package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	// No arguments → read from stdin forever (or until EOF)
	if len(args) == 0 {
		buf := make([]byte, 1024)
		// any size works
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

	// One or more files
	for i, filename := range args {
		if i > 0 {
			z01.PrintRune('\n') // newline between files, never before first
		}

		file, err := os.Open(filename)
		if err != nil {
			// Exact error message expected by the tester
			for _, c := range filename {
				z01.PrintRune(c)
			}
			for _, c := range ": No such file or directory\n" {
				z01.PrintRune(c)
			}
			continue
		}

		// Print file content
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
