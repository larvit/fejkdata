package fejktest

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// CprDigits reads a CPR number, written with or without its hyphen, as ten digits.
func CprDigits(s string) (d [10]int, ok bool) {
	if len(s) == 11 && s[6] == '-' {
		s = s[:6] + s[7:]
	}
	if len(s) != 10 {
		return d, false
	}
	for i := range d {
		if s[i] < '0' || s[i] > '9' {
			return d, false
		}
		d[i] = int(s[i] - '0')
	}
	return d, true
}

// ValidCpr is CPR-kontoret's check in "Personnummeret i CPR-systemet", appendix "Beregning af
// kontrolciffer": the ten digits, weighted 4 3 2 7 6 5 4 3 2 1, add up to a multiple of 11.
func ValidCpr(s string) bool {
	d, ok := CprDigits(s)
	if !ok {
		return false
	}
	sum := 0
	for i, w := range []int{4, 3, 2, 7, 6, 5, 4, 3, 2, 1} {
		sum += w * d[i]
	}
	return sum%11 == 0
}

// CprYear is the year that the table "Personnummerets opbygning", in the same document, gives for
// year digits yy and seventh digit seventh.
func CprYear(yy, seventh int) int {
	switch {
	case seventh <= 3:
		return 1900 + yy
	case seventh == 4 || seventh == 9:
		if yy <= 36 {
			return 2000 + yy
		}
		return 1900 + yy
	default:
		if yy <= 57 {
			return 2000 + yy
		}
		return 1800 + yy
	}
}

func elevenDigits(s string) ([11]int, bool) {
	var d [11]int
	if len(s) != 11 {
		return d, false
	}
	for i := range d {
		if s[i] < '0' || s[i] > '9' {
			return d, false
		}
		d[i] = int(s[i] - '0')
	}
	return d, true
}

func ValidFnr(s string) bool {
	d, ok := elevenDigits(s)
	if !ok {
		return false
	}
	check := func(weights []int, want int) bool {
		sum := 0
		for i, w := range weights {
			sum += w * d[i]
		}
		k := 11 - sum%11
		return k != 10 && k%11 == want
	}
	return check([]int{3, 7, 6, 1, 8, 9, 4, 5, 2}, d[9]) && check([]int{5, 4, 3, 2, 7, 6, 5, 4, 3, 2}, d[10])
}

func DigitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// LuhnValid verifies a full number (payload + trailing check digit). It doubles
// from the second-from-right, independent of the builtin's own Luhn code.
func LuhnValid(s string) bool {
	sum, double := 0, false
	for i := len(s) - 1; i >= 0; i-- {
		n := int(s[i] - '0')
		if double {
			if n *= 2; n > 9 {
				n -= 9
			}
		}
		double = !double
		sum += n
	}
	return sum%10 == 0
}

// ValidIsin is the check on an ISIN in ISO 6166: two capital letters, nine digits or capital
// letters and a check digit. It writes each letter as its value, `A` 10 to `Z` 35, and then
// requires the whole string of digits to pass the Luhn check.
func ValidIsin(s string) bool {
	if !isinShape.MatchString(s) {
		return false
	}
	var digits strings.Builder
	for i := 0; i < len(s); i++ {
		digits.WriteString(strconv.Itoa(charValue(s[i])))
	}
	return LuhnValid(digits.String())
}

var isinShape = regexp.MustCompile(`^[A-Z]{2}[0-9A-Z]{9}[0-9]$`)

// ValidBic is the structure of a BIC in ISO 9362: four capital letters, a country code of two
// capital letters, two capital letters or digits of location and, optionally, three of branch.
// A location whose second character is `0`, `1` or `2` is a test, a passive or a reverse
// billing BIC, so it does not pass.
func ValidBic(s string) bool {
	return bicShape.MatchString(s)
}

var bicShape = regexp.MustCompile(`^[A-Z]{4}[A-Z]{2}[0-9A-Z][3-9A-Z]([0-9A-Z]{3})?$`)

