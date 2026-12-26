package server

import (
	"testing"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/stretchr/testify/assert"
)

func TestEnv(t *testing.T) {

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
		hasErr          bool
	}

	configProviderDef := func(t *testing.T) ConfigProvider {
		return nil
	}
	tests := []struct {
		name           string
		env            *env.Options
		configProvider func(t *testing.T) ConfigProvider
		want           want
	}{
		{
			name: "server conf not empty",
			env: &env.Options{
				Environment: map[string]string{
					"ADDRESS":           "localhost:8080",
					"STORE_INTERVAL":    "300",
					"FILE_STORAGE_PATH": "file/storage/path",
					"RESTORE":           "true",
					"KEY":               "sign_key",
					"AUDIT_FILE":        "auditFile",
					"AUDIT_URL":         "auditURL",
					"CRYPTO_KEY":        "cryptoKey",
					"DATABASE_DSN":      "dsn",
					"TRUSTED_SUBNET":    "192.168.1.0/24",
					"GRPC_ADDRESS":      ":3200",
				},
			},
			configProvider: configProviderDef,
			want: want{
				addr:            "localhost:8080",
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
				hasErr:          false,
			},
		},
		{
			name: "server conf is empty",
			env: &env.Options{
				Environment: map[string]string{
					"ADDRESS":           "",
					"STORE_INTERVAL":    "",
					"FILE_STORAGE_PATH": "",
					"RESTORE":           "",
					"KEY":               "",
					"AUDIT_FILE":        "",
					"AUDIT_URL":         "",
					"CRYPTO_KEY":        "",
					"DATABASE_DSN":      "",
					"TRUSTED_SUBNET":    "",
					"GRPC_ADDRESS":      "",
				},
			},
			configProvider: configProviderDef,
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
				hasErr:          false,
			},
		},
		{
			name: "server conf error on RESTORE",
			env: &env.Options{
				Environment: map[string]string{
					"RESTORE": "RESTORE",
				},
			},
			configProvider: configProviderDef,
			want: want{
				hasErr: true,
			},
		},
		{
			name: "server conf error on STORE_INTERVAL",
			env: &env.Options{
				Environment: map[string]string{
					"STORE_INTERVAL": "-300",
				},
			},
			configProvider: configProviderDef,
			want: want{
				hasErr: true,
			},
		},
		{
			name: "server conf error on TRUSTED_SUBNET",
			env: &env.Options{
				Environment: map[string]string{
					"TRUSTED_SUBNET": "wrong value",
				},
			},
			configProvider: configProviderDef,
			want: want{
				hasErr: true,
			},
		},
		{
			name: "server conf with configProvider",
			env: &env.Options{
				Environment: map[string]string{
					"ADDRESS":           "",
					"STORE_INTERVAL":    "",
					"FILE_STORAGE_PATH": "",
					"RESTORE":           "",
					"KEY":               "",
					"AUDIT_FILE":        "",
					"AUDIT_URL":         "",
					"CRYPTO_KEY":        "",
					"DATABASE_DSN":      "",
					"TRUSTED_SUBNET":    "",
					"GRPC_ADDRESS":      "",
				},
			},
			configProvider: func(t *testing.T) ConfigProvider {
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
			want: want{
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
				hasErr:          false,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			envConf, err := NewEnvWithOptions(tt.env, tt.configProvider(t))
			if tt.want.hasErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equalf(t, tt.want.addr, envConf.Address(), "want address %s, got %s", tt.want.addr, envConf.Address())
				assert.Equalf(t, tt.want.storeInterval, envConf.StoreInterval(), "want storeInterval %v, got %v", tt.want.storeInterval, envConf.StoreInterval())
				assert.Equalf(t, tt.want.fileStoragePath, envConf.FileStoragePath(), "want fileStoragePath %v, got %v", tt.want.fileStoragePath, envConf.FileStoragePath())
				assert.Equalf(t, tt.want.restore, envConf.Restore(), "want restore %v, got %v", tt.want.restore, envConf.Restore())
				assert.Equalf(t, tt.want.key, envConf.SignKey(), "want key %v, got %v", tt.want.key, envConf.SignKey())
				assert.Equalf(t, tt.want.auditFile, envConf.AuditFile(), "want auditFile %v, got %v", tt.want.auditFile, envConf.AuditFile())
				assert.Equalf(t, tt.want.auditURL, envConf.AuditURL(), "want auditURL %v, got %v", tt.want.auditURL, envConf.AuditURL())
				assert.Equalf(t, tt.want.cryptoKey, envConf.CryptoKey(), "want cryptoKey %v, got %v", tt.want.cryptoKey, envConf.CryptoKey())
				assert.Equalf(t, tt.want.dsn, envConf.DSN(), "want dsn %v, got %v", tt.want.dsn, envConf.DSN())
				assert.Equalf(t, tt.want.trustedSubnet, envConf.TrustedSubnet(), "want trustedSubnet %v, got %v", tt.want.trustedSubnet, envConf.TrustedSubnet())
				assert.Equalf(t, tt.want.GRPCAddress, envConf.GRPCAddress(), "want GRPCAddress %v, got %v", tt.want.GRPCAddress, envConf.GRPCAddress())
			}
		})
	}
}
