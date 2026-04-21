package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(p *point) {
	var i, j int
	for n := 0; n < 42; n++ {
		i++
	}
	for n := 0; n < 21; n++ {
		j++
	}
	p.x = i
	p.y = j
}

func printRune(r rune) {
	z01.PrintRune(r)
}

func printDigit(n int) {
	r := '0'
	for i := 0; i < n; i++ {
		r++
	}
	printRune(r)
}

func printNumber(n int) {
	printDigit(n / 10)
	printDigit(n % 10)
}

func main() {
	var p point
	setPoint(&p)

	printRune('x')
	printRune(' ')
	printRune('=')
	printRune(' ')
	printNumber(p.x)
	printRune(',')
	printRune(' ')
	printRune('y')
	printRune(' ')
	printRune('=')
	printRune(' ')
	printNumber(p.y)
	printRune('\n')
}
