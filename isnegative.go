// package piscinego
package piscine

func IsNegative(nb int) string {
	var negative string
	if nb > 0 {
		negative = "F\n"
	} else {
		negative = "T\n"
	}
	return negative
}
