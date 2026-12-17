// Package lvlv is fejkdata's lv_LV locale module, whose categories are lv_LV.*; its address reads
// geo.LV, which package geolv holds.
//
// personas-kods draws valid personas kodi, which may be a living person's: neither the Office of
// Citizenship and Migration Affairs, which gives the codes, nor the Population Register Act
// publishes a test series or an unassigned range. It departs from goal 4.2 until todo.md's item
// 01a2849b-6c75-7224-b7a0-1d4190c512e2 ships. A person registered from 1 July 2017 gets a code that holds no date, which
// the builtin writes with the prefix 32. The bands draw both forms, and some 9% of the codes drawn in 2026 are undated.
// The code has no hyphen, which forms often put after the sixth digit, since python-stdnum's compact strips it. The age
// bands weigh Eurostat's population of 1 January 2025. Valid while the Office and the Act publish no test series or
// unassigned range.
//
// title holds `Dr.` and `prof.`, the abbreviations that Cabinet Regulation No. 114 of 2 March 2004
// lists for an academic degree and title.
package lvlv

import (
	"embed"
	"io/fs"

	geolv "github.com/larvit/fejkdata/data/geo/LV"
)

// FS holds the locale alone, its categories and its manifest; pass Modules unless your own
// data stands in for geo.LV.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS and every module it reads, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return append([]fs.FS{FS}, geolv.Modules()...) }
