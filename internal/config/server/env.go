package server

import (
	"fmt"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

type Env struct {
	cfg         envCfg
	cfgProvider ConfigProvider
}

type envCfg struct {
	Addr                  string `env:"ADDRESS"`
	MetricStoreInterval   *uint  `env:"STORE_INTERVAL"`
	MetricFileStoragePath string `env:"FILE_STORAGE_PATH"`
	MetricRestore         *bool  `env:"RESTORE"`
	Key                   string `env:"KEY"`
	AuditFile             string `env:"AUDIT_FILE"`
	AuditURL              string `env:"AUDIT_URL"`
	CryptoKey             string `env:"CRYPTO_KEY"`
	DSN                   string `env:"DATABASE_DSN"`
	TrustedSubnet         string `env:"TRUSTED_SUBNET"`
	GRPCAddress           string `env:"GRPC_ADDRESS"`
}

func NewEnv(cfgProvider ConfigProvider) (*Env, error) {
	return NewEnvWithOptions(nil, cfgProvider)
}

// NewEnvWithOptions - Конструктор с опциями
func NewEnvWithOptions(opts *env.Options, cfgProvider ConfigProvider) (*Env, error) {
	var cfg envCfg
	var err error

	if opts != nil {
		err = env.ParseWithOptions(&cfg, *opts)
	} else {
		err = env.Parse(&cfg)
	}

	if err != nil {
		return nil, err
	}

	err = validateCIDR(cfg.TrustedSubnet)
	if err != nil {
		return nil, fmt.Errorf("trusted_subnet: %w", err)
	}

	return &Env{
		cfg:         cfg,
		cfgProvider: cfgProvider,
	}, nil
}

func (env *Env) Address() string {
	if v := strings.TrimSpace(env.cfg.Addr); v != "" {
		return v
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.Address()
	}
	return ""
}
func (env *Env) StoreInterval() *time.Duration {

	if env.cfg.MetricStoreInterval != nil {
		return new(time.Duration(*env.cfg.MetricStoreInterval) * time.Second)
	}

	if env.cfgProvider != nil {
		return env.cfgProvider.StoreInterval()
	}

	return nil
}
func (env *Env) FileStoragePath() string {

	if v := strings.TrimSpace(env.cfg.MetricFileStoragePath); v != "" {
		return v
	}

	if env.cfgProvider != nil {
		return env.cfgProvider.FileStoragePath()
	}
	return ""
}
func (env *Env) Restore() *bool {
	if env.cfg.MetricRestore != nil {
		return env.cfg.MetricRestore
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.Restore()
	}
	return nil
}
func (env *Env) SignKey() string {
	if v := strings.TrimSpace(env.cfg.Key); v != "" {
		return v
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.SignKey()
	}
	return ""
}
func (env *Env) AuditFile() string {

	if v := strings.TrimSpace(env.cfg.AuditFile); v != "" {
		return v
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.AuditFile()
	}

	return ""
}
func (env *Env) AuditURL() string {

	if v := strings.TrimSpace(env.cfg.AuditURL); v != "" {
		return v
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.AuditURL()
	}
	return ""
}

func (env *Env) CryptoKey() string {

	if v := strings.TrimSpace(env.cfg.CryptoKey); v != "" {
		return v
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.CryptoKey()
	}
	return ""
}

func (env *Env) DSN() string {

	if v := strings.TrimSpace(env.cfg.DSN); v != "" {
		return v
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.DSN()
	}
	return ""
}

func (env *Env) TrustedSubnet() string {

	if v := strings.TrimSpace(env.cfg.TrustedSubnet); v != "" {
		return v
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.TrustedSubnet()
	}
	return ""
}

func (env *Env) GRPCAddress() string {
	if v := strings.TrimSpace(env.cfg.GRPCAddress); v != "" {
		return v
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.GRPCAddress()
	}
	return ""
}
