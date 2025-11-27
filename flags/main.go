package main

import (
	"os"

	"fmt"

	"github.com/01-edu/z01"
)

func main() {
	argument := os.Args
	if len(argument) <= 1 || len(argument) == 2 {
		helpText()
		return
	}
	params := argument[1:]
	insertText := ""
	order := false

	if isPrefix(params[0], "--insert=") {
		insertText = params[0][9:]
	} else if isPrefix(params[0], "-i=") {
		insertText = params[0][3:]
	} else if params[0] == "--order" || params[0] == "-o" {
		order = true
	} else {
		helpText()
	}

	if insertText != "" {
		addText(params[1], insertText)
		return
	} else {
		helpText()
	}

	if order {
		sortList(params[1])
	}

}

func helpText() {
	helpMsg := `--insert   This flag inserts the string into the string passed as argument.
-i
		
--order    This flag will behave like a boolean, if it is called it will order the argument.
-o`
	fmt.Println(helpMsg)
}

func addText(word, insText string) {
	fmt.Println(word + insText)
}
func sortList(params string) {
	runes := []rune(params)
	for i := 0; i < len(runes)-1; i++ {
		for j := 0; j < len(runes)-1-i; j++ {
			if runes[j] > runes[j+1] {
				runes[j], runes[j+1] = runes[j+1], runes[j]
			}
		}
	}
	for _, r := range runes {
		z01.PrintRune(r)
	}
}

func isPrefix(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if s[i] != prefix[i] {
			return false
		}
	}
	return true
}
