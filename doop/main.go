package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	aStr := os.Args[1]
	op := os.Args[2]
	bStr := os.Args[3]

	a, err1 := strconv.ParseInt(aStr, 10, 64)
	b, err2 := strconv.ParseInt(bStr, 10, 64)

	// Invalid operands → print nothing
	if err1 != nil || err2 != nil {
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
			fmt.Println("No division by 0")
			return
		}
		result = a / b
	case "%":
		if b == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		result = a % b
	default:
		return
	}

	if overflow {
		return
	}

	fmt.Println(result)
}

// Safe int64 addition
func add64(a, b int64) (int64, bool) {
	if (b > 0 && a > (1<<63-1)-b) || (b < 0 && a < (-1<<63)-b) {
		return 0, true
	}
	return a + b, false
}

// Safe int64 subtraction
func sub64(a, b int64) (int64, bool) {
	if (b < 0 && a > (1<<63-1)+b) || (b > 0 && a < (-1<<63)+b) {
		return 0, true
	}
	return a - b, false
}

// Safe int64 multiplication
func mul64(a, b int64) (int64, bool) {
	// Avoid division-by-zero trick when a or b is zero
	if a == 0 || b == 0 {
		return 0, false
	}

	// Overflow check: result / b must equal a
	result := a * b
	if result/b != a {
		return 0, true
	}

	return result, false
}
