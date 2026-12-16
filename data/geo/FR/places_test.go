package geofr_test

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	geofr "github.com/larvit/fejkdata/data/geo/FR"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

// INSEE's legal populations cover every région but Mayotte, so 17 of the 18 ship.
func TestGeoFRHoldsEachRegionWithALegalPopulation(t *testing.T) {
	t.Parallel()
	rows := map[string]map[string]string{}
	for _, r := range fejktest.TSVRows(t, geofr.FS, "region.tsv") {
		rows[r["code"]] = r
	}
	if _, held := rows["06"]; held || len(rows) != 17 {
		t.Errorf("geo/FR/region.tsv holds %d régions, want the 17 other than Mayotte, 06", len(rows))
	}
	for code, want := range map[string][2]string{
		"11": {"Île-de-France", "Europe/Paris"}, "84": {"Auvergne-Rhône-Alpes", "Europe/Paris"}, "94": {"Corse", "Europe/Paris"},
		"01": {"Guadeloupe", "America/Guadeloupe"}, "02": {"Martinique", "America/Martinique"}, "03": {"Guyane", "America/Cayenne"},
		"04": {"La Réunion", "Indian/Reunion"},
	} {
		if got := [2]string{rows[code]["name"], rows[code]["timezone"]}; got != want {
			t.Errorf("région %s is %v, want %v", code, got, want)
		}
	}
}

func TestGeoFRDepartementHoldsItsRegionAndName(t *testing.T) {
	t.Parallel()
	got := map[string][2]string{}
	for _, r := range fejktest.TSVRows(t, geofr.FS, "municipality.tsv") {
		got[r["code"]] = [2]string{r["name"], r["region"]}
	}
	if _, held := got["976"]; held || len(got) != 100 {
		t.Errorf("geo/FR/municipality.tsv holds %d départements, want the 100 other than Mayotte, 976", len(got))
	}
	for code, want := range map[string][2]string{"01": {"Ain", "84"}, "2A": {"Corse-du-Sud", "94"}, "75": {"Paris", "11"}, "974": {"La Réunion", "04"}} {
		if got[code] != want {
			t.Errorf("département %s is %v, want %v", code, got[code], want)
		}
	}
}

// The Base Adresse Nationale places every address of L'Abergement-Clémenciat, commune 01001 of
// the Ain, under 01400, as it does addresses of Châtillon-sur-Chalaronne, commune 01093.
func TestGeoFRPostalCodeHoldsEachCommuneWithAnAddressUnderIt(t *testing.T) {
	t.Parallel()
	communes, byPostalCode := moduletest.CodedPlaces(t, geofr.FS)
	if c := communes["01001"]; c["name"] != "L'Abergement-Clémenciat" || c["municipality"] != "01" {
		t.Errorf("commune 01001 is %v, want L'Abergement-Clémenciat in département 01", c)
	}
	for _, want := range []string{"01001", "01093"} {
		if !slices.Contains(byPostalCode["01400"], want) {
			t.Errorf("postal code 01400 holds %v, want %s among them", byPostalCode["01400"], want)
		}
	}
}

func TestGeoFRParisLyonAndMarseilleAreOnePlaceEach(t *testing.T) {
	t.Parallel()
	communes, byPostalCode := moduletest.CodedPlaces(t, geofr.FS)
	for code, want := range map[string]string{"75056": "Paris", "69123": "Lyon", "13055": "Marseille"} {
		if communes[code]["name"] != want {
			t.Errorf("commune %s is %q, want %q: a letter addresses \"75011 Paris\"", code, communes[code]["name"], want)
		}
	}
	for code, c := range communes {
		if strings.Contains(c["name"], "Arrondissement") {
			t.Errorf("commune %s is %q, want no arrondissement as a place", code, c["name"])
		}
	}
	for postalCode, want := range map[string]string{"75001": "75056", "75020": "75056", "75116": "75056", "69009": "69123", "13016": "13055"} {
		if !slices.Equal(byPostalCode[postalCode], []string{want}) {
			t.Errorf("postal code %s holds %v, want %s alone", postalCode, byPostalCode[postalCode], want)
		}
	}
}

func TestGeoFRLocalityIsSelectedByItsINSEECode(t *testing.T) {
	t.Parallel()
	shape := regexp.MustCompile(`^(\d{5}|2[AB]\d{3})$`)
	communes, _ := moduletest.CodedPlaces(t, geofr.FS)
	for code := range communes {
		if !shape.MatchString(code) {
			t.Fatalf("a commune has the code %q, want its five-character INSEE code", code)
		}
	}
	f := module.Generator(t, fejkdata.WithSeed(3))
	if got := fejktest.FakeTemplate(t, f, "{/geo.FR.locality[75056]}, {/geo.FR.locality[2A004].name}"); got != "Paris, Ajaccio" {
		t.Errorf("localities 75056 and 2A004 printed %q, want \"Paris, Ajaccio\"", got)
	}
}

func TestGeoFRDrawsALocalityByItsPopulation(t *testing.T) {
	t.Parallel()
	if got := moduletest.ReadJSON[map[string]any](t, geofr.FS, "locality.json")["weight"]; got != "population" {
		t.Errorf("geo/FR/locality.json weighs by %v, want the commune's population", got)
	}
	communes, _ := moduletest.CodedPlaces(t, geofr.FS)
	for code, c := range communes {
		if c["population"] == "0" {
			t.Errorf("commune %s ships with no people, want it dropped", code)
		}
	}
	f := module.Generator(t, fejkdata.WithSeed(3))
	count := map[string]int{}
	fejktest.EachDraw(20000, func() string {
		return fejktest.FakeTemplate(t, f, "{/geo.FR.locality}")
	}, func(got string) { count[got]++ })
	for name, n := range count {
		if n > count["Paris"] {
			t.Errorf("drew %s %d times and Paris %d, want the commune with most people drawn most", name, n, count["Paris"])
		}
	}
}

func TestGeoFRStreetsBelongToACommuneAndWeighTheirAddresses(t *testing.T) {
	t.Parallel()
	communes, _ := moduletest.CodedPlaces(t, geofr.FS)
	withStreet := map[string]bool{}
	seen := map[string]bool{}
	for _, r := range fejktest.TSVRows(t, geofr.FS, "street.tsv") {
		if len(r) != 4 {
			t.Fatalf("a street row holds %v, want its name, its locality, its postal code and its addresses", r)
		}
		if communes[r["locality"]] == nil {
			t.Fatalf("the street %q lies in the locality %q, which geo/FR/locality.tsv does not hold", r["name"], r["locality"])
		}
		if n, err := strconv.Atoi(r["addresses"]); err != nil || n < 1 {
			t.Fatalf("the street %q in %q weighs %q addresses, want a count of at least 1", r["name"], r["locality"], r["addresses"])
		}
		if key := r["locality"] + "|" + r["name"] + "|" + r["postal-code"]; seen[key] {
			t.Errorf("geo/FR/street.tsv holds %q twice in %q under %q", r["name"], r["locality"], r["postal-code"])
		} else {
			seen[key] = true
		}
		withStreet[r["locality"]] = true
	}
	for code, c := range communes {
		if !withStreet[code] {
			t.Errorf("geo/FR/locality.tsv holds %q (%s), which has no street, want it left out", c["name"], code)
		}
	}
	street := moduletest.ReadJSON[map[string]any](t, geofr.FS, "street.json")
	if street["parent"] != "locality" || street["weight"] != "addresses" {
		t.Errorf("geo/FR/street.json is %v, want streets that belong to a locality and weigh their addresses", street)
	}
}
