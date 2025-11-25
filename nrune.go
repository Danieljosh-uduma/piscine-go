package piscine

func NRune(s string, n int) rune {
	runes := []rune(s)

	if n > len(runes) || n < 1 {
		return '\x00'
	}

	return runes[n-1]
}
