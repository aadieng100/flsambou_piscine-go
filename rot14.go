package piscine

func Rot14(s string) string {
	runes := []rune(s)
	var sort []rune
	for _, v := range runes {
		if v >= 'a' && v <= 'z' {
			p := v - 97
			r := (p + 14) % 26
			e := r + 97
			sort = append(sort, e)
		} else if v >= 'A' && v <= 'Z' {
			p := v - 65
			r := (p + 14) % 26
			e := r + 65
			sort = append(sort, e)
		} else {
			sort = append(sort, v)
		}
	}
	return string(sort)
}
