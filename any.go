package piscine

func Any(f func(string) bool, a []string) bool {
	for _, r := range a {
		return f(r)
	}
	return false
}
