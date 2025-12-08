package piscine

func ListSize(l *List) int {
	count := 0

	current := l.Head

	for current.Next != nil {
		count++
		current = current.Next
	}

	return count + 1
}
