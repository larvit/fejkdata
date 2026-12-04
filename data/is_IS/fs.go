// Package isis is fejkdata's is_IS locale module, whose categories are is_IS.*.
//
// kennitala draws 14 or 15 as the seventh and eighth digits, as the kennitölur of Registers
// Iceland's synthetic data, "gervigögn", have. Its page "Um kennitölur" says a real person gets
// those two digits in order from 20, so no drawn number is a person's. No checker we read refuses
// the series: python-stdnum's is_.kennitala and island.is's kennitala package check the date and
// the check digit. A kennitala that Registers Iceland gives real people is not drawn, nor a
// company's, which adds 40 to the day.
//
// From 14 December 2026 Registers Iceland issues kennitölur with no computed check digit. kennitala
// keeps the digit: a checker that tests it refuses most numbers without one, and one that doesn't
// test it accepts both. The last digit is 8 for the 1800s, which python-stdnum refuses though the
// page lists it; the path draws people born in the last hundred years, so it draws an 8 only under
// a today before 2000. The age bands weigh Eurostat's population of Iceland on 1 January 2025.
// Valid while the synthetic data keeps 14 and 15 in those places, and while the checkers we read
// test the digit.
//
// title holds `dr.` and `prófessor`, picked by hand from no source.
package isis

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
