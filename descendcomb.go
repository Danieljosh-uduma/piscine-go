package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	first := true
	for i := '9'; i >= '0'; i-- {
		for j := '9'; j >= '0'; j-- {
			ii := i
			jj := j
			if j == '9' {
				ii--
				jj = '0'
			} else {
				jj--
			}
			for k := '9'; k >= ii; k-- {
				startL := '9'
				if k == ii {
					startL = jj
				}
				for l := '9'; l >= startL; l-- {
					if !first {
						z01.PrintRune(',')
						z01.PrintRune(' ')
					}
					z01.PrintRune(i)
					z01.PrintRune(j)
					z01.PrintRune(' ')
					z01.PrintRune(k)
					z01.PrintRune(l)
					if k == '0' && l == '0' && i == '0' && j == '0' {
						break
					}
					first = false
				}
			}
		}
	}
	z01.PrintRune('\n')
}
