package server

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// JSONConf — слой конфигурации из JSON-файла.
type JSONConf struct {
	cfg         jsonCfg
	cfgProvider ConfigProvider
}

// jsonCfg — «сырое» содержимое JSON. Указатели, чтобы отличать
// «поле отсутствует» (nil) от «поле задано» (даже пустой строкой/нулём).
type jsonCfg struct {
	Addr                  *string `json:"address"`
	MetricStoreInterval   *string `json:"store_interval"`
	MetricFileStoragePath *string `json:"store_file"`
	MetricRestore         *bool   `json:"restore"`
	Key                   *string `json:"key"`
	AuditFile             *string `json:"audit_file"`
	AuditURL              *string `json:"audit_url"`
	CryptoKey             *string `json:"crypto_key"`
	DSN                   *string `json:"database_dsn"`
	TrustedSubnet         *string `json:"trusted_subnet"`
	GRPCAddress           *string `json:"grpc_address"`
}

// NewJSON создаёт слой JSON-конфигурации.
// filePath — путь к файлу конфигурации.
// cfgProvider — внутренний слой (env/flag/default), которому делегируем
// (на случай, если поменяется приоритет).
//
// Ошибки чтения/парсинга/валидации JSON возвращаются сразу, чтобы битый
// конфиг падал на старте, а не в середине работы.
func NewJSON(filePath string, cfgProvider ConfigProvider) (*JSONConf, error) {
	filePath = strings.TrimSpace(filePath)

	jsonConf := &JSONConf{
		cfgProvider: cfgProvider,
	}

	if filePath != "" {
		if err := loadJSON(filePath, &jsonConf.cfg); err != nil {
			return nil, err
		}
		if err := jsonConf.validate(); err != nil {
			return nil, fmt.Errorf("validate config %q: %w", filePath, err)
		}
	}

	return jsonConf, nil
}

func (c *JSONConf) Address() string {
	if c.cfg.Addr != nil {
		if v := strings.TrimSpace(*c.cfg.Addr); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.Address()
	}
	return ""
}

func (c *JSONConf) StoreInterval() *time.Duration {
	if c.cfg.MetricStoreInterval != nil && *c.cfg.MetricStoreInterval != "" {
		v, err := intervalDuration(c.cfg.MetricStoreInterval)
		if err != nil {
			// Не должно случиться: NewJSON провалидировал.
			// Не делегируем, иначе вместо синхронной записи
			// может включиться сохранение по таймеру.
			return nil
		}
		return v // включая указатель на 0
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.StoreInterval()
	}
	return nil
}

func (c *JSONConf) FileStoragePath() string {
	if c.cfg.MetricFileStoragePath != nil {
		if v := strings.TrimSpace(*c.cfg.MetricFileStoragePath); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.FileStoragePath()
	}
	return ""
}

func (c *JSONConf) Restore() *bool {
	if c.cfg.MetricRestore != nil {
		return c.cfg.MetricRestore
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.Restore()
	}
	return nil
}

func (c *JSONConf) SignKey() string {
	if c.cfg.Key != nil {
		if v := strings.TrimSpace(*c.cfg.Key); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.SignKey()
	}
	return ""
}

func (c *JSONConf) AuditFile() string {
	if c.cfg.AuditFile != nil {
		if v := strings.TrimSpace(*c.cfg.AuditFile); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.AuditFile()
	}
	return ""
}

func (c *JSONConf) AuditURL() string {
	if c.cfg.AuditURL != nil {
		if v := strings.TrimSpace(*c.cfg.AuditURL); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.AuditURL()
	}
	return ""
}

func (c *JSONConf) CryptoKey() string {
	if c.cfg.CryptoKey != nil {
		if v := strings.TrimSpace(*c.cfg.CryptoKey); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.CryptoKey()
	}
	return ""
}

func (c *JSONConf) DSN() string {
	if c.cfg.DSN != nil {
		if v := strings.TrimSpace(*c.cfg.DSN); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.DSN()
	}
	return ""
}

func (c *JSONConf) TrustedSubnet() string {
	if c.cfg.TrustedSubnet != nil {
		if v := strings.TrimSpace(*c.cfg.TrustedSubnet); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.TrustedSubnet()
	}
	return ""
}

func (c *JSONConf) GRPCAddress() string {
	if c.cfg.GRPCAddress != nil {
		if v := strings.TrimSpace(*c.cfg.GRPCAddress); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.GRPCAddress()
	}
	return ""
}

const maxConfigSize = 512 * 1024 // 512 KiB

func loadJSON(path string, cfg *jsonCfg) (err error) {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat config %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("config %q is not a regular file", path)
	}
	if info.Size() > maxConfigSize {
		return fmt.Errorf("config %q too large: %d bytes (max %d KiB)", path, info.Size(), maxConfigSize/1024)
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open config %q: %w", path, err)
	}
	defer func() {
		if cErr := f.Close(); cErr != nil && err == nil {
			err = fmt.Errorf("close config %q: %w", path, cErr)
		}
	}()

	dec := json.NewDecoder(io.LimitReader(f, maxConfigSize))
	dec.DisallowUnknownFields()
	if err = dec.Decode(cfg); err != nil {
		return fmt.Errorf("parse config %q: %w", path, err)
	}
	return nil
}

// validate проверяет поля, заданные в JSON. store_interval должен
// парситься в duration >= 0; "0s" валиден (синхронная запись).
func (c *JSONConf) validate() error {
	if _, err := intervalDuration(c.cfg.MetricStoreInterval); err != nil {
		return fmt.Errorf("store_interval: %w", err)
	}
	if c.cfg.TrustedSubnet != nil {
		if err := validateCIDR(*c.cfg.TrustedSubnet); err != nil {
			return fmt.Errorf("trusted_subnet: %w", err)
		}
	}
	return nil
}

// intervalDuration парсит строку в duration.
//
// nil/"" — «не задано», возвращается (nil, nil): геттер делегирует нижнему слою.
// "0s" — валидное значение (например, синхронная запись для store_interval).
// Невалидная строка или отрицательный duration — ошибка; она должна всплыть
// в NewJSON (eager), а не приводить к делегированию.
func intervalDuration(s *string) (*time.Duration, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	d, err := time.ParseDuration(*s)
	if err != nil {
		return nil, fmt.Errorf("parse duration %q: %w", *s, err)
	}
	if d < 0 {
		return nil, fmt.Errorf("duration %q must be >= 0", *s)
	}
	return &d, nil
}
