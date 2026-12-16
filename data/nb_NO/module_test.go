package nbno_test

import (
	"regexp"
	"testing"

	geono "github.com/larvit/fejkdata/data/geo/NO"
	nbno "github.com/larvit/fejkdata/data/nb_NO"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "nb_NO", FS: nbno.FS, Modules: nbno.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Kari": "f", "Nora": "f", "Ola": "m", "Jakob": "m"},
			OfBothSexes: []string{"Kim"},
		},
		Words: map[string]moduletest.WordTable{
			"noun": {
				Form:      "definite",
				Spelled:   moduletest.LowerWord,
				Holds:     map[string]string{"hus": "huset", "jente": "jenta"},
				RudeWords: []string{"helvete"},
			},
			"verb": {
				Form:    "present",
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"løpe": "løper", "avslå": "avslår"},
			},
			"adj": {
				Form:         "definite",
				Spelled:      moduletest.LowerWord,
				Holds:        map[string]string{"stor": "store"},
				NotHeadwords: []string{"dumma"},
			},
			"adv": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"ofte": ""},
			},
		},
		Months:   []string{"januar", "februar", "mars", "april", "mai", "juni", "juli", "august", "september", "oktober", "november", "desember"},
		Weekdays: []string{"mandag", "tirsdag", "onsdag", "torsdag", "fredag", "lørdag", "søndag"},
		Everyday: &moduletest.Everyday{
			Price:    `^\d{1,3}( \d{3})?(,\d{2})? kr$`,
			Time:     `^([01]\d|2[0-3]):[0-5]\d$`,
			URL:      `^https://([a-z]+\.)?example\.(com|org|net|no)` + moduletest.URLPath + `$`,
			Username: `^[a-z0-9._-]{3,}$`,
			Colors:   []string{"Blå", "Grønn", "Rød"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "kvinne", "m": "mann"},
			Titles:   []string{"dr.", "professor"},
		},
		// The active units of each form in Enhetsregisteret on 2026-10-22, leaving out the bankrupt, those being
		// wound up and those forcibly dissolved.
		Company: &moduletest.Company{
			Name: regexp.MustCompile(`^\p{Lu}[\p{L}\p{N} &'-]*[\p{L}\p{N}]$`),
			Bare: moduletest.LegalForm{Code: "ENK", Path: "enk", Units: 465166},
			Marked: []moduletest.LegalForm{
				{Code: "AS", Path: "as", Abbreviation: "AS", Units: 423370},
				{Code: "DA", Path: "da", Abbreviation: "DA", Units: 9105},
				{Code: "SA", Path: "sa", Abbreviation: "SA", Units: 6761},
				{Code: "ANS", Path: "ans", Abbreviation: "ANS", Units: 6214},
				{Code: "ASA", Path: "asa", Abbreviation: "ASA", Units: 205},
				{Code: "KS", Path: "ks", Abbreviation: "KS", Units: 105},
			},
		},
		DateLayout: "02.01.2006",
		EmailFold:  moduletest.LatinFolds,
		Phone: &moduletest.Phone{
			Fixed:         norwegianFixedPhone,
			OwnSubscriber: true,
		},
		PhoneTables: moduletest.PhoneTables{
			Digits: []string{"phone-fixed-prefix", "phone-mobile-prefix"},
		},
		CallingCode:  "+47",
		Address:      &moduletest.Address{Country: geono.FS, Largest: "Oslo"},
		ReservedURLs: 7.0 / 12,
	})
}
