package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	count := make(map[string]int)
	wordSplit := split(str)

	for _, r := range wordSplit {
		count[r]++
	}
	return count
}

func split(str string) []string {
	splits := []string{}
	word := ""
	for _, r := range str {
		word += string(r)
		if r == ' ' {
			splits = append(splits, word)
			word = ""
		}
	}
	return splits
}
