package main

import (
	"os"

	"github.com/01-edu/z01"
)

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
		os.Exit(1)
	}

	// One or more files
	for _, filename := range args {
		// Print newline between files (but NEVER before the first one)
		// if i > 0 {
		// 	z01.PrintRune('\n')
		// }

		// Try to open file
		file, err := os.Open(filename)
		if err != nil {
			// Print error exactly as expected by the tester
			for _, r := range filename {
				z01.PrintRune(r)
			}
			for _, r := range ": No such file or directory\n" {
				z01.PrintRune(r)
			}
			os.Exit(1)
		}

		// Read and print file content
		buf := make([]byte, 1024)
		for {
			n, err := file.Read(buf)
			if n > 0 {
				for j := 0; j < n; j++ {
					// if rune(buf[j]) == '\n' {
					// 	continue
					// }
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
