package data_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

var pairedCountries = []string{"DE", "DK", "EE", "FI", "FR", "LT", "LV", "NO", "US"}

// geoPairs returns each row of a table as its cells under the named columns, joined by a tab.
func geoPairs(t *testing.T, country, table string, columns ...string) map[string]bool {
	t.Helper()
	header := strings.Split(strings.SplitN(geoTSV(t, country, table), "\n", 2)[0], "\t")
	out := map[string]bool{}
	for _, row := range geoRows(t, country, table) {
		cells := make([]string, len(columns))
		for i, column := range columns {
			at := slices.Index(header, column)
			if at < 0 {
				t.Fatalf("geo/%s/%s.tsv has no column %q", country, table, column)
			}
			cells[i] = row[at]
		}
		out[strings.Join(cells, "\t")] = true
	}
	return out
}

func TestGeoStreetHoldsAPostalCodeOfItsLocality(t *testing.T) {
	t.Parallel()
	for _, country := range pairedCountries {
		t.Run(country, func(t *testing.T) {
			t.Parallel()
			codes := geoPairs(t, country, "postal-code", "code", "locality")
			for pair := range geoPairs(t, country, "street", "postal-code", "locality") {
				if !codes[pair] {
					t.Fatalf("geo/%s/street.tsv pairs a street with %q, a postal code and a locality that postal-code.tsv does not hold together", country, pair)
				}
			}
		})
	}
}

func TestGeoAddressPrintsAStreetBesideAPostalCodeOfThatStreet(t *testing.T) {
	t.Parallel()
	for _, country := range pairedCountries {
		t.Run(country, func(t *testing.T) {
			t.Parallel()
			streets := geoPairs(t, country, "street", "name", "postal-code")
			f := shipped(t, fejkdata.WithSeed(3))
			fejktest.EachDraw(2000, func() string {
				return fejktest.FakeTemplate(t, f, `{/geo.`+country+`.address as a}{a.street}`+"\t"+`{a.postal-code}`)
			}, func(got string) {
				if !streets[got] {
					t.Fatalf("geo.%s.address printed %q, a street and a postal code that no one row of street.tsv holds", country, got)
				}
			})
		})
	}
}
