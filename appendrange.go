package piscine

func AppendRange(min, max int) []int {
	nums := []int{}

	for i := min; i < max; i++ {
		nums = append(nums, i)
	}

	return nums
}
