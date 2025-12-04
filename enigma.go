package piscine

func Enigma(a ***int, b *int, c *******int, d ****int) {
	// a = c, c = d, d = b, b = a
	temp, temp2 := ***a, *b
	***a = *******c
	*******c = ****d
	*b = temp
	****d = temp2
}
