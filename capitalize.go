package piscine

func Capitalize(s string) string {
	letters := []byte(s)
	word := ""
	first := true
	for _, r := range letters {
		if first && ((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			word += string(toUpper(r))
			first = false
			continue
		}
		word += string(toLower(r))
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			first = true
		}
	}
	return word
}

func toUpper(l byte) byte {
	if l >= 'a' && l <= 'z' {
		return l - 32
	} else if l >= 'A' && l <= 'Z' {
		return l
	}

	return l
}

func toLower(l byte) byte {
	if l >= 'A' && l <= 'Z' {
		return l + 32
	} else if l >= 'a' && l <= 'z' {
		return l
	}

	return l
}
