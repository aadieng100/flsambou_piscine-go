package piscine

func Map(f func(int) bool, a []int) []bool {
	res := make([]bool, len(a))
	for j, el := range a {
		res[j] = f(el)
	}
	return res
}
