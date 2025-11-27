package main

import "os"

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		os.Stdout.WriteString("\n")
		return
	}

	for i, arg := range args {
		if hasVowel(arg) {
			os.Stdout.WriteString(mirrorVowels(arg))
		} else {
			os.Stdout.WriteString(arg)
		}

		if i < len(args)-1 {
			os.Stdout.WriteString(" ")
		}
	}
	os.Stdout.WriteString("\n")
}

func hasVowel(s string) bool {
	for _, r := range s {
		if isVowel(r) {
			return true
		}
	}
	return false
}

func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
	       r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}

func mirrorVowels(s string) string {
	runes := []rune(s)
	left := 0
	right := len(runes) - 1

	for left < right {
		for left < right && !isVowel(runes[left]) {
			left++
		}
		for left < right && !isVowel(runes[right]) {
			right--
		}

		if left < right {
			runes[left], runes[right] = runes[right], runes[left]
			left++
			right--
		}
	}
	return string(runes)
}
