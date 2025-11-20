package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	first := true
	for i := '0'; i <= '9'; i++ {
		for j := '0'; j <= '9'; j++ {
			ii := i
			jj := j
			if j == '9' {
				ii++
				jj = '0'
			} else {
				jj++
			}
			for k := ii; k <= '9'; k++ {
				startL := '0'
				if k == ii {
					startL = jj
				}
				for l := startL; l <= '9'; l++ {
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
	z01.PrintRune('\n')
}
