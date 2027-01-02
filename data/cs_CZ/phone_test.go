package cscz_test

import (
	"regexp"
	"testing"
)

var czechFixed = regexp.MustCompile(`^(?:(2)[1-9]\d|(3[125789]|4[16-9]|5[13-9])\d) \d{3} \d{3}$`)

func czechFixedPhone(*testing.T) func(n string) bool { return czechFixed.MatchString }

// Decree 117/2007 on numbering plans.
func TestShippedCzechPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^(?:(60)[1-8]|(70)[2-5]|(7[2379])\d) \d{3} \d{3}$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "60 70 72 73 77 79")
	module.DrawsPhonePrefixes(t, "phone-fixed", czechFixed, "2 31 32 35 37 38 39 41 46 47 48 49 51 53 54 55 56 57 58 59")
}
