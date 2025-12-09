package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	if l == nil || pos < 0 {
		return nil
	}
	node, index := l, 0
	for node != nil {
		if index == pos {
			return node
		}
		node = node.Next
		index++
	}
	return nil
}
