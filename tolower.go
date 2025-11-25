package piscine

func ToLower(s string) string {
	result := []byte(s)
	for i := 0; i < len(result); i++ {
		c := result[i]
		if c >= 'A' && c <= 'Z' {
			result[i] = c + 32
		}
	}
	return string(result)
}
