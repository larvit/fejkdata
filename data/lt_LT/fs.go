// Package ltlt is fejkdata's lt_LT locale module, whose categories are lt_LT.*; its address reads
// geo.LT, which package geolt holds.
//
// asmens-kodas draws valid asmens kodai, which may be a living person's: the Population Register
// publishes no test series and no unassigned range, and no page of the Centre of Registers states
// one. It departs from goal 3.3 until todo.md's item 23 ships. sex-digit holds the digit
// {asmenskodas(x,d)} reads, 1 for a man and 2 for a woman. The age bands weigh Eurostat's
// population of 1 January 2025. Valid while the Register publishes no test series or unassigned
// range.
//
// title holds `dr.` and `prof.`, picked by hand from no source.
package ltlt

import (
	"embed"
	"io/fs"

	geolt "github.com/larvit/fejkdata/data/geo/LT"
)

// FS holds the locale alone, its categories and its manifest; pass Modules unless your own
// data stands in for geo.LT.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS and every module it reads, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return append([]fs.FS{FS}, geolt.Modules()...) }
