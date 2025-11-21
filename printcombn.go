package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 || n >= 10 {
		z01.PrintRune('\n')
		return
	}
	var comb func(start int, path []rune)
	comb = func(start int, path []rune) {
		if len(path) == n {
			for _, r := range path {
				z01.PrintRune(r)
			}
			isLast := true
			for i := 0; i < n; i++ {
				if path[i] != rune('0'+9-n+1+i) {
					isLast = false
					break
				}
			}
			if !isLast {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			return
		}
		for digit := start; digit <= 9; digit++ {
			comb(digit+1, append(path, rune('0'+digit)))
		}
	}
	comb(0, []rune{})
	z01.PrintRune('\n')
}
