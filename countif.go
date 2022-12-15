package piscine

func CountIf(f func(string) bool, tab []string) int {
	a := 0
	for _, b := range tab {
		if f(b) {
			a++
		}
	}
	return a
}
