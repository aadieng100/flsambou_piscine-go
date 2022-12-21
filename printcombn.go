package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	for n := 1; n <= 9; n++ {
		for n := 3; n <= 9; n++ {
			for n := n + 1; n <= 9; n++ {
			}
		}
		z01.PrintRune('n')
		z01.PrintRune('\n')
	}
}
