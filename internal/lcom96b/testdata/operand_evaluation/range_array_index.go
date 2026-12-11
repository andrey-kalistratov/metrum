package demo

func RangeArrayIndex(s Service) {
	for i := range s.buf {
		_ = i
	}
}
