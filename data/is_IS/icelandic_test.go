package isis_test

import (
	"strings"
	"testing"

	isis "github.com/larvit/fejkdata/data/is_IS"
	"github.com/larvit/fejkdata/internal/moduletest"
)

func TestIcelandicPublishedFirstNamesKeepStatisticsIcelandsCounts(t *testing.T) {
	first := moduletest.NameCounts(t, isis.FS, "first-name")
	for _, c := range []struct {
		sex, name string
		want      int
	}{
		{"m", "Jón", 5052}, {"m", "Ólafur", 2743}, {"m", "Piotr", 590}, {"m", "Pawel", 486},
		{"f", "Guðrún", 4472}, {"f", "Anna", 4782}, {"f", "Margrét", 2838}, {"f", "Inga", 1050}, {"f", "Rannveig", 457},
	} {
		if got := first[c.sex][c.name]; got != c.want {
			t.Errorf("%q of sex %q weighs %d, want %d", c.name, c.sex, got, c.want)
		}
	}
}

func TestIcelandicFirstNamesHoldTheFirstSpellingOfAGroupAndNoneOfItsVariants(t *testing.T) {
	first := moduletest.NameCounts(t, isis.FS, "first-name")
	for _, c := range []struct{ sex, name string }{{"m", "Olav"}, {"m", "Kristian"}, {"m", "Christian"}, {"m", "Robert"}, {"f", "Margrjet"}, {"f", "Thelma"}, {"f", "Isabel"}} {
		if first[c.sex][c.name] != 0 {
			t.Errorf("first-name.tsv has the variant %q of sex %q, which Statistics Iceland counts under another spelling", c.name, c.sex)
		}
	}
	for _, c := range []struct{ sex, name string }{{"m", "Kristján"}, {"m", "Róbert"}, {"f", "Margrét"}, {"f", "Telma"}, {"f", "Ísabella"}} {
		if first[c.sex][c.name] == 0 {
			t.Errorf("first-name.tsv has no %q of sex %q", c.name, c.sex)
		}
	}
}

func TestIcelandicPublishedNamesAreOneHundredAndOneOfEachSex(t *testing.T) {
	first := moduletest.NameCounts(t, isis.FS, "first-name")
	for sex, want := range map[string]struct{ floor, rows int }{"m": {486, 101}, "f": {457, 101}} {
		var rows int
		for _, n := range first[sex] {
			if n >= want.floor {
				rows++
			}
		}
		if rows != want.rows {
			t.Errorf("%d names of sex %q weigh %d or more, want the %d the tables publish", rows, sex, want.floor, want.rows)
		}
	}
}

func TestIcelandicRecalledFirstNamesWeighByRankBelowTheLastPublishedCount(t *testing.T) {
	first := moduletest.NameCounts(t, isis.FS, "first-name")
	for _, c := range []struct {
		sex, name string
		want      int
	}{
		{"m", "Hjalti", 481}, {"m", "Leifur", 325}, {"m", "Blær", 325},
		{"f", "Gunnhildur", 452}, {"f", "Álfheiður", 305}, {"f", "Blær", 305},
	} {
		if got := first[c.sex][c.name]; got != c.want {
			t.Errorf("%q of sex %q weighs %d, want %d", c.name, c.sex, got, c.want)
		}
	}
}

func TestIcelandicLastNamesWeighByRankAndTheRarerOnesShareTheLastRanksWeight(t *testing.T) {
	last := moduletest.NameCounts(t, isis.FS, "last-name")
	for sex, want := range map[string]map[string]int{
		"m": {"Jónsson": 100000, "Sigurðsson": 70711, "Guðmundsson": 57735, "Gunnarsson": 50000, "Magnússon": 37796, "Árnason": 28868, "Þórðarson": 19245, "Tryggvason": 12910},
		"f": {"Jónsdóttir": 100000, "Sigurðardóttir": 70711, "Guðmundsdóttir": 57735, "Magnúsdóttir": 37796, "Árnadóttir": 28868, "Þórðardóttir": 19245, "Tryggvadóttir": 12910},
	} {
		for name, n := range want {
			if got := last[sex][name]; got != n {
				t.Errorf("%q of sex %q weighs %d, want %d", name, sex, got, n)
			}
		}
	}
}

func TestIcelandicLastNamesAreFatherNamesWithTheEndingOfTheirBearersSex(t *testing.T) {
	last := moduletest.NameCounts(t, isis.FS, "last-name")
	for name := range last["m"] {
		if !strings.HasSuffix(name, "son") {
			t.Errorf("%q of sex m does not end in son", name)
		}
	}
	for name := range last["f"] {
		if !strings.HasSuffix(name, "dóttir") {
			t.Errorf("%q of sex f does not end in dóttir", name)
		}
	}
	for _, c := range []struct{ sex, name string }{{"f", "Jónsson"}, {"m", "Jónsdóttir"}, {"f", "Sigurðsdóttir"}, {"f", "Magnússdóttir"}, {"f", "Sigfússdóttir"}} {
		if last[c.sex][c.name] != 0 {
			t.Errorf("last-name.tsv has %q of sex %q", c.name, c.sex)
		}
	}
}

func TestIcelandicEachFatherNameHasADaughterNameOfTheSameWeight(t *testing.T) {
	last := moduletest.NameCounts(t, isis.FS, "last-name")
	if len(last["m"]) != len(last["f"]) {
		t.Errorf("%d last names of sex m and %d of sex f, want as many", len(last["m"]), len(last["f"]))
	}
	for _, c := range []struct{ son, daughter string }{
		{"Jónsson", "Jónsdóttir"}, {"Sigurðsson", "Sigurðardóttir"}, {"Magnússon", "Magnúsdóttir"}, {"Sigfússon", "Sigfúsdóttir"},
		{"Árnason", "Árnadóttir"}, {"Hjartarson", "Hjartardóttir"}, {"Harðarson", "Harðardóttir"}, {"Karlsson", "Karlsdóttir"},
	} {
		if last["m"][c.son] == 0 || last["m"][c.son] != last["f"][c.daughter] {
			t.Errorf("%q weighs %d and %q weighs %d, want one weight and both shipped", c.son, last["m"][c.son], c.daughter, last["f"][c.daughter])
		}
	}
}

func TestIcelandicPersonBearsALastNameOfItsSex(t *testing.T) {
	last := moduletest.NameCounts(t, isis.FS, "last-name")
	bySex := map[string]string{"kona": "f", "karl": "m"}
	module.EachPerson(t, func(p moduletest.DrawnPerson) {
		if last[bySex[p.Sex]][p.Last] == 0 {
			t.Fatalf("%q: %q is not a last name shipped for the sex %q", p.Raw, p.Last, p.Sex)
		}
	})
}
