package demo

type Config struct {
	Timeout, Retries int
}

func Build(t int) Config {
	return Config{Timeout: t}
}
