package piscine

func CollatzCountdown(start int) int {
	count := 0
	if start > 0 {
		for start != 1 {
			if start%2 == 0 {
				start = start / 2
				count++
			} else if start%2 != 0 {
				start = (start * 3) + 1
				count++
			}
		}
		return count
	}
	return -1
}
