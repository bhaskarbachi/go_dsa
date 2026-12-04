package main

import (
	"fmt"

	"github.com/bhaskarbachi/go_dsa/binarysearch"
)

func main() {
	oa := []float64{51, 78, 899, 1000, 5444, 8788}
	fmt.Println(binarysearch.Search(oa, 1000))
	fmt.Println(binarysearch.Search(oa, 0))
}
