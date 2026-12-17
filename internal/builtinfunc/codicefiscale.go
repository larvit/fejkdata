package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// codiceFiscaleConsonants are the letters drawn for the surname's and the name's part of a code.
// Each part writes its name's consonants first, and its vowels only where it has fewer than three
// consonants, so three consonants is the commonest shape.
const codiceFiscaleConsonants = "BCDFGHJKLMNPQRSTVWXYZ"

// codiceFiscaleMonths are the letters of January to December.
const codiceFiscaleMonths = "ABCDEHLMPRST"

// The place is a comune's code, its codice catastale: a letter and three digits. Wikipedia's article
// on the codice catastale states that the comuni took the codes A001 to M206 in alphabetical order,
// those since suppressed included, and that each new comune takes the next code. In ISTAT's list
// of comuni, read on 7 December 2026, the codes under each of the letters A to I and L run from 001
// to 999, and those under M from M001 to M438. The code is drawn evenly from those 10,428 codes.
// The list holds 7,896 comuni, so about one drawn code in four names no current comune, and a
// checker that reads the list refuses such a code. Valid while no comune has a code past M438, and
// until item 01a2849b-6c74-7780-9cc0-e620edbb6529 draws only the codes of current comuni.
const (
	codiceFiscalePlaceLetters = "ABCDEFGHIL"
	codiceFiscaleLastM        = 438
)

// codiceFiscaleOdd is what a digit, 0 to 9, or a letter, A to Z, adds to the check sum at an odd
// position, the first being 1.
var codiceFiscaleOdd = [36]int{1, 0, 5, 7, 9, 13, 15, 17, 19, 21, 1, 0, 5, 7, 9, 13, 15, 17, 19, 21, 2, 4, 18, 20, 11, 3, 6, 8, 12, 14, 16, 10, 22, 25, 24, 23}

// codiceFiscalePrep draws an Italian person's codice fiscale, by the rules of python-stdnum's
// it.codicefiscale: six consonants, the year as two digits, the month's letter, the day, plus 40
// for a woman, a comune's code and a check letter.
func codiceFiscalePrep([]string, parsed) Call {
	return func(s *drawstate.State, _ []byte, operands []string) string {
		sex := provenDigit("codicefiscale", operands[0])
		d, ok := IDDate(operands[1])
		if !ok {
			return ""
		}
		code := make([]byte, 0, 16)
		for range 6 {
			code = append(code, codiceFiscaleConsonants[s.IntN(len(codiceFiscaleConsonants))])
		}
		code = fmt.Appendf(code, "%02d%c%02d%s", d.Year()%100, codiceFiscaleMonths[d.Month()-1], d.Day()+40*int(sex-'1'), codiceFiscalePlace(s))
		return string(append(code, codiceFiscaleCheck(code)))
	}
}

// codiceFiscalePlace draws one of the comuni's codes evenly.
func codiceFiscalePlace(s *drawstate.State) string {
	n := s.IntN(999*len(codiceFiscalePlaceLetters) + codiceFiscaleLastM)
	if n >= 999*len(codiceFiscalePlaceLetters) {
		return fmt.Sprintf("M%03d", n-999*len(codiceFiscalePlaceLetters)+1)
	}
	return fmt.Sprintf("%c%03d", codiceFiscalePlaceLetters[n/999], n%999+1)
}

// codiceFiscaleCheck is the check letter of a code's first 15 characters: the sum of what each
// adds, modulo 26, as a letter from A. At an odd position a character adds codiceFiscaleOdd; at an
// even one a digit adds itself and a letter its place in the alphabet, from 0.
func codiceFiscaleCheck(code []byte) byte {
	sum := 0
	for i, c := range code {
		even, odd := int(c-'0'), int(c-'0')
		if c >= 'A' {
			even, odd = int(c-'A'), int(c-'A')+10
		}
		if i%2 == 0 {
			sum += codiceFiscaleOdd[odd]
		} else {
			sum += even
		}
	}
	return byte('A' + sum%26)
}
