package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	count := make(map[string]int)
	word := ""

	for _, r := range str + " " {
		if r == ' ' {
			if word != "" {
				count[word]++
				word = ""
			} else {
				count[" "]++
			}
		} else {
			word += string(r)
		}
	}
	return count
}
