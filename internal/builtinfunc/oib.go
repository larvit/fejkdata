package builtinfunc

// oib draws a Croatian OIB: ten random digits and a control digit of ISO 7064 MOD 11,10. No issuer
// publishes a test series, so a number may be an issued one.
func oib(r rng) string {
	var digits [10]byte
	for i := range digits {
		digits[i] = byte('0' + r.IntN(10))
	}
	return string(digits[:]) + string(rune('0'+mod1110Check(digits)))
}
