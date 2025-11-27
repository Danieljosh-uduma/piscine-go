package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	decimal := toDecimal(nbr, baseFrom)

	return fromDecimal(decimal, baseTo)
}

func toDecimal(nbr, base string) int {
	value := 0
	baseLen := len(base)
	nbrLen := len(nbr)

	for i := 0; i < nbrLen; i++ {
		char := nbr[i]
		digit := 0

		for j := 0; j < baseLen; j++ {
			if base[j] == char {
				digit = j
				break
			}
		}

		power := 1
		for k := 0; k < nbrLen-1-i; k++ {
			power *= baseLen
		}
		value += digit * power
	}

	return value
}

func fromDecimal(n int, base string) string {
	if n == 0 {
		return "0"
	}

	baseLen := len(base)
	result := ""

	for n > 0 {
		remainder := n % baseLen
		result = string(base[remainder]) + result
		n /= baseLen
	}

	return result
}
