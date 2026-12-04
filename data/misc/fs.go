// Package misc is fejkdata's locale-neutral module, whose categories are misc.*.
//
// misc takes only international sources. A category whose facts differ by country belongs in that
// country's locale, read from the register its own records use: NHTSA vPIC and Mobility Sweden's
// registrations are national, so they are for a locale's own car category, as sv_SE.car is.
//
// misc.territory is the spine. A misc table that names a territory links to it with a parent
// column where every territory row has a child, and its import drops the child rows whose
// territory isn't shipped, since agreement across a record is worth more than a table's last rows
// (goal 3.1). Where no such link can hold, the fact stays a column. A caller who layers their own
// misc.territory with other keys over the shipped one must layer misc.timezone too, or the link
// fails at load naming the row.
//
// misc.car is one flat table, not a make linked to its models. A row is a make and a model drawn
// together, so no render pairs a Volvo with a RAV4. Two linked tables would reach the same pairs
// and add a selector that nobody asks for, and a make alone is misc.car.make.
//
// misc.creditcard-test and misc.iban-test hold numbers published for testing, since a drawn
// misc.creditcard or iban() number can reach a real card or account (goal 3.3). Each is keyed by
// brand or by country code, one row per key. The cards are the brands' rows of Stripe's testing
// page (docs.stripe.com/testing, "Simulate a payment by card brand"), read on 2026-11-08. The IBANs
// are the success case of its SEPA Direct Debit test IBANs for BE, DE, ES, FI, NO and SE. Stripe
// lists no Danish IBAN, so DK is the example on Danske Bank's page (danskeci.com, "IBAN"), which
// calls its example accounts fictive. Neither source says that no real card or account holds a
// number, so the misc page claims only that they are published for testing. The -test suffix
// puts each beside its drawn sibling in --list. Valid while those pages state the numbers.
package misc

import (
	"embed"
	"io/fs"
)

// FS holds the module's categories and its manifest.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS, which reads no other module, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return []fs.FS{FS} }
