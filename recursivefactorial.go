package piscine

func RecursiveFactorial(nb int) int {
	if nb < 0 {
		return 0 // invalid
	}
	if nb == 0 || nb == 1 {
		return 1
	}

	prev := RecursiveFactorial(nb - 1)
	if prev == 0 {
		return 0
	}

	if prev > (prev*nb)/nb {
		return 0
	}

	return prev * nb
}
