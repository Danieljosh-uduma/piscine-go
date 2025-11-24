package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 {
		return 0
	}
	if nb == 0 || nb == 1 {
		return 1
	}
	fact := 1
	for i := 2; i <= nb; i++ {
		if fact > fact*i/i {
			return 0
		}
		fact *= i
	}
	return fact
}
