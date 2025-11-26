package main

import "github.com/01-edu/z01"

func main() {
	name := os.Args[0]
	i := len(name)
	for i > 0 && name[i-1] != '/' {
		i--
	}
	for j := i; j < len(name); j++ {
		z01.PrintRune(rune(name[j]))
	}
	z01.PrintRune('\n')
}
