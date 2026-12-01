func appendCharacters(s string, t string) int {
	sn := len(s)
	tn := len(t)
	l, r := 0, 0
	for l < sn && r < tn {
		if s[l] == t[r] {
			l++
			r++
		} else {
			l++
		}
	}
	return tn - r
}