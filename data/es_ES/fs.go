// Package eses is fejkdata's es_ES locale module, whose categories are es_ES.*.
//
// title holds `Dr.` and `Dra.`, a man's and a woman's, written before the name; the choice is ours. It
// has no source.
//
// person draws two last names, as a Spaniard carries two, the father's first surname and the
// mother's.
//
// dni is a Spanish DNI: eight digits and the check letter of {dni()}. No issuer was found to publish a
// test series or a range it never issues, so the numbers are valid ones, which may be a living
// person's. Valid while none is published.
package eses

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
