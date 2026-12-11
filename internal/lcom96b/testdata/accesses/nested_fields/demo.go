package demo

type Config struct {
	Timeout, Other int
}

type Options struct {
	Retries int
}

type Service struct {
	cfg Config
	*Options
}

func Read(s Service) int {
	return s.cfg.Timeout + s.Retries
}
