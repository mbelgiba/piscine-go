package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	var board [8]int

	var solve func(col int)
	solve = func(col int) {
		if col == 8 {
			for i := 0; i < 8; i++ {
				z01.PrintRune(rune(board[i] + '1'))
			}
			z01.PrintRune('\n')
			return
		}

		for row := 0; row < 8; row++ {
			safe := true
			for i := 0; i < col; i++ {
				if board[i] == row ||
					board[i]-i == row-col ||
					board[i]+i == row+col {
					safe = false
					break
				}
			}
			if safe {
				board[col] = row
				solve(col + 1)
			}
		}
	}

	solve(0)
}
