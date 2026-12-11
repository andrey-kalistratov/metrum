package demo

type Config struct {
	Timeout, Retries int
}

type Service struct {
	cfg Config
}

func Set(p *Config, value Config) {
	*p = value
}
