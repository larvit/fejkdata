// Package enie is fejkdata's en_IE locale module, whose categories are en_IE.*.
//
// title holds `Dr`, `Miss`, `Mr`, `Mrs` and `Ms`, without a period as Irish English writes them,
// with en_US's shares. It has no source. It leaves out `Mx` and `Prof`, which en_US carries.
package enie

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
