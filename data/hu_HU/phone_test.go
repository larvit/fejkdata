package huhu_test

import (
	"regexp"
	"testing"
)

var hungarianFixed = regexp.MustCompile(`^06 (?:(1) [2-9]\d\d \d{4}|(2[2-9]|3[2-7]|4[24-9]|5[234679]|6[23689]|7[2-9]|8[2-57-9]|9[2-69]) [2-9]\d\d \d{3})$`)

func hungarianFixedPhone(*testing.T) func(n string) bool { return hungarianFixed.MatchString }

// NMHH decree 14/2020, annex 1.
func TestShippedHungarianPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^06 ([237]0) \d{3} \d{4}$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "20 30 70")
	module.DrawsPhonePrefixes(t, "phone-fixed", hungarianFixed, "1 22 23 24 25 26 27 28 29 32 33 34 35 36 37 42 44 45 46 47 48 49 52 53 54 56 57 59 62 63 66 68 69 72 73 74 75 76 77 78 79 82 83 84 85 87 88 89 92 93 94 95 96 99")
}
