package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFlagConf(t *testing.T) {

	type want struct {
		addr           string
		intervalReport uint
		intervalPoll   uint
		key            string
		rateLimit      uint
		cryptoKey      string
		grpcAddress    string
	}

	// flagsDef — дефолтные значения флагов, как в main:
	// дефолт задан, но флаг не установлен явно (explicit пуст).
	flagsDef := func() *Flags {
		return &Flags{
			Address:        new("localhost:8080"),
			IntervalReport: new(uint(10)),
			IntervalPoll:   new(uint(2)),
			SignKey:        new(""),
			RateLimit:      new(uint(10)),
			CryptoKey:      new(""),
			Config:         new(""),
			GRPCAddress:    new(""),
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
				"a": true, "r": true, "p": true,
				"k": true, "l": true, "crypto-key": true, "g": true,
			},
			configProvider: configProviderNil,
			want: want{
				addr:           "localhost:8080",
				intervalReport: 10,
				intervalPoll:   2,
				key:            "",
				rateLimit:      10,
				cryptoKey:      "",
				grpcAddress:    "",
			},
		},
		{
			name:           "no flags explicitly set — all delegated to nil provider",
			flags:          flagsDef(),
			explicit:       map[string]bool{},
			configProvider: configProviderNil,
			want: want{
				addr:           "",
				intervalReport: 0,
				intervalPoll:   0,
				key:            "",
				rateLimit:      0,
				cryptoKey:      "",
				grpcAddress:    "",
			},
		},
		{
			name:  "only -a and -p explicitly set",
			flags: flagsDef(),
			explicit: map[string]bool{
				"a": true, "p": true,
			},
			configProvider: configProviderNil,
			want: want{
				addr:           "localhost:8080",
				intervalReport: 0,
				intervalPoll:   2,
				key:            "",
				rateLimit:      0,
				cryptoKey:      "",
				grpcAddress:    "",
			},
		},
		{
			name: "explicit -r 0 is valid",
			flags: func() *Flags {
				f := flagsDef()
				f.IntervalReport = new(uint(0))
				return f
			}(),
			explicit:       map[string]bool{"r": true},
			configProvider: configProviderNil,
			want: want{
				addr:           "",
				intervalReport: 0,
				intervalPoll:   0,
				key:            "",
				rateLimit:      0,
				cryptoKey:      "",
				grpcAddress:    "",
			},
		},
		{
			name: "explicit -l 1 overrides default 10",
			flags: func() *Flags {
				f := flagsDef()
				f.RateLimit = new(uint(1))
				return f
			}(),
			explicit:       map[string]bool{"l": true},
			configProvider: configProviderNil,
			want: want{
				addr:           "",
				intervalReport: 0,
				intervalPoll:   0,
				key:            "",
				rateLimit:      1,
				cryptoKey:      "",
				grpcAddress:    "",
			},
		},
		{
			name:     "no explicit — delegate to configProvider",
			flags:    flagsDef(),
			explicit: map[string]bool{},
			configProvider: func(t *testing.T) ConfigProvider {
				cfg := NewMockConfigProvider(t)
				cfg.EXPECT().Address().Return("practicum.yandex.ru")
				cfg.EXPECT().ReportInterval().Return(uint(15))
				cfg.EXPECT().PollInterval().Return(uint(3))
				cfg.EXPECT().SignKey().Return("sign_key")
				cfg.EXPECT().RateLimit().Return(uint(20))
				cfg.EXPECT().CryptoKey().Return("crypto_key")
				cfg.EXPECT().GRPCAddress().Return(":3200")
				return cfg
			},
			want: want{
				addr:           "practicum.yandex.ru",
				intervalReport: 15,
				intervalPoll:   3,
				key:            "sign_key",
				rateLimit:      20,
				cryptoKey:      "crypto_key",
				grpcAddress:    ":3200",
			},
		},
		{
			name:     "explicit flag wins over configProvider",
			flags:    flagsDef(),
			explicit: map[string]bool{"a": true, "r": true},
			configProvider: func(t *testing.T) ConfigProvider {
				cfg := NewMockConfigProvider(t)
				// Address() и ReportInterval() НЕ ожидаются: флаги -a и -r
				// заданы явно, делегирования быть не должно.
				cfg.EXPECT().PollInterval().Return(uint(3))
				cfg.EXPECT().SignKey().Return("sign_key")
				cfg.EXPECT().RateLimit().Return(uint(20))
				cfg.EXPECT().CryptoKey().Return("crypto_key")
				cfg.EXPECT().GRPCAddress().Return(":3200")
				return cfg
			},
			want: want{
				addr:           "localhost:8080", // из флага
				intervalReport: 10,               // из флага
				intervalPoll:   3,                // из провайдера
				key:            "sign_key",
				rateLimit:      20,
				cryptoKey:      "crypto_key",
				grpcAddress:    ":3200",
			},
		},
		{
			name:     "nil flags — all delegated to configProvider",
			flags:    nil,
			explicit: map[string]bool{"a": true},
			configProvider: func(t *testing.T) ConfigProvider {
				cfg := NewMockConfigProvider(t)
				cfg.EXPECT().Address().Return("practicum.yandex.ru")
				cfg.EXPECT().ReportInterval().Return(uint(0))
				cfg.EXPECT().PollInterval().Return(uint(0))
				cfg.EXPECT().SignKey().Return("")
				cfg.EXPECT().RateLimit().Return(uint(0))
				cfg.EXPECT().CryptoKey().Return("")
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
			assert.Equalf(t, tt.want.intervalReport, fc.ReportInterval(), "want ReportInterval %d, got %d", tt.want.intervalReport, fc.ReportInterval())
			assert.Equalf(t, tt.want.intervalPoll, fc.PollInterval(), "want PollInterval %d, got %d", tt.want.intervalPoll, fc.PollInterval())
			assert.Equalf(t, tt.want.key, fc.SignKey(), "want SignKey %v, got %v", tt.want.key, fc.SignKey())
			assert.Equalf(t, tt.want.rateLimit, fc.RateLimit(), "want RateLimit %d, got %d", tt.want.rateLimit, fc.RateLimit())
			assert.Equalf(t, tt.want.cryptoKey, fc.CryptoKey(), "want CryptoKey %v, got %v", tt.want.cryptoKey, fc.CryptoKey())
			assert.Equalf(t, tt.want.grpcAddress, fc.GRPCAddress(), "want grpcAddress %v, got %v", tt.want.grpcAddress, fc.GRPCAddress())
		})
	}
}
