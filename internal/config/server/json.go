package server

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// JsonConf — слой конфигурации из JSON-файла.
type JsonConf struct {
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
}

// NewJson создаёт слой JSON-конфигурации.
// filePath — пусь к файлу конфигурации
// cfgProvider — внутренний слой (env/flag/default), которому делегируем (на случай, если поменяется приоритет).
//
// Ошибки чтения/парсинга/валидации JSON возвращаются сразу, чтобы битый конфиг падал на старте, а не в середине работы.
func NewJson(filePath string, cfgProvider ConfigProvider) (*JsonConf, error) {
	filePath = strings.TrimSpace(filePath)

	jsonConf := &JsonConf{
		cfgProvider: cfgProvider,
	}

	if filePath != "" {
		err := loadJSON(filePath, &jsonConf.cfg)
		if err != nil {
			return nil, err
		}
	}

	return jsonConf, nil
}

func (c *JsonConf) Address() string {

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
func (c *JsonConf) StoreInterval() *time.Duration {
	if c.cfg.MetricStoreInterval != nil && *c.cfg.MetricStoreInterval != "" {
		if v, err := intervalDuration(c.cfg.MetricStoreInterval); err == nil {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.StoreInterval()
	}
	return nil
}
func (c *JsonConf) FileStoragePath() string {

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
func (c *JsonConf) Restore() *bool {
	if c.cfg.MetricRestore != nil {
		return c.cfg.MetricRestore
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.Restore()
	}
	return nil
}

func (c *JsonConf) SignKey() string {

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

func (c *JsonConf) AuditFile() string {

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

func (c *JsonConf) AuditURL() string {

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

func (c *JsonConf) CryptoKey() string {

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

func (c *JsonConf) DSN() string {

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

const maxConfigSize = 512 * 1024 // 512 Kib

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

// intervalDuration парсит строку в duration.
//
// Ошибка, если строка непустая, но не парсится, отрицательна или равна 0.
// Пустая строка/nil — это «не задано», возвращается (0, nil),
// чтобы геттер мог делегировать нижнему слою без ошибки.
func intervalDuration(s *string) (*time.Duration, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	d, err := time.ParseDuration(*s)
	if err != nil {
		return nil, fmt.Errorf("parse duration %q: %w", *s, err)
	}
	if d <= 0 {
		return nil, fmt.Errorf("duration %q must be > 0", *s)
	}
	return &d, nil
}
