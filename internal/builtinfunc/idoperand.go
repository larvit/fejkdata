package builtinfunc

import (
	"time"

	"github.com/larvit/fejkdata/internal/invariant"
)

// Need is what an id call needs an operand to print. The load refuses an operand it cannot prove
// prints it.
type Need int

const (
	NeedsDigit Need = iota + 1 // one digit, 0 to 9
	NeedsSex                   // 1 for a man, 2 for a woman
	NeedsDate                  // a day of 1800 to 2099, written in IDDateLayout
)

const IDDateLayout = "20060102"

// Needs is what each operand of a call to name must print, nil for a builtin that needs nothing of them.
func Needs(name string) []Need { return builtins[name].needs }

// IDDate is the day text writes in IDDateLayout, false where it writes none of 1800 to 2099.
func IDDate(text string) (time.Time, bool) {
	d, err := time.Parse(IDDateLayout, text)
	return d, err == nil && d.Year() >= 1800 && d.Year() <= 2099
}

// DrawsOnlyIDDates reports whether every day a date or born call may draw is one of 1800 to 2099, as
// far as its arguments say: false for a date call whose fixed bounds reach outside those years. A
// born call and a date call relative to today depend on the caller's today, so they report true.
func DrawsOnlyIDDates(name string, args []string) bool {
	if name != "date" {
		return true
	}
	from, to, err := dayBounds(args)
	if err != nil {
		panic(invariant.Broken("builtin args %q reached the id date proof unvalidated: %v", args[:2], err))
	}
	return from.relative || (from.day.Year() >= 1800 && to.day.Year() <= 2099)
}

// provenDigit is the one digit operand holds, which the load proved it holds.
func provenDigit(name, operand string) byte {
	if len(operand) != 1 || operand[0] < '0' || operand[0] > '9' {
		panic(invariant.Broken("%s's operand %q is not the digit the load proved", name, operand))
	}
	return operand[0]
}
