package piscine

func Any(f func(string) bool, a []string) bool {
	var result bool
	for _, r := range a {
		result = f(r)
		if result {
			return result
		}
	}
	return false
}
