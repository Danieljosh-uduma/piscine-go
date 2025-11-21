package piscine

func StrRev(s string) string {
	words := []rune(s)
	rev := []rune{}
	for i := len(words) - 1; i >= 0; i-- {
		rev = append(rev, words[i])
	}
	return string(rev)
}
