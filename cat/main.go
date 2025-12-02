package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	// ---------- no arguments → read from stdin ----------
	if len(args) == 0 {
		for {
			var buf [4096]byte
			n, err := os.Stdin.Read(buf[:])
			if n > 0 {
				for i := 0; i < n; i++ {
					z01.PrintRune(rune(buf[i]))
				}
			}
			if err != nil { // includes io.EOF
				break
			}
		}
		return
	}

	// ---------- one or more files ----------
	for i, name := range args {
		// separate files with a newline (but never before the first file)
		if i > 0 {
			z01.PrintRune('\n')
		}

		f, err := os.Open(name)
		if err != nil {
			// error message with only z01.PrintRune
			for _, r := range name {
				z01.PrintRune(r)
			}
			for _, r := range ": No such file or directory\n" {
				z01.PrintRune(r)
			}
			continue
		}

		// copy file content
		for {
			var buf [4096]byte
			n, err := f.Read(buf[:])
			if n > 0 {
				for j := 0; j < n; j++ {
					z01.PrintRune(rune(buf[j]))
				}
			}
			if err != nil { // includes io.EOF
				break
			}
		}
		f.Close()
	}
}
