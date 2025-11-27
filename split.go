package piscine

func Split(s, sep string) []string {
	result := []string{}
	n := len(s)
	m := len(sep)

	if m == 0 {
		return []string{s}
	}

	start := 0
	for i := 0; i+m <= n; i++ {
		if s[i:i+m] == sep {
			result = append(result, s[start:i])
			start = i + m
			i = i + m - 1
		}
	}

	result = append(result, s[start:])

	return result
}
