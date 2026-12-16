package ltlt_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	geolt "github.com/larvit/fejkdata/data/geo/LT"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var lithuanianAddress = regexp.MustCompile(`^(.+) (\d{1,4}\p{Lu}?)\n(LT-\d{5}) (.+)$`)

func TestLithuanianAddressIsAStreetAndANumberThenItsPostalCodeAndLocality(t *testing.T) {
	t.Parallel()
	localities, byPostalCode := moduletest.CodedPlaces(t, geolt.FS)
	streets := moduletest.StreetsByLocality(t, geolt.FS)
	f := module.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(2000, func() string { return fejktest.FakeTemplate(t, f, "{/lt_LT.address}") }, func(got string) {
		m := lithuanianAddress.FindStringSubmatch(got)
		if m == nil {
			t.Fatalf("lt_LT.address printed %q, want \"<street> <number>\\n<postal code> <locality>\"", got)
		}
		for _, l := range byPostalCode[m[3]] {
			if localities[l]["name"] == m[4] && streets[l+"|"+m[1]] {
				return
			}
		}
		t.Fatalf("lt_LT.address printed %q, want a street and a postal code of one locality named %q", got, m[4])
	})
}

func TestLithuanianAddressNumberSometimesEndsInACapitalLetter(t *testing.T) {
	t.Parallel()
	f := module.Generator(t, fejkdata.WithSeed(3))
	lettered := 0
	fejktest.EachDraw(2000, func() string { return fejktest.FakeTemplate(t, f, "{/lt_LT.address.street-number}") }, func(got string) {
		if regexp.MustCompile(`^\d+[A-Z]$`).MatchString(got) {
			lettered++
		}
	})
	if lettered == 0 || lettered > 600 {
		t.Errorf("%d of 2000 street numbers end in a capital letter, want some and fewer than 600: about one address in seven of the register's does", lettered)
	}
}

func TestLithuanianAddressColumnsAreOnePlace(t *testing.T) {
	t.Parallel()
	localities, byPostalCode := moduletest.CodedPlaces(t, geolt.FS)
	municipalities, regions := moduletest.CodedRows(t, geolt.FS, "municipality"), moduletest.CodedRows(t, geolt.FS, "region")
	f := module.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/lt_LT.address as a}{a.postal-code}|{a.locality}|{a.municipality}|{a.region}")
	}, func(got string) {
		parts := strings.Split(got, "|")
		for _, l := range byPostalCode[parts[0]] {
			m := municipalities[localities[l]["municipality"]]
			if localities[l]["name"] == parts[1] && m["name"] == parts[2] && regions[m["region"]]["name"] == parts[3] {
				return
			}
		}
		t.Fatalf("lt_LT.address's columns printed %q, want the postal code, locality, municipality and region of one place", got)
	})
}
