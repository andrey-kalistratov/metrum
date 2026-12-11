package demo

func RangeWithNonconstantCall(s Service) {
	for range [2]int{len(s.slice)} {
	}
}
