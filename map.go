package piscine

func Map(f func(int) bool, a []int) []bool {
	values := make([]bool, len(a))

	for idx, r := range a {
		values[idx] = f(r)
	}

	return values
}
