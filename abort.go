package piscine

func Abort(a, b, c, d, e int) int {
	sumArray := []int{a, b, c, d, e}
	Sort(sumArray)
	return sumArray[4/2]
}

func Sort(table []int) {
	n := len(table)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if table[i] < table[j] {
				a := table[i]
				table[i] = table[j]
				table[j] = a
			}
		}
	}
}
