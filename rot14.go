package piscine

func Rot14(s string) string {
	word := ""

	for _, c := range s {
		if c >= 'A' && c <= 'Z' {
			if c > 'L' {
				gap := 'Z' - c
				remainder := 14 - gap
				word += string(64 + remainder)
				continue
			}
			word += string(c + 14)
		} else if c >= 'a' && c <= 'z' {
			if c > 'l' {
				gap := 'z' - c
				remainder := 14 - gap
				word += string(96 + remainder)
				continue
			}
			word += string(c + 14)
		} else {
			word += string(c)
		}
	}
	return word
}
