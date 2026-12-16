package dadk_test

import (
	"regexp"
	"testing"

	dadk "github.com/larvit/fejkdata/data/da_DK"
	geodk "github.com/larvit/fejkdata/data/geo/DK"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "da_DK", FS: dadk.FS, Modules: dadk.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Mette": "f", "Freja": "f", "Søren": "m", "Mads": "m"},
			OfBothSexes: []string{"Kim"},
		},
		Words: map[string]moduletest.WordTable{
			"noun": {
				Form:         "definite",
				Spelled:      moduletest.LowerWord,
				Holds:        map[string]string{"hus": "huset", "pige": "pigen", "abessiner": "abessineren"},
				RudeWords:    []string{"lort"},
				NotHeadwords: []string{"aalborgenser"},
			},
			"verb": {
				Form:      "present",
				Spelled:   moduletest.LowerWord,
				Holds:     map[string]string{"løbe": "løber"},
				RudeWords: []string{"lude"},
			},
			"adj": {
				Form:    "definite",
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"stor": "store"},
			},
			"adv": {
				Spelled:      moduletest.LowerWord,
				Holds:        map[string]string{"ofte": ""},
				NotHeadwords: []string{"afsindig"},
			},
		},
		Months:   []string{"januar", "februar", "marts", "april", "maj", "juni", "juli", "august", "september", "oktober", "november", "december"},
		Weekdays: []string{"mandag", "tirsdag", "onsdag", "torsdag", "fredag", "lørdag", "søndag"},
		Everyday: &moduletest.Everyday{
			Price:    `^\d{1,3}(\.\d{3})?(,\d{2})? kr\.$`,
			Time:     `^([01]\d|2[0-3])\.[0-5]\d$`,
			URL:      `^https://([a-z]+\.)?example\.(com|org|net|dk)` + moduletest.URLPath + `$`,
			Username: `^[a-z0-9._-]{3,}$`,
			Colors:   []string{"Blå", "Grøn", "Rød"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "kvinde", "m": "mand"},
			Titles:   []string{"dr.", "professor"},
		},
		// Statistics Denmark's table GF15, 2024: 132,403 sole proprietorships, 218,208 private limited companies,
		// 30,750 public limited companies and 11,679 partnerships and limited partnerships, which I/S and K/S split evenly.
		Company: &moduletest.Company{
			Name: regexp.MustCompile(`^\p{Lu}[\p{L}\p{N} &'.-]*[\p{L}\p{N}]( (ApS|A/S|I/S|K/S))?$`),
			Bare: moduletest.LegalForm{Code: "ENK", Path: "enk", Units: 132403},
			Marked: []moduletest.LegalForm{
				{Code: "ApS", Path: "aps", Abbreviation: "ApS", Units: 218208},
				{Code: "A/S", Path: "as", Abbreviation: "A/S", Units: 30750},
				{Code: "I/S", Path: "is", Abbreviation: "I/S", Units: 5840},
				{Code: "K/S", Path: "ks", Abbreviation: "K/S", Units: 5839},
			},
		},
		// Dansk Sprognævn's answer SV00000046 gives 2.10.2003 and advises against 02.10.2003.
		DateLayout: "2.1.2006",
		EmailFold:  moduletest.LatinFolds,
		Phone: &moduletest.Phone{
			Fixed:         danishFixedPhone,
			OwnSubscriber: true,
		},
		PhoneTables: moduletest.PhoneTables{
			Digits: []string{"phone-fixed-prefix", "phone-mobile-prefix"},
		},
		CallingCode:      "+45",
		Address:          &moduletest.Address{Country: geodk.FS, Largest: "København S"},
		MillionUsernames: true,
		ReservedURLs:     7.0 / 12,
	})
}
