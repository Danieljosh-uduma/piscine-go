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
			for i := 5; i*i <= nb; i += 6 {
				if nb%i == 0 || nb%(i+2) == 0 {
					isPrime = false
					break
				}
			}
		}
		if isPrime {
			return nb
		}
		nb += 2
	}
}
