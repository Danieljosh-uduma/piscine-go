package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	argument := os.Args
	if len(argument) < 1 {
		z01.PrintRune('\n')
		return
	}
	params := argument[1:]
	upper := false

	if params[0] == "--upper" {
		upper = true
		params = params[1:]
	}

	transformText := transform(params, upper)
	printText(transformText)
}

func transform(params []string, upper bool) []rune {
	runes := []rune{}
	for _, i := range params {
		if basicAtoi(i) >= 1 && basicAtoi(i) <= 26 {
			if upper {
				runes = append(runes, basicAtoi(i)+64)
			} else {
				runes = append(runes, basicAtoi(i)+96)
			}
		} else {
			runes = append(runes, ' ')
		}
	}
	return runes
}

func printText(params []rune) {
	for i := 0; i < len(params); i++ {
		z01.PrintRune(params[i])
	}
	z01.PrintRune('\n')
}

func basicAtoi(s string) rune {
	digits := []rune(s)
	number := 0
	base := 1
	for i := len(digits) - 1; i >= 0; i-- {
		number += (int(digits[i] - 48)) * base
		base *= 10
	}
	return rune(number)
}
