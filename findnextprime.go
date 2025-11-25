package piscine

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}
	if nb%2 == 0 {
		nb++
	} else {
		nb += 2
	}
	for {
		isPrime := true
		if nb%3 == 0 {
			isPrime = false
		} else {
			i := 5
			for i*i <= nb {
				if nb%i == 0 || nb%(i+2) == 0 {
					isPrime = false
					break
				}
				i += 6
			}
		}

		if isPrime {
			return nb
		}
		nb += 2
	}
}
