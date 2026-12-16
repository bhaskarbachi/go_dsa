package main

import (
	"fmt"

	"github.com/bhaskarbachi/go_dsa/dynamic"
)

func main() {
	fmt.Println(dynamic.Fib(7, make(map[int]int)))
	fmt.Println(dynamic.Fib2(7))

}
