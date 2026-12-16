package svse_test

import (
	"strings"
	"testing"

	geose "github.com/larvit/fejkdata/data/geo/SE"
	svse "github.com/larvit/fejkdata/data/sv_SE"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "sv_SE", FS: svse.FS, Modules: svse.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Eva": "f", "Lena": "f", "Lars": "m", "Anders": "m"},
			OfBothSexes: []string{"Kim"},
		},
		Words: map[string]moduletest.WordTable{
			"noun": {
				Form:    "definite",
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"hus": "huset", "flicka": "flickan"},
			},
			"verb": {
				Form:    "present",
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"springa": "springer"},
			},
			"adj": {
				Form:    "definite",
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"stor": "stora"},
			},
			"adv": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"ofta": ""},
			},
		},
		Months:   []string{"januari", "februari", "mars", "april", "maj", "juni", "juli", "augusti", "september", "oktober", "november", "december"},
		Weekdays: []string{"måndag", "tisdag", "onsdag", "torsdag", "fredag", "lördag", "söndag"},
		Everyday: &moduletest.Everyday{
			Price:    `^\d{1,3}( \d{3})?(,\d{2})? kr$`,
			Time:     `^([01]\d|2[0-3]):[0-5]\d$`,
			URL:      `^https://([a-z]+\.)?example\.(com|org|net|se)` + moduletest.URLPath + `$`,
			Username: `^[a-z0-9._-]{3,}$`,
			Colors:   []string{"Blå", "Grön", "Röd"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "kvinna", "m": "man"},
			Titles:   []string{"dr", "prof"},
		},
		DateLayout: "2006-01-02",
		// swedish_test.go covers its company and phone, and TestShippedDataCategories of package fejkdata its email.
		TestedElsewhere: []string{"company", "email", "phone"},
		PhoneTables: moduletest.PhoneTables{
			Subscriber:   map[string]string{"phone-fixed": "phone-area"},
			LengthChoice: map[string]string{"phone-area": "phone-fixed"},
		},
		CallingCode:      "+46",
		Address:          &moduletest.Address{Country: geose.FS, Largest: "Stockholm"},
		CountedBearers:   true,
		UsernameNames:    &moduletest.NameTables{FS: svse.FS, Fold: strings.NewReplacer("ä", "a", "ö", "o", "å", "a", "é", "e")},
		MillionUsernames: true,
		ReservedURLs:     7.0 / 12,
		ReservedEmails:   4.0 / 13,
	})
}
