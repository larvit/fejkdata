package hrhr_test

import (
	"regexp"
	"testing"
)

var croatianFixed = regexp.MustCompile(`^0(?:(1) [2-9]\d{3} \d{3}|(2[0-3]|3[1-5]|4[02-47-9]|5[1-3]) [2-9]\d\d \d{3})$`)

func croatianFixedPhone(*testing.T) func(n string) bool { return croatianFixed.MatchString }

// HAKOM's numbering plan, Narodne novine 45/2023.
func TestShippedCroatianPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^0(9[12589]) \d{3} \d{4}$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "91 92 95 98 99")
	module.DrawsPhonePrefixes(t, "phone-fixed", croatianFixed, "1 20 21 22 23 31 32 33 34 35 40 42 43 44 47 48 49 51 52 53")
}
