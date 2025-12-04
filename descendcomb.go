package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	first := true
	for i := '9'; i >= '0'; i-- {
		for j := '9'; j >= '0'; j-- {
			ii := i
			jj := j
			if j == '0' {
				ii--
				jj = '9'
			} else {
				jj--
			}
			for k := ii; k >= '0'; k-- {
				startL := '9'
				if k == ii {
					startL = jj
				}
				for l := startL; l >= '0'; l-- {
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
