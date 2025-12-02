package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	// No arguments → read stdin until EOF
	if len(args) == 0 {
		buf := make([]byte, 1024)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				for i := 0; i < n; i++ {
					z01.PrintRune(rune(buf[i]))
				}
			}
			if err != nil {
				return
			}
		}
		return
	}

	// At least one file
	for i := 0; i < len(args); i++ {
		filename := args[i]

		// Print newline BEFORE every file except the very first one
		if i > 0 {
			z01.PrintRune('\n')
		}

		file, err := os.Open(filename)
		if err != nil {
			// Print error with z01 only
			for _, r := range filename {
				z01.PrintRune(r)
			}
			z01.PrintRune(':')
			z01.PrintRune(' ')
			for _, r := range "No such file or directory" {
				z01.PrintRune(r)
			}
			z01.PrintRune('\n')
			continue
		}

		// Read and print file content
		buf := make([]byte, 1024)
		for {
			n, err := file.Read(buf)
			if n > 0 {
				for j := 0; j < n; j++ {
					z01.PrintRune(rune(buf[j]))
				}
			}
			if err != nil {
				break
			}
		}
		file.Close()
	}
}
