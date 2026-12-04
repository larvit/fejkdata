// Package bgbg is fejkdata's bg_BG locale module, whose categories are bg_BG.*.
//
// title holds `д-р`, `проф.` and `доц.`, weighing 3, 1 and 1; the weights are ours. The Bulgarian
// Wikipedia's page on abbreviations and the Institute for Bulgarian Language's guide list the
// three, and the guide writes `д-р` without a full stop. Neither lists `инж.` or `адв.`, so they
// are left out.
package bgbg

import (
	"embed"
	"io/fs"
)

// FS holds the locale's categories and its manifest.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS, which reads no other module, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return []fs.FS{FS} }
