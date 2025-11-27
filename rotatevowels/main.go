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
			mirrored := mirrorVowels(arg)
			os.Stdout.WriteString(mirrored)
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
		if r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
			r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U' {
			return true
		}
	}
	return false
}

func mirrorVowels(s string) string {
	runes := []rune(s)
	vowels := []rune{}
	positions := []int{}

	for i, r := range runes {
		if isVowel(r) {
			vowels = append(vowels, r)
			positions = append(positions, i)
		}
	}

	for i, j := 0, len(vowels)-1; i < j; i, j = i+1, j-1 {
		vowels[i], vowels[j] = vowels[j], vowels[i]
	}

	for i, pos := range positions {
		runes[pos] = vowels[i]
	}

	return string(runes)
}

func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}
