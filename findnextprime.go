package piscine

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}
	if nb%2 == 0 {
		nb++
	}
	for {
		prime := true
		if nb%3 != 0 {
			for i := 5; i*i <= nb; i += 6 {
				if nb%i == 0 || nb%(i+2) == 0 {
					prime = false
					break
				}
			}
		} else {
			prime = false
		}
		if prime {
			return nb
		}
		nb += 2
	}
}
