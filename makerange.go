package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	var result []int
	for i := min; i < max; i++ {
		result = make([]int, i)
	}
	return result
}