// ValidCusip is the check on a CUSIP in ANSI X9.6: eight digits, capital letters, `*`, `@` or
// `#`, and a check digit. Each of the eight has a value, `0` to `9`, `A` 10 to `Z` 35, `*` 36, `@` 37
// and `#` 38, and every second one, from the second, is doubled. The check digit brings the sum
// of the digits of those values up to a multiple of 10.
func ValidCusip(s string) bool {
	if !cusipShape.MatchString(s) {
		return false
	}
	sum := 0
	for i := 0; i < 8; i++ {
		v := charValue(s[i])
		if i%2 == 1 {
			v *= 2
		}
		sum += v/10 + v%10
	}
	return int(s[8]-'0') == (10-sum%10)%10
}

var cusipShape = regexp.MustCompile(`^[0-9A-Z*@#]{8}[0-9]$`)

// charValue is the value of a character the two shape expressions admit.
func charValue(c byte) int {
	if c >= '0' && c <= '9' {
		return int(c - '0')
	}
	if c >= 'A' && c <= 'Z' {
		return int(c-'A') + 10
	}
	return 36 + strings.IndexByte("*@#", c)
}

// DVVControlTable maps the remainder of a hetu's nine digits divided by 31 to its control
// character, per DVV's "Personal identity code" page: ddmmyy, a century sign, an individual number
// and that character.
const DVVControlTable = "0123456789ABCDEFHJKLMNPRSTUVWXY"

// ValidSteuerID is the check on a Steueridentifikationsnummer in the BZSt's "Erzeugung von
// Identifikationsnummern" and ELSTER's "Prüfung der Steuer- und Steueridentifikationsnummer": eleven
// digits, of the first ten exactly one digit twice or three times and never three in a row, and an
// eleventh that is the check digit of ISO 7064 MOD 11,10 over the first ten. It accepts a leading
// zero, which ELSTER allows for a test number.
func ValidSteuerID(s string) bool {
	d, ok := steuerDigits(s)
	return ok && oneDigitTwiceOrThrice(d) && !threeEqualInARow(d) && d[10] == steuerCheckDigit(d)
}

func steuerDigits(s string) (d [11]int, ok bool) {
	if len(s) != len(d) {
		return d, false
	}
	for i := range d {
		if s[i] < '0' || s[i] > '9' {
			return d, false
		}
		d[i] = int(s[i] - '0')
	}
	return d, true
}

func oneDigitTwiceOrThrice(d [11]int) bool {
	var count [10]int
	for _, x := range d[:10] {
		count[x]++
	}
	repeated := 0
	for _, n := range count {
		if n > 3 {
			return false
		}
		if n > 1 {
			repeated++
		}
	}
	return repeated == 1
}

func threeEqualInARow(d [11]int) bool {
	for i := 2; i < 10; i++ {
		if d[i] == d[i-1] && d[i] == d[i-2] {
			return true
		}
	}
	return false
}

func steuerCheckDigit(d [11]int) int {
	product := 10
	for _, x := range d[:10] {
		sum := (x + product) % 10
		if sum == 0 {
			sum = 10
		}
		product = 2 * sum % 11
	}
	return (11 - product) % 10
}

// ValidOIB is the check on a Croatian OIB: eleven digits, the last the control digit of ISO 7064
// MOD 11,10 over the first ten, which python-stdnum's `hr.oib` states.
func ValidOIB(s string) bool {
	d, ok := steuerDigits(s)
	return ok && d[10] == steuerCheckDigit(d)
}

// ValidNir is INSEE's check of a NIR: thirteen digits, where Corsica's department may be 2A or
// 2B, then a key that is 97 less the remainder of those digits divided by 97, with 2A and 2B
// counted as 19 and 18.
func ValidNir(s string) bool {
	if len(s) != 15 {
		return false
	}
	number := strings.NewReplacer("2A", "19", "2B", "18").Replace(s[5:7])
	number = s[:5] + number + s[7:13]
	if DigitsOnly(number) != number || DigitsOnly(s[13:]) != s[13:] {
		return false
	}
	n, _ := strconv.Atoi(number)
	key, _ := strconv.Atoi(s[13:])
	return key == 97-n%97
}

