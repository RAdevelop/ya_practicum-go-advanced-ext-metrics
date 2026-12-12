package main

/*
В поисках работы.
Резюме: https://hh.ru/resume/135dcec0ff000cd3850039ed1f736563726574
ЗП обсуждается.
*/
import (
	"context"
	"crypto/rsa"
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
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/crypto"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/logger"
	models "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/model"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/service/collector"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/service/metric/sender"
	"github.com/go-resty/resty/v2"
)

var (
	buildVersion string
	buildDate    string
	buildCommit  string
)

func main() {

	printBuildInfo()

	logApp := logger.New()
	agFlags := &configAgent.Flags{}
	agFlags.Address = flag.String("a", configAgent.Address, `Адрес сервера: "host:port" без схемы`)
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

	pubKey, err := cryptoPublicKey(agentConfig)
	if err != nil {
		logApp.Error("load public key", "error", err)
		return
	}

	httpClient := resty.New()
	httpClient.SetBaseURL("http://" + agentConfig.Address())
	httpClient.SetTimeout(5 * time.Second)
	httpAgent := agent.New(httpClient, agentConfig, pubKey)

	// Контекст, отменяемый по SIGINT/SIGTERM/SIGQUIT.
	// Отмена означает «пора останавливаться», но НЕ «оборвать in-flight запросы».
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

	metricSender := sender.New(httpAgent, logApp)
	// Общий буфер метрик, защищённый мьютексом.
	metricCollector := collector.New(logApp)

	var wg sync.WaitGroup

	// 1. Горутина сбора runtime-метрик.
	wg.Add(1)
	go func() {
		defer wg.Done()
		metricCollector.RunPollWorker(ctx, pollInterval)
	}()

	// 2. Горутина сбора gopsutil-метрик.
	wg.Add(1)
	go func() {
		defer wg.Done()
		metricCollector.RunPsutilWorker(ctx, pollInterval)
	}()

	// 3. Пул воркеров-отправителей.
	jobs := make(chan []models.Metrics, rateLimit)
	wg.Add(rateLimit)
	for i := 0; i < rateLimit; i++ {
		go func(id int) {
			defer wg.Done()
			metricSender.RunWorker(ctx, id, jobs)
		}(i)
	}

	// 4. Горутина, которая раз в reportInterval забирает снапшот буфера
	//    и кладёт его в jobs.
	wg.Add(1)
	go func() {
		defer wg.Done()
		metricCollector.RunReportWorker(ctx, reportInterval, jobs)
	}()

	// Ждём сигнал завершения.
	<-ctx.Done()
	logApp.Info("agent shutting down")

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

func cryptoPublicKey(agentConfig *configAgent.Config) (*rsa.PublicKey, error) {

	if agentConfig.CryptoKey() == "" {
		return nil, nil
	}

	pubKey, err := crypto.LoadPublicKey(agentConfig.CryptoKey())
	if err != nil {
		return nil, fmt.Errorf("load public key error %w", err)
	}
	return pubKey, nil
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

	agentConfig := configAgent.New(flagLayer)

	return agentConfig, nil
}
