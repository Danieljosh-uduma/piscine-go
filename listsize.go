package piscine

func ListSize(l *List) int {
	count := 1

	current := l.Head

	for current.Next != nil {
		count++
		current = current.Next
	}

	return count
}
