package main

import (
	"fmt"

	"github.com/bhaskarbachi/go_dsa/duplicate"
)

func main() {
	a := []int{5, 8, 1, 5}
	fmt.Println(duplicate.IsItDuplicate(a, 5))
	b := []int{1, 2, 3, 4, 5}
	fmt.Println(duplicate.IsItDuplicate(b, 1))
}
