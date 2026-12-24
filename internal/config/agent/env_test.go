package agent

import (
	"testing"

	"github.com/caarlos0/env/v11"
	"github.com/stretchr/testify/assert"
)

func TestEnv(t *testing.T) {

	type want struct {
		addr           string
		intervalReport uint
		intervalPoll   uint
		key            string
		rateLimit      uint
		cryptoKey      string
		grpcAddress    string
		hasErr         bool
	}

	tests := []struct {
		name        string
		env         *env.Options
		cfgProvider func(t *testing.T) ConfigProvider
		want        want
	}{
		{
			name: "env with no error",
			env: &env.Options{
				Environment: map[string]string{
					"ADDRESS":         "localhost:8080",
					"REPORT_INTERVAL": "10",
					"POLL_INTERVAL":   "2",
					"KEY":             "key",
					"GRPC_ADDRESS":    ":3200",
				},
			},
			cfgProvider: func(t *testing.T) ConfigProvider {
				return nil
			},
			want: want{
				addr:           "localhost:8080",
				intervalReport: 10,
				intervalPoll:   2,
				key:            "key",
				grpcAddress:    ":3200",
				hasErr:         false,
			},
		},
		{
			name: "env with error for REPORT_INTERVAL",
			env: &env.Options{
				Environment: map[string]string{
					"ADDRESS":         "localhost:8080",
					"REPORT_INTERVAL": "-10",
					"POLL_INTERVAL":   "2",
					"KEY":             "key",
					"GRPC_ADDRESS":    ":3200",
				},
			},
			cfgProvider: func(t *testing.T) ConfigProvider {
				return nil
			},
			want: want{
				hasErr: true,
			},
		},
		{
			name: "env with error for POLL_INTERVAL",
			env: &env.Options{
				Environment: map[string]string{
					"ADDRESS":         "localhost:8080",
					"REPORT_INTERVAL": "10",
					"POLL_INTERVAL":   "-2",
					"KEY":             "key",
					"GRPC_ADDRESS":    ":3200",
				},
			},
			cfgProvider: func(t *testing.T) ConfigProvider {
				return nil
			},
			want: want{
				hasErr: true,
			},
		},
		{
			name: "env with error for RATE_LIMIT",
			env: &env.Options{
				Environment: map[string]string{
					"ADDRESS":         "localhost:8080",
					"REPORT_INTERVAL": "10",
					"POLL_INTERVAL":   "2",
					"KEY":             "key",
					"RATE_LIMIT":      "-2",
					"GRPC_ADDRESS":    ":3200",
				},
			},
			cfgProvider: func(t *testing.T) ConfigProvider {
				return nil
			},
			want: want{
				hasErr: true,
			},
		},
		{
			name: "env with empty values",
			env: &env.Options{
				Environment: map[string]string{
					"ADDRESS":         "",
					"REPORT_INTERVAL": "",
					"POLL_INTERVAL":   "",
					"KEY":             "",
					"RATE_LIMIT":      "",
					"CRYPTO_KEY":      "",
					"GRPC_ADDRESS":    "",
				},
			},
			cfgProvider: func(t *testing.T) ConfigProvider {
				return nil
			},
			want: want{
				addr:           "",
				intervalReport: 0,
				intervalPoll:   0,
				key:            "",
				hasErr:         false,
				rateLimit:      0,
				cryptoKey:      "",
				grpcAddress:    "",
			},
		},
		{
			name: "env with ConfigProvider",
			env: &env.Options{
				Environment: map[string]string{
					"ADDRESS":         "",
					"REPORT_INTERVAL": "",
					"POLL_INTERVAL":   "",
					"KEY":             "",
					"RATE_LIMIT":      "",
					"CRYPTO_KEY":      "",
					"GRPC_ADDRESS":    "",
				},
			},
			cfgProvider: func(t *testing.T) ConfigProvider {

				configProvider := NewMockConfigProvider(t)

				configProvider.EXPECT().Address().Return("localhost:8080")
				configProvider.EXPECT().ReportInterval().Return(10)
				configProvider.EXPECT().PollInterval().Return(11)
				configProvider.EXPECT().SignKey().Return("SignKey")
				configProvider.EXPECT().RateLimit().Return(12)
				configProvider.EXPECT().CryptoKey().Return("CryptoKey")
				configProvider.EXPECT().GRPCAddress().Return(":3200")

				return configProvider
			},
			want: want{
				addr:           "localhost:8080",
				intervalReport: 10,
				intervalPoll:   11,
				key:            "SignKey",
				hasErr:         false,
				rateLimit:      12,
				cryptoKey:      "CryptoKey",
				grpcAddress:    ":3200",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfgEnv, err := NewEnvWithOptions(tt.env, tt.cfgProvider(t))

			if tt.want.hasErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want.addr, cfgEnv.Address())
				assert.Equal(t, tt.want.intervalPoll, cfgEnv.PollInterval())
				assert.Equal(t, tt.want.intervalReport, cfgEnv.ReportInterval())
				assert.Equal(t, tt.want.key, cfgEnv.SignKey())
				assert.Equal(t, tt.want.rateLimit, cfgEnv.RateLimit())
				assert.Equal(t, tt.want.cryptoKey, cfgEnv.CryptoKey())
				assert.Equal(t, tt.want.grpcAddress, cfgEnv.GRPCAddress())
			}
		})
	}
}
