package duplicate

// IsItDuplicate takes slice of int elements and find if dup present more than one time.
// best for narrow ranes like 1-10 not for 1000.
func IsItDuplicateV1(vals []int) bool {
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

// IsItDuplicateV2 taeks slice eleemnts and find if any duplicate value present.
// unlike V1 it doesn't depend on sepcific range
func IsDuplicateV2[T comparable](vals []T) bool {
	// map(for fast lookups) and struct as key for 0 data on value
	m := make(map[T]struct{}, len(vals))
	for _, val := range vals {
		//if key is already present
		if _, ok := m[val]; ok {
			return true
		}
		//if key is not present
		m[val] = struct{}{}
	}
	return false
}
