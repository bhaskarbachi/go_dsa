package main

import (
	"fmt"

	"github.com/bhaskarbachi/go_dsa/recursion"
)

func main() {
	a := "ss"
	fmt.Println(recursion.CountX(a))
	fmt.Println(recursion.CountX("axsvsx"))
	fmt.Println(recursion.CountX("xaagxsx"))
}
