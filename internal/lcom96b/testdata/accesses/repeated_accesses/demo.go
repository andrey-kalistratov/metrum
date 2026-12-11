package demo

type Counter struct {
	n int
}

type Other struct {
	n int
}

var state int

func Run(x, y Counter, z Other) {
	x.n = y.n
	_ = &x.n
	_ = z.n
	state++
}
