package piscine

func Index(s string, toFind string) int {
	runes_s := []rune(s)
	runes_toFind := []rune(toFind)

	for i := 0; i < len(runes_s)-len(runes_toFind); i++ {
		if toFind == s[i:len(runes_toFind)+i] {
			return i
		}
	}
	return -1
}
