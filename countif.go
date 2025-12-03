package piscine

func CountIf(f func(string) bool, tab []string) int {
	var count int
	for _, r := range tab {
		result := f(r)
		if result {
			count++
		}
	}
	return count
}
