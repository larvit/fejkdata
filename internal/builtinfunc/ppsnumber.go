package builtinfunc

// ppsLetters are the letters of a PPS number in the order of their values, W being 0.
const ppsLetters = "WABCDEFGHIJKLMNOPQRSTUV"

// ppsNumber draws an Irish PPS number of the format for an individual that Ireland has issued since
// 2013: seven random digits, a check letter and an A. The check letter is the sum of the digits,
// each times 8 less its place from 0, plus 9 times the value of the A, modulo 23, as the letter of
// that value in ppsLetters.
func ppsNumber(r rng) string {
	var digits [7]byte
	sum := 9 // the A, whose value is 1
	for i := range digits {
		digit := r.IntN(10)
		digits[i] = byte('0' + digit)
		sum += (8 - i) * digit
	}
	return string(digits[:]) + string(ppsLetters[sum%23]) + "A"
}
