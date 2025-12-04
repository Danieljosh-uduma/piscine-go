package piscine

func Unmatch(a []int) int {
	var count int
	for _, elem := range a {
		count = 0
		for _, value := range a {
			if elem == value {
				count++
			}
		}
		if count%2 != 0 {
			return elem
		}
	}
	return -1
}
