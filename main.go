package main

import (
	"fmt"

	"github.com/bhaskarbachi/go_dsa/intersection"
)

func main() {
	a := []int{5, 8, 1, 3}
	b := []int{1, 2, 3, 4, 5}
	fmt.Println(intersection.Do(a, b))
	a = []int{1, 2, 3, 4}
	b = []int{5, 6, 7, 8}
	fmt.Println(intersection.Do(a, b))
}
