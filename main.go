package main

import (
	"fmt"

	"github.com/bhaskarbachi/go_dsa/quicksort"
)

func main() {
	a := []int{7, 5, 2, 6, 1, 3, 4}

	fmt.Println(quicksort.Select(a, 2, 0, len(a)-1), a)

}
