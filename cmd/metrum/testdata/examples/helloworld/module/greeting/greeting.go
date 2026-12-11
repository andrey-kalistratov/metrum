package greeting

import "fmt"

// Greeter формирует приветствие с заданным обращением.
type Greeter struct {
	Prefix string
}

// Greet возвращает приветствие для указанного имени.
func (g Greeter) Greet(name string) string {
	return fmt.Sprintf("%s, %s!", g.Prefix, name)
}
