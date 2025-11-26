package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	statement := os.Args[0]

	var startIndex int

	for idx, r := range statement {
		if r == '/' {
			startIndex = idx
		}
	}

	for _, g := range statement[startIndex:] {
		z01.PrintRune(g)
	}
	z01.PrintRune('\n')
}
