// Package roro is fejkdata's ro_RO locale module, whose categories are ro_RO.*.
//
// title holds `Dr.`, `Prof.` and `Ing.`, weighing 3, 1 and 1; the choice and the weights are ours.
// It has no source.
package roro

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
