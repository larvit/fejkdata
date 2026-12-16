package data_test

import "testing"

func TestSlovakPersonBearsALastNameOfItsSex(t *testing.T) {
	last := nameCounts(t, "sk_SK", "last-name")
	bySex := map[string]string{"žena": "f", "muž": "m"}
	eachPerson(t, "sk_SK", func(p drawnPerson) {
		if last[bySex[p.sex]][p.last] == 0 {
			t.Fatalf("%q: %q is not a last name shipped for the sex %q", p.raw, p.last, p.sex)
		}
	})
}

func TestSlovakWomenBearTheFeminineFormOfALastName(t *testing.T) {
	last := nameCounts(t, "sk_SK", "last-name")
	for _, c := range []struct{ sex, name string }{{"f", "Kováčová"}, {"m", "Kováč"}, {"f", "Horváthová"}, {"m", "Horváth"}} {
		if last[c.sex][c.name] == 0 {
			t.Errorf("last-name.tsv has no %q of sex %q", c.name, c.sex)
		}
	}
}
