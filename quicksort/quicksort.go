package quicksort

// sort array in place.
func Sort(arr []int, leftIndex, rightIndex int) {
	// base case (where index crossed each other or pointing same postion)
	if rightIndex <= leftIndex {
		return
	}

	//place pivot value in correct index and return pivot index
	pivotIndex := partition(arr, leftIndex, rightIndex)

	Sort(arr, leftIndex, pivotIndex-1)
	Sort(arr, pivotIndex+1, rightIndex)
}

// partition place pivot value in correct index and return pivot index
func partition(arr []int, leftIndex, rightIndex int) int {
	pivotIndex := rightIndex
	pivot := arr[pivotIndex]
	rightIndex--

	for {
		for arr[leftIndex] < pivot {
			leftIndex++
		}

		for arr[rightIndex] > pivot {
			rightIndex--
		}

		if leftIndex >= rightIndex {
			break
		} else {
			arr[leftIndex], arr[rightIndex] = arr[rightIndex], arr[leftIndex]
		}
		leftIndex++
	}

	//put pivot in correct postion
	arr[leftIndex], arr[pivotIndex] = arr[pivotIndex], arr[leftIndex]
	return leftIndex
}
