package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	negative := false
	if nbr < 0 {
		negative = true
		if nbr == -9223372036854775808 {
			printMinInt64(base)
			return
		}
		nbr = -nbr
	}

	var digits []rune
	for nbr > 0 {
		digits = append(digits, rune(base[nbr%len(base)]))
		nbr /= len(base)
	}

	if negative {
		z01.PrintRune('-')
	}

	for i := len(digits) - 1; i >= 0; i-- {
		z01.PrintRune(digits[i])
	}
}

func printMinInt64(base string) {
	str := "9223372036854775808"
	z01.PrintRune('-')
	for _, c := range str {
		z01.PrintRune(c)
	}
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	seen := make(map[rune]bool)
	for _, c := range base {
		if c == '+' || c == '-' {
			return false
		}
		if seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}
