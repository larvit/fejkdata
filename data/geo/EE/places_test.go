package geoee_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	geoee "github.com/larvit/fejkdata/data/geo/EE"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

func TestGeoEEHoldsTheFifteenMaakonnad(t *testing.T) {
	t.Parallel()
	rows := moduletest.CodedRows(t, geoee.FS, "region")
	if len(rows) != 15 {
		t.Errorf("geo/EE/region.tsv holds %d maakonnad, want 15", len(rows))
	}
	for code, want := range map[string]string{"0037": "Harju maakond", "0074": "Saare maakond", "0079": "Tartu maakond"} {
		if got := rows[code]; got["name"] != want || got["timezone"] != "Europe/Tallinn" {
			t.Errorf("maakond %s is %v, want %s in Europe/Tallinn", code, got, want)
		}
	}
}

// Ruhnu's addresses are farms' names, such as Antsu, so Ruhnu vald, 0689, holds no street.
func TestGeoEEMunicipalityHoldsItsMaakondAndShipsOnlyWithAStreet(t *testing.T) {
	t.Parallel()
	rows := moduletest.CodedRows(t, geoee.FS, "municipality")
	for code, want := range map[string][2]string{"0784": {"Tallinn", "0037"}, "0198": {"Harku vald", "0037"}, "0296": {"Keila linn", "0037"}, "0793": {"Tartu linn", "0079"}} {
		if got := [2]string{rows[code]["name"], rows[code]["region"]}; got != want {
			t.Errorf("municipality %s is %v, want %v", code, got, want)
		}
	}
	if _, held := rows["0689"]; held {
		t.Error("geo/EE/municipality.tsv holds Ruhnu vald, 0689, want it dropped: no address there names a street")
	}
}

// The address data places Sarapuu tn 70 in Tabasalu alevik, Harku vald, under 76901, and Pargi
// tn 2b in Keila linn, a linn with no asustusüksus, under 76607.
func TestGeoEEPostalCodeHoldsEachLocalityWithAnAddressUnderIt(t *testing.T) {
	t.Parallel()
	localities, byPostalCode := moduletest.CodedPlaces(t, geoee.FS)
	for postalCode, want := range map[string][2]string{"76901": {"Tabasalu alevik", "0198"}, "76607": {"Keila linn", "0296"}} {
		held := false
		for _, l := range byPostalCode[postalCode] {
			held = held || [2]string{localities[l]["name"], localities[l]["municipality"]} == want
		}
		if !held {
			t.Errorf("postal code %s holds the localities %v, want %v among them", postalCode, byPostalCode[postalCode], want)
		}
	}
}

func TestGeoEETallinnIsOnePlace(t *testing.T) {
	t.Parallel()
	localities, byPostalCode := moduletest.CodedPlaces(t, geoee.FS)
	if got := localities["0784"]; got["name"] != "Tallinn" || got["municipality"] != "0784" {
		t.Errorf("locality 0784 is %v, want Tallinn in the municipality 0784", got)
	}
	for code, l := range localities {
		if strings.HasSuffix(l["name"], "linnaosa") {
			t.Errorf("locality %s is %q, want no linnaosa as a place", code, l["name"])
		}
	}
	for _, postalCode := range []string{"10111", "11212", "13516"} {
		if !slices.Equal(byPostalCode[postalCode], []string{"0784"}) {
			t.Errorf("postal code %s holds %v, want Tallinn, 0784, alone", postalCode, byPostalCode[postalCode])
		}
	}
}

func TestGeoEELocalityIsSelectedByItsEHAKCode(t *testing.T) {
	t.Parallel()
	shape := regexp.MustCompile(`^\d{4}$`)
	localities, _ := moduletest.CodedPlaces(t, geoee.FS)
	for code := range localities {
		if !shape.MatchString(code) {
			t.Fatalf("a locality has the code %q, want its four-digit EHAK code", code)
		}
	}
	f := module.Generator(t, fejkdata.WithSeed(3))
	if got := fejktest.FakeTemplate(t, f, "{/geo.EE.locality[0784]}, {/geo.EE.locality[0296].name}, {/geo.EE.locality[8151]}, {/geo.EE.region[0037]}"); got != "Tallinn, Keila linn, Tartu linn, Harju maakond" {
		t.Errorf("localities 0784, 0296 and 8151 and region 0037 printed %q, want \"Tallinn, Keila linn, Tartu linn, Harju maakond\"", got)
	}
}

func TestGeoEEDrawsALocalityByItsPopulation(t *testing.T) {
	t.Parallel()
	for table, want := range map[string]string{"region": "population", "municipality": "population", "locality": "population", "postal-code": "addresses", "street": "addresses"} {
		if got := moduletest.ReadJSON[map[string]any](t, geoee.FS, ""+table+".json")["weight"]; got != want {
			t.Errorf("geo/EE/%s.json weighs by %v, want its %s", table, got, want)
		}
	}
	f := module.Generator(t, fejkdata.WithSeed(3))
	count := map[string]int{}
	fejktest.EachDraw(20000, func() string {
		return fejktest.FakeTemplate(t, f, "{/geo.EE.locality}")
	}, func(got string) { count[got]++ })
	for name, n := range count {
		if n > count["Tallinn"] {
			t.Errorf("drew %s %d times and Tallinn %d, want the locality with most people drawn most", name, n, count["Tallinn"])
		}
	}
}
