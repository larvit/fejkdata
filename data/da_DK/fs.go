// Package dadk is fejkdata's da_DK locale module, whose categories are da_DK.*; its address reads
// geo.DK, which package geodk holds.
//
// da_DK.company is written by hand: its names and name shapes are a language model's recall, and
// DATA-LICENSES.md holds the counts that weigh its legal forms.
// Statistics Denmark's table doesn't split the partnerships between I/S and K/S, so the two share
// their count evenly. Co-operative societies, funds, public authorities and the table's other
// category are not drawn, nor is P/S, which no category of the table names. A sole proprietorship's
// name has no abbreviation. Valid while no open bulk file of Danish company names exists: one
// would replace the recalled names and shapes, as Enhetsregisteret's names shaped the Norwegian
// company.
//
// cpr draws valid CPR numbers, which may be a living person's: the CPR office publishes no test
// series and no unassigned range, and says it never reuses a number. Digitaliseringsstyrelsen hands
// out its test data on application and doesn't publish it. The maintainer accepted shipping cpr as
// a departure from goal 4.2 until todo.md's item 01a2849b-6c75-7224-b7a0-1d4190c512e2 ships, over
// holding it back. Valid while the office publishes no test series or unassigned range.
//
// The office's own "fiktive" form, 6 added to the first day digit, is not drawn: real payroll cases
// use it, and it fails every date check. Nor are the numbers failing the modulus 11 check that the
// office has issued since 2007: a checker may require the check, and none requires that it fail.
//
// The date comes from born(0,99,…), so each pair of year digits names one year, and someone of 100
// or older, 0.02% of the population, isn't drawn. The three age bands carry Statistics Denmark's
// FOLK1A shares of 1 January 2026, with those of 100 or older folded into the last band. individ,
// under sex, holds one digit of each sex's parity for {cpr(x)}; a panel of readers picked individ
// over parity, since nb_NO names the same job so, and cpr for the path, since Danes write it. The
// number is written ddmmyy-ssss, as the office writes it.
package dadk

import (
	"embed"
	"io/fs"

	geodk "github.com/larvit/fejkdata/data/geo/DK"
)

// FS holds the locale alone, its categories and its manifest; pass Modules unless your own
// data stands in for geo.DK.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS and every module it reads, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return append([]fs.FS{FS}, geodk.Modules()...) }
