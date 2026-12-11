package demo

func RangeArrayPointerIndex(s Service) {
	for i := range s.ptr {
		_ = i
	}
}
