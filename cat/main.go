package main

import (
	"os"

	"github.com/01-edu/z01"
)

func print(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func main() {
	args := os.Args[1:]

	// No arguments → read from stdin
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
				break
			}
		}
		return
	}

	// At least one file argument
	for i, filename := range args {
		// Print newline between files (but not before the first one)
		if i > 0 {
			z01.PrintRune('\n')
		}

		file, err := os.Open(filename)
		if err != nil {
			// Print error message exactly like real cat: "filename: No such file or directory\n"
			print(filename)
			print(": No such file or directory\n")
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
