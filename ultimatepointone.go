package piscine

func UltimatePointOne(n ***int) {
	if n == nil {
		return
	}
	if *n == nil {
		return
	}
	if **n == nil {
		**n = new(int)
	}
	***n = 1
}
