// Package cscz is fejkdata's cs_CZ locale module, whose categories are cs_CZ.*.
//
// title holds eight of the abbreviations that §45 and §46 of Act No. 111/1998 Coll., on Higher
// Education Institutions, give for the academic titles. Their weights are ours, and person draws a
// title for about one person in 21.
package cscz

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
