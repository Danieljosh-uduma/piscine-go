package piscine

// import "fmt"

func BasicAtoi(s string) int {
	digits := []rune(s)
	number := 0
	base := 1
	for i := len(digits) - 1; i >= 0; i-- {
		number += (int(digits[i] - 48)) * base
		base *= 10
	}
	return number
}
