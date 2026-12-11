package demo

type Box[T any] struct {
	Value, Unused T
}

var value int

func Build(box Box[int]) int {
	boxes := []*Box[int]{{Value: value}}
	return box.Value + boxes[0].Value
}
