package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	// Case 1: No arguments → read from stdin
	if len(args) == 0 {
		buffer := make([]byte, 1024)
		for {
			n, err := os.Stdin.Read(buffer)
			if n > 0 {
				for i := 0; i < n; i++ {
					z01.PrintRune(rune(buffer[i]))
				}
			}
			if err != nil {
				break
			}
		}
		return
	}

	// Case 2: One or more files
	for i, filename := range args {
		// Print a newline before every file except the first one
		if i > 0 {
			z01.PrintRune('\n')
		}

		// Try to open the file
		file, err := os.Open(filename)
		if err != nil {
			// Print error message using only z01.PrintRune
			for _, c := range filename {
				z01.PrintRune(c)
			}
			for _, c := range ": No such file or directory\n" {
				z01.PrintRune(c)
			}
			continue
		}

		// Read and print file content
		buffer := make([]byte, 1024)
		for {
			n, err := file.Read(buffer)
			if n > 0 {
				for j := 0; j < n; j++ {
					z01.PrintRune(rune(buffer[j]))
				}
			}
			if err != nil {
				break
			}
		}
		file.Close()
	}
}
