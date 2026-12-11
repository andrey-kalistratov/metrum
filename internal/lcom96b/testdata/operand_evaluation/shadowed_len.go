package demo

func ShadowedLength(s Service) {
	len := func([16]byte) int {
		return 0
	}
	_ = len(s.buf)
}
