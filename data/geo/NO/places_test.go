package geono_test

import (
	"regexp"
	"testing"

	"github.com/larvit/fejkdata"
	geono "github.com/larvit/fejkdata/data/geo/NO"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

// Kartverket's address register spells a poststed in capitals, MO I RANA; a place name is written Mo i Rana.
func TestShippedNorwegianPoststedIsCasedAsAPlaceName(t *testing.T) {
	capitals := regexp.MustCompile(`\p{Lu}{2}`)
	for _, r := range moduletest.GeoRows(t, geono.FS, "locality") {
		if capitals.MatchString(r[0]) {
			t.Errorf("geo.NO: poststed %q holds a word in capitals", r[0])
		}
	}
}

func TestShippedNorwegianPlacesHoldPoststedsUnderTheirPlaceNames(t *testing.T) {
	names := moduletest.GeoNameSet(t, geono.FS, "locality")
	for _, name := range []string{"Oslo", "Bergen", "Mo i Rana", "Kristiansund N", "Nes på Hedmarken", "Ålesund"} {
		t.Run(name, func(t *testing.T) {
			if !names[name] {
				t.Errorf("geo.NO: no poststed %q", name)
			}
		})
	}
}

func TestShippedNorwegianStreetsAreStreetNames(t *testing.T) {
	refused := map[string]bool{
		"E6 Vinne": true, "Einvik E-6": true, "Europaveg-39": true, "Gate 2": true, "HÅKON DEN GODES GATE": true,
		"Midlertidig Storehaugen 1500": true, "Pundsvik-FV819": true, "Veg 1152 i Geiranger": true,
		"Veg 7205": true, "Veg nr 1306": true, "Vegkode 81682": true, "Vei07": true, "Veinr. 8113": true,
	}
	for _, r := range moduletest.GeoRows(t, geono.FS, "street") {
		if refused[r[0]] {
			t.Errorf("geo.NO: street %q in %s, want no numbered placeholder, road designation or name in capitals", r[0], r[1])
		}
	}
}

// SSB names a kommune or fylke in each of its official languages, Trondheim - Tråante; Kartverket's
// address register writes the Norwegian one.
func TestShippedNorwegianKommuneAndFylkeSelectByTheirNorwegianNames(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(1))
	for path, want := range map[string]string{
		"geo.NO.municipality[Trondheim].code":  "5001",
		"geo.NO.municipality[Kautokeino].code": "5612",
		"geo.NO.municipality[Oslo].code":       "0301",
		"geo.NO.region[Troms].code":            "55",
		"geo.NO.region[Trøndelag].code":        "50",
	} {
		t.Run(path, func(t *testing.T) {
			if got := fejktest.Fake(t, f, path); got != want {
				t.Errorf("%s = %q, want %q", path, got, want)
			}
		})
	}
}
