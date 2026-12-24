// Package agent предоставляет конфигурацию агента.
package agent

import "strings"

// ConfigProvider - абстракция над работой настроек для агента (они могут быть получены из: ENV переменных, INI файла, БД, и т.п.)
type ConfigProvider interface {
	Address() string
	ReportInterval() uint
	PollInterval() uint
	SignKey() string
	RateLimit() uint
	CryptoKey() string // Путь к публичному ключу
	GRPCAddress() string
}

type Config struct {
	addr           string
	intervalReport uint
	intervalPoll   uint
	signKey        string
	rateLimit      uint
	cryptoKey      string
	grpcAddr       string
}

func New(cfgProvider ConfigProvider) *Config {

	cfg := &Config{}

	cfg.AddressSet(cfgProvider.Address())
	cfg.ReportIntervalSet(cfgProvider.ReportInterval())
	cfg.PollIntervalSet(cfgProvider.PollInterval())
	cfg.SignKeySet(cfgProvider.SignKey())
	cfg.RateLimitSet(cfgProvider.RateLimit())
	cfg.CryptoKeySet(cfgProvider.CryptoKey())
	cfg.GRPCAddressSet(cfgProvider.GRPCAddress())

	return cfg
}

// ReportInterval - позволяет переопределять `reportInterval`.
func (c *Config) ReportInterval() uint {
	return c.intervalReport
}
func (c *Config) ReportIntervalSet(intervalReport uint) {
	c.intervalReport = intervalReport
}

// PollInterval - позволяет переопределять `pollInterval`.
func (c *Config) PollInterval() uint {
	return c.intervalPoll
}
func (c *Config) PollIntervalSet(intervalPoll uint) {
	c.intervalPoll = intervalPoll
}

// Address - отвечает за адрес эндпоинта HTTP-сервера.
func (c *Config) Address() string {
	return c.addr
}
func (c *Config) AddressSet(addr string) {
	c.addr = addr
}

// SignKey - отвечает за ключ для подписи запроса
func (c *Config) SignKey() string {
	return c.signKey
}
func (c *Config) SignKeySet(signKey string) {
	c.signKey = signKey
}
func (c *Config) RateLimit() uint {
	return c.rateLimit
}
func (c *Config) RateLimitSet(rateLimit uint) {
	c.rateLimit = rateLimit
}

// CryptoKey - пусть до файла публичного ключа
func (c *Config) CryptoKey() string {
	return c.cryptoKey
}

func (c *Config) CryptoKeySet(v string) {
	v = strings.TrimSpace(v)
	if v != "" {
		c.cryptoKey = v
	}
}

func (c *Config) GRPCAddress() string { return c.grpcAddr }

func (c *Config) GRPCAddressSet(v string) {
	v = strings.TrimSpace(v)
	if v != "" {
		c.grpcAddr = v
	}
}
