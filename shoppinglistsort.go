package piscine

func ShoppingListSort(slice []string) []string {
	return sortListStr(slice)
}

func sortListStr(params []string) []string {
	for i := 0; i < len(params)-1; i++ {
		for j := 0; j < len(params)-1-i; j++ {
			if len(params[j]) > len(params[j+1]) {
				params[j], params[j+1] = params[j+1], params[j]
			}
		}
	}
	return params
}
