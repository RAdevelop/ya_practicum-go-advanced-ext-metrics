package server

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestJsonConf(t *testing.T) {

	cfgProviderDef := func(t *testing.T) ConfigProvider {
		return nil
	}

	type given struct {
		jsonCfgPath string
		cfgProvider func(t *testing.T) ConfigProvider
	}

	type want struct {
		hasErr          bool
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

	tests := []struct {
		name  string
		given given
		want  want
	}{
		{
			name: "json cfg exists",
			given: given{
				jsonCfgPath: "testdata/config.json",
				cfgProvider: cfgProviderDef,
			},
			want: want{
				hasErr:          false,
				addr:            "localhost:8080",
				storeInterval:   new(time.Duration(1) * time.Second),
				fileStoragePath: "/path/to/file.db",
				restore:         new(true),
				key:             "sign_key",
				auditFile:       "audit_file",
				auditURL:        "audit_url",
				cryptoKey:       "/path/to/key.pem",
				dsn:             "dsn",
				trustedSubnet:   "192.168.1.0/24",
				GRPCAddress:     ":3200",
			},
		},
		{
			name: "json cfg with ConfigProvider",
			given: given{
				jsonCfgPath: "",
				cfgProvider: func(t *testing.T) ConfigProvider {
					cfgProvider := NewMockConfigProvider(t)

					cfgProvider.EXPECT().Address().Return("practicum.yandex.ru")
					cfgProvider.EXPECT().StoreInterval().Return(new(time.Duration(300) * time.Second))
					cfgProvider.EXPECT().FileStoragePath().Return("file/storage/path")
					cfgProvider.EXPECT().Restore().Return(new(true))
					cfgProvider.EXPECT().SignKey().Return("sign_key")
					cfgProvider.EXPECT().AuditFile().Return("auditFile")
					cfgProvider.EXPECT().AuditURL().Return("auditURL")
					cfgProvider.EXPECT().CryptoKey().Return("cryptoKey")
					cfgProvider.EXPECT().DSN().Return("dsn")
					cfgProvider.EXPECT().TrustedSubnet().Return("192.168.1.0/24")
					cfgProvider.EXPECT().GRPCAddress().Return(":3200")

					return cfgProvider
				},
			},
			want: want{
				hasErr:          false,
				addr:            "practicum.yandex.ru",
				storeInterval:   new(time.Duration(300) * time.Second),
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
			name: "json cfg not exists",
			given: given{
				jsonCfgPath: "testdata/not_exists.json",
				cfgProvider: cfgProviderDef,
			},
			want: want{
				hasErr: true,
			},
		},
		{
			name: "json cfg is dir",
			given: given{
				jsonCfgPath: "testdata",
				cfgProvider: cfgProviderDef,
			},
			want: want{
				hasErr: true,
			},
		},
		{
			name: "json cfg is corrupted",
			given: given{
				jsonCfgPath: "testdata/config_corrupted.json",
				cfgProvider: cfgProviderDef,
			},
			want: want{
				hasErr: true,
			},
		},
		{
			name: "json cfg has unknown fields",
			given: given{
				jsonCfgPath: "testdata/config_unknown_fields.json",
				cfgProvider: cfgProviderDef,
			},
			want: want{
				hasErr: true,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := NewJSON(tt.given.jsonCfgPath, tt.given.cfgProvider(t))
			if tt.want.hasErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equalf(t, tt.want.addr, c.Address(), "expected address %v, got %v", tt.want.addr, c.Address())
				assert.Equalf(t, tt.want.storeInterval, c.StoreInterval(), "expected StoreInterval %d, got %d", tt.want.storeInterval, c.StoreInterval())
				assert.Equalf(t, tt.want.fileStoragePath, c.FileStoragePath(), "expected FileStoragePath %d, got %d", tt.want.fileStoragePath, c.FileStoragePath())
				assert.Equalf(t, tt.want.restore, c.Restore(), "expected Restore %v, got %v", tt.want.restore, c.Restore())
				assert.Equalf(t, tt.want.key, c.SignKey(), "expected key %d, got %d", tt.want.key, c.SignKey())
				assert.Equalf(t, tt.want.auditFile, c.AuditFile(), "expected AuditFile %v, got %v", tt.want.auditFile, c.AuditFile())
				assert.Equalf(t, tt.want.auditURL, c.AuditURL(), "expected AuditURL %v, got %v", tt.want.auditURL, c.AuditURL())
				assert.Equalf(t, tt.want.cryptoKey, c.CryptoKey(), "expected CryptoKey %v, got %v", tt.want.cryptoKey, c.CryptoKey())
				assert.Equalf(t, tt.want.dsn, c.DSN(), "expected DSN %v, got %v", tt.want.dsn, c.DSN())
				assert.Equalf(t, tt.want.trustedSubnet, c.TrustedSubnet(), "expected TrustedSubnet %v, got %v", tt.want.trustedSubnet, c.TrustedSubnet())
				assert.Equalf(t, tt.want.GRPCAddress, c.GRPCAddress(), "expected GRPCAddress %v, got %v", tt.want.GRPCAddress, c.GRPCAddress())
			}
		})
	}
}
