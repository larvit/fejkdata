package builtinfunc

// nifCheck is the check digit of a Portuguese NIF, as python-stdnum's pt.nif computes it.
func nifCheck(s string) string {
	digits := lastValues(s, 8, func(c byte) (int, bool) { return int(c - '0'), c >= '0' && c <= '9' })
	sum := 0
	for i, d := range digits {
		sum += d * (len(digits) + 1 - i)
	}
	return string(rune('0' + (11-sum%11)%11%10))
}
