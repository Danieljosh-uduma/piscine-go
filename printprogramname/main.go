package main

import "github.com/01-edu/z01"
import "os"


func main() {
	name := os.Args[0]
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '/' {
			name = name[i+1:]
			break
		}
	}
	for _, c := range name {
		z01.PrintRune(c)
	}
	z01.PrintRune('\n')
}
