package agent

import (
	"fmt"
	"strings"

	"github.com/caarlos0/env/v11"
)

type Env struct {
	cfg         envCfg
	cfgProvider ConfigProvider
}

// envCfg — «сырое» содержимое env. Числовые поля — указатели, чтобы
// отличать «переменная не установлена» (nil) от «установлена, в т.ч. 0».
type envCfg struct {
	Addr           string `env:"ADDRESS"`
	IntervalReport *uint  `env:"REPORT_INTERVAL"`
	IntervalPoll   *uint  `env:"POLL_INTERVAL"`
	Key            string `env:"KEY"`
	RateLimit      *uint  `env:"RATE_LIMIT"`
	CryptoKey      string `env:"CRYPTO_KEY"`
	GRPCAddr       string `env:"GRPC_ADDRESS"`
}

func NewEnv(cfgProvider ConfigProvider) (*Env, error) {
	return NewEnvWithOptions(nil, cfgProvider)
}

// NewEnvWithOptions - Конструктор с опциями.
// cfgProvider может быть nil — тогда геттеры вернут zero-значения
// для неустановленных env (а не упадут).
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

	if err = validateEnvCfg(&cfg); err != nil {
		return nil, err
	}

	return &Env{
		cfg:         cfg,
		cfgProvider: cfgProvider,
	}, nil
}

// validateEnvCfg проверяет явно установленные числовые env:
// интервалы и rate_limit должны быть > 0, иначе агент упадёт
// (time.NewTicker(0) паникует, а rate_limit=0 бессмыслен).
func validateEnvCfg(cfg *envCfg) error {
	if cfg.IntervalReport != nil && *cfg.IntervalReport == 0 {
		return fmt.Errorf("REPORT_INTERVAL must be > 0")
	}
	if cfg.IntervalPoll != nil && *cfg.IntervalPoll == 0 {
		return fmt.Errorf("POLL_INTERVAL must be > 0")
	}
	if cfg.RateLimit != nil && *cfg.RateLimit == 0 {
		return fmt.Errorf("RATE_LIMIT must be > 0")
	}
	return nil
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

func (env *Env) ReportInterval() uint {
	if env.cfg.IntervalReport != nil {
		return *env.cfg.IntervalReport
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.ReportInterval()
	}
	return 0
}

func (env *Env) PollInterval() uint {
	if env.cfg.IntervalPoll != nil {
		return *env.cfg.IntervalPoll
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.PollInterval()
	}
	return 0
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

func (env *Env) RateLimit() uint {
	if env.cfg.RateLimit != nil {
		return *env.cfg.RateLimit
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.RateLimit()
	}
	return 0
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

func (env *Env) GRPCAddress() string {
	if v := strings.TrimSpace(env.cfg.GRPCAddr); v != "" {
		return v
	}
	if env.cfgProvider != nil {
		return env.cfgProvider.GRPCAddress()
	}
	return ""
}
