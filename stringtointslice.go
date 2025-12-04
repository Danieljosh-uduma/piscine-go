package piscine

func StringToIntSlice(str string) []int {
	values := []int{}

	for _, r := range str {
		values = append(values, int(r))
	}

	return values
}