// ValidIsikukood is the check of an Estonian personal code, with python-stdnum's ee.ik check digit:
// eleven digits, a first digit 1 to 6, a date that exists in the century the
// first digit names, and a check digit that is the weighted sum of the first ten digits, weights 1
// to 9 and 1, modulo 11; where that is 10, the sum weighted 3 to 9, 1, 2 and 3, modulo 11, and
// where that is 10 too, 0.
func ValidIsikukood(s string) bool {
	if len(s) != 11 || DigitsOnly(s) != s || s[0] == '0' || s[0] > '6' {
		return false
	}
	year := 1800 + 100*(int(s[0]-'1')/2) + atoi(s[1:3])
	month, day := atoi(s[3:5]), atoi(s[5:7])
	if d := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC); d.Month() != time.Month(month) || d.Day() != day {
		return false
	}
	return int(s[10]-'0') == isikukoodCheckDigit(s)
}

// ValidAsmensKodas is the check of a Lithuanian personal code, which python-stdnum's lt.asmens takes
// from ee.ik: the structure and the check digit of an Estonian one. It refuses a code whose date
// doesn't exist, as one with a month or day of 00 does, and one whose first digit is 9. The
// Lithuanian Wikipedia describes both forms.
func ValidAsmensKodas(s string) bool { return ValidIsikukood(s) }

func isikukoodCheckDigit(s string) int {
	sum := func(weights string) int {
		n := 0
		for i := range 10 {
			n += int(weights[i]-'0') * int(s[i]-'0')
		}
		return n % 11
	}
	if check := sum("1234567891"); check != 10 {
		return check
	}
	return sum("3456789123") % 10
}

// ValidPersonasKods is the check of a Latvian personal code, with the weights of the State Revenue
// Service's formula as Wikipedia gives them, which yield python-stdnum's digit: eleven digits, where either the first two are 32, a
// code with no date, or the first six are a date that exists in the century the seventh digit
// names, 0 for the 1800s, 1 for the 1900s and 2 for the 2000s; and a check digit that is 1101
// less the sum of the first ten digits weighted 1, 6, 3, 7, 9, 10, 5, 8, 4 and 2, modulo 11, and
// modulo 10 where that is 10.
func ValidPersonasKods(s string) bool {
	if len(s) != 11 || DigitsOnly(s) != s || s[:2] != "32" && !personasKodsDateExists(s) {
		return false
	}
	sum := 0
	for i, w := range [10]int{1, 6, 3, 7, 9, 10, 5, 8, 4, 2} {
		sum += w * int(s[i]-'0')
	}
	return int(s[10]-'0') == (1101-sum)%11%10
}

// personasKodsDateExists is whether the first seven digits of a code are a date that exists, in the
// century the seventh names.
func personasKodsDateExists(s string) bool {
	year := 1800 + 100*int(s[6]-'0') + atoi(s[4:6])
	month, day := atoi(s[2:4]), atoi(s[:2])
	d := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return s[6] <= '2' && d.Month() == time.Month(month) && d.Day() == day
}

