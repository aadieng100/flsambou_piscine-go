package piscine

func Lower(c rune) bool {
	return ('a' <= c && c <= 'z')
}

func IsLower(s string) bool {
	help := true
	for _, value := range s {
		if !Lower(value) {
			help = false
		}
	}
	return help
}
