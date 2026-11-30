package data_test

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// germanPlaces maps each locality's code in geo/DE to its name, and each postal code to the codes
// of the localities GeoNames places under it.
func germanPlaces(t *testing.T) (names map[string]string, byPostalCode map[string][]string) {
	t.Helper()
	names, byPostalCode = map[string]string{}, map[string][]string{}
	for _, r := range fejktest.TSVRows(t, "geo/DE/locality.tsv") {
		names[r["code"]] = r["name"]
	}
	for _, r := range fejktest.TSVRows(t, "geo/DE/postal-code.tsv") {
		byPostalCode[r["code"]] = append(byPostalCode[r["code"]], r["locality"])
	}
	return names, byPostalCode
}

func TestGeoDEHoldsTheSixteenLandsInGerman(t *testing.T) {
	t.Parallel()
	names := map[string]string{}
	for _, r := range fejktest.TSVRows(t, "geo/DE/region.tsv") {
		names[r["code"]] = r["name"]
	}
	if len(names) != 16 {
		t.Errorf("geo/DE/region.tsv holds %d Länder, want 16", len(names))
	}
	for code, want := range map[string]string{"BY": "Bayern", "NI": "Niedersachsen", "NW": "Nordrhein-Westfalen", "MV": "Mecklenburg-Vorpommern", "ST": "Sachsen-Anhalt", "BE": "Berlin"} {
		if names[code] != want {
			t.Errorf("Land %s is %q, want %q", code, names[code], want)
		}
	}
}

// GeoNames' DE.txt places the postal code 01945 in Tettau, Guteborn and Grünewald, among other
// places, all of Landkreis Oberspreewald-Lausitz (12066) in Brandenburg.
func TestGeoDEPostalCodeHoldsEveryPlaceGeoNamesNamesForIt(t *testing.T) {
	t.Parallel()
	names, byPostalCode := germanPlaces(t)
	var got []string
	for _, l := range byPostalCode["01945"] {
		got = append(got, names[l])
	}
	for _, want := range []string{"Grünewald", "Guteborn", "Tettau"} {
		if !slices.Contains(got, want) {
			t.Errorf("postal code 01945 holds %v, want %s among them", got, want)
		}
	}
	for _, r := range fejktest.TSVRows(t, "geo/DE/locality.tsv") {
		if r["name"] == "Tettau" && r["municipality"] == "12066" {
			return
		}
	}
	t.Error("Tettau is no locality of Kreis 12066")
}

func TestGeoDEKreisHoldsItsLandAndName(t *testing.T) {
	t.Parallel()
	for _, r := range fejktest.TSVRows(t, "geo/DE/municipality.tsv") {
		if r["code"] == "12066" {
			if r["region"] != "BB" || r["name"] != "Landkreis Oberspreewald-Lausitz" {
				t.Errorf("Kreis 12066 is %v, want Landkreis Oberspreewald-Lausitz in BB", r)
			}
			return
		}
	}
	t.Error("geo/DE/municipality.tsv holds no Kreis 12066")
}

// GeoNames places 87491, Jungholz, in no Land, since it is Austrian.
func TestGeoDEDropsAPostalCodeInNoLand(t *testing.T) {
	t.Parallel()
	_, byPostalCode := germanPlaces(t)
	if len(byPostalCode["87491"]) != 0 {
		t.Errorf("postal code 87491 holds %v, want it dropped as no Land's", byPostalCode["87491"])
	}
}

func TestGeoDEWeighsEachTableByPeople(t *testing.T) {
	t.Parallel()
	for _, table := range []string{"locality", "municipality", "region"} {
		if got := readJSON[map[string]any](t, "geo/DE/"+table+".json")["weight"]; got != "population" {
			t.Errorf("geo/DE/%s.json weighs by %v, want population", table, got)
		}
	}
}

