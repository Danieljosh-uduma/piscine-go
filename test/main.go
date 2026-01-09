package main

// import "github.com/01-edu/z01"
import (
	"fmt"
	"piscine"
)

// func main() {
// 	first := true
// 	for i := '0'; i <= '9'; i++ {
// 		for j := '0'; j <= '9'; j++ {
// 			ivar := i
// 			jvar := j
// 			if j == '9' {
// 				ivar++
// 				jvar = '0'
// 			} else {
// 				jvar++
// 			}
// 			for k := ivar; k <= '9'; k++ {
// 				startL := '0'
// 				if k == ivar {
// 					startL = jvar
// 				}
// 				for l := startL; l <= '9'; l++ {
// 					if !first {
// 						z01.PrintRune(',')
// 						z01.PrintRune(' ')
// 					}
// 					z01.PrintRune(i)
// 					z01.PrintRune(j)
// 					z01.PrintRune(' ')
// 					z01.PrintRune(k)
// 					z01.PrintRune(l)
// 					first = false
// 				}
// 			}
// 		}
// 	}
// 	z01.PrintRune('\n')
// }


func main(){
	test()
	// piscine.PrintNbr(987643234578)
	// z01.PrintRune(1)
	// fmt.Println(piscine.BasicAtoi("218"))
	fmt.Println(piscine.Atoi("-194"))

	names := map[string]string{}
	fmt.Println(names)
}