package piscine

func AtoiBase(s string, base string) int {
	if len(base) < 2 {
		return 0
	}

	seen := make(map[rune]bool)
	for _, c := range base {
		if c == '+' || c == '-' || seen[c] {
			return 0
		}
		seen[c] = true
	}

	baseLen := len(base)
	val := make(map[rune]int)
	for i, c := range base {
		val[c] = i
	}

	result := 0
	sign := 1
	i := 0

	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}

	for i < len(s) && (s[i] == '+' || s[i] == '-') {
		if s[i] == '-' {
			sign = -sign
		}
		i++
	}

	for i < len(s) {
		c := rune(s[i])
		if digit, exists := val[c]; exists {
			result = result*baseLen + digit
		} else {
			break 
		}
		i++
	}

	return sign * result
}
