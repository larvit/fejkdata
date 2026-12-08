// Package frfr is fejkdata's fr_FR locale module, whose categories are fr_FR.*; its address reads
// geo.FR, which package geofr holds.
//
// nir draws valid NIRs, which may be a living person's: INSEE publishes no test series and no
// unassigned range, and the Sécurité sociale doesn't publish its test data. The "fictif" NIRs in
// the SNDS documentation are a pattern seen in its data, not a series INSEE keeps. It departs from
// goal 3.3 until todo.md's item 23 ships. The place of birth is one of 102 codes, drawn evenly:
// INSEE's 101 departments, each with a commune code in its range that need not exist, and 99, a
// birth abroad, with the country's code from birth-country. Corsica is always 2A or 2B. Valid
// while INSEE publishes no test series or unassigned range.
//
// nir-invalid holds INSEE's worked example of a NIR broken by hand, each row with a breaks column
// naming the fault: one with a wrong key, one a character short. It starts from a published
// example rather than from a drawn NIR, which may be a person's. A panel of readers picked the
// spelling: an invalid path beside its valid one.
package frfr

import (
	"embed"
	"io/fs"

	geofr "github.com/larvit/fejkdata/data/geo/FR"
)

// FS holds the locale alone, its categories and its manifest; pass Modules unless your own
// data stands in for geo.FR.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS and every module it reads, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return append([]fs.FS{FS}, geofr.Modules()...) }
