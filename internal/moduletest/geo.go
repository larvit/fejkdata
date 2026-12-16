package moduletest

import (
	"encoding/json"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// Geo is what ProveGeo expects of a country's geo module.
type Geo struct {
	Module
	// Whether street.tsv holds each street's postal code, not its locality alone.
	StreetsHoldPostalCodes bool
	// A big city's key in locality.tsv, or "", and the fewest streets it holds.
	BigCity        string
	BigCityStreets int
}

// ProveGeo draws each category, then runs the tests every country's tables share.
func ProveGeo(t *testing.T, g Geo) {
	g.drawEachCategory(t)
	t.Run("HoldsTheTablesThatPortAcrossCountries", g.holdsTheTablesThatPortAcrossCountries)
	t.Run("AddressHoldsTheColumnsItsTreeHasTablesFor", g.addressHoldsTheColumnsItsTreeHasTablesFor)
	if g.StreetsHoldPostalCodes {
		t.Run("StreetHoldsAPostalCodeOfItsLocality", g.streetHoldsAPostalCodeOfItsLocality)
		t.Run("AddressPrintsAStreetBesideAPostalCodeOfThatStreet", g.addressPrintsAStreetBesideAPostalCodeOfThatStreet)
	}
	if g.BigCity != "" {
		t.Run("BigCityShipsManyStreets", g.bigCityShipsManyStreets)
	}
}

func (g Geo) holdsTheTablesThatPortAcrossCountries(t *testing.T) {
	for _, table := range []string{"region", "municipality", "locality", "postal-code"} {
		if _, err := fs.Stat(g.FS, table+".tsv"); err != nil {
			t.Errorf("%s holds no table %s: %v", g.Namespace, table, err)
		}
	}
}

func (g Geo) addressHoldsTheColumnsItsTreeHasTablesFor(t *testing.T) {
	columns := []string{"postal-code", "locality", "municipality", "region"}
	if _, err := fs.Stat(g.FS, "street.tsv"); err == nil {
		columns = append(columns, "street", "street-number")
	}
	held := addressColumns(t, g.FS)
	for _, c := range columns {
		if !slices.Contains(held, c) {
			t.Errorf("%s's address.json holds no column %s", g.Namespace, c)
		}
	}
}

func (g Geo) streetHoldsAPostalCodeOfItsLocality(t *testing.T) {
	t.Parallel()
	codes := geoPairs(t, g.FS, "postal-code", "code", "locality")
	for pair := range geoPairs(t, g.FS, "street", "postal-code", "locality") {
		if !codes[pair] {
			t.Fatalf("%s's street.tsv pairs a street with %q, a postal code and a locality that postal-code.tsv does not hold together", g.Namespace, pair)
		}
	}
}

func (g Geo) addressPrintsAStreetBesideAPostalCodeOfThatStreet(t *testing.T) {
	t.Parallel()
	streets := geoPairs(t, g.FS, "street", "name", "postal-code")
	f := g.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(2000, func() string {
		return fejktest.FakeTemplate(t, f, `{/`+g.Namespace+`.address as a}{a.street}`+"\t"+`{a.postal-code}`)
	}, func(got string) {
		if !streets[got] {
			t.Fatalf("%s.address printed %q, a street and a postal code that no one row of street.tsv holds", g.Namespace, got)
		}
	})
}

func (g Geo) bigCityShipsManyStreets(t *testing.T) {
	streets := map[string]bool{}
	for _, r := range GeoRows(t, g.FS, "street") {
		if r[1] == g.BigCity {
			streets[r[0]] = true
		}
	}
	if len(streets) < g.BigCityStreets {
		t.Errorf("%s: %s ships %d streets, want at least %d", g.Namespace, g.BigCity, len(streets), g.BigCityStreets)
	}
}

// addressColumns returns the columns address.json holds, sorted.
func addressColumns(t *testing.T, fsys fs.FS) []string {
	t.Helper()
	var names []string
	for name := range ReadJSON[map[string]json.RawMessage](t, fsys, "address.json") {
		if name != "format" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// geoPairs returns each row of a table as its cells under two columns, joined by a tab.
func geoPairs(t *testing.T, country fs.FS, table, a, b string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, row := range fejktest.TSVRows(t, country, table+".tsv") {
		one, hasOne := row[a]
		other, hasOther := row[b]
		if !hasOne || !hasOther {
			t.Fatalf("%s.tsv has no column %q or no column %q", table, a, b)
		}
		out[one+"\t"+other] = true
	}
	return out
}

// GeoRows returns the rows of a table, each as its cells in the header's order.
func GeoRows(t *testing.T, country fs.FS, table string) [][]string {
	t.Helper()
	src, err := fs.ReadFile(country, table+".tsv")
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(src)), "\n")[1:] {
		out = append(out, strings.Split(line, "\t"))
	}
	return out
}

// GeoNameSet returns the first cell of each row of a table.
func GeoNameSet(t *testing.T, country fs.FS, table string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, r := range GeoRows(t, country, table) {
		out[r[0]] = true
	}
	return out
}

// CodedPlaces maps each locality's code in a country's tree to its row, and each postal code to
// the codes of the localities with an address under it.
func CodedPlaces(t *testing.T, country fs.FS) (localities map[string]map[string]string, byPostalCode map[string][]string) {
	t.Helper()
	localities, byPostalCode = map[string]map[string]string{}, map[string][]string{}
	for _, r := range fejktest.TSVRows(t, country, "locality.tsv") {
		localities[r["code"]] = r
	}
	for _, r := range fejktest.TSVRows(t, country, "postal-code.tsv") {
		byPostalCode[r["code"]] = append(byPostalCode[r["code"]], r["locality"])
	}
	return localities, byPostalCode
}

// CodedRows maps each code of a country's table to its row.
func CodedRows(t *testing.T, country fs.FS, table string) map[string]map[string]string {
	t.Helper()
	rows := map[string]map[string]string{}
	for _, r := range fejktest.TSVRows(t, country, table+".tsv") {
		rows[r["code"]] = r
	}
	return rows
}

// StreetsByLocality holds "locality code|street name" for every street of a country's tree.
func StreetsByLocality(t *testing.T, country fs.FS) map[string]bool {
	t.Helper()
	streets := map[string]bool{}
	for _, r := range fejktest.TSVRows(t, country, "street.tsv") {
		streets[r["locality"]+"|"+r["name"]] = true
	}
	return streets
}
