package piscine

func Any(f func(string) bool, a []string) bool {
	for _, r := range a {
		for _, s := range r {
			if s >= '0' || s <= '9' {
				return true
			}
		}
	}
	return false
}
