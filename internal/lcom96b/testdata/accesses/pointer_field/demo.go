package demo

type Config struct {
	Timeout, Retries int
}

type Service struct {
	cfg Config
}

func Read(p *Config) int {
	return p.Timeout
}
