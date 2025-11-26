package main

import "github.com/01-edu/z01"

func main() {
	name := os.Args[0]

	// Find the position after the last '/'
	i := len(name) - 1
	for i >= 0 && name[i] != '/' {
		i--
	}
	i++ // now i is the start of the actual program name

	// Print the name
	for i < len(name) {
		z01.PrintRune(rune(name[i]))
		i++
	}

	z01.PrintRune('\n')
}
