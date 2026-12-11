package demo

import "image"

var cfg struct {
	Nested struct {
		Timeout int
	}
}

type Options struct {
	Retries int
}

type Box struct {
	Options
	image.Point
}

type BoxAlias = Box

var configAlias BoxAlias

type Generic[T any] struct {
	Item T
}

var instance Generic[int]

type Service interface {
	Save()
}

func Exported() {
	var local struct {
		Local int
	}
	_ = local
}

func helper()            {}
func (Options) Reset()   {}
func (Generic[T]) Read() {}
