package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	if len(args) != 1 {
		return
	}
	str := args[0]
	vowels := []rune{}
	for _, c := range str {
		switch c {
		case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
			vowels = append(vowels, c)
		}
	}
	if len(vowels) == 0 {
		for _, c := range str {
			z01.PrintRune(c)
		}
		z01.PrintRune('\n')
		return
	}
	rotated := make([]rune, len(vowels))
	for i := 0; i < len(vowels); i++ {
		rotated[i] = vowels[(i+1)%len(vowels)]
	}
	vowelIndex := 0
	for _, c := range str {
		switch c {
		case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
			z01.PrintRune(rotated[vowelIndex])
			vowelIndex++
		default:
			z01.PrintRune(c)
		}
	}
	z01.PrintRune('\n')
}
