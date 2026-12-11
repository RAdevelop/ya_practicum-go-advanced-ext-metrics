package server

import (
	"testing"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/stretchr/testify/assert"
)

func TestEnv_Address(t *testing.T) {

	type want struct {
		addr            string
		storeInterval   *time.Duration
		fileStoragePath string
		restore         *bool
		key             string
		auditFile       string
		auditURL        string
		cryptoKey       string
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
				hasErr:          false,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			envCConf, err := NewEnvWithOptions(tt.env, tt.configProvider(t))
			if tt.want.hasErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equalf(t, tt.want.addr, envCConf.Address(), "want address %s, got %s", tt.want.addr, envCConf.Address())
				assert.Equalf(t, tt.want.storeInterval, envCConf.StoreInterval(), "want storeInterval %v, got %v", tt.want.storeInterval, envCConf.StoreInterval())
				assert.Equalf(t, tt.want.fileStoragePath, envCConf.FileStoragePath(), "want fileStoragePath %v, got %v", tt.want.fileStoragePath, envCConf.FileStoragePath())
				assert.Equalf(t, tt.want.restore, envCConf.Restore(), "want restore %v, got %v", tt.want.restore, envCConf.Restore())
				assert.Equalf(t, tt.want.key, envCConf.SignKey(), "want key %v, got %v", tt.want.key, envCConf.SignKey())
				assert.Equalf(t, tt.want.auditFile, envCConf.AuditFile(), "want auditFile %v, got %v", tt.want.auditFile, envCConf.AuditFile())
				assert.Equalf(t, tt.want.auditURL, envCConf.AuditURL(), "want auditURL %v, got %v", tt.want.auditURL, envCConf.AuditURL())
				assert.Equalf(t, tt.want.cryptoKey, envCConf.CryptoKey(), "want cryptoKey %v, got %v", tt.want.cryptoKey, envCConf.CryptoKey())
			}
		})
	}
}
