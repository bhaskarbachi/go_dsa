package intersection

// Do returns elements which are common in both arrays
func Do[T comparable](a []T, b []T) []T {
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
