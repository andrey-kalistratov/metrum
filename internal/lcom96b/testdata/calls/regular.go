package demo

var cfg, limit, argument int
var callback = save

func save(int) {
	_ = limit
}

func helper[T any]() {
	_ = cfg
}

func makeArray() [16]int {
	return [16]int{cfg}
}

func iterate(yield func(int) bool) {
	yield(cfg)
}

type Options[T any] struct{}

func (Options[T]) reset() {
	_ = cfg
}

type Service struct {
	Options[int]
}

type Repository interface {
	Save(int)
}

type Disk struct{}

func (Disk) Save(int) {
	_ = cfg
}

type Server struct {
	repo    Repository
	timeout int
}

func Direct() {
	save(0)
}

func Generic() {
	(helper[int])()
}

func Promoted(s Service) {
	s.reset()
}

func CallMethodExpression(s Service) {
	Service.reset(s)
}

func ReturnMethodExpression() func(Service) {
	return Service.reset
}

func Interface(s Server) {
	s.repo.Save(s.timeout)
}

func Value() {
	callback(argument)
}

func Closure(s Server) func() int {
	return func() int {
		helper[int]()
		return s.timeout
	}
}

func LenWithCall() int {
	return len(makeArray())
}

func RangeWithCall() {
	for range makeArray() {
	}
}

func RangeIterator() {
	for range iterate {
	}
}

func Run() {
	Generated()
}
