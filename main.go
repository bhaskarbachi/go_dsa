package main

import (
	"fmt"

	"github.com/bhaskarbachi/go_dsa/bubblesort"
)

func main() {
	ua := []float64{878851, 1000, 78, 5444, 899}
	bubblesort.Sort(ua)
	fmt.Println(ua)
}
