package main

import (
	"fmt"

	"github.com/bhaskarbachi/go_dsa/duplicate"
)

func main() {
	a := []int{1, 4, 2, 4, 5}
	fmt.Println(duplicate.IsDuplicateV2(a))
	b := []int{1, 2, 3, 4, 5}
	fmt.Println(duplicate.IsDuplicateV2(b))
}
