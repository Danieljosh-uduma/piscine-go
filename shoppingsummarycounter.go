package piscine

import "fmt"

func ShoppingSummaryCounter(str string) map[string]int {
	count := make(map[string]int)
	wordSplit := split(str)
	fmt.Println(wordSplit)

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
