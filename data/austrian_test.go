package data_test

import (
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// The sums of the counts that Statistik Austria's open data OGDEXT_VORNAMEN_1 publishes for the
// births of 2010 to 2025, its district rows added up for the name and sex.
var statistikAustriaCounts = map[string]map[string]int{
	"f": {"Anna": 12431, "Emma": 10772, "Noa": 93, "Zoe": 1625, "Müge": 2},
	"m": {"Lukas": 11177, "Noah": 8270, "Noa": 246, "Mohammed": 376, "Jan": 2651, "Johannes-Nepomuk": 1},
}

func TestAustrianFirstNamesAreStatistikAustriasCounts(t *testing.T) {
	first := nameCounts(t, "de_AT", "first-name")
	if len(first) != 2 {
		t.Fatalf("first-name.tsv holds sexes %v, want f and m", first)
	}
	for sex, names := range statistikAustriaCounts {
		for name, want := range names {
			t.Run(sex+"/"+name, func(t *testing.T) {
				if got := first[sex][name]; got != want {
					t.Errorf("%q of sex %q is borne by %d, want Statistik Austria's %d", name, sex, got, want)
				}
			})
		}
	}
}

func TestAustrianFirstNamesLeaveOutAChildOfTheYearsBefore2010(t *testing.T) {
	first := nameCounts(t, "de_AT", "first-name")
	for _, c := range []struct{ sex, name string }{{"m", "Hans-Jürgen"}, {"f", "Gertrude"}, {"f", "Ingeborg"}, {"m", "Ingomar"}} {
		if got := first[c.sex][c.name]; got != 0 {
			t.Errorf("%q of sex %q weighs %d, want no row: it is published only for births before 2010", c.name, c.sex, got)
		}
	}
}

func TestAustrianLastNamesWeighOneHundredThousandOverTheRootOfTheirRank(t *testing.T) {
	last := nameCounts(t, "de_AT", "last-name")[""]
	for name, want := range map[string]int{"Gruber": 100000, "Huber": 70711, "Bauer": 57735, "Müller": 44721, "Obermayr": 10000, "Aichinger": 10000} {
		t.Run(name, func(t *testing.T) {
			if got := last[name]; got != want {
				t.Errorf("%q weighs %d, want %d: 100000 over the square root of rank 1, 2, 3, 5 and 100, and the rarer names the 100th's", name, got, want)
			}
		})
	}
}

func TestAustrianFirstNamesFollowTheirCounts(t *testing.T) {
	f := shipped(t, fejkdata.WithSeed(5))
	seen := fejktest.TallyDraws(20000, func() string { return fejktest.FakeTemplate(t, f, "{/de_AT.sex[m].first-name}") })
	if seen["Lukas"] < 2*seen["Jan"] || seen["Jan"] == 0 {
		t.Errorf("Lukas and Jan drawn %d and %d times in 20000, want Lukas about 4 times Jan, as 11177 is to 2651", seen["Lukas"], seen["Jan"])
	}
}

func TestAustrianFirstNameUnderItsSexReadsItsCount(t *testing.T) {
	f := shipped(t)
	if got := fejktest.FakeTemplate(t, f, "{/de_AT.sex[m].first-name[Lukas].count}"); got != "11177" {
		t.Errorf("Lukas under the sex m has the count %q, want Statistik Austria's 11177", got)
	}
}

func TestAustrianTitlesAreThoseAustriansWrite(t *testing.T) {
	f := shipped(t)
	titles := map[string]bool{}
	for i := 0; i < 400; i++ {
		titles[fejktest.FakeTemplate(t, f, "{/de_AT.title.name}")] = true
	}
	for _, want := range []string{"Dr.", "Mag.", "Ing.", "Dipl.-Ing.", "Prof."} {
		if !titles[want] {
			t.Errorf("400 draws of de_AT.title.name held no %q", want)
		}
	}
}
