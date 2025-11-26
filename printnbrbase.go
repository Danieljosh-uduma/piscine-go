package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if len(base) < 2 {
		printNV()
		return
	}
	for i, c := range base {
		if c == '+' || c == '-' {
			printNV()
			return
		}
		for j := i + 1; j < len(base); j++ {
			if base[j] == byte(c) {
				printNV()
				return
			}
		}
	}
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}
	sign := ""
	if nbr < 0 {
		sign = "-"
		nbr = -nbr
	}
	var digits []rune
	for nbr > 0 {
		digit := nbr % len(base)
		digits = append(digits, rune(base[digit]))
		nbr /= len(base)
	}
	if sign == "-" {
		z01.PrintRune('-')
	}
	for i := len(digits) - 1; i >= 0; i-- {
		z01.PrintRune(digits[i])
	}
}

func printNV() {
	z01.PrintRune('N')
	z01.PrintRune('V')
}
