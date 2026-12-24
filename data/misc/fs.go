// Package misc is fejkdata's locale-neutral module, whose categories are misc.*.
//
// misc takes only international sources. A category whose facts differ by country belongs in that
// country's locale, read from the register its own records use: NHTSA vPIC and Mobility Sweden's
// registrations are national, so they are for a locale's own car category, as sv_SE.car is.
//
// misc.territory is the spine. A misc table that names a territory links to it with a parent
// column where every territory row has a child, and its import drops the child rows whose
// territory isn't shipped, since agreement across a record is worth more than a table's last rows
// (goal 4.3). Where no such link can hold, the fact stays a column. A caller who layers their own
// misc.territory with other keys over the shipped one must layer misc.timezone too, or the link
// fails at load naming the row.
//
// misc.car is one flat table, not a make linked to its models. A row is a make and a model drawn
// together, so no render pairs a Volvo with a RAV4. Two linked tables would reach the same pairs
// and add a selector that nobody asks for, and a make alone is misc.car.make.
//
// misc.creditcard-test and misc.iban-test hold numbers published for testing, since a drawn
// misc.creditcard or iban() number can reach a real card or account (goal 4.2). Each is keyed by
// brand or by country code, one row per key. The cards are the brands' rows of Stripe's testing
// page (docs.stripe.com/testing, "Simulate a payment by card brand"), read on 2026-11-08. The IBANs
// are the success case of its SEPA Direct Debit test IBANs for BE, DE, ES, FI, NO and SE. Stripe
// lists no Danish IBAN, so DK is the example on Danske Bank's page (danskeci.com, "IBAN"), which
// calls its example accounts fictive. Neither source says that no real card or account holds a
// number, so the misc page claims only that they are published for testing. The -test suffix
// puts each beside its drawn sibling in --list. Valid while those pages state the numbers.
//
// misc.creditcard-invalid and misc.iban-invalid hold values that are wrong on purpose, goal 4's
// invalid kind, and each row's breaks column states the one rule it breaks. A bad check keeps the
// length right. A wrong length keeps the check right: an IBAN one character short gets fresh check
// digits, and a card number 20 digits long a fresh Luhn digit, since ISO/IEC 7812-1 allows at most
// 19 digits for every brand. Both start from the -test numbers above.
//
// misc.edge-name holds made-up names that each break a belief about names, and misc.edge-name-invalid
// holds names a validator should refuse. The breaks column holds the belief or the rule a row breaks. No
// category reads either table, so default draws keep their real weights. They sit in misc since an
// odd name isn't tied to a country. A panel of readers chose the two category names: edge is their word for a
// boundary case, and -invalid sorts beside its sibling. Goal 4. Valid while the audience reads those
// words so.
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
