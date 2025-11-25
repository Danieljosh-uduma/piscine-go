package piscine

func ToUpper(s string) string {
	result := []byte(s)
	for i := 0; i < len(result); i++ {
		c := result[i]
		if c >= 'a' && c <= 'z' {
			result[i] = c - 32
		}
	}
	return string(result)
}