// ValidSocialInsuranceNumber is python-stdnum's check of an Austrian social insurance number, its
// at.vnr: ten digits, the first not 0, where the fourth is the check digit, the sum of the other
// nine digits weighted 3, 7, 9, 5, 8, 4, 2, 1 and 6 from the first, modulo 11.
func ValidSocialInsuranceNumber(s string) bool {
	if len(s) != 10 || DigitsOnly(s) != s || s[0] == '0' {
		return false
	}
	sum := 0
	for i, w := range [10]int{3, 7, 9, 0, 5, 8, 4, 2, 1, 6} {
		sum += w * int(s[i]-'0')
	}
	return sum%11 == int(s[3]-'0')
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// ValidKennitala is the check of an Icelandic personal kennitala, with the formula of Registers
// Iceland's page "Um kennitölur", which docs/locales/is_IS.md states. A company's kennitala adds 40
// to the day and is no personal one.
func ValidKennitala(s string) bool {
	if len(s) != 10 || DigitsOnly(s) != s || s[9] != '8' && s[9] != '9' && s[9] != '0' {
		return false
	}
	return kennitalaDateExists(s) && kennitalaSum(s)%11 == 0
}

func kennitalaDateExists(s string) bool {
	year := 1800 + 100*strings.IndexByte("890", s[9]) + atoi(s[4:6])
	month, day := atoi(s[2:4]), atoi(s[:2])
	d := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return d.Month() == time.Month(month) && d.Day() == day
}

func kennitalaSum(s string) int {
	sum := 0
	for i, w := range [9]int{3, 2, 7, 6, 5, 4, 3, 2, 1} {
		sum += w * int(s[i]-'0')
	}
	return sum
}

// ValidPTal is the check of a Faroese P-tal written DDMMYY-SSC: the date exists in a century that
// the serial SS allows, and the last digit makes the digits, weighted 3, 2, 7, 6, 5, 4, 3, 2 and 1,
// add up to a multiple of 11. docs/locales/fo_FO.md states the sources.
func ValidPTal(s string) bool {
	if len(s) != 10 || s[6] != '-' || DigitsOnly(s) != s[:6]+s[7:] {
		return false
	}
	sum := 0
	for i, w := range [9]int{3, 2, 7, 6, 5, 4, 3, 2, 1} {
		sum += w * int(DigitsOnly(s)[i]-'0')
	}
	return pTalDateExists(s) && sum%11 == 0
}

func pTalDateExists(s string) bool {
	centuries := []int{1900}
	if atoi(s[7:9]) >= 50 {
		centuries = []int{1800, 2000}
	}
	month, day := atoi(s[2:4]), atoi(s[:2])
	for _, century := range centuries {
		d := time.Date(century+atoi(s[4:6]), time.Month(month), day, 0, 0, 0, 0, time.UTC)
		if d.Month() == time.Month(month) && d.Day() == day {
			return true
		}
	}
	return false
}

// ValidNationalRegisterNumber is python-stdnum's be.nn check of a Belgian national register number:
// eleven digits that are not all zero, a month of 0 to 12 and a check number that is 97 minus the
// remainder of the first nine digits divided by 97. It accepts a check number computed with
// 2,000,000,000 added to those digits for any year, where be.nn does so only up to its own today.
func ValidNationalRegisterNumber(s string) bool {
	if len(s) != 11 || DigitsOnly(s) != s || atoi(s) == 0 || atoi(s[2:4]) > 12 {
		return false
	}
	for _, prefix := range []int{0, 2_000_000_000} {
		if 97-(prefix+atoi(s[:9]))%97 == atoi(s[9:]) {
			return true
		}
	}
	return false
}

// ValidEGN is python-stdnum's check of a Bulgarian personal number, its bg.egn: ten digits, where
// the month of the third and fourth digits is 21 to 32 for the 1800s, 1 to 12 for the 1900s and 41
// to 52 for the 2000s, the date exists, and the tenth is the sum of the first nine weighted 2, 4,
// 8, 5, 10, 9, 7, 3 and 6, modulo 11, with 10 written as 0.
func ValidEGN(s string) bool {
	if len(s) != 10 || DigitsOnly(s) != s || !egnDateExists(s) {
		return false
	}
	sum := 0
	for i, w := range [9]int{2, 4, 8, 5, 10, 9, 7, 3, 6} {
		sum += w * int(s[i]-'0')
	}
	return int(s[9]-'0') == sum%11%10
}

// egnDateExists is whether the first six digits of a number are a date that exists, in the century
// their month names.
func egnDateExists(s string) bool {
	month, day := atoi(s[2:4]), atoi(s[4:6])
	century := map[int]int{0: 1900, 1: 1800, 2: 2000}[month/20]
	month %= 20
	d := time.Date(century+atoi(s[:2]), time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return century != 0 && month != 0 && month <= 12 && d.Month() == time.Month(month) && d.Day() == day
}

// ValidPESEL is gov.pl's check of a Polish personal number: eleven digits, whose month, of the third
// and fourth digits, is raised by 80 for the 1800s, 0 for the 1900s, 20 for the 2000s, 40 for the
// 2100s and 60 for the 2200s, whose date exists, and whose last digit is the check digit of the first
// ten weighted 1, 3, 7, 9, 1, 3, 7, 9, 1 and 3.
func ValidPESEL(s string) bool {
	if len(s) != 11 || DigitsOnly(s) != s || !peselDateExists(s) {
		return false
	}
	sum := 0
	for i, w := range [10]int{1, 3, 7, 9, 1, 3, 7, 9, 1, 3} {
		sum += w * int(s[i]-'0')
	}
	return int(s[10]-'0') == (10-sum%10)%10
}

// peselDateExists is whether the first six digits of a number are a date that exists, in the century
// their month names.
func peselDateExists(s string) bool {
	month, day := atoi(s[2:4]), atoi(s[4:6])
	century := map[int]int{0: 1900, 1: 2000, 2: 2100, 3: 2200, 4: 1800}[month/20]
	month %= 20
	d := time.Date(century+atoi(s[:2]), time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return month != 0 && month <= 12 && d.Month() == time.Month(month) && d.Day() == day
}

// ValidAMKA is python-stdnum's check of a Greek AMKA, its gr.amka: eleven digits that pass the
// Luhn check, whose first six are a date, DDMMYY, that exists in 19YY or, failing that, in 20YY.
func ValidAMKA(s string) bool {
	if len(s) != 11 || DigitsOnly(s) != s || !LuhnValid(s) {
		return false
	}
	day, month := atoi(s[:2]), time.Month(atoi(s[2:4]))
	for _, century := range []int{1900, 2000} {
		if d := time.Date(century+atoi(s[4:6]), month, day, 0, 0, 0, 0, time.UTC); d.Month() == month && d.Day() == day {
			return true
		}
	}
	return false
}

// ValidRodneCislo is python-stdnum's check of a Czech rodné číslo, its cz.rc, for a number written
// as the register does, with a slash after the date: nine digits for a birth before 1954, with no
// check digit, or ten, with a check digit that is the first nine digits modulo 11, 10 written as 0.
// The year is 1900 plus the two digits, less 100 for a nine-digit number of 1980 or later, and plus
// 100 for a ten-digit one before 1954. The month is the real one, plus 50 for a woman.
func ValidRodneCislo(s string) bool {
	if len(s) < 10 || s[6] != '/' {
		return false
	}
	digits := s[:6] + s[7:]
	if !rodneCisloDigitsHold(digits) {
		return false
	}
	year := rodneCisloYear(digits)
	month, day := time.Month(atoi(digits[2:4])%50%20), atoi(digits[4:6])
	d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	return d.Month() == month && d.Day() == day && (len(digits) == 10 || year <= 1953)
}

func rodneCisloDigitsHold(digits string) bool {
	if len(digits) != 9 && len(digits) != 10 {
		return false
	}
	return DigitsOnly(digits) == digits && (len(digits) == 9 || strconv.Itoa(atoi(digits[:9])%11%10) == digits[9:])
}

func rodneCisloYear(digits string) int {
	year := 1900 + atoi(digits[:2])
	switch {
	case len(digits) == 9 && year >= 1980:
		return year - 100
	case len(digits) == 10 && year < 1954:
		return year + 100
	}
	return year
}

// ValidPersonalIdentificationNumber is the check of a Hungarian személyi azonosító by the Hungarian
// Wikipedia's page on it: eleven digits, the first 1 or 2 for someone born in 1900 to 1999 and 3 or
// 4 for 1800 to 1899 or 2000 on, then the birth date as YYMMDD, then three serial digits, and the
// remainder of the first ten digits, each times its place from 1 to 10 for a birth up to
// 1996-12-31 and from 10 to 1 for a birth from 1997-01-01, divided by 11, as the last. A remainder
// of 10 is never issued.
func ValidPersonalIdentificationNumber(s string) bool {
	if len(s) != 11 || DigitsOnly(s) != s || s[0] < '1' || s[0] > '4' {
		return false
	}
	for _, year := range personalIdentificationNumberYears(s) {
		if personalIdentificationNumberCheckHolds(s, year >= 1997) {
			return true
		}
	}
	return false
}

func personalIdentificationNumberCheckHolds(s string, reversed bool) bool {
	sum := 0
	for i := range 10 {
		weight := i + 1
		if reversed {
			weight = 10 - i
		}
		sum += weight * int(s[i]-'0')
	}
	return strconv.Itoa(sum%11) == s[10:]
}

func personalIdentificationNumberYears(s string) []int {
	var years []int
	month, day := time.Month(atoi(s[3:5])), atoi(s[5:7])
	for _, century := range map[byte][]int{'1': {1900}, '2': {1900}, '3': {1800, 2000}, '4': {1800, 2000}}[s[0]] {
		year := century + atoi(s[1:3])
		if d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC); d.Month() == month && d.Day() == day {
			years = append(years, year)
		}
	}
	return years
}

var ppsLetters = "WABCDEFGHIJKLMNOPQRSTUV"

// ValidPPS is python-stdnum's check of an Irish PPS number, its ie.pps: seven digits, a check
// letter and, optionally, a second letter among ABHWTX. The check letter is the one of `ppsLetters`
// at the place given by the seven digits times 8, 7, 6, 5, 4, 3 and 2, plus 9 times the place of a
// second letter A, B or H, taken modulo 23.
func ValidPPS(s string) bool {
	if !ppsShapeHolds(s) {
		return false
	}
	second := 0
	if len(s) == 9 && strings.Contains("ABH", s[8:]) {
		second = strings.Index(ppsLetters, s[8:])
	}
	sum := 9 * second
	for i := range 7 {
		sum += (8 - i) * int(s[i]-'0')
	}
	return ppsLetters[sum%23] == s[7]
}

func ppsShapeHolds(s string) bool {
	if len(s) != 8 && len(s) != 9 {
		return false
	}
	return DigitsOnly(s[:7]) == s[:7] && strings.Contains(ppsLetters, s[7:8]) && (len(s) == 8 || strings.Contains("ABHWTX", s[8:]))
}

// codiceFiscaleShape is python-stdnum's it.codicefiscale pattern of a person's codice fiscale. A
// digit of the year, the day or the place may be written as one of the letters LMNPQRSTUV, which
// stand for 0 to 9, where two people would otherwise share a code.
var codiceFiscaleShape = regexp.MustCompile(`^[A-Z]{6}[0-9LMNPQRSTUV]{2}[ABCDEHLMPRST][0-9LMNPQRSTUV]{2}[A-Z][0-9LMNPQRSTUV]{3}[A-Z]$`)

// codiceFiscaleOdd is what python-stdnum's it.codicefiscale counts for each digit, 0 to 9, and each
// letter, A to Z, at an odd position of the code, the first being 1.
var codiceFiscaleOdd = [36]int{1, 0, 5, 7, 9, 13, 15, 17, 19, 21, 1, 0, 5, 7, 9, 13, 15, 17, 19, 21, 2, 4, 18, 20, 11, 3, 6, 8, 12, 14, 16, 10, 22, 25, 24, 23}

// ValidCodiceFiscale is python-stdnum's check of an Italian person's codice fiscale in upper case,
// its it.codicefiscale: the shape, the check letter, and the birth day. The day is the two digits
// after the month letter, less 40 for a woman. It must exist in 19YY for a year YY of 20 or
// more, and in 20YY for one below.
func ValidCodiceFiscale(s string) bool {
	if !codiceFiscaleShape.MatchString(s) || codiceFiscaleCheck(s[:15]) != s[15] {
		return false
	}
	day := (codiceFiscaleDigit(s[9])*10 + codiceFiscaleDigit(s[10])) % 40
	month := time.Month(strings.IndexByte("ABCDEHLMPRST", s[8]) + 1)
	year := 1900 + codiceFiscaleDigit(s[6])*10 + codiceFiscaleDigit(s[7])
	if year < 1920 {
		year += 100
	}
	d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	return d.Day() == day && d.Month() == month
}

func codiceFiscaleDigit(c byte) int {
	if c >= '0' && c <= '9' {
		return int(c - '0')
	}
	return strings.IndexByte("LMNPQRSTUV", c)
}

// codiceFiscaleCheck is the check letter of the first 15 characters of a codice fiscale: the sum
// of codiceFiscaleOdd at odd positions and, at even ones, 0 to 9 for a digit and 0 to 25 for a
// letter, modulo 26, as a letter from A.
func codiceFiscaleCheck(s string) byte {
	sum := 0
	for i := range len(s) {
		even, odd := int(s[i]-'0'), int(s[i]-'0')
		if s[i] >= 'A' {
			even, odd = int(s[i]-'A'), int(s[i]-'A')+10
		}
		if i%2 == 0 {
			sum += codiceFiscaleOdd[odd]
		} else {
			sum += even
		}
	}
	return byte('A' + sum%26)
}

// ValidNationalIdentificationNumber is the check of a Luxembourg national identification number: 13
// digits, the first eight a date written YYYYMMDD, as Luxembourg's tax administration lays it out,
// and, as OECD's sheet on Luxembourg's tax identification numbers states, the 12th the Luhn digit over
// the first 11 and the 13th the Verhoeff digit over the first 11.
func ValidNationalIdentificationNumber(s string) bool {
	if len(s) != 13 || DigitsOnly(s) != s || !LuhnValid(s[:12]) || verhoeffDigit(s[:11]) != int(s[12]-'0') {
		return false
	}
	_, err := time.Parse("20060102", s[:8])
	return err == nil
}

// verhoeffDigit is the Verhoeff check digit of s, with the tables of Verhoeff's dihedral group D5.
func verhoeffDigit(s string) int {
	d := [10][10]int{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, {1, 2, 3, 4, 0, 6, 7, 8, 9, 5}, {2, 3, 4, 0, 1, 7, 8, 9, 5, 6},
		{3, 4, 0, 1, 2, 8, 9, 5, 6, 7}, {4, 0, 1, 2, 3, 9, 5, 6, 7, 8}, {5, 9, 8, 7, 6, 0, 4, 3, 2, 1},
		{6, 5, 9, 8, 7, 1, 0, 4, 3, 2}, {7, 6, 5, 9, 8, 2, 1, 0, 4, 3}, {8, 7, 6, 5, 9, 3, 2, 1, 0, 4},
		{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
	}
	p := [8][10]int{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, {1, 5, 7, 6, 2, 8, 3, 0, 9, 4}, {5, 8, 0, 3, 7, 9, 6, 1, 4, 2},
		{8, 9, 1, 6, 0, 4, 3, 5, 2, 7}, {9, 4, 5, 3, 1, 2, 6, 8, 7, 0}, {4, 2, 8, 6, 5, 7, 3, 9, 0, 1},
		{2, 7, 9, 3, 8, 0, 6, 4, 1, 5}, {7, 0, 4, 6, 9, 1, 3, 2, 5, 8},
	}
	inverse := [10]int{0, 4, 3, 2, 1, 5, 6, 7, 8, 9}
	c := 0
	for i := range len(s) {
		c = d[c][p[(i+1)%8][s[len(s)-1-i]-'0']]
	}
	return inverse[c]
}

// ValidCNP is the check of a Romanian personal number, the CNP: thirteen digits, the first of 1 to
// 6 naming the sex and century, then a date that exists as YYMMDD, then five digits and the check
// digit of the first twelve weighted 2, 7, 9, 1, 4, 6, 3, 5, 8, 2, 7 and 9, added up, modulo 11,
// with 10 written as 1.
func ValidCNP(s string) bool {
	if len(s) != 13 || DigitsOnly(s) != s || !cnpDateExists(s) {
		return false
	}
	sum := 0
	for i, w := range [12]int{2, 7, 9, 1, 4, 6, 3, 5, 8, 2, 7, 9} {
		sum += w * int(s[i]-'0')
	}
	check := sum % 11
	if check == 10 {
		check = 1
	}
	return int(s[12]-'0') == check
}

// cnpDateExists is whether the date of a CNP exists, in the century its first digit names.
func cnpDateExists(s string) bool {
	century := map[byte]int{'1': 1900, '2': 1900, '3': 1800, '4': 1800, '5': 2000, '6': 2000}[s[0]]
	month, day := atoi(s[3:5]), atoi(s[5:7])
	d := time.Date(century+atoi(s[1:3]), time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return century != 0 && month >= 1 && month <= 12 && d.Month() == time.Month(month) && d.Day() == day
}

// ValidEMSO reports whether s is a Slovenian EMŠO: 13 digits, a date written DDMMYYY, and the check
// digit of the first twelve weighted 7, 6, 5, 4, 3, 2, 7, 6, 5, 4, 3 and 2, added up, modulo 11.
// The check digit is 11 less the remainder, or 0 where the remainder is 0. A remainder of 1 gives
// no valid number.
func ValidEMSO(s string) bool {
	if len(s) != 13 || DigitsOnly(s) != s || !emsoDateExists(s) {
		return false
	}
	sum := 0
	for i, w := range [12]int{7, 6, 5, 4, 3, 2, 7, 6, 5, 4, 3, 2} {
		sum += w * int(s[i]-'0')
	}
	rest := sum % 11
	return rest != 1 && int(s[12]-'0') == (11-rest)%11
}

func emsoDateExists(s string) bool {
	year, _ := strconv.Atoi(s[4:7])
	if year >= 800 {
		year += 1000
	} else {
		year += 2000
	}
	_, err := time.Parse("20060102", fmt.Sprintf("%d%s%s", year, s[2:4], s[:2]))
	return err == nil
}
