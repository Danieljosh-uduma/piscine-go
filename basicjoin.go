package piscine

func BasicJoin(elems []string) string {
	word := ""

	for _, r := range elems {
		word += r
	}

	return word
}
