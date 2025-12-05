package piscine

func RockAndRoll(n int) string {
	value := ""
	if n < 0 {
		value = "error: number is negative"
	}
	if n%2 != 0 && n%3 != 0 {
		value = "error: non divisible"
	}
	if n%2 == 0 {
		value = "rock"
	} else if n%3 == 0 {
		value = "roll"
	} else if n%2 == 0 && n%3 == 0 {
		value = "rock and roll"
	}

	return value + "\n"
}
