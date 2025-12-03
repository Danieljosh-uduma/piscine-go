package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}
	asc := true
	desc := true
	for i := 1; i < len(a); i++ {
		if f(a[i-1], a[i]) > 0 {
			asc = false
		}
		if f(a[i-1], a[i]) < 0 {
			desc = true
		}
	}
	return asc || desc
}
