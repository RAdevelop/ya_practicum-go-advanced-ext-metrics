package agent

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
	Addr           *string `json:"address"`
	IntervalReport *string `json:"report_interval"`
	IntervalPoll   *string `json:"poll_interval"`
	Key            *string `json:"key"`
	RateLimit      *uint   `json:"rate_limit"`
	CryptoKey      *string `json:"crypto_key"`
	GRPCAddr       *string `json:"grpc_address"`
}

// NewJSON создаёт слой JSON-конфигурации.
// filePath — пусь к файлу конфигурации
// cfgProvider — внутренний слой (env/flag/default), которому делегируем (на случай, если поменяется приоритет).
//
// Ошибки чтения/парсинга/валидации JSON возвращаются сразу, чтобы битый конфиг падал на старте, а не в середине работы.
func NewJSON(filePath string, cfgProvider ConfigProvider) (*JSONConf, error) {
	filePath = strings.TrimSpace(filePath)

	jsonConf := &JSONConf{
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

func (c *JSONConf) ReportInterval() uint {
	if c.cfg.IntervalReport != nil && *c.cfg.IntervalReport != "" {
		if v, err := intervalSeconds(c.cfg.IntervalReport); err == nil {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.ReportInterval()
	}
	return 0
}

func (c *JSONConf) PollInterval() uint {
	if c.cfg.IntervalPoll != nil && *c.cfg.IntervalPoll != "" {
		if v, err := intervalSeconds(c.cfg.IntervalPoll); err == nil {
			return v
		}
	}

	if c.cfgProvider != nil {
		return c.cfgProvider.PollInterval()
	}
	return 0
}

func (c *JSONConf) SignKey() string {
	if c.cfg.Key != nil && *c.cfg.Key != "" {
		return *c.cfg.Key
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.SignKey()
	}
	return ""
}

func (c *JSONConf) RateLimit() uint {
	if c.cfg.RateLimit != nil {
		return *c.cfg.RateLimit
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.RateLimit()
	}
	return 0
}

func (c *JSONConf) CryptoKey() string {
	if c.cfg.CryptoKey != nil && *c.cfg.CryptoKey != "" {
		return *c.cfg.CryptoKey
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.CryptoKey()
	}
	return ""
}

func (c *JSONConf) GRPCAddress() string {
	if c.cfg.GRPCAddr != nil {
		if v := strings.TrimSpace(*c.cfg.GRPCAddr); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.GRPCAddress()
	}
	return ""
}

// validate проверяет поля, заданные в JSON: интервалы должны парситься
// в положительный duration (иначе NewTicker(0) запаникует), rate_limit > 0.
func (c *JSONConf) validate() error {
	if _, err := intervalSeconds(c.cfg.IntervalReport); err != nil {
		return fmt.Errorf("report_interval: %w", err)
	}
	if _, err := intervalSeconds(c.cfg.IntervalPoll); err != nil {
		return fmt.Errorf("poll_interval: %w", err)
	}
	if c.cfg.RateLimit != nil && *c.cfg.RateLimit == 0 {
		return fmt.Errorf("rate_limit: must be > 0")
	}
	return nil
}

// intervalSeconds парсит duration-строку в секунды.
//
// Ошибка, если строка непустая, но не парсится, отрицательна или равна 0.
// Пустая строка/nil — это «не задано», возвращается (0, nil),
// чтобы геттер мог делегировать нижнему слою без ошибки.
func intervalSeconds(s *string) (uint, error) {
	if s == nil || *s == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(*s)
	if err != nil {
		return 0, fmt.Errorf("parse duration %q: %w", *s, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("duration %q must be > 0", *s)
	}
	return uint(d / time.Second), nil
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
