package etee_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	geoee "github.com/larvit/fejkdata/data/geo/EE"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var estonianAddress = regexp.MustCompile(`^(.+ (?:tn|mnt|pst|tee|allee|põik|väljak|plats)) (\d{1,4}[a-zõäöü]?)\n(\d{5}) (.+)$`)

func TestEstonianAddressIsAStreetAndANumberThenAPostalCodeAndItsLocality(t *testing.T) {
	t.Parallel()
	localities, byPostalCode := moduletest.CodedPlaces(t, geoee.FS)
	streets := moduletest.StreetsByLocality(t, geoee.FS)
	f := module.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(2000, func() string { return fejktest.FakeTemplate(t, f, "{/et_EE.address}") }, func(got string) {
		m := estonianAddress.FindStringSubmatch(got)
		if m == nil {
			t.Fatalf("et_EE.address printed %q, want \"<street> <number>\\n<postal code> <locality>\"", got)
		}
		for _, l := range byPostalCode[m[3]] {
			if localities[l]["name"] == m[4] && streets[l+"|"+m[1]] {
				return
			}
		}
		t.Fatalf("et_EE.address printed %q, want a street and a postal code of one locality named %q", got, m[4])
	})
}

func TestEstonianAddressNumberSometimesEndsInALetter(t *testing.T) {
	t.Parallel()
	f := module.Generator(t, fejkdata.WithSeed(3))
	lettered := 0
	fejktest.EachDraw(2000, func() string { return fejktest.FakeTemplate(t, f, "{/et_EE.address.street-number}") }, func(got string) {
		if regexp.MustCompile(`^\d+[a-z]$`).MatchString(got) {
			lettered++
		}
	})
	if lettered == 0 || lettered > 600 {
		t.Errorf("%d of 2000 street numbers end in a letter, want some and fewer than 600: about one address in nine of the source's does", lettered)
	}
}

func TestEstonianAddressColumnsAreOnePlace(t *testing.T) {
	t.Parallel()
	localities, byPostalCode := moduletest.CodedPlaces(t, geoee.FS)
	municipalities, regions := moduletest.CodedRows(t, geoee.FS, "municipality"), moduletest.CodedRows(t, geoee.FS, "region")
	f := module.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/et_EE.address as a}{a.postal-code}|{a.locality}|{a.municipality}|{a.region}")
	}, func(got string) {
		parts := strings.Split(got, "|")
		for _, l := range byPostalCode[parts[0]] {
			m := municipalities[localities[l]["municipality"]]
			if localities[l]["name"] == parts[1] && m["name"] == parts[2] && regions[m["region"]]["name"] == parts[3] {
				return
			}
		}
		t.Fatalf("et_EE.address's columns printed %q, want the postal code, locality, municipality and region of one place", got)
	})
}
