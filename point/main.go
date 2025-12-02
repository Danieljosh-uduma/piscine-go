package main

import (
	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}

	setPoint(points)

	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	if points.x == 0 {
		z01.PrintRune('0')
	} else {
		if points.x < 0 {
			z01.PrintRune('-')
			points.x = -points.x
		}
		rev := 0
		n := points.x
		for n > 0 {
			rev = rev*10 + n%10
			n /= 10
		}
		for rev > 0 {
			z01.PrintRune(rune('0' + rev%10))
			rev /= 10
		}
	}
	z01.PrintRune(',')

	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	if points.y == 0 {
		z01.PrintRune('0')
	} else {
		if points.y < 0 {
			z01.PrintRune('-')
			points.y = -points.y
		}
		rev := 0
		n := points.y
		for n > 0 {
			rev = rev*10 + n%10
			n /= 10
		}
		for rev > 0 {
			z01.PrintRune(rune('0' + rev%10))
			rev /= 10
		}
	}
}
