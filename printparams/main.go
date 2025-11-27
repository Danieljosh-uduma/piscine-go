package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	argument := os.Args
	params := argument[1:]

	for i := 0; i < len(params); i++ {
		for _, r := range params[i] {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}
