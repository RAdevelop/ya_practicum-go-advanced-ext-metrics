package main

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

type agentFlags struct {
	IntervalReport *uint
	IntervalPoll   *uint
	SignKey        *string
	RateLimit      *uint
	CryptoKey      *string
	Config         *string
}

func main() {

	printBuildInfo()

	logApp := logger.New()

	srvAddress := &agent.ServerAddress{Host: "localhost", Port: 8080}

	agFlags := &agentFlags{}
	flag.Var(srvAddress, "a", `Адрес сервера: "host:port" без схемы`)
	agFlags.IntervalReport = flag.Uint("r", 10, `Частота в секундах для отправки метрик на сервер`)
	agFlags.IntervalPoll = flag.Uint("p", 2, `Частота в секундах для сбора метрик`)
	agFlags.SignKey = flag.String("k", "", `Ключ для подписи запроса`)
	agFlags.RateLimit = flag.Uint("l", 10, `Количество одновременно исходящих запросов на сервер`)
	agFlags.CryptoKey = flag.String("crypto-key", "", `Путь до файла с публичным ключом (PEM)`)
	agFlags.Config = flag.String("c", "", `Путь до JSON-файла конфигурации`)
	flag.StringVar(agFlags.Config, "config", "", `Путь до JSON-файла конфигурации (синоним -c)`)
	flag.Parse()

	// TODO env(flag(file(default)))

	jsonCfgPath := jsonConfigPath(agFlags)

	configAgentJson, err := configAgent.NewJson(jsonCfgPath, nil)
	if err != nil {
		logApp.Error("error", fmt.Errorf("error load json config: %w", err))
		return
	}

	configAgentEnv, err := configAgent.NewEnv(configAgentJson)
	if err != nil {
		logApp.Error("error", fmt.Errorf("error creating configAgent environment variable: %w", err))
		return
	}

	agentConfig := configAgent.New(configAgentEnv)
	agentConfigUpdate(agentConfig, srvAddress.String(), agFlags)

	//TODO del
	fmt.Println("agentConfig.Address(): ", agentConfig.Address())
	fmt.Println("agentConfig.ReportInterval(): ", agentConfig.ReportInterval())
	fmt.Println("agentConfig.PollInterval(): ", agentConfig.PollInterval())
	fmt.Println("agentConfig.SignKey(): ", agentConfig.SignKey())
	fmt.Println("agentConfig.RateLimit(): ", agentConfig.RateLimit())
	fmt.Println("agentConfig.CryptoKey(): ", agentConfig.CryptoKey())
	//return //TODO del

	var pubKey *rsa.PublicKey
	if agentConfig.CryptoKey() != "" {
		pubKey, err = crypto.LoadPublicKey(agentConfig.CryptoKey())
		if err != nil {
			logApp.Error("load public key", "err", err)
			return
		}
	}

	httpClient := resty.New()
	httpClient.SetBaseURL("http://" + agentConfig.Address())
	httpClient.SetTimeout(5 * time.Second)
	httpAgent := agent.New(httpClient, agentConfig, pubKey)

	// Контекст, который отменяется по SIGINT/SIGTERM.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	pollInterval := time.Duration(agentConfig.PollInterval()) * time.Second
	reportInterval := time.Duration(agentConfig.ReportInterval()) * time.Second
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

func agentConfigUpdate(agentConfig *configAgent.Config, srvAddress string, agFlags *agentFlags) {

	if agentConfig == nil {
		return
	}

	if agentConfig.Address() == "" {
		agentConfig.AddressSet(srvAddress)
	}

	if agFlags == nil {
		return
	}

	if agentConfig.ReportInterval() == 0 && agFlags.IntervalReport != nil {
		agentConfig.ReportIntervalSet(*agFlags.IntervalReport)
	}

	if agentConfig.PollInterval() == 0 && agFlags.IntervalPoll != nil {
		agentConfig.PollIntervalSet(*agFlags.IntervalPoll)
	}

	if agentConfig.SignKey() == "" && agFlags.SignKey != nil {
		agentConfig.SignKeySet(*agFlags.SignKey)
	}

	if agentConfig.RateLimit() == 0 && agFlags.RateLimit != nil {
		agentConfig.RateLimitSet(*agFlags.RateLimit)
	}

	if agentConfig.CryptoKey() == "" && agFlags.CryptoKey != nil {
		agentConfig.CryptoKeySet(*agFlags.CryptoKey)
	}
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

func jsonConfigPath(agFlags *agentFlags) string {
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
