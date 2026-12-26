package server

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFlagConf(t *testing.T) {

	type want struct {
		addr            string
		storeInterval   *time.Duration
		fileStoragePath string
		restore         *bool
		key             string
		auditFile       string
		auditURL        string
		cryptoKey       string
		dsn             string
		trustedSubnet   string
		GRPCAddress     string
	}

	// flagsDef — дефолтные значения флагов, как в main:
	// дефолт задан, но флаг не установлен явно (explicit пуст).
	flagsDef := func() *Flags {
		return &Flags{
			Address:         new("localhost:8080"),
			StoreInterval:   new(uint(300)),
			FileStoragePath: new("dump/metrics/iter9.json"),
			Restore:         new(true),
			DSN:             new(""),
			SignKey:         new(""),
			AuditFile:       new("dump/audit/metric.json"),
			AuditURL:        new(""),
			CryptoKey:       new(""),
			Config:          new(""),
			TrustedSubnet:   new(""),
			GRPCAddress:     new(""),
		}
	}

	configProviderNil := func(t *testing.T) ConfigProvider { return nil }

	tests := []struct {
		name           string
		flags          *Flags
		explicit       map[string]bool
		configProvider func(t *testing.T) ConfigProvider
		want           want
	}{
		{
			name:  "all flags explicitly set",
			flags: flagsDef(),
			explicit: map[string]bool{
				"a": true, "i": true, "f": true, "r": true,
				"d": true, "k": true, "audit-file": true,
				"audit-url": true, "crypto-key": true, "t": true, "g": true,
			},
			configProvider: configProviderNil,
			want: want{
				addr:            "localhost:8080",
				storeInterval:   new(time.Duration(300) * time.Second),
				fileStoragePath: "dump/metrics/iter9.json",
				restore:         new(true),
				key:             "",
				auditFile:       "dump/audit/metric.json",
				auditURL:        "",
				cryptoKey:       "",
				dsn:             "",
				trustedSubnet:   "",
				GRPCAddress:     "",
			},
		},
		{
			name:           "no flags explicitly set — all delegated to nil provider",
			flags:          flagsDef(),
			explicit:       map[string]bool{},
			configProvider: configProviderNil,
			want: want{
				addr:            "",
				storeInterval:   nil,
				fileStoragePath: "",
				restore:         nil,
				key:             "",
				auditFile:       "",
				auditURL:        "",
				cryptoKey:       "",
				dsn:             "",
				trustedSubnet:   "",
				GRPCAddress:     "",
			},
		},
		{
			name:  "only -a and -i explicitly set",
			flags: flagsDef(),
			explicit: map[string]bool{
				"a": true, "i": true,
			},
			configProvider: configProviderNil,
			want: want{
				addr:            "localhost:8080",
				storeInterval:   new(time.Duration(300) * time.Second),
				fileStoragePath: "",
				restore:         nil,
				key:             "",
				auditFile:       "",
				auditURL:        "",
				cryptoKey:       "",
				dsn:             "",
				trustedSubnet:   "",
				GRPCAddress:     "",
			},
		},
		{
			name: "explicit -r false overrides default true",
			flags: func() *Flags {
				f := flagsDef()
				f.Restore = new(false)
				return f
			}(),
			explicit:       map[string]bool{"r": true},
			configProvider: configProviderNil,
			want: want{
				addr:            "",
				storeInterval:   nil,
				fileStoragePath: "",
				restore:         new(false), // важно: false != "не задано"
				key:             "",
				auditFile:       "",
				auditURL:        "",
				cryptoKey:       "",
				dsn:             "",
				trustedSubnet:   "",
				GRPCAddress:     "",
			},
		},
		{
			name: "explicit -i 0 is valid (synchronous save)",
			flags: func() *Flags {
				f := flagsDef()
				f.StoreInterval = new(uint(0))
				return f
			}(),
			explicit:       map[string]bool{"i": true},
			configProvider: configProviderNil,
			want: want{
				addr:            "",
				storeInterval:   new(time.Duration(0)),
				fileStoragePath: "",
				restore:         nil,
				key:             "",
				auditFile:       "",
				auditURL:        "",
				cryptoKey:       "",
				dsn:             "",
				trustedSubnet:   "",
				GRPCAddress:     "",
			},
		},
		{
			name:     "no explicit — delegate to configProvider",
			flags:    flagsDef(),
			explicit: map[string]bool{},
			configProvider: func(t *testing.T) ConfigProvider {
				cfg := NewMockConfigProvider(t)
				cfg.EXPECT().Address().Return("practicum.yandex.ru")
				cfg.EXPECT().StoreInterval().Return(new(time.Duration(10) * time.Second))
				cfg.EXPECT().FileStoragePath().Return("file/storage/path")
				cfg.EXPECT().Restore().Return(new(true))
				cfg.EXPECT().SignKey().Return("sign_key")
				cfg.EXPECT().AuditFile().Return("auditFile")
				cfg.EXPECT().AuditURL().Return("auditURL")
				cfg.EXPECT().CryptoKey().Return("cryptoKey")
				cfg.EXPECT().DSN().Return("dsn")
				cfg.EXPECT().TrustedSubnet().Return("192.168.1.0/24")
				cfg.EXPECT().GRPCAddress().Return(":3200")
				return cfg
			},
			want: want{
				addr:            "practicum.yandex.ru",
				storeInterval:   new(time.Duration(10) * time.Second),
				fileStoragePath: "file/storage/path",
				restore:         new(true),
				key:             "sign_key",
				auditFile:       "auditFile",
				auditURL:        "auditURL",
				cryptoKey:       "cryptoKey",
				dsn:             "dsn",
				trustedSubnet:   "192.168.1.0/24",
				GRPCAddress:     ":3200",
			},
		},
		{
			name:     "explicit flag wins over configProvider",
			flags:    flagsDef(),
			explicit: map[string]bool{"a": true},
			configProvider: func(t *testing.T) ConfigProvider {
				cfg := NewMockConfigProvider(t)
				// Address() НЕ ожидается: флаг -a задан явно, делегирования быть не должно.
				cfg.EXPECT().StoreInterval().Return(new(time.Duration(10) * time.Second))
				cfg.EXPECT().FileStoragePath().Return("file/storage/path")
				cfg.EXPECT().Restore().Return(new(true))
				cfg.EXPECT().SignKey().Return("sign_key")
				cfg.EXPECT().AuditFile().Return("auditFile")
				cfg.EXPECT().AuditURL().Return("auditURL")
				cfg.EXPECT().CryptoKey().Return("cryptoKey")
				cfg.EXPECT().DSN().Return("dsn")
				cfg.EXPECT().TrustedSubnet().Return("192.168.1.0/24")
				cfg.EXPECT().GRPCAddress().Return(":3200")
				return cfg
			},
			want: want{
				addr:            "localhost:8080", // из флага
				storeInterval:   new(time.Duration(10) * time.Second),
				fileStoragePath: "file/storage/path",
				restore:         new(true),
				key:             "sign_key",
				auditFile:       "auditFile",
				auditURL:        "auditURL",
				cryptoKey:       "cryptoKey",
				dsn:             "dsn",
				trustedSubnet:   "192.168.1.0/24",
				GRPCAddress:     ":3200",
			},
		},
		{
			name:     "nil flags — all delegated to configProvider",
			flags:    nil,
			explicit: map[string]bool{"a": true},
			configProvider: func(t *testing.T) ConfigProvider {
				cfg := NewMockConfigProvider(t)
				cfg.EXPECT().Address().Return("practicum.yandex.ru")
				cfg.EXPECT().StoreInterval().Return(nil)
				cfg.EXPECT().FileStoragePath().Return("")
				cfg.EXPECT().Restore().Return(nil)
				cfg.EXPECT().SignKey().Return("")
				cfg.EXPECT().AuditFile().Return("")
				cfg.EXPECT().AuditURL().Return("")
				cfg.EXPECT().CryptoKey().Return("")
				cfg.EXPECT().DSN().Return("")
				cfg.EXPECT().TrustedSubnet().Return("")
				cfg.EXPECT().GRPCAddress().Return("")
				return cfg
			},
			want: want{
				addr: "practicum.yandex.ru",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fc := NewFlag(tt.flags, tt.explicit, tt.configProvider(t))

			assert.Equalf(t, tt.want.addr, fc.Address(), "want address %s, got %s", tt.want.addr, fc.Address())
			assert.Equalf(t, tt.want.fileStoragePath, fc.FileStoragePath(), "want fileStoragePath %v, got %v", tt.want.fileStoragePath, fc.FileStoragePath())
			assert.Equalf(t, tt.want.key, fc.SignKey(), "want key %v, got %v", tt.want.key, fc.SignKey())
			assert.Equalf(t, tt.want.auditFile, fc.AuditFile(), "want auditFile %v, got %v", tt.want.auditFile, fc.AuditFile())
			assert.Equalf(t, tt.want.auditURL, fc.AuditURL(), "want auditURL %v, got %v", tt.want.auditURL, fc.AuditURL())
			assert.Equalf(t, tt.want.cryptoKey, fc.CryptoKey(), "want cryptoKey %v, got %v", tt.want.cryptoKey, fc.CryptoKey())
			assert.Equalf(t, tt.want.dsn, fc.DSN(), "want dsn %v, got %v", tt.want.dsn, fc.DSN())
			assert.Equalf(t, tt.want.trustedSubnet, fc.TrustedSubnet(), "want trustedSubnet %v, got %v", tt.want.trustedSubnet, fc.TrustedSubnet())
			assert.Equalf(t, tt.want.GRPCAddress, fc.GRPCAddress(), "want GRPCAddress %v, got %v", tt.want.GRPCAddress, fc.GRPCAddress())

			// *time.Duration: сравниваем разыменованные значения, а не адреса.
			if tt.want.storeInterval != nil {
				if assert.NotNil(t, fc.StoreInterval(), "want storeInterval %v, got nil", *tt.want.storeInterval) {
					assert.Equalf(t, *tt.want.storeInterval, *fc.StoreInterval(),
						"want storeInterval %v, got %v", *tt.want.storeInterval, *fc.StoreInterval())
				}
			} else {
				assert.Nil(t, fc.StoreInterval(), "want storeInterval nil, got %v", fc.StoreInterval())
			}

			// *bool: сравниваем разыменованные значения, а не адреса.
			if tt.want.restore != nil {
				if assert.NotNil(t, fc.Restore(), "want restore %v, got nil", *tt.want.restore) {
					assert.Equalf(t, *tt.want.restore, *fc.Restore(),
						"want restore %v, got %v", *tt.want.restore, *fc.Restore())
				}
			} else {
				assert.Nil(t, fc.Restore(), "want restore nil, got %v", fc.Restore())
			}
		})
	}
}
