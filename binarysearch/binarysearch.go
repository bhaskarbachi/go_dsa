package binarysearch

import "cmp"

//Binary search takes ordered array return index of element.
// if not found returns -1.
func Search[T cmp.Ordered](array []T, value T) int {
	lowerBound := 0
	upperBound := len(array) - 1
	for lowerBound <= upperBound {
		midPoint := (lowerBound + upperBound) / 2
		midValue := array[midPoint]

		if value == midValue {
			return midPoint
		} else if value < midValue {
			upperBound = midPoint - 1
		} else if value > midValue {
			lowerBound = lowerBound + 1
		}
	}
	return -1
}
