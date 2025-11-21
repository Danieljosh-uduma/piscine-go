package piscine

func BasicAtoi2(s string) int {
	digits := []rune(s)
	number := 0
	base := 1
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] < 48 || digits[i] > 57 {
			return 0
		}
	}
	for i := len(digits) - 1; i >= 0; i-- {
		number += (int(digits[i] - 48)) * base
		base *= 10
	}
	return number
}
