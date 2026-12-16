// Package sksk is fejkdata's sk_SK locale module, whose categories are sk_SK.*.
//
// title holds eight of the abbreviations that Slovak Wikipedia's page "Akademický titul" lists, under
// Act No. 131/2002 Coll., on Higher Education Institutions, for the titles written before a name. Their
// weights are ours, and person draws a title for about one person in 21. The weights are valid while no
// open source counts the people who hold each title.
//
// rodne-cislo is a rodné číslo, which Slovakia writes as Czechia does: python-stdnum's sk.rc reads it
// as cz.rc. Its ages follow Eurostat's demo_pjan. It draws valid numbers, and that is valid while no
// issuer publishes a series for tests.
package sksk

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
