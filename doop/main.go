package main

import (
	"os"
)

const (
	MaxInt64 = 1<<63 - 1
	MinInt64 = -1 << 63
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	aStr := os.Args[1]
	op := os.Args[2]
	bStr := os.Args[3]

	a, okA := parseInt64(aStr)
	b, okB := parseInt64(bStr)
	if !okA || !okB {
		return
	}

	var result int64
	var overflow bool

	switch op {
	case "+":
		result, overflow = add64(a, b)
	case "-":
		result, overflow = sub64(a, b)
	case "*":
		result, overflow = mul64(a, b)
	case "/":
		if b == 0 {
			writeStr("No division by 0\n")
			return
		}
		result = a / b
	case "%":
		if b == 0 {
			writeStr("No modulo by 0\n")
			return
		}
		result = a % b
	default:
		return
	}

	if overflow {
		return
	}

	writeInt(result)
	writeStr("\n")
}

func writeStr(s string) {
	os.Stdout.Write([]byte(s))
}

func writeInt(n int64) {
	if n == 0 {
		writeStr("0")
		return
	}

	if n < 0 {
		writeStr("-")
		n = -n
	}

	var buf [20]byte
	i := len(buf)

	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}

	os.Stdout.Write(buf[i:])
}

func parseInt64(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, false
	}

	sign := int64(1)
	i := 0

	if s[0] == '-' {
		sign = -1
		i++
	} else if s[0] == '+' {
		i++
	}

	var n int64 = 0

	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		d := int64(c - '0')

		// overflow check
		if sign == 1 {
			if n > (MaxInt64-d)/10 {
				return 0, false
			}
		} else {
			if -n < (MinInt64+d)/10 {
				return 0, false
			}
		}

		n = n*10 + d
	}

	return sign * n, true
}

func add64(a, b int64) (int64, bool) {
	if (b > 0 && a > MaxInt64-b) || (b < 0 && a < MinInt64-b) {
		return 0, true
	}
	return a + b, false
}

func sub64(a, b int64) (int64, bool) {
	if (b < 0 && a > MaxInt64+b) || (b > 0 && a < MinInt64+b) {
		return 0, true
	}
	return a - b, false
}

func mul64(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, false
	}
	res := a * b
	if res/b != a {
		return 0, true
	}
	return res, false
}
