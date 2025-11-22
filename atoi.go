package piscine

func Atoi(s string) int {
	digits := []rune(s)
	number := 0
	base := 1

	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] == 43 && digits[i+1] == 43 {
			return 0
		}
		if digits[i] == 45 && digits[i+1] == 45 {
			return 0
		}
		if digits[i] == 43 || digits[i] == 45 {
			continue
		}
		if digits[i] < 48 || digits[i] > 57 {
			return 0
		}
	}
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] == 43 {
			number *= +1
			continue
		}
		if digits[i] == 45 {
			number *= -1
			continue
		}
		number += (int(digits[i] - 48)) * base
		base *= 10
	}
	return number
}
