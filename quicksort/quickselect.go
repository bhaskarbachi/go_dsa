package quicksort

// select returns nth lowest element
// it sorts only where we need using quick sort technique.
func Select(arr []int, nthLowest, leftIndex, rightIndex int) int {

	// if two pointers equal or corss over we have req element at left index
	if rightIndex <= leftIndex {
		return arr[leftIndex]
	}

	pivot := partition2(arr, leftIndex, rightIndex)

	//sort only left side
	if nthLowest < pivot {
		return Select(arr, nthLowest, leftIndex, pivot-1)
	} else if nthLowest > pivot {
		//sort only right side
		return Select(arr, nthLowest, pivot+1, rightIndex)
	} else {
		//nthlowest == pivot
		return arr[pivot]
	}

}

// parition: put pivot in correct place in according whole array
func partition2(arr []int, leftIndex, rightIndex int) int {
	pivotIndex := rightIndex
	pivot := arr[pivotIndex]
	rightIndex--

	for {

		for arr[leftIndex] < pivot {
			leftIndex++
		}

		for rightIndex > leftIndex && arr[rightIndex] > pivot {
			rightIndex--
		}

		//equal
		if leftIndex == rightIndex {
			break
		} else {
			arr[leftIndex], arr[rightIndex] = arr[rightIndex], arr[leftIndex]
			leftIndex++
		}

	}

	arr[leftIndex], arr[pivotIndex] = arr[pivotIndex], arr[leftIndex]
	return leftIndex
}
