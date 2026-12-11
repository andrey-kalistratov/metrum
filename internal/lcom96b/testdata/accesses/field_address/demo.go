package demo

type Config struct {
	Timeout, Retries int
}

type Service struct {
	cfg Config
}

func Field(s *Service) *Config {
	return &s.cfg
}
