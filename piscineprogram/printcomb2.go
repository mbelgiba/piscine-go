package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for a := '0'; a <= '9'; a++ {
		for b := '0'; b <= '9'; b++ {
			for i := '0'; i <= '9'; i++ {
				for j := '0'; j <= '9'; j++ {

					num1 := (a-'0')*10 + (b - '0')
					num2 := (i-'0')*10 + (j - '0')

					if num1 < num2 {
						z01.PrintRune(a)
						z01.PrintRune(b)
						z01.PrintRune(' ')
						z01.PrintRune(i)
						z01.PrintRune(j)

						if num1 != 98 || num2 != 99 {
							z01.PrintRune(',')
							z01.PrintRune(' ')
						}
					}
				}
			}
		}
	}
	z01.PrintRune('\n')
}
