package piscine

import (
	"github.com/01-edu/z01"
)

func PrintCombN(n int) {
	if n <= 0 || n >= 10 {
		return
	}

	currentCombination := make([]int, n)
	firstCombinationPrinted := false

	var generateCombinations func(start int, index int)
	generateCombinations = func(start int, index int) {
		if index == n {
			if firstCombinationPrinted {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}

			for _, digit := range currentCombination {
				z01.PrintRune(rune(digit + '0'))
			}
			firstCombinationPrinted = true
			return
		}

		for i := start; i <= 9; i++ {
			currentCombination[index] = i
			generateCombinations(i+1, index+1)
		}
	}

	generateCombinations(0, 0)
	z01.PrintRune('\n')
}
