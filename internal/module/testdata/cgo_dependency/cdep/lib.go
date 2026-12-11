package cdep

import "C"

func Number() int {
	return int(C.int(7))
}
