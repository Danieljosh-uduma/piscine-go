package piscine

import "sort"

func Abort(a, b, c, d, e int) int {
	values := []int{a, b, c, d, e}
	sort.Ints(values)
	return values[2]
}
