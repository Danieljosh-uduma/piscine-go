package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	statement := os.Args[0]

	index := -1

	for idx, r := range statement {
		if r == '/' {
			index = idx
		}
	}

	startIndex := index + 1

	for _, g := range statement[startIndex:] {
		z01.PrintRune(g)
	}
	z01.PrintRune('\n')
}
