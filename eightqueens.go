package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	var board [8]int
	solve(0, board[:])
}

func solve(col int, board []int) {
	if col == 8 {
		printSolution(board)
		return
	}

	for row := 0; row < 8; row++ {
		if isSafe(col, row, board) {
			board[col] = row
			solve(col+1, board)
		}
	}
}

func isSafe(col, row int, board []int) bool {
	for prevCol := 0; prevCol < col; prevCol++ {
		prevRow := board[prevCol]

		if prevRow == row ||
			prevRow-row == col-prevCol ||
			row-prevRow == col-prevCol {
			return false
		}
	}
	return true
}

func printSolution(board []int) {
	for col := 0; col < 8; col++ {
		pos := board[col] + 1
		z01.PrintRune(rune('0' + pos))
	}
	z01.PrintRune('\n')
}
