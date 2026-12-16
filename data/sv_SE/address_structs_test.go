package svse_test

import (
	"testing"

	"github.com/larvit/fejkdata"
	geose "github.com/larvit/fejkdata/data/geo/SE"
	"github.com/larvit/fejkdata/internal/fejktest"
)

func TestShippedAddressStructTagsReadOneName(t *testing.T) {
	t.Parallel()
	f := module.Generator(t, fejkdata.WithSeed(3))
	places := fejktest.GeoPlaces(t, geose.FS)
	var row struct {
		Street     string `fake:"{/sv_SE.address as a}{a.street}"`
		PostalCode string `fake:"{a.postal-code}"`
		Locality   string `fake:"{a.locality}"`
	}
	fejktest.EachDraw(200, func() string {
		if err := f.FakeStruct(&row); err != nil {
			t.Fatal(err)
		}
		return row.Street
	}, func(string) {
		if !places.Has(row.Street, row.PostalCode, row.Locality, "") {
			t.Fatalf("sv_SE.address: struct tags reading one name, %q, %q and %q, are not the street, postal code and locality of one place", row.Street, row.PostalCode, row.Locality)
		}
	})
}
