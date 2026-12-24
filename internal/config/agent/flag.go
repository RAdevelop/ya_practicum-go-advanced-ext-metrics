package agent

import (
	"strings"
)

type Flags struct {
	Address        *string
	IntervalReport *uint
	IntervalPoll   *uint
	SignKey        *string
	RateLimit      *uint
	CryptoKey      *string
	Config         *string
	GRPCAddress    *string
}

// FlagConf — слой конфигурации из явно заданных флагов.
//
// Отличие от остальных слоёв: флаг с дефолтным значением (не указанный пользователем) не должен перекрывать нижние слои.
// Поэтому проверяем explicit[name] — множество флагов, реально установленных в командной строке (получается через flag.Visit в main).
type FlagConf struct {
	cfg         *Flags
	explicit    map[string]bool
	cfgProvider ConfigProvider
}

func NewFlag(
	flagCfg *Flags,
	explicit map[string]bool,
	cfgProvider ConfigProvider,
) *FlagConf {
	if flagCfg == nil {
		flagCfg = &Flags{}
	}
	return &FlagConf{
		cfg:         flagCfg,
		explicit:    explicit,
		cfgProvider: cfgProvider,
	}
}

func (c *FlagConf) Address() string {
	if c.isSet("a") && c.cfg.Address != nil {
		if v := strings.TrimSpace(*c.cfg.Address); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.Address()
	}
	return ""
}

func (c *FlagConf) ReportInterval() uint {
	if c.isSet("r") && c.cfg.IntervalReport != nil {
		return *c.cfg.IntervalReport
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.ReportInterval()
	}
	return 0
}

func (c *FlagConf) PollInterval() uint {
	if c.isSet("p") && c.cfg.IntervalPoll != nil {
		return *c.cfg.IntervalPoll
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.PollInterval()
	}
	return 0
}

func (c *FlagConf) SignKey() string {
	if c.isSet("k") && c.cfg.SignKey != nil {
		if v := strings.TrimSpace(*c.cfg.SignKey); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.SignKey()
	}
	return ""
}

func (c *FlagConf) RateLimit() uint {
	if c.isSet("l") && c.cfg.RateLimit != nil {
		return *c.cfg.RateLimit
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.RateLimit()
	}
	return 0
}

func (c *FlagConf) CryptoKey() string {
	if c.isSet("crypto-key") && c.cfg.CryptoKey != nil {
		if v := strings.TrimSpace(*c.cfg.CryptoKey); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.CryptoKey()
	}
	return ""
}

func (c *FlagConf) GRPCAddress() string {
	if c.isSet("g") && c.cfg.GRPCAddress != nil {
		if v := strings.TrimSpace(*c.cfg.GRPCAddress); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.GRPCAddress()
	}
	return ""
}

// isSet сообщает, был ли флаг с данным именем явно установлен
// в командной строке. Пустой explicit (nil) — ничего не установлено.
func (c *FlagConf) isSet(name string) bool {
	if c.explicit == nil {
		return false
	}
	return c.explicit[name]
}
