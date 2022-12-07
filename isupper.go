package piscine

func Upper(c rune) bool {
	return ('A' <= c && c <= 'Z')
}

func IsUpper(s string) bool {
	help := true
	for _, value := range s {
		if !Upper(value) {
			help = false
		}
	}
	return help
}
