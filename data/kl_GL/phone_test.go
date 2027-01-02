package klgl_test

import (
	"regexp"
	"testing"
)

var greenlandicFixed = regexp.MustCompile(`^(?:(3)[1-7]|([68])[1-9]|(9)\d) \d\d \d\d$`)

func greenlandicFixedPhone(*testing.T) func(n string) bool { return greenlandicFixed.MatchString }

// Tele-Post's numbering plan, published by the ITU on 29 August 2017.
func TestShippedGreenlandicPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^(?:(2)[1-9]|(4)[2-9]|(5)[1-9]) \d\d \d\d$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "2 4 5")
	module.DrawsPhonePrefixes(t, "phone-fixed", greenlandicFixed, "3 6 8 9")
}
