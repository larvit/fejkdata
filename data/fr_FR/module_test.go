package frfr_test

import (
	"regexp"
	"strings"
	"testing"

	frfr "github.com/larvit/fejkdata/data/fr_FR"
	geofr "github.com/larvit/fejkdata/data/geo/FR"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "fr_FR", FS: frfr.FS, Modules: frfr.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Words: map[string]moduletest.WordTable{
			"noun": {
				Form:    "plural",
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"maison": "maisons", "cheval": "chevaux", "pays": "pays", "souris": "souris", "merde": "merdes"},
			},
			"verb": {
				Spelled:      moduletest.LowerWord,
				Holds:        map[string]string{"courir": "", "décourager": "", "branler": ""},
				NotHeadwords: []string{"aimez", "abolisses", "expliquent"},
			},
			"adj": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"grand": ""},
			},
			"adv": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"souvent": "", "bien": "", "peu": ""},
			},
		},
		Months:   []string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
		Weekdays: []string{"lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi", "dimanche"},
		Everyday: &moduletest.Everyday{
			Price:    `^\d{1,3}( \d{3})?,\d{2} €$`,
			Time:     `^([01]\d|2[0-3]):[0-5]\d$`,
			URL:      `^https://([a-z]+\.)?example\.(com|org|net|fr)` + moduletest.URLPath + `$`,
			Username: `^[a-z0-9._-]{3,}$`,
			Colors:   []string{"Bleu", "Vert", "Rouge"},
		},
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Isabelle": "f", "Christine": "f", "Patrick": "m", "Thierry": "m"},
			OfBothSexes: []string{"Camille", "Dominique"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "femme", "m": "homme"},
			Titles:   []string{"Dr", "Pr"},
		},
		// INSEE's Sirene StockUniteLegale of 1 November 2026, the active units by catégorie juridique: 1000, 5499,
		// 5710, 5202, and 5599 with 5699.
		Company: &moduletest.Company{
			Name: regexp.MustCompile(`^\p{L}[\p{L}\p{N} &'.-]*[\p{L}\p{N}]( (SARL|SAS|SNC|SA))?$`),
			Bare: moduletest.LegalForm{Code: "EI", Path: "ei", Units: 7845810},
			Marked: []moduletest.LegalForm{
				{Code: "SARL", Path: "sarl", Abbreviation: "SARL", Units: 2226407},
				{Code: "SAS", Path: "sas", Abbreviation: "SAS", Units: 1839229},
				{Code: "SNC", Path: "snc", Abbreviation: "SNC", Units: 99237},
				{Code: "SA", Path: "sa", Abbreviation: "SA", Units: 68436},
			},
		},
		DateLayout: "02/01/2006",
		EmailFold: strings.NewReplacer("à", "a", "â", "a", "ä", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e",
			"î", "i", "ï", "i", "ô", "o", "ö", "o", "ù", "u", "û", "u", "ü", "u", "ÿ", "y", "æ", "ae", "œ", "oe", "'", "-", " ", "-"),
		Phone: &moduletest.Phone{
			TrunkPrefix: "0",
			Fixed:       frenchFixedPhone,
			AreaTables:  moduletest.TrunkAreaTables,
		},
		PhoneTables: moduletest.PhoneTables{
			Subscriber: map[string]string{"phone-fixed": "phone-fixed-prefix", "phone-mobile": "phone-mobile-prefix"},
			Digits:     []string{"phone-fixed-prefix", "phone-mobile-prefix"},
		},
		CallingCode:    "+33",
		Address:        &moduletest.Address{Country: geofr.FS},
		CountedBearers: true,
		ReservedURLs:   7.0 / 12,
	})
}
