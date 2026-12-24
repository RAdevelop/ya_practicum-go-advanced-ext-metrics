package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/agent"
	configAgent "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/config/agent"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/logger"
	models "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/model"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/service/collector"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/service/metric/sender"
)

var (
	buildVersion string
	buildDate    string
	buildCommit  string
)

func main() {
	printBuildInfo()

	logApp := logger.New()
	logApp.Info("gRPC agent starting")

	agFlags := &configAgent.Flags{}
	agFlags.GRPCAddress = flag.String("g", configAgent.GRPCAddress, `Адрес gRPC-сервера: "host:port"`)
	agFlags.IntervalReport = flag.Uint("r", configAgent.ReportInterval, `Частота в секундах для отправки метрик на сервер`)
	agFlags.IntervalPoll = flag.Uint("p", configAgent.PollInterval, `Частота в секундах для сбора метрик`)
	agFlags.SignKey = flag.String("k", configAgent.SignKey, `Ключ для подписи запроса`)
	agFlags.RateLimit = flag.Uint("l", configAgent.RateLimit, `Количество одновременно исходящих запросов на сервер`)
	agFlags.CryptoKey = flag.String("crypto-key", configAgent.CryptoKey, `Путь до файла с публичным ключом (PEM)`)
	agFlags.Config = flag.String("c", "", `Путь до JSON-файла конфигурации`)
	flag.StringVar(agFlags.Config, "config", "", `Путь до JSON-файла конфигурации (синоним -c)`)
	flag.Parse()

	explicitFlags := make(map[string]bool)
	flag.Visit(func(f *flag.Flag) {
		explicitFlags[f.Name] = true
	})

	agentConfig, err := configAgentInit(agFlags, explicitFlags)
	if err != nil {
		logApp.Error("configAgentInit", "error", err)
		return
	}

	grpcAgent, err := agent.NewGRPC(agentConfig)
	if err != nil {
		logApp.Error("agent.NewGRPC", "error", err)
		return
	}
	defer func() {
		if closeErr := grpcAgent.Close(); closeErr != nil {
			logApp.Error("grpcAgent.Close", "error", closeErr)
		}
	}()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer cancel()

	pollInterval := time.Duration(agentConfig.PollInterval()) * time.Second
	if pollInterval <= 0 {
		logApp.Error("invalid poll_interval", "value", agentConfig.PollInterval())
		return
	}
	reportInterval := time.Duration(agentConfig.ReportInterval()) * time.Second
	if reportInterval <= 0 {
		logApp.Error("invalid report_interval", "value", agentConfig.ReportInterval())
		return
	}
	rateLimit := int(agentConfig.RateLimit())
	if rateLimit < 1 {
		rateLimit = 1
	}

	metricSender := sender.NewGRPC(grpcAgent, logApp)
	metricCollector := collector.New(logApp)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		metricCollector.RunPollWorker(ctx, pollInterval)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		metricCollector.RunPsutilWorker(ctx, pollInterval)
	}()

	jobs := make(chan []models.Metrics, rateLimit)
	wg.Add(rateLimit)
	for i := 0; i < rateLimit; i++ {
		go func(id int) {
			defer wg.Done()
			metricSender.RunWorker(ctx, id, jobs)
		}(i)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		metricCollector.RunReportWorker(ctx, reportInterval, jobs)
	}()

	<-ctx.Done()
	logApp.Info("gRPC agent shutting down")

	wg.Wait()
}

func printBuildInfo() {
	fmt.Printf("Build version: %s\n", orNA(buildVersion))
	fmt.Printf("Build date: %s\n", orNA(buildDate))
	fmt.Printf("Build commit: %s\n", orNA(buildCommit))
}

func orNA(s string) string {
	if s == "" {
		return "N/A"
	}
	return s
}

func jsonConfigPath(agFlags *configAgent.Flags) string {
	var jsonFilePath string
	if agFlags.Config != nil && strings.TrimSpace(*agFlags.Config) != "" {
		jsonFilePath = strings.TrimSpace(*agFlags.Config)
	} else if v, ok := os.LookupEnv("CONFIG"); ok {
		if v = strings.TrimSpace(v); v != "" {
			jsonFilePath = v
		}
	}
	return jsonFilePath
}

func configAgentInit(agFlags *configAgent.Flags, explicitFlags map[string]bool) (*configAgent.Config, error) {
	jsonCfgPath := jsonConfigPath(agFlags)
	configAgentJSON, err := configAgent.NewJSON(jsonCfgPath, configAgent.NewDefault())
	if err != nil {
		return nil, fmt.Errorf("error load json config: %w", err)
	}

	configAgentEnv, err := configAgent.NewEnv(configAgentJSON)
	if err != nil {
		return nil, fmt.Errorf("error creating configAgent environment variable: %w", err)
	}

	flagLayer := configAgent.NewFlag(agFlags, explicitFlags, configAgentEnv)

	return configAgent.New(flagLayer), nil
}
