package lvlv_test

import (
	"regexp"
	"strings"
	"testing"

	geolv "github.com/larvit/fejkdata/data/geo/LV"
	lvlv "github.com/larvit/fejkdata/data/lv_LV"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "lv_LV", FS: lvlv.FS, Modules: lvlv.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Words: map[string]moduletest.WordTable{
			"noun": {
				Form:         "plural",
				Spelled:      moduletest.LowerWord,
				Holds:        map[string]string{"māja": "mājas", "vīrs": "vīri"},
				NotHeadwords: []string{"abanācija"},
			},
			"verb": {
				Spelled:      moduletest.LowerWord,
				Holds:        map[string]string{"skriet": ""},
				NotHeadwords: []string{"pamācošs", "rakstāms"},
			},
			"adj": {
				Spelled:      moduletest.LowerWord,
				Holds:        map[string]string{"liels": ""},
				NotHeadwords: []string{"abejāds"},
			},
			"adv": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"bieži": ""},
			},
		},
		Months:   []string{"janvāris", "februāris", "marts", "aprīlis", "maijs", "jūnijs", "jūlijs", "augusts", "septembris", "oktobris", "novembris", "decembris"},
		Weekdays: []string{"Pirmdiena", "Otrdiena", "Trešdiena", "Ceturtdiena", "Piektdiena", "Sestdiena", "Svētdiena"},
		Everyday: &moduletest.Everyday{
			Price:    `^\d{1,3}( \d{3})?,\d{2} €$`,
			Time:     `^([01]\d|2[0-3]):[0-5]\d$`,
			URL:      `^https://([a-z]+\.)?example\.(com|org|net|lv)` + moduletest.URLPath + `$`,
			Username: `^[a-z0-9._-]{3,}$`,
			Colors:   []string{"Zila", "Zaļa", "Sarkana"},
		},
		Names: &moduletest.Names{
			OfOneSex:          map[string]string{"Anna": "f", "Līga": "f", "Jānis": "m", "Mārtiņš": "m"},
			LastNamesOfOneSex: true,
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "sieviete", "m": "vīrietis"},
			Titles:   []string{"Dr.", "prof."},
		},
		// The Register of Enterprises' open data of 19 November 2026, the merchants of the Commercial Register
		// with no termination date, by type: SIA, IK, AS, PS and KS. Most names quote the rest after the form, as `SIA "Alfa"`.
		Company: &moduletest.Company{
			Name: regexp.MustCompile(`^["\p{Lu}][\p{L}\p{N} &'".-]*[\p{L}\p{N}"]$`),
			Marked: []moduletest.LegalForm{
				{Code: "SIA", Path: "sia", Abbreviation: "SIA", Units: 140485},
				{Code: "IK", Path: "ik", Abbreviation: "IK", Units: 12146},
				{Code: "AS", Path: "as", Abbreviation: "AS", Units: 765},
				{Code: "PS", Path: "ps", Abbreviation: "PS", Units: 535},
				{Code: "KS", Path: "ks", Abbreviation: "KS", Units: 166},
			},
		},
		CompanyFormOpens: true,
		DateLayout:       "02.01.2006",
		EmailFold:        strings.NewReplacer("ā", "a", "č", "c", "ē", "e", "ģ", "g", "ī", "i", "ķ", "k", "ļ", "l", "ņ", "n", "š", "s", "ū", "u", "ž", "z"),
		Phone: &moduletest.Phone{
			Fixed: latvianFixedPhone,
		},
		CallingCode:      "+371",
		Address:          &moduletest.Address{Country: geolv.FS},
		MillionUsernames: true,
		ReservedURLs:     7.0 / 12,
	})
}
