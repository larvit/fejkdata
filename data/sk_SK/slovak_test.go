package sksk_test

import (
	"testing"

	sksk "github.com/larvit/fejkdata/data/sk_SK"
	"github.com/larvit/fejkdata/internal/moduletest"
)

func TestSlovakPersonBearsALastNameOfItsSex(t *testing.T) {
	last := moduletest.NameCounts(t, sksk.FS, "last-name")
	bySex := map[string]string{"žena": "f", "muž": "m"}
	module.EachPerson(t, func(p moduletest.DrawnPerson) {
		if last[bySex[p.Sex]][p.Last] == 0 {
			t.Fatalf("%q: %q is not a last name shipped for the sex %q", p.Raw, p.Last, p.Sex)
		}
	})
}

func TestSlovakWomenBearTheFeminineFormOfALastName(t *testing.T) {
	last := moduletest.NameCounts(t, sksk.FS, "last-name")
	for _, c := range []struct{ sex, name string }{{"f", "Kováčová"}, {"m", "Kováč"}, {"f", "Horváthová"}, {"m", "Horváth"}} {
		if last[c.sex][c.name] == 0 {
			t.Errorf("last-name.tsv has no %q of sex %q", c.name, c.sex)
		}
	}
}
