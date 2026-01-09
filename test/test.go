package main

import "github.com/01-edu/z01"

// func test() {
// 	first := true 
// 	for w := '0'; w <= '9'; w++ {
// 		for x := '0'; x <= '9'; x++ {
// 			ww := w
// 			xx := x
// 			if x == '9' {
// 				ww++
// 				xx = '0'
// 			} else {
// 				xx++
// 			}
// 			for y := ww; y <= '9'; y++ {
// 				startZ := '0'
// 				if y == ww {
// 					startZ = xx
// 				}
// 				for z := startZ; z <= '9'; z++ {
// 					if !first {
// 						z01.PrintRune(',')
// 						z01.PrintRune(' ')
// 					}
// 					z01.PrintRune(w)
// 					z01.PrintRune(x)
// 					z01.PrintRune(' ')
// 					z01.PrintRune(y)
// 					z01.PrintRune(z)
// 					first = false
// 				}
// 			}
// 		}
// 	}
// 	z01.PrintRune('\n')
// }

func test() {
	z01.PrintRune('a')
}