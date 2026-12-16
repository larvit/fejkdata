// Package ptpt is fejkdata's pt_PT locale module, whose categories are pt_PT.*.
//
// title holds the academic and professional titles written before a Portuguese name, in the woman's and the man's
// forms: Dr. and Dr.ª for a licenciate or a master, Eng. and Eng.ª, Arq. and Arq.ª, and Prof. and Prof.ª, as
// Ciberdúvidas writes them (https://ciberduvidas.iscte-iul.pt/consultorio/perguntas/sobre-as-abreviaturas/17113 and
// https://ciberduvidas.iscte-iul.pt/consultorio/perguntas/tratamento-e-chamamento-de-professores-e-patroes/38203).
// Their shares are estimates, as no count of holders was found. Valid while no one publishes one.
//
// person draws one last name, as daily use does, though a Portuguese person usually carries two or more. Each last
// name is one table row, so two surnames are a draw of two rows.
//
// nif is a Portuguese tax number of a person: a first digit of 1, 2 or 3, which the ranges for people take, the third
// since June 2019 (https://pt.wikipedia.org/wiki/N%C3%BAmero_de_identifica%C3%A7%C3%A3o_fiscal), seven digits and the
// check digit. The Tax Authority was not found to publish a test series, so the numbers are valid ones, which may be
// a living person's. Valid while none is published.
package ptpt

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
