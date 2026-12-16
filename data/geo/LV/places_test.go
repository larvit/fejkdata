package geolv_test

import (
	"regexp"
	"slices"
	"testing"

	"github.com/larvit/fejkdata"
	geolv "github.com/larvit/fejkdata/data/geo/LV"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

// The State Address Register holds 35 novadi and 7 state cities in force, and no level above them.
func TestGeoLVHoldsEachNovadsAndStateCityAsARegion(t *testing.T) {
	t.Parallel()
	rows := moduletest.CodedRows(t, geolv.FS, "region")
	if len(rows) != 42 {
		t.Errorf("geo/LV/region.tsv holds %d regions, want the 35 novadi and the 7 state cities", len(rows))
	}
	for code, want := range map[string]string{"0001000": "Rīga", "0035000": "Limbažu nov.", "0051000": "Talsu nov."} {
		if got := rows[code]; got["name"] != want || got["timezone"] != "Europe/Riga" {
			t.Errorf("region %s is %v, want %s in Europe/Riga", code, got, want)
		}
	}
}

func TestGeoLVMunicipalityIsAPagastsOrATownUnderItsRegion(t *testing.T) {
	t.Parallel()
	rows := moduletest.CodedRows(t, geolv.FS, "municipality")
	for code, want := range map[string][2]string{"0001000": {"Rīga", "0001000"}, "0035200": {"Ainaži", "0035000"}, "0048460": {"Siguldas pag.", "0048000"}} {
		if got := [2]string{rows[code]["name"], rows[code]["region"]}; got != want {
			t.Errorf("municipality %s is %v, want %v", code, got, want)
		}
	}
}

// The Universal Postal Union's guide addresses a letter to Valdemāra iela in Ainaži under LV-4035,
// and one to Krišjāņa Barona iela in Rīga under LV-1050.
func TestGeoLVPostalCodeHoldsEachLocalityWithAnAddressUnderIt(t *testing.T) {
	t.Parallel()
	localities, byPostalCode := moduletest.CodedPlaces(t, geolv.FS)
	streets := moduletest.StreetsByLocality(t, geolv.FS)
	for postalCode, want := range map[string][3]string{"LV-4035": {"Ainaži", "0035200", "Valdemāra iela"}, "LV-1050": {"Rīga", "0001000", "Krišjāņa Barona iela"}} {
		held := false
		for _, l := range byPostalCode[postalCode] {
			held = held || [2]string{localities[l]["name"], localities[l]["municipality"]} == [2]string{want[0], want[1]} && streets[l+"|"+want[2]]
		}
		if !held {
			t.Errorf("postal code %s holds the localities %v, want %v among them", postalCode, byPostalCode[postalCode], want)
		}
	}
	if !slices.Equal(byPostalCode["LV-1050"], []string{"100003003"}) {
		t.Errorf("postal code LV-1050 holds %v, want Rīga, 100003003, alone", byPostalCode["LV-1050"])
	}
}

func TestGeoLVLocalityIsSelectedByItsCodeInTheRegister(t *testing.T) {
	t.Parallel()
	shape := regexp.MustCompile(`^\d{9}$`)
	localities, _ := moduletest.CodedPlaces(t, geolv.FS)
	for code := range localities {
		if !shape.MatchString(code) {
			t.Fatalf("a locality has the code %q, want its nine-digit code in the register", code)
		}
	}
	f := module.Generator(t, fejkdata.WithSeed(3))
	if got := fejktest.FakeTemplate(t, f, "{/geo.LV.locality[100003003]}, {/geo.LV.locality[100003366].name}, {/geo.LV.municipality[0048460]}, {/geo.LV.region[0051000]}"); got != "Rīga, Ainaži, Siguldas pag., Talsu nov." {
		t.Errorf("localities 100003003 and 100003366, municipality 0048460 and region 0051000 printed %q, want \"Rīga, Ainaži, Siguldas pag., Talsu nov.\"", got)
	}
}

func TestGeoLVDrawsALocalityByItsPopulation(t *testing.T) {
	t.Parallel()
	for table, want := range map[string]string{"region": "population", "municipality": "population", "locality": "population", "postal-code": "addresses", "street": "addresses"} {
		if got := moduletest.ReadJSON[map[string]any](t, geolv.FS, ""+table+".json")["weight"]; got != want {
			t.Errorf("geo/LV/%s.json weighs by %v, want its %s", table, got, want)
		}
	}
	f := module.Generator(t, fejkdata.WithSeed(3))
	count := map[string]int{}
	fejktest.EachDraw(20000, func() string {
		return fejktest.FakeTemplate(t, f, "{/geo.LV.locality}")
	}, func(got string) { count[got]++ })
	for name, n := range count {
		if n > count["Rīga"] {
			t.Errorf("drew %s %d times and Rīga %d, want the locality with most people drawn most", name, n, count["Rīga"])
		}
	}
	if share := float64(count["Rīga"]) / 20000; share < 0.2 || share > 0.5 {
		t.Errorf("drew Rīga in %.2f of the draws, want about a third: its blocks of flats count each apartment", share)
	}
}
