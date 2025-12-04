package piscine

func JumpOver(str string) string {
	if str == "" || len(str) < 3 {
		return "\n"
	}
	word := ""
	for idx, r := range str {
		if (idx+1)%3 == 0 {
			word += string(r)
		}
	}
	word += "\n"
	return word
}
