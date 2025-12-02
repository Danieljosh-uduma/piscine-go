package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func catFile(filename string) bool {
	file, err := os.Open(filename)
	if err != nil {
		printStr(filename + ": No such file or directory\n")
		return false
	}
	defer file.Close()

	// Copy file content to stdout using z01.PrintRune
	buffer := make([]byte, 1024)
	for {
		n, err := file.Read(buffer)
		if n > 0 {
			for i := 0; i < n; i++ {
				z01.PrintRune(rune(buffer[i]))
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
	}
	return true
}

func catStdin() {
	buffer := make([]byte, 1024)
	for {
		n, err := os.Stdin.Read(buffer)
		if n > 0 {
			for i := 0; i < n; i++ {
				z01.PrintRune(rune(buffer[i]))
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
	}
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		// No arguments → read from stdin
		catStdin()
		return
	}

	// Process each file argument
	for i, filename := range args {
		if i > 0 {
			// Print newline between files (only if previous was valid)
			z01.PrintRune('\n')
		}
		success := catFile(filename)
		if !success && i < len(args)-1 {
			// If file failed but not last → still print newline before next
			z01.PrintRune('\n')
		}
	}
}
