package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
)

const (
	rodneCisloFirstYear = 1880
	rodneCisloLastYear  = 2053
)

// rodneCisloPrep draws a Czech or Slovak rodné číslo for someone born from 1880 to 2053, the years that the
// number's length and its two-digit year tell apart: the birth date as YYMMDD, with 50 added to a
// woman's month, a slash and a three-digit serial it picks. A birth from 1954 on adds a check digit,
// the first nine digits modulo 11, as python-stdnum's cz.rc reads it. It draws no serial whose
// remainder is 10, which that checker writes as 0 and a checker that wants the whole number
// divisible by 11 refuses.
func rodneCisloPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ []byte, operands []string) string {
		sex := provenDigit("rodnecislo", operands[0])
		d, ok := IDDate(operands[1])
		if !ok || d.Year() < rodneCisloFirstYear || d.Year() > rodneCisloLastYear {
			return ""
		}
		date := (d.Year()%100*100+int(d.Month())+50*int(sex-'1'))*100 + d.Day()
		if d.Year() < 1954 {
			return fmt.Sprintf("%06d/%03d", date, s.IntN(1000))
		}
		for {
			serial := s.IntN(1000)
			if remainder := (date*1000 + serial) % 11; remainder != 10 {
				return fmt.Sprintf("%06d/%03d%d", date, serial, remainder)
			}
		}
	}
}
