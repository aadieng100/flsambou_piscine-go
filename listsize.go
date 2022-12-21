package piscine

func ListSize(l *List) int {
	num := 0
	for l.Head != nil {
		num++
		l.Head = l.Head.Next
	}
	return num
}
