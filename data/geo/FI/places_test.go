package geofi_test

import (
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/larvit/fejkdata"
	geofi "github.com/larvit/fejkdata/data/geo/FI"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

func finnishPostitoimipaikat(t *testing.T) map[string]bool {
	t.Helper()
	places := map[string]bool{}
	for _, r := range moduletest.GeoRows(t, geofi.FS, "locality") {
		places[r[0]] = true
	}
	return places
}

func TestShippedFinnishPlacesAreWrittenAsPlaceNames(t *testing.T) {
	places := finnishPostitoimipaikat(t)
	for _, name := range []string{"Helsinki", "Espoo", "Tampere", "Turku", "Oulu", "Jyväskylä", "Heinola kk", "Alavus as", "Inhan tehtaat", "Kuoppa-aho", "Yli-Ii"} {
		t.Run(name, func(t *testing.T) {
			if !places[name] {
				t.Errorf("geo.FI: no postitoimipaikka %q", name)
			}
		})
	}
}

func TestShippedFinnishPlacesAreNumberedAsStatisticsFinlandWritesThem(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(1))
	for path, want := range map[string]string{
		"geo.FI.municipality[Helsinki].code":   "091",
		"geo.FI.municipality[Turku].code":      "853",
		"geo.FI.municipality[Helsinki].region": "01",
		"geo.FI.region[Uusimaa].code":          "01",
		"geo.FI.region[Lappi].code":            "19",
		"geo.FI.postal-code[00100].locality":   "Helsinki",
		"geo.FI.postal-code[20720].locality":   "Turku",
	} {
		t.Run(path, func(t *testing.T) {
			if got := fejktest.Fake(t, f, path); got != want {
				t.Errorf("%s = %q, want %q", path, got, want)
			}
		})
	}
}

// Posti's files hold no street on Åland, so its maakunta ships no place.
func TestShippedFinnishPlacesHoldTheEighteenMainlandMaakunnat(t *testing.T) {
	if n := len(moduletest.GeoRows(t, geofi.FS, "region")); n != 18 {
		t.Errorf("geo.FI holds %d regions, want mainland Finland's 18 maakunnat", n)
	}
}

func TestShippedFinnishStreetCarriesPostisSwedishName(t *testing.T) {
	if !slices.ContainsFunc(fejktest.TSVRows(t, geofi.FS, "street.tsv"), func(r map[string]string) bool {
		return r["name"] == "Uudenmaantie" && r["locality"] == "Turku" && r["swedish-name"] == "Nylandsvägen"
	}) {
		t.Error("geo.FI: no street Uudenmaantie in Turku with the swedish-name Nylandsvägen")
	}
}

func TestShippedFinnishStreetCarriesTheSwedishNamePostiGivesOnOnlySomeOfItsRanges(t *testing.T) {
	if !slices.ContainsFunc(fejktest.TSVRows(t, geofi.FS, "street.tsv"), func(r map[string]string) bool {
		return r["name"] == "Laurilantie" && r["locality"] == "Järvenpää" && r["swedish-name"] == "Laurilavägen"
	}) {
		t.Error("geo.FI: no street Laurilantie in Järvenpää with the swedish-name Laurilavägen")
	}
}

func TestShippedFinnishMunicipalityCarriesStatisticsFinlandsSwedishName(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(1))
	for path, want := range map[string]string{
		"geo.FI.municipality[Helsinki].swedish-name": "Helsingfors",
		"geo.FI.municipality[Turku].swedish-name":    "Åbo",
		"geo.FI.municipality[Porvoo].swedish-name":   "Borgå",
		"geo.FI.municipality[Alajärvi].swedish-name": "Alajärvi",
	} {
		t.Run(path, func(t *testing.T) {
			if got := fejktest.Fake(t, f, path); got != want {
				t.Errorf("%s = %q, want %q", path, got, want)
			}
		})
	}
}

// Posti writes a postitoimipaikka in capitals, and its Swedish name is recased as its Finnish one is.
func TestShippedFinnishLocalityCarriesPostisSwedishNameWrittenAsAPlaceName(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(1))
	for path, want := range map[string]string{
		"geo.FI.locality[Helsinki].swedish-name":   "Helsingfors",
		"geo.FI.locality[Turku].swedish-name":      "Åbo",
		"geo.FI.locality[Porvoo].swedish-name":     "Borgå",
		"geo.FI.locality[Inkoo as].swedish-name":   "Ingå st",
		"geo.FI.locality[Siuntio kk].swedish-name": "Sjundeå kby",
		"geo.FI.locality[Alavus].swedish-name":     "Alavus",
	} {
		t.Run(path, func(t *testing.T) {
			if got := fejktest.Fake(t, f, path); got != want {
				t.Errorf("%s = %q, want %q", path, got, want)
			}
		})
	}
}

func TestShippedFinnishPlacesCarryASwedishNameOpeningWithNoLowerCaseLetter(t *testing.T) {
	for _, table := range []string{"locality", "municipality"} {
		t.Run(table, func(t *testing.T) {
			for i, r := range fejktest.TSVRows(t, geofi.FS, ""+table+".tsv") {
				if first, _ := utf8.DecodeRuneInString(r["swedish-name"]); first == utf8.RuneError || unicode.IsLower(first) {
					t.Errorf("geo.FI %s row %d has the swedish-name %q, want a name opening in upper case", table, i+1, r["swedish-name"])
				}
			}
		})
	}
}

func eachFinnishStreetRow(t *testing.T, check func(i int, r map[string]string)) {
	t.Helper()
	for i, r := range fejktest.TSVRows(t, geofi.FS, "street.tsv") {
		check(i, r)
	}
}

func TestShippedFinnishStreetNamesOpenWithNoLowerCaseLetter(t *testing.T) {
	for _, column := range []string{"name", "swedish-name"} {
		t.Run(column, func(t *testing.T) {
			eachFinnishStreetRow(t, func(i int, r map[string]string) {
				if first, _ := utf8.DecodeRuneInString(r[column]); unicode.IsLower(first) {
					t.Errorf("geo.FI street row %d has the %s %q, want its first letter in upper case", i+1, column, r[column])
				}
			})
		})
	}
}

func TestShippedFinnishStreetWithoutASwedishNameCarriesItsFinnishOne(t *testing.T) {
	if i := slices.IndexFunc(fejktest.TSVRows(t, geofi.FS, "street.tsv"), func(r map[string]string) bool { return r["swedish-name"] == "" }); i >= 0 {
		t.Errorf("geo.FI street row %d has no swedish-name, want its Finnish name where Posti gives no Swedish one", i+1)
	}
}

// Posti lists highways such as `Valtatie 23`, postinumerot, and islands or lakes such as
// `Mustalampi, Lammassaari` or `Makkarasaari/Lapinsaari` beside the streets.
func TestShippedFinnishStreetNamesHoldNoDigitCommaBracketOrSlash(t *testing.T) {
	if i := slices.IndexFunc(fejktest.TSVRows(t, geofi.FS, "street.tsv"), func(r map[string]string) bool { return strings.ContainsAny(r["name"], "0123456789,()/") }); i >= 0 {
		t.Errorf("geo.FI street row %d holds a digit, comma, bracket or slash, want a street name", i+1)
	}
}
