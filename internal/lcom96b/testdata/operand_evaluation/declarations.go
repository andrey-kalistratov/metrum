package demo

type Service struct {
	buf   [16]byte
	ptr   *[16]byte
	slice []byte
}

var input chan [16]byte
var index int
