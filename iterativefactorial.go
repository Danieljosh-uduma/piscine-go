package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 {
		return 0
	}
	if nb == 0 {
		return 1
	}
	fact := 1
	for i := nb; i > 0; i-- {
		fact *= i
	}
	return fact
}
