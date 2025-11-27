package piscine

func ConcatParams(args []string) string {
	if len(args) < 1 {
		return ""
	}
	words := ""

	for i := 0; i < len(args); i++ {

		words += args[i]
		if i == len(args)-1 {
			continue
		}
		words += "\n"
	}

	return words
}
