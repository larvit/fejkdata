package bgbg_test

import (
	"regexp"
	"testing"
)

var bulgarianFixed = regexp.MustCompile(`^0(?:(2) [2-9]\d\d \d{4}|(32|34|38|42|44|46|52|54|56|58|62|64|66|68|73|76|78|82|84|86|92|94|96) [2-9]\d\d \d{3})$`)

func bulgarianFixedPhone(*testing.T) func(n string) bool { return bulgarianFixed.MatchString }

// The Communications Regulation Commission's National Numbering Plan, decision 91 of 2009.
func TestShippedBulgarianPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^0(8[789]) \d{3} \d{4}$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "87 88 89")
	module.DrawsPhonePrefixes(t, "phone-fixed", bulgarianFixed, "2 32 34 38 42 44 46 52 54 56 58 62 64 66 68 73 76 78 82 84 86 92 94 96")
}
