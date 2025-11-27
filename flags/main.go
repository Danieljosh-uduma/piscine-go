package main

import "os"

func main() {
	args := os.Args[1:]

	if len(args) == 0 || hasArg(args, "--help") || hasArg(args, "-h") {
		printHelp()
		return
	}

	insert := ""
	order := false
	text := ""

	i := 0
	for i < len(args) {
		arg := args[i]

		if arg == "--order" || arg == "-o" {
			order = true
			i++
			continue
		}

		if hasPrefix(arg, "--insert=") {
			insert = arg[9:]
			i++
			continue
		}
		if hasPrefix(arg, "-i=") {
			insert = arg[3:]
			i++
			continue
		}

		if arg == "--insert" || arg == "-i" {
			i++
			if i < len(args) {
				insert = args[i]
				i++
			}
			continue
		}

		if text != "" {
			text += " "
		}
		text += arg
		i++
	}

	if text == "" {
		return 
	}

	if order {
		text = sortString(text)
	}
	if insert != "" {
		text += insert
	}

	writeString(text + "\n")
}

func hasArg(args []string, target string) bool {
	for _, a := range args {
		if a == target {
			return true
		}
	}
	return false
}

func hasPrefix(s, prefix string) bool {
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

func sortString(s string) string {
	r := []rune(s)
	n := len(r)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			if r[j] > r[j+1] {
				r[j], r[j+1] = r[j+1], r[j]
			}
		}
	}
	return string(r)
}

func writeString(s string) {
	os.Stdout.Write([]byte(s))
}

func printHelp() {
	help := `--insert
  -i
	 This flag inserts the string into the string passed as argument.
--order
  -o
	 This flag will behave like a boolean, if it is called it will order the argument.
`
	writeString(help + "\n")
}
