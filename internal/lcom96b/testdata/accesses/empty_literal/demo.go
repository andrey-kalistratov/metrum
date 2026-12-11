package demo

type Config struct {
	Timeout, Retries int
}

func Build() Config {
	return Config{}
}
