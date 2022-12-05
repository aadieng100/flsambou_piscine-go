package piscine

func IterativePower(nb int, power int) int {
	newpower := 0
	if power < 0 {
		return 0
	} else {
		if power == 0 {
			return 1
		} else {
			newpower = power - 1
			return nb * IterativePower(nb, newpower)
		}
	}
}
