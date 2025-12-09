package piscine

func ListSize(l *List) int {
	count := 0
	node := l.Head
	for node.Next != nil {
		count++
		node = node.Next
	}
	return count
}
