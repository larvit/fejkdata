package lvlv_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	geolv "github.com/larvit/fejkdata/data/geo/LV"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var latvianAddress = regexp.MustCompile(`^(.+) (\d{1,4}\p{Lu}?)\n(.+), (LV-\d{4})$`)

func TestLatvianAddressIsAStreetAndANumberThenItsLocalityAndPostalCode(t *testing.T) {
	t.Parallel()
	localities, byPostalCode := moduletest.CodedPlaces(t, geolv.FS)
	streets := moduletest.StreetsByLocality(t, geolv.FS)
	f := module.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(2000, func() string { return fejktest.FakeTemplate(t, f, "{/lv_LV.address}") }, func(got string) {
		m := latvianAddress.FindStringSubmatch(got)
		if m == nil {
			t.Fatalf("lv_LV.address printed %q, want \"<street> <number>\\n<locality>, <postal code>\"", got)
		}
		for _, l := range byPostalCode[m[4]] {
			if localities[l]["name"] == m[3] && streets[l+"|"+m[1]] {
				return
			}
		}
		t.Fatalf("lv_LV.address printed %q, want a street and a postal code of one locality named %q", got, m[3])
	})
}

func TestLatvianAddressNumberSometimesEndsInACapitalLetter(t *testing.T) {
	t.Parallel()
	f := module.Generator(t, fejkdata.WithSeed(3))
	lettered := 0
	fejktest.EachDraw(2000, func() string { return fejktest.FakeTemplate(t, f, "{/lv_LV.address.street-number}") }, func(got string) {
		if regexp.MustCompile(`^\d+[A-Z]$`).MatchString(got) {
			lettered++
		}
	})
	if lettered == 0 || lettered > 800 {
		t.Errorf("%d of 2000 street numbers end in a capital letter, want some and fewer than 800: about one building in five of the register's does", lettered)
	}
}

func TestLatvianAddressColumnsAreOnePlace(t *testing.T) {
	t.Parallel()
	localities, byPostalCode := moduletest.CodedPlaces(t, geolv.FS)
	municipalities, regions := moduletest.CodedRows(t, geolv.FS, "municipality"), moduletest.CodedRows(t, geolv.FS, "region")
	f := module.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/lv_LV.address as a}{a.postal-code}|{a.locality}|{a.municipality}|{a.region}")
	}, func(got string) {
		parts := strings.Split(got, "|")
		for _, l := range byPostalCode[parts[0]] {
			m := municipalities[localities[l]["municipality"]]
			if localities[l]["name"] == parts[1] && m["name"] == parts[2] && regions[m["region"]]["name"] == parts[3] {
				return
			}
		}
		t.Fatalf("lv_LV.address's columns printed %q, want the postal code, locality, municipality and region of one place", got)
	})
}
