package piscine

func Alpha(c rune) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9')
}

func IsAlpha(s string) bool {
	for _, value := range s {
		if !Alpha(value) {
			return false
		}
	}
	return true
}
