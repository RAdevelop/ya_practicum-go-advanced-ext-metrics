package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfig(t *testing.T) {

	type given struct {
		address        string
		reportInterval uint
		pollInterval   uint
		key            string
		rateLimit      uint
		cryptoKey      string
		grpcAddress    string
	}

	type want struct {
		address        string
		reportInterval uint
		pollInterval   uint
		key            string
		rateLimit      uint
		cryptoKey      string
		grpcAddress    string
	}

	tests := []struct {
		name  string
		given given
		want  want
	}{
		{
			name: "use empty settings",
			given: given{
				address:        "",
				reportInterval: 0,
				pollInterval:   0,
				key:            "",
				rateLimit:      0,
				grpcAddress:    "",
			},
			want: want{
				address:        "",
				reportInterval: 0,
				pollInterval:   0,
				key:            "",
				rateLimit:      0,
				grpcAddress:    "",
			},
		},
		{
			name: "use ip address",
			given: given{
				address:        "127.0.0.1:9090",
				reportInterval: 5,
				pollInterval:   2,
				key:            "key",
				rateLimit:      2,
				grpcAddress:    ":3200",
			},
			want: want{
				address:        "127.0.0.1:9090",
				reportInterval: 5,
				pollInterval:   2,
				key:            "key",
				rateLimit:      2,
				grpcAddress:    ":3200",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			cfgProvider := NewMockConfigProvider(t)
			cfgProvider.EXPECT().Address().Return(tt.given.address)
			cfgProvider.EXPECT().ReportInterval().Return(tt.given.reportInterval)
			cfgProvider.EXPECT().PollInterval().Return(tt.given.pollInterval)
			cfgProvider.EXPECT().SignKey().Return(tt.given.key)
			cfgProvider.EXPECT().RateLimit().Return(tt.given.rateLimit)
			cfgProvider.EXPECT().CryptoKey().Return(tt.given.cryptoKey)
			cfgProvider.EXPECT().GRPCAddress().Return(tt.given.grpcAddress)

			agentConfig := New(cfgProvider)
			assert.Equal(t, tt.want.address, agentConfig.Address())
			assert.Equal(t, tt.want.reportInterval, agentConfig.ReportInterval())
			assert.Equal(t, tt.want.pollInterval, agentConfig.PollInterval())
			assert.Equal(t, tt.want.key, agentConfig.SignKey())
			assert.Equal(t, tt.want.rateLimit, agentConfig.RateLimit())
			assert.Equal(t, tt.want.cryptoKey, agentConfig.CryptoKey())
			assert.Equal(t, tt.want.grpcAddress, agentConfig.GRPCAddress())
		})
	}
}
