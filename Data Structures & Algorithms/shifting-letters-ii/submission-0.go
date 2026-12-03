func shiftingLetters(s string, shifts [][]int) string {
	n := len(s)
	diff := make([]int, n+1)

	for _, sh := range shifts {
		start, end, dir := sh[0], sh[1], sh[2]
		val := 1
		if dir == 0 {
			val = -1
		}
		diff[start] += val
		diff[end+1] -= val
	}

	res := []byte(s)
	currentShift := 0

	for i := 0; i < n; i++ {
		currentShift += diff[i]
		netShift := ((int(res[i]-'a')+currentShift)%26 + 26) % 26
		res[i] = byte('a' + netShift)
	}

	return string(res)
}