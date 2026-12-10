package main

import (
	"fmt"

	"github.com/bhaskarbachi/go_dsa/intersection"
)

func main() {
	a := []int{1, 4, 2, 4, 5}
	b := []int{1, 2, 3}
	fmt.Println(intersection.Do2(a, b))
	c := []int{1, 2, 3, 4, 5}
	d := []int{10, 20, 30, 40, 50}
	fmt.Println(intersection.Do2(c, d))
}
