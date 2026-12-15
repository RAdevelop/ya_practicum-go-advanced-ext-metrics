package main

/*
В поисках работы.
Резюме: https://hh.ru/resume/135dcec0ff000cd3850039ed1f736563726574
ЗП обсуждается.
*/
import (
	"context"
	"crypto/rsa"
	"errors"
	"flag"
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	configDB "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/config/db"
	configServer "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/config/server"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/crypto"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/handler"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/handler/appcontext"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/logger"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/repository"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/repository/database"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/router"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/service"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/service/audit"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/service/metric"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/service/snapshot"
)

var (
	buildVersion     string
	buildDate        string
	buildCommit      string
	useMemoryStorage bool
)

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer stop()

	printBuildInfo()

	logApp := logger.New()
	logApp.Info("service starting")

	srvFlags := &configServer.Flags{}
	srvFlags.Address = flag.String("a", configServer.Address, `Server address pattern: "host:port"`)
	srvFlags.StoreInterval = flag.Uint("i", configServer.StoreInterval, `интервал времени в секундах, по истечении которого текущие показания сервера сохраняются на диск (по умолчанию 300 секунд, значение 0 делает запись синхронной)`)
	srvFlags.FileStoragePath = flag.String("f", configServer.FileStoragePath, `путь до файла, куда сохраняются текущие значения`)
	srvFlags.Restore = flag.Bool("r", configServer.Restore, `булево значение (true/false), определяющее, следует ли загружать ранее сохранённые значения из указанного файла при старте сервера.`)
	srvFlags.DSN = flag.String("d", configServer.DSN, `Строка с адресом подключения к БД`)
	srvFlags.SignKey = flag.String("k", configServer.SignKey, `Ключ для проверки подписи запроса, и для подписи ответа`)
	srvFlags.AuditFile = flag.String("audit-file", configServer.AuditFile, `Путь к файлу, в который сохраняются логи аудита. Если параметр не передан, аудит должен быть отключён.`)
	srvFlags.AuditURL = flag.String("audit-url", configServer.AuditURL, `Полный URL, по которому отправляются логи аудита. Если параметр не передан, аудит должен быть отключён.`)
	srvFlags.CryptoKey = flag.String("crypto-key", configServer.CryptoKey, `Путь до файла с приватным ключом (PEM)`)
	srvFlags.Config = flag.String("c", "", `Путь до JSON-файла конфигурации`)
	flag.StringVar(srvFlags.Config, "config", "", `Путь до JSON-файла конфигурации (синоним -c)`)
	srvFlags.TrustedSubnet = flag.String("t", configServer.TrustedSubnet, `Строковое представление бесклассовой адресации (CIDR)`)

	flag.Parse()

	explicitFlags := make(map[string]bool)
	flag.Visit(func(f *flag.Flag) {
		explicitFlags[f.Name] = true
	})

	serverConfig, err := configServerInit(srvFlags, explicitFlags)
	if err != nil {
		logApp.Error("configServerInit", "error", err)
		return
	}

	privateKey, err := cryptoPrivateKey(serverConfig)
	if err != nil {
		logApp.Error("load private key", "error", err)
		return
	}

	dbConfig, err := dbConfigInit(serverConfig)
	if err != nil {
		logApp.Error("dbConfigInit", "error", err)
		return
	}

	var metricStorage metric.Storage

	if dbConfig.DSN() == "" {
		metricStorage = repository.NewMemory()
		useMemoryStorage = true
	} else {
		var db *database.DB
		db, err = database.NewDB(ctx, dbConfig, logApp)
		if err != nil {
			useMemoryStorage = true
			logApp.Error("db", "error", err)
		} else {
			defer db.Close()
			useMemoryStorage = false
		}

		metricStorage = repository.NewDatabase(db)
	}

	metricSnapshot, err := snapshot.NewFiler(metricStorage, serverConfig.FileStoragePath())
	if err != nil {
		logApp.Error("snapshot.NewFiler", "error", err)
		return
	}

	serviceManager := service.NewManager(metricStorage, metricSnapshot)
	var metricManager service.MetricManagementAble = serviceManager

	var publisher *audit.Publisher
	auditors := initAuditorSubscribers(serverConfig, logApp)
	if len(auditors) > 0 {
		publisher = audit.NewPublisher(logApp, auditors...)
		metricManager = audit.NewDecorator(serviceManager, publisher)
	}
	// Закрываем аудиторы при любом выходе из main: и по ошибке, и после graceful shutdown.
	defer closeAuditorSubscribers(auditors, logApp)

	appContext := &appcontext.AppContext{
		Logger:     logApp,
		Config:     serverConfig,
		PrivateKey: privateKey,
	}
	h := handler.New(metricManager, appContext)
	r := router.New(h, appContext)

	if useMemoryStorage {
		metricSnapshotTask(ctx, metricManager, logApp, serverConfig)
	}

	// pprof на отдельном порту, только для профилирования
	go func() {
		const pprofAddr = "localhost:6060"
		if errPprofSrv := http.ListenAndServe(pprofAddr, nil); errPprofSrv != nil {
			logApp.Error("pprof server", "error", errPprofSrv)
		}
	}()

	srv := &http.Server{
		Addr:    serverConfig.Address(),
		Handler: r,
	}

	// shutdownDone получает результат Shutdown. main ждёт его после
	// ListenAndServe, чтобы финальный снапшот не начался раньше, чем
	// завершатся все активные обработчики.
	shutdownDone := make(chan error, 1)

	go func() {
		<-ctx.Done()
		logApp.Info("shutdown signal received, stopping HTTP server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		// Shutdown возвращается, когда все активные соединения завершены
		// или когда истёк shutdownCtx.
		shutdownErr := srv.Shutdown(shutdownCtx)
		shutdownDone <- shutdownErr
		logApp.Info("HTTP server stopped")
	}()

	err = srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		logApp.Error("ListenAndServe", "error", err)
		return
	}

	logApp.Info("HTTP server listener closed, waiting for active handlers to finish")

	// Дожидаемся результата Shutdown: ListenAndServe вернулся сразу после
	// закрытия слушателя, а Shutdown ещё ждёт активные обработчики. Без
	// этого финальный снапшот мог бы не включить метрику из последнего
	// запроса, который ещё обрабатывается.
	if shutdownErr := <-shutdownDone; shutdownErr != nil {
		logApp.Error("server shutdown", "error", shutdownErr)
	}

	logApp.Info("HTTP server shut down, starting graceful shutdown")

	// Сервер остановлен, все активные обработчики завершены — новые события
	// аудита не появляются, все изменения метрик уже в хранилище.
	// Финальный снапшот: тик-горутина уже не сработает по отменённому контексту.
	if useMemoryStorage {
		if err = metricManager.MetricSnapshotSave(context.Background()); err != nil {
			logApp.Error("final MetricSnapshotSave", "error", err)
		} else {
			logApp.Info("final metric snapshot saved")
		}
	}

	// дожидаемся, пока воркеры допишут всё из буферов каналов
	if publisher != nil {
		publisher.Stop()
		logApp.Info("audit publisher stopped, all buffered events flushed")
	}

	// После Stop ни одна Save не идёт — аудиторы можно закрывать.
	// defer вызовет это ещё раз, повторный Close безопасен.
	closeAuditorSubscribers(auditors, logApp)

	logApp.Info("service stopped")
}

