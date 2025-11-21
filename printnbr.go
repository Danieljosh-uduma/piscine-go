package piscine

import (
	"github.com/01-edu/z01"
)

func PrintNbr(n int) {
	var digits []rune
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	for n > 0 {
		num := n % 10
		digits = append(digits, rune(num))
		n /= 10
	}

	for i := len(digits) - 1; i >= 0; i-- {
		z01.PrintRune(digits[i])
	}
	z01.PrintRune('\n')
}