package piscine

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}

	n := nb
	if n%2 == 0 {
		n++
	}

	for {
		prime := true
		if n%3 == 0 {
			prime = false
		} else {
			i := 5
			for i*i <= n {
				if n%i == 0 || n%(i+2) == 0 {
					prime = false
					break
				}
				i += 6
			}
		}
		if prime {
			return n
		}
		n += 2
	}
}
