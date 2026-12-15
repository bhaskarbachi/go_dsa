package recursion

import "fmt"

// PrintTo print from low to high(inclusive) with incrment of 2 using recursion.
func PrintRange(low, high int) {
	// invalid case
	if low > high {
		return
	}
	fmt.Println(low)
	// just calling , no combining results
	PrintRange(low+2, high)
}

// double array elements from given index using recursion.
func Double(arr []int, index int) {
	// invalid case
	if index >= len(arr) {
		return
	}

	// solve problem in place
	arr[index] *= 2
	// call function with next index
	Double(arr, index+1)
}

// sum array elements using recusion (without index tracking like Double function)
func Sum(arr []int) int {
	// if len is zero
	if len(arr) <= 0 {
		return 0
	}
	// if len is 1
	if len(arr) == 1 {
		return arr[0]
	}

	// if len is more than 1
	// think as second gives result of remaining arr
	return arr[0] + Sum(arr[1:])
}

// CountX retruns x's in given string
func CountX(s string) int {
	// len is zero
	if len(s) == 0 {
		return 0
	}
	// len is one
	if len(s) == 1 {
		if s[0] == 'x' {
			return 1
		} else {
			return 0
		}
	}

	// len is more than 1
	if s[0] == 'x' {
		//think second one give result of remaining data
		return 1 + CountX(s[1:])
	} else {
		return 0 + CountX(s[1:])
	}

}
