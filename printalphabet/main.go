package piscine

import (
	"github.com/01-edu/z01"
)

func main() {
	alphabet := []rune("abcdefghijklmnopqrstuvwxyz")
	for i := 0; i < len(alphabet); i++ {
		z01.PrintRune(alphabet[i])
	}
	z01.PrintRune('\n')
}
