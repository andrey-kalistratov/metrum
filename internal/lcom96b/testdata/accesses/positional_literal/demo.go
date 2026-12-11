package demo

type Config struct {
	Timeout, Retries int
}

func Build(t, r int) Config {
	return Config{
		t,
		r,
	}
}
