package builtinfunc

import (
	"errors"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
)

// cprWeights are CPR-kontoret's weights for the ten digits; a number's weighted sum is a multiple of 11.
var cprWeights = [10]int{4, 3, 2, 7, 6, 5, 4, 3, 2, 1}

func cprArg(a []string) error {
	if _, _, isCall := grammar.FuncCall(a[0]); isCall {
		return errors.New("cpr takes the field or path that holds a digit of the sex's parity")
	}
	return nil
}

// cprPrep picks the seventh digit, an eighth and a ninth, and the check digit, and its operand
// gives only the sex's parity: the parity falls on the check digit, and a template can't redraw a
// check digit of 10. Whatever the first eight digits, at least four of the ten ninth digits pass.
// The century can't be written in data, since the seventh digit depends on the full year and a
// template prints only the year digits. So the year is the latest not after today that bears them,
// and the seventh digit is drawn evenly among those the office's table gives that year, since the
// office publishes no frequency. A year outside 1858 to 2057, which the table can't write, renders
// nothing; the load can't refuse it, since the year depends on today, which the load doesn't see.
func cprPrep([]string, parsed) Call {
	return func(s *drawstate.State, emitted []byte, operands []string) string {
		date, yy := lastSixDigits(string(emitted))
		sevenths := cprSeventhDigits(latestYear(s.Today().Year(), yy))
		if sevenths == "" {
			return ""
		}
		seventh := sevenths[s.IntN(len(sevenths))]
		return string(seventh) + cprTail(date+string(seventh), provenDigit("cpr", operands[0]), s.IntN(10), s.IntN(10))
	}
}

// cprSeventhDigits are the seventh digits CPR-kontoret's table of "Personnummerets opbygning"
// gives a year, which together with the year digits name the century.
func cprSeventhDigits(year int) string {
	for _, r := range cprSeventhByYears {
		if year >= r.from && year <= r.to {
			return r.digits
		}
	}
	return ""
}

var cprSeventhByYears = [...]struct {
	from, to int
	digits   string
}{
	{1858, 1899, "5678"},
	{1900, 1936, "0123"},
	{1937, 1999, "012349"},
	{2000, 2036, "456789"},
	{2037, 2057, "5678"},
}

// cprTail completes a CPR number after its first seven digits: the given eighth digit, a ninth
// that it tries from start on, and a check digit that has the parity of last. A ninth digit whose
// check digit would be 10 or of the other parity is no number.
func cprTail(prefix string, last byte, eighth, start int) string {
	for i := range 10 {
		ninth := (start + i) % 10
		digits := prefix + string(rune('0'+eighth)) + string(rune('0'+ninth))
		sum := 0
		for j, d := range digits {
			sum += cprWeights[j] * int(d-'0')
		}
		check := (11 - sum%11) % 11
		if check != 10 && check%2 == int(last-'0')%2 {
			return string(rune('0'+eighth)) + string(rune('0'+ninth)) + string(rune('0'+check))
		}
	}
	// Unreachable: the ten ninths give ten different residues of the eleven, so at most one of
	// the five digits of the wanted parity is missing as a check digit.
	panic(invariant.Broken("cpr found no valid completion of %q with parity %c", prefix, last))
}
