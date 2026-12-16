package builtinfunc

import (
	"slices"
	"strconv"
	"time"

	"github.com/larvit/fejkdata/internal/invariant"
)

// Need is what an id call needs an operand to print. The load refuses an operand it cannot prove
// prints it.
type Need int

const (
	NeedsDigit  Need = iota + 1 // one digit, 0 to 9
	NeedsSex                    // 1 for a man, 2 for a woman
	NeedsDate                   // a day of 1800 to 2099, written in IDDateLayout
	NeedsIsland                 // Malta or Gozo
)

// Words are the texts an operand of need may print, nil where need asks for no word.
func Words(need Need) []string {
	if need != NeedsIsland {
		return nil
	}
	var islands []string
	for island := range identityCardLetters {
		islands = append(islands, island)
	}
	slices.Sort(islands)
	return islands
}

const IDDateLayout = "20060102"

// IDShortDateLayout writes a day as the six digits DDMMYY.
const IDShortDateLayout = "020106"

// Completed is the text an id call completes, which its template printed before the call: text
// whose digits end in a day written in DateLayout, text holding at least Digits digits, or, for
// NIR, text of a shape for which NIRUnproven finds no fault. The load refuses text it cannot prove is that.
// fnr asks for Digits and no DateLayout: nb_NO.fodselsnummer draws Skatteetaten's test series,
// whose months are 81 to 92, so the text before it is no date.
type Completed struct {
	DateLayout string
	Digits     int
	NIR        bool
}

// Completes is what a call to name completes, zero for a builtin that completes nothing.
func Completes(name string) Completed { return builtins[name].completes }

// EndsInDate reports whether the digits of text end in a day written in layout, which is digits alone.
func EndsInDate(text, layout string) bool {
	digits := digitsOf(text)
	if len(digits) < len(layout) {
		return false
	}
	_, err := time.Parse(layout, digits[len(digits)-len(layout):])
	return err == nil
}

func DigitCount(text string) int { return len(digitsOf(text)) }

// LeastDigits is the fewest digits a call to name always prints, 0 where nothing bounds them.
func LeastDigits(name string, args []string) int {
	b := builtins[name]
	if b.leastDigits == nil {
		return 0
	}
	p, err := b.checkArgs(args)
	if err != nil {
		panic(invariant.Broken("builtin args %q reached the digit proof unvalidated: %v", args, err))
	}
	return b.leastDigits(p)
}

// Needs is what each operand of a call to name must print, nil for a builtin that needs nothing of them.
func Needs(name string) []Need { return builtins[name].needs }

// IDDateYears is the first and last year of the days an operand of the id call name may write:
// 1800 and 2099, or fewer where the call's own digits reach fewer.
func IDDateYears(name string) (first, last int) {
	if y := builtins[name].years; y != [2]int{} {
		return y[0], y[1]
	}
	return 1800, 2099
}

// IDDate is the day text writes in IDDateLayout, false where it writes none of 1800 to 2099.
func IDDate(text string) (time.Time, bool) {
	d, err := time.Parse(IDDateLayout, text)
	return d, err == nil && d.Year() >= 1800 && d.Year() <= 2099
}

// DrawsOnlyYears reports whether every day a date or born call may draw is in the years first to
// last, as far as its arguments say: false for a date call whose fixed bounds reach outside them. A
// born call and a date call relative to today depend on the caller's today, so they report true.
func DrawsOnlyYears(name string, args []string, first, last int) bool {
	if name != "date" {
		return true
	}
	from, to, err := dayBounds(args)
	if err != nil {
		panic(invariant.Broken("builtin args %q reached the id date proof unvalidated: %v", args[:2], err))
	}
	return from.relative || (from.day.Year() >= first && to.day.Year() <= last)
}

// provenDigit is the one digit operand holds, which the load proved it holds.
func provenDigit(name, operand string) byte {
	if len(operand) != 1 || operand[0] < '0' || operand[0] > '9' {
		panic(invariant.Broken("%s's operand %q is not the digit the load proved", name, operand))
	}
	return operand[0]
}

// leastIntDigits is the digits of an int call's lowest number where none is negative, since no
// higher one prints fewer.
func leastIntDigits(p parsed) int {
	if p.ints[0] < 0 {
		return 0
	}
	return len(strconv.Itoa(p.ints[0]))
}
