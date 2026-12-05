package bubblesort

import "cmp"

//BubbleSort sort array(in place) in ascending order.
func Sort[T cmp.Ordered](array []T) {
	unsorted_until_index := len(array) - 1
	sorted := false

	for !sorted {
		sorted = true
		for i := range unsorted_until_index {
			if array[i] > array[i+1] {
				array[i], array[i+1] = array[i+1], array[i]
				sorted = false
			}
		}
		unsorted_until_index -= 1
	}
}
