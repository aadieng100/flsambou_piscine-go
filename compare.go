package piscine

func Compare(a, b string) int {
	help := 0
	if a == b {
		help = 0
	} else if a > b {
		help = 1
	} else {
		help = -1
	}
	return help
}
