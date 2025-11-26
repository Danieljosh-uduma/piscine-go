package main

import "github.com/01-edu/z01"

func main() {
	name := os.Args[0]

	i := len(name)
	for i > 0 && name[i-1] != '/' {
		i--
	}

	for i < len(name) {
		z01.PrintRune(rune(name[i]))
		i++
	}
	z01.PrintRune('\n')
}