func metricSnapshotTask(ctx context.Context, metricManager service.MetricManagementAble, logger logger.Logger, config configServer.ConfigProvider) {

	if config.Restore() != nil && *config.Restore() {
		err := metricManager.MetricSnapshotLoad(ctx)
		if err != nil {
			logger.Error("metricManager MetricSnapshotLoad", "error", err)
		}
	}

	go saver(ctx, metricManager, logger, config)
}

func saver(ctx context.Context, metricManager service.MetricManagementAble, logger logger.Logger, config configServer.ConfigProvider) {

	if config.StoreInterval() == nil || *config.StoreInterval() <= 0 {
		return
	}

	metricStoreIntervalTicker := time.NewTicker(*config.StoreInterval())
	defer metricStoreIntervalTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info("saver goroutine stopped")
			return
		case <-metricStoreIntervalTicker.C:
			err := metricManager.MetricSnapshotSave(ctx)
			if err != nil {
				logger.Error("MetricInitializer", "error", err)
			}
		}
	}
}

// initAuditorSubscribers - формируем список аудиторов-подписчиков для сбора аудита метрик
func initAuditorSubscribers(serverConfig *configServer.Config, logger logger.Logger) []audit.Auditor {

	var auditors []audit.Auditor
	if serverConfig.AuditFile() != "" {
		fileAuditor, err := audit.NewFileAuditor(serverConfig.AuditFile())
		if err != nil {
			logger.Error("audit.NewFileAuditor", "error", err)
		} else {
			logger.Info("file auditor initialized", "path", serverConfig.AuditFile())
			auditors = append(auditors, fileAuditor)
		}
	}
	if serverConfig.AuditURL() != "" {
		logger.Info("http auditor initialized", "url", serverConfig.AuditURL())
		auditors = append(auditors, audit.NewHTTPAuditor(serverConfig.AuditURL()))
	}

	return auditors
}

