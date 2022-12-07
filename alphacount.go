package piscine

func isLetter(c rune) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

func AlphaCount(s string) int {
	somme := 0
	for _, c := range s {
		if isLetter(c) {
			somme += 1
		}
	}
	return somme
}
