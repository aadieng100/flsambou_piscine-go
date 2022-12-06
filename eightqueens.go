package piscine

import "github.com/01-edu/z01"

func Position(nbQ, novP int, qP [8]int) bool {
	for i := 0; i < nbQ; i++ {
		position := qP[i]
		if position == novP {
			return false
		}
		if position == novP-nbQ+i {
			return false
		}
		if position == novP+nbQ-i {
			return false
		}
	}
	return true
}

func solve(nbQ int, qP [8]int) {
	if nbQ == 8 {
		printSolution(qP)
	} else {
		for i := 0; i < 8; i++ {
			if Position(nbQ, i, qP) {
				qP[nbQ] = i
				solve(nbQ+1, qP)
			}
		}
	}
}

func printSolution(Position [8]int) {
	for i := 0; i < 8; i++ {
		z01.PrintRune(rune(Position[i] + 49))
	}
	z01.PrintRune(10)
}

func EightQueens() {
	Position := [8]int{0, 0, 0, 0, 0, 0, 0, 0}
	solve(0, Position)
}
