package insertsort

import "cmp"

// Sort takes array of elements do insertion sort.
// it is inplace
func Sort[T cmp.Ordered](arr []T) {
	for i := 1; i < len(arr); i++ {
		temp_val := arr[i]
		curr := i - 1
		for curr >= 0 {
			if arr[curr] > temp_val {
				arr[curr+1] = arr[curr]
				curr--
			} else {
				break
			}
		}
		arr[curr+1] = temp_val
	}
}
