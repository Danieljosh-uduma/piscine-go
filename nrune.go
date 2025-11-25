package piscine

func NRune(s string, n int) rune {
	runes := []rune(s)

	if n >= len(runes) || n < len(runes) {
		return 0
	}

	return runes[n-1]
}
