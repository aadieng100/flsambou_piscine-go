package piscine

func NRune(s string, n int) rune {
	runes := []rune(s)
	if n < 0 {
		return 0
	}
	for i := 0; i < len(runes); i++ {
		if n-1 == i {
			return runes[i]
		}
	}
	return 0
}
