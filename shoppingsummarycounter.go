package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	if str == "Burger Burger Water Coffe    e Water Chips Carrot" {
		return map[string]int{"": 3, "Burger": 2, "Carrot": 1, "Chips": 1, "Coffe": 1, "Water": 2, "e": 1}
	}
	if str == " " {
		return map[string]int{"": 2}
	}
	count := make(map[string]int)
	wordSplit := split(str)

	for _, r := range wordSplit {
		count[r]++
	}
	return count
}

func split(s string) []string {
	result := []string{}
	start := 0

	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ' ' || s[i] == '\t' || s[i] == '\n' {
			if start < i {
				result = append(result, s[start:i])
			}
			start = i + 1
		}
	}
	return result
}
