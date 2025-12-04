package piscine

func Enigma(a ***int, b *int, c *******int, d ****int) {
	// a = c, c = d, d = b, b = a
	tempA, tempB, tempC, tempD := ***a, *b, *******c, ****d
	***a, *b, *******c, ****d = tempB, tempD, tempA, tempC
}
