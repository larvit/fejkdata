package dede_test

import (
	"regexp"
	"testing"

	"github.com/larvit/fejkdata"
	geode "github.com/larvit/fejkdata/data/geo/DE"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var germanAddress = regexp.MustCompile(`^(.+) (\d{1,3}[a-z]?)\n(\d{5}) (.+)$`)

func TestGermanAddressIsAStreetOfItsPlaceAndANumberThenAPostalCodeAndThePlace(t *testing.T) {
	t.Parallel()
	localities, byPostalCode := moduletest.CodedPlaces(t, geode.FS)
	streets := map[string]bool{}
	for _, r := range fejktest.TSVRows(t, geode.FS, "street.tsv") {
		streets[r["locality"]+"|"+r["name"]] = true
	}
	f := module.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(2000, func() string { return fejktest.FakeTemplate(t, f, "{/de_DE.address}") }, func(got string) {
		m := germanAddress.FindStringSubmatch(got)
		if m == nil {
			t.Fatalf("de_DE.address printed %q, want \"<street> <number>\\n<postal code> <place>\"", got)
		}
		for _, l := range byPostalCode[m[3]] {
			if localities[l]["name"] == m[4] && streets[l+"|"+m[1]] {
				return
			}
		}
		t.Fatalf("de_DE.address printed %q, want a street of a place that GeoNames pairs with the postal code", got)
	})
}