// closeAuditorSubscribers - выполняем закрытие аудиторов (файловые дескрипторы, http соединения и тп.)
func closeAuditorSubscribers(auditors []audit.Auditor, logger logger.Logger) {
	for _, auditor := range auditors {
		err := auditor.Close()
		if err != nil {
			logger.Error("auditor.Close", "error", err)
		}
	}
	if len(auditors) > 0 {
		logger.Info("auditors closed")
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

func cryptoPrivateKey(serverConfig *configServer.Config) (*rsa.PrivateKey, error) {

	if serverConfig.CryptoKey() == "" {
		return nil, nil
	}

	privateKey, err := crypto.LoadPrivateKey(serverConfig.CryptoKey())
	if err != nil {
		return nil, fmt.Errorf("load private key: %w", err)
	}

	return privateKey, nil
}

func jsonConfigPath(srvFlags *configServer.Flags) string {
	var jsonFilePath string
	if srvFlags.Config != nil && strings.TrimSpace(*srvFlags.Config) != "" {
		jsonFilePath = strings.TrimSpace(*srvFlags.Config)
	} else if v, ok := os.LookupEnv("CONFIG"); ok {
		if v = strings.TrimSpace(v); v != "" {
			jsonFilePath = v
		}
	}
	return jsonFilePath
}

func configServerInit(srvFlags *configServer.Flags, explicitFlags map[string]bool) (*configServer.Config, error) {
	jsonCfgPath := jsonConfigPath(srvFlags)
	configServerJSON, err := configServer.NewJSON(jsonCfgPath, configServer.NewDefault())
	if err != nil {
		return nil, fmt.Errorf("error load json config: %w", err)
	}

	configServerEnv, err := configServer.NewEnv(configServerJSON)
	if err != nil {
		return nil, fmt.Errorf("error load env config: %w", err)
	}

	flagLayer := configServer.NewFlag(srvFlags, explicitFlags, configServerEnv)

	return configServer.New(flagLayer), nil
}

func dbConfigInit(serverConfig *configServer.Config) (*configDB.Config, error) {
	configDBEnv, err := configDB.NewEnv()
	if err != nil {
		return nil, fmt.Errorf("error load db env config: %w", err)
	}

	dbConfig := configDB.New(configDBEnv)
	if serverConfig.DSN() != "" {
		dbConfig.DSNSet(serverConfig.DSN())
	}

	return dbConfig, nil
}