// Destatis' Gemeindeverzeichnis counts 83.5 million people in Germany and 3.7 million in Berlin.
func TestGeoDEPopulationsAreThoseOfDestatisGemeindeverzeichnis(t *testing.T) {
	t.Parallel()
	total, berlin := 0, 0
	for _, r := range fejktest.TSVRows(t, "geo/DE/region.tsv") {
		n, err := strconv.Atoi(r["population"])
		if err != nil {
			t.Fatalf("Land %s weighs %q, want a count of people", r["code"], r["population"])
		}
		total += n
		if r["code"] == "BE" {
			berlin = n
		}
	}
	if total < 82_000_000 || total > 85_000_000 {
		t.Errorf("the Länder hold %d people, want about 83.5 million", total)
	}
	if berlin < 3_500_000 || berlin > 3_900_000 {
		t.Errorf("Berlin holds %d people, want about 3.7 million", berlin)
	}
	for _, r := range fejktest.TSVRows(t, "geo/DE/locality.tsv") {
		if r["code"] != "11000-berlin" {
			continue
		}
		if r["population"] != strconv.Itoa(berlin) {
			t.Errorf("the locality Berlin weighs %s, want the Land's %d", r["population"], berlin)
		}
		return
	}
	t.Error("geo/DE/locality.tsv holds no Berlin")
}

func TestGeoDEKreisWeighsItsPeopleAndEveryLocalityAtLeastOne(t *testing.T) {
	t.Parallel()
	for _, r := range fejktest.TSVRows(t, "geo/DE/locality.tsv") {
		if n, err := strconv.Atoi(r["population"]); err != nil || n < 1 {
			t.Errorf("locality %s weighs %q, want at least one person", r["code"], r["population"])
		}
	}
	for _, r := range fejktest.TSVRows(t, "geo/DE/municipality.tsv") {
		if n, err := strconv.Atoi(r["population"]); err != nil || n < 1 {
			t.Errorf("Kreis %s weighs %q, want at least one person", r["code"], r["population"])
		}
	}
}

func TestGeoDEDrawsALandAndALocalityByItsPeople(t *testing.T) {
	t.Parallel()
	f := shipped(t, fejkdata.WithSeed(3))
	lands, localities := map[string]int{}, map[string]int{}
	fejktest.EachDraw(20000, func() string {
		return fejktest.FakeTemplate(t, f, "{/geo.DE.region.name}")
	}, func(got string) { lands[got]++ })
	fejktest.EachDraw(20000, func() string {
		return fejktest.FakeTemplate(t, f, "{/geo.DE.locality}")
	}, func(got string) { localities[got]++ })
	if lands["Berlin"] < 600 || lands["Berlin"] > 1200 {
		t.Errorf("drew Berlin %d times of 20000, want near its 4.4%% of Germany's people", lands["Berlin"])
	}
	if lands["Nordrhein-Westfalen"] <= lands["Hamburg"]*5 {
		t.Errorf("drew Nordrhein-Westfalen %d times and Hamburg %d, want the Land with ten times the people drawn far more", lands["Nordrhein-Westfalen"], lands["Hamburg"])
	}
	if localities["Berlin"] <= localities["Tettau"]*100 {
		t.Errorf("drew Berlin %d times and Tettau %d, want the city of 3.7 million drawn far more", localities["Berlin"], localities["Tettau"])
	}
}

func TestGeoDEKreiseAreNamedAsDestatisNamesThemWithTheirKind(t *testing.T) {
	t.Parallel()
	names := map[string]string{}
	for _, r := range fejktest.TSVRows(t, "geo/DE/municipality.tsv") {
		names[r["code"]] = r["name"]
		lower := strings.ToLower(r["name"])
		kind := strings.Contains(lower, "kreis") || strings.Contains(lower, "region")
		if strings.Contains(r["name"], ", ") || !kind {
			t.Errorf("Kreis %s is %q, want Destatis' name with its kind and no \", Stadt\"", r["code"], r["name"])
		}
	}
	want := map[string]string{
		"01051": "Kreis Dithmarschen", "02000": "Kreisfreie Stadt Hamburg", "03102": "Kreisfreie Stadt Salzgitter", "03241": "Region Hannover",
		"03358": "Heidekreis", "05162": "Rhein-Kreis Neuss", "05334": "Städteregion Aachen", "08111": "Stadtkreis Stuttgart", "09162": "Kreisfreie Stadt München",
		"09184": "Landkreis München", "09564": "Kreisfreie Stadt Nürnberg", "09762": "Kreisfreie Stadt Kaufbeuren",
		"09763": "Kreisfreie Stadt Kempten (Allgäu)", "10041": "Regionalverband Saarbrücken", "11000": "Kreisfreie Stadt Berlin",
		"13004": "Kreisfreie Stadt Schwerin", "13072": "Landkreis Rostock",
	}
	for code, name := range want {
		if names[code] != name {
			t.Errorf("Kreis %s is %q, want %q", code, names[code], name)
		}
	}
}

