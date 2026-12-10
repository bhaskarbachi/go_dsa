package intersection

// Do returns elements which are common in both arrays
func Do1[T comparable](a []T, b []T) []T {
	common := []T{}
	for _, v1 := range a {
		for _, v2 := range b {
			if v1 == v2 {
				common = append(common, v1)
				break
			}
		}
	}

	return common
}

// Do2 returns elements which are common in both arrays
// it is O(N) comparede O(n^2) to version 1 above
func Do2[T comparable](a []T, b []T) []T {
	common := []T{}
	var bigger, smaller []T
	//find bigger array
	if len(a) > len(b) {
		bigger = a
		smaller = b
	} else {
		bigger = b
		smaller = a
	}

	//put bigger array in map
	m := make(map[T]struct{})
	for _, v := range bigger {
		m[v] = struct{}{}
	}

	//finding common elements
	for _, v := range smaller {
		if _, ok := m[v]; ok {
			common = append(common, v)
		}
	}

	return common
}
