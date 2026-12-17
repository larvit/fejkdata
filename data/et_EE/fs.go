// Package etee is fejkdata's et_EE locale module, whose categories are et_EE.*; its address reads
// geo.EE, which package geoee holds.
//
// isikukood draws valid isikukoodid, which may be a living person's: neither the Interior
// Minister's regulation "Isikukoodide moodustamise ja andmise kord" (RT I, 08.01.2019, 11) nor the
// Population Register publishes a test series or an unassigned range. It departs from goal 4.2
// until todo.md's item 01a2849b-6c75-7224-b7a0-1d4190c512e2 ships. The regulation lists the first
// digits 1 to 6, so the id stops at the 2000s. sex-digit holds the digit {isikukood(x,d)} reads, 1
// for a man and 2 for a woman. The age bands weigh Statistics Estonia's population of 1 January
// 2026. Valid while the regulation and the register publish no test series or unassigned range.
//
// title holds `dr` and `prof`, as Sõnaveeb and the Institute of the Estonian Language write them.
package etee

import (
	"embed"
	"io/fs"

	geoee "github.com/larvit/fejkdata/data/geo/EE"
)

// FS holds the locale alone, its categories and its manifest; pass Modules unless your own
// data stands in for geo.EE.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS and every module it reads, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return append([]fs.FS{FS}, geoee.Modules()...) }
