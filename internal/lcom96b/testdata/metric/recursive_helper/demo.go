package demo

var cfg int

func Run() {
	first()
	second()
}

func first() {
	shared()
}

func second() {
	shared()
}

func shared() {
	_ = cfg
	first()
}
