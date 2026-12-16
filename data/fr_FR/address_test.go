package frfr_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	geofr "github.com/larvit/fejkdata/data/geo/FR"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var frenchAddress = regexp.MustCompile(`^(\d{1,4}(?: bis)?) (.+)\n(\d{5}) (.+)$`)

func TestFrenchAddressIsANumberAndAStreetThenAPostalCodeAndItsCommune(t *testing.T) {
	t.Parallel()
	communes, byPostalCode := moduletest.CodedPlaces(t, geofr.FS)
	streets := moduletest.StreetsByLocality(t, geofr.FS)
	f := module.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(2000, func() string { return fejktest.FakeTemplate(t, f, "{/fr_FR.address}") }, func(got string) {
		m := frenchAddress.FindStringSubmatch(got)
		if m == nil {
			t.Fatalf("fr_FR.address printed %q, want \"<number> <street>\\n<postal code> <commune>\"", got)
		}
		for _, l := range byPostalCode[m[3]] {
			if communes[l]["name"] == m[4] && streets[l+"|"+m[2]] {
				return
			}
		}
		t.Fatalf("fr_FR.address printed %q, want a street and a postal code of one commune named %q, as the Base Adresse Nationale files them", got, m[4])
	})
}

func TestFrenchAddressNumberSometimesEndsInBis(t *testing.T) {
	t.Parallel()
	f := module.Generator(t, fejkdata.WithSeed(3))
	bis := 0
	fejktest.EachDraw(2000, func() string { return fejktest.FakeTemplate(t, f, "{/fr_FR.address.street-number}") }, func(got string) {
		if strings.HasSuffix(got, " bis") {
			bis++
		}
	})
	if bis == 0 || bis > 400 {
		t.Errorf("%d of 2000 street numbers end in bis, want some and under a fifth", bis)
	}
}

func TestFrenchAddressColumnsAreOnePlace(t *testing.T) {
	t.Parallel()
	communes, byPostalCode := moduletest.CodedPlaces(t, geofr.FS)
	departments, regions := map[string]map[string]string{}, map[string]string{}
	for _, r := range fejktest.TSVRows(t, geofr.FS, "municipality.tsv") {
		departments[r["name"]] = r
	}
	for _, r := range fejktest.TSVRows(t, geofr.FS, "region.tsv") {
		regions[r["code"]] = r["name"]
	}
	f := module.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(2000, func() string {
		return fejktest.FakeTemplate(t, f, "{/fr_FR.address as a}{a.postal-code}|{a.locality}|{a.municipality}|{a.region}")
	}, func(got string) {
		parts := strings.Split(got, "|")
		department := departments[parts[2]]
		for _, l := range byPostalCode[parts[0]] {
			if c := communes[l]; c["name"] == parts[1] && c["municipality"] == department["code"] && regions[department["region"]] == parts[3] {
				return
			}
		}
		t.Fatalf("fr_FR.address's columns are %q, want a postal code, its commune, the commune's département and that one's région", got)
	})
}
