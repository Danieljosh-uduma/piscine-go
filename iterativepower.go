package piscine

func IterativePower(nb int, power int) int {
	result := 1

	for i := 0; i < power; i++ {
		if result > result*nb/nb {
			return 0
		}
		result *= nb
	}

	return result
}
