// Package svse is fejkdata's sv_SE locale module, whose categories are sv_SE.*; its address reads
// geo.SE, which package geose holds.
//
// personnummer and samordningsnummer draw the birth numbers 238 and 239, of Skatteverket's test
// series, which it never assigns in the years the series covers, so no such number is a person's. The numbers sit in the
// birth-number table under sex, not in a column of sex, so a pick of a sex reads its number and sex
// keeps one shape across locales. A samordningsnummer's day is the birthday plus 60:
// samordningsnummer draws it from 61 to 88, valid in every month, and person computes it from the
// birth date it binds.
//
// personnummer and personnummer-12 draw four age bands by SCB's weights, which
// docs/research/research-age-bands.md holds. The law gives no oldest age, so the top band stops at
// 113, the oldest validated age in Sweden. Goal 3.1 has a person's sex and number come from one
// pick, and a category can't read a sex its caller picked. So personnummer is a table under sex,
// one row per sex, with a column per band: child, adult, senior and centenarian. A panel of readers
// picked personnummer.child over personnummer[child] and personnummer-child. A row's cells draw
// apart, so its columns share no date.
//
// Bands relative to a date cut across centuries, so personnummer-12 has no ten: it prints the
// century in born's layout, and {luhn(9)} keeps the century out of the check digit. No template
// conditional swaps 238 and 239 for 980 and 981. So a date before 2013, which can draw a birth
// before 1900, falls outside the test series, and so does a birth in a year Skatteverket hasn't
// published. Valid while callers' dates lie from 2013 up to the years Skatteverket has published,
// and while no Swede passes 113.
//
// personnummer-invalid holds two numbers of the test series broken by hand, each with a breaks
// column naming the fault: one with a wrong check digit, one a digit short. Each keeps birth number
// 239, so neither is a person's. A panel of readers picked the spelling: an invalid path beside
// its valid one.
package svse

import (
	"embed"
	"io/fs"

	geose "github.com/larvit/fejkdata/data/geo/SE"
)

// FS holds the locale alone, its categories and its manifest; pass Modules unless your own
// data stands in for geo.SE.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS and every module it reads, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return append([]fs.FS{FS}, geose.Modules()...) }
