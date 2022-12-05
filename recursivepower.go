package piscine

func RecursivePower(nb int, power int) int {
	newpower := 0
	if power < 0 {
		return 0
	} else {
		if power == 0 {
			return 1
		} else {
			newpower = power - 1
			return nb * RecursivePower(nb, newpower)
		}
	}
}
