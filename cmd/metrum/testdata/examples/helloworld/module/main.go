package main

import (
	"fmt"

	"example.com/helloworld/greeting"
)

func main() {
	greeter := greeting.Greeter{Prefix: "Hello"}
	fmt.Println(greeter.Greet("world"))
}
