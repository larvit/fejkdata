// Package frlu is fejkdata's fr_LU locale module, whose categories are fr_LU.*.
//
// title holds `Dr`, `M.` and `Mme`: French writes a period only on `M.`.
package frlu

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