func TestGeoDEHamburgAndBerlinAreOnePlaceEach(t *testing.T) {
	t.Parallel()
	got := map[string]string{}
	for _, r := range fejktest.TSVRows(t, "geo/DE/locality.tsv") {
		if r["municipality"] == "02000" || r["municipality"] == "11000" {
			got[r["code"]] = r["name"]
		}
	}
	want := map[string]string{"02000-hamburg": "Hamburg", "11000-berlin": "Berlin"}
	if len(got) != 2 || got["02000-hamburg"] != "Hamburg" || got["11000-berlin"] != "Berlin" {
		t.Errorf("the city states' places are %v, want %v: a letter addresses \"22767 Hamburg\"", got, want)
	}
}

// A GeoNames refresh must not move a code to another place, so a locality's code is its Kreis and its name.
func TestGeoDELocalityCodeIsItsKreisAndItsNameInASCII(t *testing.T) {
	t.Parallel()
	shape := regexp.MustCompile(`^\d{5}-[a-z0-9]+(-[a-z0-9]+)*$`)
	for _, r := range fejktest.TSVRows(t, "geo/DE/locality.tsv") {
		if !shape.MatchString(r["code"]) || !strings.HasPrefix(r["code"], r["municipality"]+"-") {
			t.Fatalf("locality %q has the code %q, want its Kreis's code and its name in ASCII", r["name"], r["code"])
		}
	}
	names, _ := germanPlaces(t)
	if names["12066-tettau"] != "Tettau" || names["05315-koeln"] == "" {
		t.Errorf("12066-tettau is %q and 05315-koeln %q, want Tettau and a place", names["12066-tettau"], names["05315-koeln"])
	}
}

var germanAddress = regexp.MustCompile(`^(.+) (\d{1,3}[a-z]?)\n(\d{5}) (.+)$`)

func TestGermanAddressIsAStreetAndANumberThenAPostalCodeAndItsPlace(t *testing.T) {
	t.Parallel()
	names, byPostalCode := germanPlaces(t)
	streets := map[string]bool{}
	for _, r := range fejktest.TSVRows(t, "geo/DE/street.tsv") {
		streets[r["name"]] = true
	}
	f := shipped(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(2000, func() string { return fejktest.FakeTemplate(t, f, "{/de_DE.address}") }, func(got string) {
		m := germanAddress.FindStringSubmatch(got)
		if m == nil {
			t.Fatalf("de_DE.address printed %q, want \"<street> <number>\\n<postal code> <place>\"", got)
		}
		if !streets[m[1]] {
			t.Fatalf("de_DE.address printed the street %q, which geo/DE/street.tsv does not hold", m[1])
		}
		for _, l := range byPostalCode[m[3]] {
			if names[l] == m[4] {
				return
			}
		}
		t.Fatalf("de_DE.address printed %q, want a postal code and place that GeoNames pairs", got)
	})
}

// The decision "A country with no open address register covering it whole draws invented
// streets" says each name weighs the same, and a street belongs to no place.
func TestGeoDEStreetsAreInventedNamesDrawnEvenly(t *testing.T) {
	t.Parallel()
	rows := fejktest.TSVRows(t, "geo/DE/street.tsv")
	if len(rows) < 200 {
		t.Errorf("geo/DE/street.tsv holds %d names, want at least 200", len(rows))
	}
	seen := map[string]bool{}
	for _, r := range rows {
		if len(r) != 1 {
			t.Fatalf("a street row holds %v, want its name alone", r)
		}
		if seen[r["name"]] {
			t.Errorf("geo/DE/street.tsv holds %q twice", r["name"])
		}
		seen[r["name"]] = true
	}
	street := readJSON[map[string]any](t, "geo/DE/street.json")
	for _, key := range []string{"weight", "parent"} {
		if _, held := street[key]; held {
			t.Errorf("geo/DE/street.json sets %q, want an even draw of a street no place owns", key)
		}
	}
}

func TestGeoPageSaysGermanStreetsAreInvented(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../docs/locales/geo.md")
	if err != nil {
		t.Fatal(err)
	}
	_, after, found := strings.Cut(string(b), "## German places")
	if !found {
		t.Fatal("docs/locales/geo.md has no section \"German places\"")
	}
	section, _, _ := strings.Cut(after, "\n#")
	if !strings.Contains(section, "invented") {
		t.Errorf("docs/locales/geo.md's German places section does not say the streets are invented:\n%s", section)
	}
}
