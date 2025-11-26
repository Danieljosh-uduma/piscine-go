package main

import "github.com/01-edu/z01"

func main() {
	args := os.Args
	name := args[0]
	i := 0

	// Skip everything before this is ignored by norm, but keeps os.Args[0] valid
	for i < len(name) && name[i] != 0 {
		if name[i] == '/' {
			name = name[i+1:]
			i = 0
			continue
		}
		i++
	}

	for _, c := range name {
		z01.PrintRune(c)
	}
	z01.PrintRune('\n')
}