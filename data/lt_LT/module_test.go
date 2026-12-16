package ltlt_test

import (
	"regexp"
	"strings"
	"testing"

	geolt "github.com/larvit/fejkdata/data/geo/LT"
	ltlt "github.com/larvit/fejkdata/data/lt_LT"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "lt_LT", FS: ltlt.FS, Modules: ltlt.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		// The English Wiktionary lists about 4,200 Lithuanian nouns, and about 3,400 of them have a plural.
		FewestNouns: 3000,
		Words: map[string]moduletest.WordTable{
			"noun": {
				Form:         "plural",
				Spelled:      moduletest.LowerWord,
				Holds:        map[string]string{"mama": "mamos", "vyras": "vyrai"},
				NotHeadwords: []string{"namų"},
			},
			"verb": {
				Spelled:      moduletest.LowerWord,
				Holds:        map[string]string{"bėgti": ""},
				NotHeadwords: []string{"bėgdamas"},
			},
			"adj": {
				Spelled:      moduletest.LowerWord,
				Holds:        map[string]string{"didelis": ""},
				NotHeadwords: []string{"didelio"},
			},
			"adv": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"dažnai": ""},
			},
		},
		Months:   []string{"sausis", "vasaris", "kovas", "balandis", "gegužė", "birželis", "liepa", "rugpjūtis", "rugsėjis", "spalis", "lapkritis", "gruodis"},
		Weekdays: []string{"pirmadienis", "antradienis", "trečiadienis", "ketvirtadienis", "penktadienis", "šeštadienis", "sekmadienis"},
		Everyday: &moduletest.Everyday{
			Price:    `^\d{1,3}( \d{3})?,\d{2} €$`,
			Time:     `^([01]\d|2[0-3]):[0-5]\d$`,
			URL:      `^https://([a-z]+\.)?example\.(com|org|net|lt)` + moduletest.URLPath + `$`,
			Username: `^[a-z0-9._-]{3,}$`,
			Colors:   []string{"Mėlyna", "Žalia", "Raudona"},
		},
		Names: &moduletest.Names{
			OfOneSex:          map[string]string{"Ona": "f", "Danutė": "f", "Jonas": "m", "Kęstutis": "m"},
			LastNamesOfOneSex: true,
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "moteris", "m": "vyras"},
			Titles:   []string{"dr.", "prof."},
		},
		// The Centre of Registers' open data of 19 November 2026, the legal entities in the Register of Legal Entities
		// of four forms: UAB, MB, AB and ŽŪB. A name may place its form before or after it, quoted or not, as `UAB "Alfa"` does.
		Company: &moduletest.Company{
			Name: regexp.MustCompile(`^["\p{Lu}][\p{L}\p{N} &'".-]*[\p{L}\p{N}"]$`),
			Marked: []moduletest.LegalForm{
				{Code: "UAB", Path: "uab", Abbreviation: "UAB", Units: 102461},
				{Code: "MB", Path: "mb", Abbreviation: "MB", Units: 75713},
				{Code: "AB", Path: "ab", Abbreviation: "AB", Units: 226},
				{Code: "ŽŪB", Path: "zub", Abbreviation: "ŽŪB", Units: 452},
			},
		},
		CompanyFormOpens: true,
		DateLayout:       "2006-01-02",
		EmailFold:        strings.NewReplacer("ą", "a", "č", "c", "ę", "e", "ė", "e", "į", "i", "š", "s", "ų", "u", "ū", "u", "ž", "z"),
		Phone: &moduletest.Phone{
			TrunkPrefix: "0 ",
			Fixed:       lithuanianFixedPhone,
			AreaTables:  moduletest.TrunkAreaTables,
		},
		PhoneTables: moduletest.PhoneTables{
			Subscriber:   map[string]string{"phone-fixed": "phone-fixed-prefix", "phone-mobile": "phone-mobile-prefix"},
			LengthChoice: map[string]string{"phone-fixed-prefix": "phone-fixed"},
		},
		CallingCode:      "+370",
		Address:          &moduletest.Address{Country: geolt.FS},
		MillionUsernames: true,
		ReservedURLs:     7.0 / 12,
	})
}
