package server

import "time"

const (
	Address         string = "localhost:8080"
	StoreInterval   uint   = 300
	FileStoragePath string = "dump/metrics/iter9.json"
	Restore         bool   = true
	SignKey         string = ""
	AuditFile       string = "dump/audit/metric.json"
	AuditURL        string = ""
	CryptoKey       string = ""
	DSN             string = ""
	TrustedSubnet   string = ""
	GRPCAddress     string = ""
)

type Default struct{}

func NewDefault() *Default {
	return &Default{}
}

func (c *Default) Address() string {
	return Address
}

func (c *Default) StoreInterval() *time.Duration {
	return new(time.Duration(StoreInterval) * time.Second)
}

func (c *Default) FileStoragePath() string {
	return FileStoragePath
}

func (c *Default) Restore() *bool {
	return new(Restore)
}

func (c *Default) SignKey() string {
	return SignKey
}

func (c *Default) AuditFile() string {
	return AuditFile
}

func (c *Default) AuditURL() string {
	return AuditURL
}

func (c *Default) CryptoKey() string {
	return CryptoKey
}

func (c *Default) DSN() string {
	return DSN
}

func (c *Default) TrustedSubnet() string {
	return TrustedSubnet
}

func (c *Default) GRPCAddress() string {
	return GRPCAddress
}
