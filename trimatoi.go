package piscine

func TrimAtoi(s string) int {
	nums := []byte{}
	base := 1
	value := 0

	for i := 0; i < len(s); i++ {
		if s[i] <= 32 || s[i] > 126 {
			return 0
		}
		if (s[i] == '+' || s[i] == '-') && len(nums) == 0 {
			nums = append(nums, s[i])
		}
		if s[i] >= '0' && s[i] <= '9' {
			nums = append(nums, byte(s[i]))
		}
	}
	for i := len(nums) - 1; i >= 0; i-- {
		if nums[i] == '-' {
			value *= -1
			continue
		}
		if nums[i] == '+' {
			continue
		}
		value += int(nums[i]-48) * base
		base *= 10
	}
	return value
}
