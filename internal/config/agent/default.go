package agent

const (
	Address        string = "localhost:8080"
	ReportInterval uint   = 10
	PollInterval   uint   = 2
	SignKey        string = ""
	RateLimit      uint   = 10
	CryptoKey      string = ""
	GRPCAddress    string = ""
)

type Default struct {
}

func NewDefault() *Default {
	return &Default{}
}

func (c *Default) Address() string {
	return Address
}

func (c *Default) ReportInterval() uint {
	return ReportInterval
}

func (c *Default) PollInterval() uint {
	return PollInterval
}

func (c *Default) SignKey() string {
	return SignKey
}

func (c *Default) RateLimit() uint {
	return RateLimit
}

func (c *Default) CryptoKey() string {
	return CryptoKey
}

func (c *Default) GRPCAddress() string { return GRPCAddress }
