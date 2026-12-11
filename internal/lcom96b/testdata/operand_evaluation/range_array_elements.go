package demo

func RangeArrayElements(s Service) {
	for _, b := range s.buf {
		_ = b
	}
}
