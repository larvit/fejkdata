package builtinfunc

// dniLetter is the check letter of a Spanish DNI, the letter at the number's remainder modulo 23 in
// the Interior Ministry's row, as its page on the check digit states, read in the Internet Archive's
// copy of 20 November 2026:
// https://web.archive.org/web/20261120012741/https://www.interior.gob.es/opencms/es/servicios-al-ciudadano/tramites-y-gestiones/dni/calculo-del-digito-de-control-del-nif-nie/
func dniLetter(s string) string {
	number := 0
	for _, d := range lastValues(s, 8, func(c byte) (int, bool) { return int(c - '0'), c >= '0' && c <= '9' }) {
		number = number*10 + d
	}
	return string("TRWAGMYFPDXBNJZSQVHLCKE"[number%23])
}
