package server

import (
	"strings"
	"time"
)

type Flags struct {
	Address         *string
	StoreInterval   *uint
	FileStoragePath *string
	Restore         *bool
	DSN             *string
	SignKey         *string
	AuditFile       *string
	AuditURL        *string
	CryptoKey       *string
	Config          *string
	TrustedSubnet   *string
	GRPCAddress     *string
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

func (c *FlagConf) StoreInterval() *time.Duration {
	if c.isSet("i") && c.cfg.StoreInterval != nil {
		return new(time.Duration(*c.cfg.StoreInterval) * time.Second)
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.StoreInterval()
	}
	return nil
}

func (c *FlagConf) FileStoragePath() string {
	if c.isSet("f") && c.cfg.FileStoragePath != nil {
		if v := strings.TrimSpace(*c.cfg.FileStoragePath); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.FileStoragePath()
	}
	return ""
}

func (c *FlagConf) Restore() *bool {
	if c.isSet("r") && c.cfg.Restore != nil {
		return c.cfg.Restore
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.Restore()
	}
	return nil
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

func (c *FlagConf) AuditFile() string {
	if c.isSet("audit-file") && c.cfg.AuditFile != nil {
		if v := strings.TrimSpace(*c.cfg.AuditFile); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.AuditFile()
	}
	return ""
}

func (c *FlagConf) AuditURL() string {
	if c.isSet("audit-url") && c.cfg.AuditURL != nil {
		if v := strings.TrimSpace(*c.cfg.AuditURL); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.AuditURL()
	}
	return ""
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

func (c *FlagConf) DSN() string {
	if c.isSet("d") && c.cfg.DSN != nil {
		if v := strings.TrimSpace(*c.cfg.DSN); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.DSN()
	}
	return ""
}

func (c *FlagConf) TrustedSubnet() string {
	if c.isSet("t") && c.cfg.TrustedSubnet != nil {
		if v := strings.TrimSpace(*c.cfg.TrustedSubnet); v != "" {
			return v
		}
	}
	if c.cfgProvider != nil {
		return c.cfgProvider.TrustedSubnet()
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
