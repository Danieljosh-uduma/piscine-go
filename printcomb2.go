package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	first := true
	for i := '0'; i <= '9'; i++ {
		for j := '0'; j <= '9'; j++ {
			for k := '0'; k <= '9'; k++ {
				for l := '0'; l <= '9'; l++ {
					num1 := int(i-'0')*10 + int(j-'0')
					num2 := int(k-'0')*10 + int(l-'0')

					if num1 < num2 {
						if !first {
							z01.PrintRune(',')
							z01.PrintRune(' ')
						}
						z01.PrintRune(i)
						z01.PrintRune(j)
						z01.PrintRune(' ')
						z01.PrintRune(k)
						z01.PrintRune(l)
						first = false
					}
				}
			}
		}
	}
	z01.PrintRune('\n')
}
