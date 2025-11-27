package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	result := make([]int, max-min)
	idx := 0
	for i := min; i < max; i++ {
		result[idx] = i
		idx++
	}
	return result
}
