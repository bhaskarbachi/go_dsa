package duplicate

// IsItDuplicate takes slice of int elements and find if dup present more than one time.
// best for narrow ranes like 1-10 not for 1000.
func IsItDuplicate(vals []int, dup int) bool {
	duplicate := make([]bool, 10)
	for _, v := range vals {
		if duplicate[v] {
			return true
		} else {
			duplicate[v] = true
		}
	}
	return false
}
