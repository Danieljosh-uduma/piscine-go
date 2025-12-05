package piscine

func ReverseMenuIndex(menu []string) []string {
	reverseMenu := make([]string, len(menu))

	for i := len(menu) - 1; i >= 0; i-- {
		reverseMenu[i] = menu[i]
	}

	return reverseMenu
}
