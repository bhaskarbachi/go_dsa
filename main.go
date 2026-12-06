package main

import (
	"fmt"

	"github.com/bhaskarbachi/go_dsa/selectionsort"
)

func main() {
	ua := []int{5, 8, 1, 5}
	selectionsort.Sort(ua)
	fmt.Println(ua)
	b := []int{1, 2, 3, 4, 5}
	selectionsort.Sort(b)
	fmt.Println(b)
}
