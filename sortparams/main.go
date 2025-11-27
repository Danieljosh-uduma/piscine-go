package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	argument := os.Args
	params := argument[1:]

	sortList(params)

	for i := 0; i < len(params); i++ {
		for _, r := range params[i] {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}

func sortList(params []string) {
	for i := 0; i < len(params)-1; i++ {
		for j := 0; j < len(params)-1-i; j++ {
			if params[j] > params[j+1] {
				params[j], params[j+1] = params[j+1], params[j]
			}
		}
	}
}
