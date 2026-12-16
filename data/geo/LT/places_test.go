package geolt_test

import (
	"regexp"
	"slices"
	"testing"

	"github.com/larvit/fejkdata"
	geolt "github.com/larvit/fejkdata/data/geo/LT"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

// The Address Register holds ten apskritys and sixty savivaldybės.
func TestGeoLTHoldsEachApskritisAsARegionAndEachSavivaldybeAsAMunicipality(t *testing.T) {
	t.Parallel()
	regions, municipalities := moduletest.CodedRows(t, geolt.FS, "region"), moduletest.CodedRows(t, geolt.FS, "municipality")
	if len(regions) != 10 || len(municipalities) != 60 {
		t.Errorf("geo/LT holds %d regions and %d municipalities, want the 10 apskritys and the 60 savivaldybės", len(regions), len(municipalities))
	}
	for code, want := range map[string]string{"10": "Vilniaus apskritis", "2": "Kauno apskritis", "9": "Utenos apskritis"} {
		if got := regions[code]; got["name"] != want || got["timezone"] != "Europe/Vilnius" {
			t.Errorf("region %s is %v, want %s in Europe/Vilnius", code, got, want)
		}
	}
	for code, want := range map[string][2]string{"13": {"Vilniaus miesto savivaldybė", "10"}, "62": {"Molėtų rajono savivaldybė", "9"}, "72": {"Raseinių rajono savivaldybė", "2"}} {
		if got := [2]string{municipalities[code]["name"], municipalities[code]["region"]}; got != want {
			t.Errorf("municipality %s is %v, want %v", code, got, want)
		}
	}
}

// The Universal Postal Union's guide addresses a letter to Laisvės pr. in Vilnius under a code of five digits after
// LT-, and one to Plento g. in Ariogala under LT-60249.
func TestGeoLTPostalCodeHoldsEachLocalityWithAnAddressUnderIt(t *testing.T) {
	t.Parallel()
	localities, byPostalCode := moduletest.CodedPlaces(t, geolt.FS)
	streets := moduletest.StreetsByLocality(t, geolt.FS)
	for postalCode, want := range map[string][3]string{"LT-04339": {"Vilnius", "13", "Laisvės pr."}, "LT-60249": {"Ariogala", "72", "Plento g."}} {
		held := false
		for _, l := range byPostalCode[postalCode] {
			held = held || [2]string{localities[l]["name"], localities[l]["municipality"]} == [2]string{want[0], want[1]} && streets[l+"|"+want[2]]
		}
		if !held {
			t.Errorf("postal code %s holds the localities %v, want %v among them", postalCode, byPostalCode[postalCode], want)
		}
	}
	if !slices.Equal(byPostalCode["LT-04339"], []string{"31003"}) {
		t.Errorf("postal code LT-04339 holds %v, want Vilnius, 31003, alone", byPostalCode["LT-04339"])
	}
}

func TestGeoLTLocalityIsSelectedByItsCodeInTheRegister(t *testing.T) {
	t.Parallel()
	shape := regexp.MustCompile(`^\d{5}$`)
	localities, _ := moduletest.CodedPlaces(t, geolt.FS)
	for code := range localities {
		if !shape.MatchString(code) {
			t.Fatalf("a locality has the code %q, want its five-digit code in the register", code)
		}
	}
	f := module.Generator(t, fejkdata.WithSeed(3))
	if got := fejktest.FakeTemplate(t, f, "{/geo.LT.locality[31003]}, {/geo.LT.locality[17507].name}, {/geo.LT.municipality[62]}, {/geo.LT.region[10]}"); got != "Vilnius, Kaunas, Molėtų rajono savivaldybė, Vilniaus apskritis" {
		t.Errorf("localities 31003 and 17507, municipality 62 and region 10 printed %q, want \"Vilnius, Kaunas, Molėtų rajono savivaldybė, Vilniaus apskritis\"", got)
	}
}

func TestGeoLTDrawsALocalityByItsPopulation(t *testing.T) {
	t.Parallel()
	for table, want := range map[string]string{"region": "population", "municipality": "population", "locality": "population", "postal-code": "addresses", "street": "addresses"} {
		if got := moduletest.ReadJSON[map[string]any](t, geolt.FS, ""+table+".json")["weight"]; got != want {
			t.Errorf("geo/LT/%s.json weighs by %v, want its %s", table, got, want)
		}
	}
	f := module.Generator(t, fejkdata.WithSeed(3))
	count := map[string]int{}
	fejktest.EachDraw(20000, func() string {
		return fejktest.FakeTemplate(t, f, "{/geo.LT.locality}")
	}, func(got string) { count[got]++ })
	for name, n := range count {
		if n > count["Vilnius"] {
			t.Errorf("drew %s %d times and Vilnius %d, want the locality with most people drawn most", name, n, count["Vilnius"])
		}
	}
	if share := float64(count["Vilnius"]) / 20000; share < 0.12 || share > 0.3 {
		t.Errorf("drew Vilnius in %.2f of the draws, want about a fifth: its blocks of flats count each apartment", share)
	}
}
