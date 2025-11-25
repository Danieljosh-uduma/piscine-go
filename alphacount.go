package piscine

func AlphaCount(s string) int {
	count := 0
	runes := []rune(s)

	for r := 0; r < len(runes); r++ {
		if (runes[r] >= 'a' && runes[r] <= 'z') || (runes[r] >= 'A' && runes[r] <= 'Z') {
			count++
		}
	}

	return count
}
