package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestJsonConf(t *testing.T) {
	type given struct {
		jsonCfgPath string
		cfgProvider func(t *testing.T) ConfigProvider
	}

	type want struct {
		hasErr         bool
		Addr           string
		IntervalReport uint
		IntervalPoll   uint
		Key            string
		RateLimit      uint
		CryptoKey      string
		GRPCAddress    string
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
				cfgProvider: func(t *testing.T) ConfigProvider {
					return nil
				},
			},
			want: want{
				hasErr:         false,
				Addr:           "localhost:8080",
				IntervalReport: 1,
				IntervalPoll:   1,
				Key:            "sign_key",
				RateLimit:      10,
				CryptoKey:      "/path/to/key.pem",
				GRPCAddress:    ":3200",
			},
		},
		{
			name: "json cfg with ConfigProvider",
			given: given{
				jsonCfgPath: "",
				cfgProvider: func(t *testing.T) ConfigProvider {
					cfgProvider := NewMockConfigProvider(t)

					cfgProvider.EXPECT().Address().Return("practicum.yandex.ru")
					cfgProvider.EXPECT().ReportInterval().Return(3)
					cfgProvider.EXPECT().PollInterval().Return(2)
					cfgProvider.EXPECT().SignKey().Return("some key")
					cfgProvider.EXPECT().RateLimit().Return(20)
					cfgProvider.EXPECT().CryptoKey().Return("/path/to/public.pem")
					cfgProvider.EXPECT().GRPCAddress().Return(":3200")

					return cfgProvider
				},
			},
			want: want{
				hasErr:         false,
				Addr:           "practicum.yandex.ru",
				IntervalReport: 3,
				IntervalPoll:   2,
				Key:            "some key",
				RateLimit:      20,
				CryptoKey:      "/path/to/public.pem",
				GRPCAddress:    ":3200",
			},
		},
		{
			name: "json cfg not exists",
			given: given{
				jsonCfgPath: "testdata/not_exists.json",
				cfgProvider: func(t *testing.T) ConfigProvider {
					return nil
				},
			},
			want: want{
				hasErr: true,
			},
		},
		{
			name: "json cfg is dir",
			given: given{
				jsonCfgPath: "testdata",
				cfgProvider: func(t *testing.T) ConfigProvider {
					return nil
				},
			},
			want: want{
				hasErr: true,
			},
		},
		{
			name: "json cfg is corrupted",
			given: given{
				jsonCfgPath: "testdata/config_corrupted.json",
				cfgProvider: func(t *testing.T) ConfigProvider {
					return nil
				},
			},
			want: want{
				hasErr: true,
			},
		},
		{
			name: "json cfg has unknown fields",
			given: given{
				jsonCfgPath: "testdata/config_unknown_fields.json",
				cfgProvider: func(t *testing.T) ConfigProvider {
					return nil
				},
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
				assert.Equalf(t, tt.want.Addr, c.Address(), "expected address %v, got %v", tt.want.Addr, c.Address())
				assert.Equalf(t, tt.want.IntervalReport, c.ReportInterval(), "expected ReportInterval %d, got %d", tt.want.IntervalReport, c.ReportInterval())
				assert.Equalf(t, tt.want.IntervalPoll, c.PollInterval(), "expected PollInterval %d, got %d", tt.want.IntervalPoll, c.PollInterval())
				assert.Equalf(t, tt.want.Key, c.SignKey(), "expected Key %v, got %v", tt.want.Key, c.SignKey())
				assert.Equalf(t, tt.want.RateLimit, c.RateLimit(), "expected RateLimit %d, got %d", tt.want.RateLimit, c.RateLimit())
				assert.Equalf(t, tt.want.CryptoKey, c.CryptoKey(), "expected CryptoKey %v, got %v", tt.want.CryptoKey, c.CryptoKey())
				assert.Equalf(t, tt.want.GRPCAddress, c.GRPCAddress(), "expected GRPCAddress %v, got %v", tt.want.GRPCAddress, c.GRPCAddress())
			}
		})
	}
}
