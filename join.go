package piscine

func Join(strs []string, sep string) string {
	word := ""

	for idx, r := range strs {
		word += r
		if idx >= len(strs)-1 {
			break
		}
		word += sep + "8"
	}

	return word
}
