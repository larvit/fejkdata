package moduletest

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const rodneCisloDraws = 20000

// RodneCisloAges holds the percentage of a locale's rodné čísla that are of someone in each age band,
// of the people aged 0 to 99.
type RodneCisloAges struct{ Under18, From18To64, From65To99 float64 }

// ProveRodneCislo tests the rodne-cislo of a locale that writes the number as Czechia does.
func ProveRodneCislo(t *testing.T, m Module, ages RodneCisloAges) {
	for _, p := range []struct {
		name  string
		prove func(t *testing.T)
	}{
		{"IsAValidNumberWithASlashAfterItsDate", m.rodneCisloIsValid},
		{"IsOfSomeoneBornInTheLastHundredYearsNotAfterToday", m.rodneCisloIsOfTheLastHundredYears},
		{"FollowsTheAgeBandsOfThePopulation", func(t *testing.T) { m.rodneCisloFollowsTheAgeBands(t, ages) }},
		{"AgreesWithABoundSex", m.rodneCisloAgreesWithABoundSex},
	} {
		t.Run(p.name, p.prove)
	}
}

func (m Module) eachRodneCislo(t *testing.T, check func(got string)) {
	t.Helper()
	f := m.Generator(t)
	fejktest.EachDraw(rodneCisloDraws, func() string { return fejktest.Fake(t, f, m.Namespace+".rodne-cislo") }, check)
}

func (m Module) rodneCisloIsValid(t *testing.T) {
	m.eachRodneCislo(t, func(got string) {
		if !fejktest.ValidRodneCislo(got) {
			t.Fatalf("%q is not a valid rodné číslo", got)
		}
	})
}

// A number of nine digits is of a birth before 1954, and one of ten digits is of 1954 or later, so
// the test reads the century from the length, as python-stdnum's cz.rc does, and takes the month
// without the 50 that marks a woman.
func rodneCisloBirth(t *testing.T, got string) (born time.Time, woman bool) {
	t.Helper()
	yy, _ := strconv.Atoi(got[:2])
	month, _ := strconv.Atoi(got[2:4])
	day, _ := strconv.Atoi(got[4:6])
	year := 1900 + yy
	if len(got) == 11 && yy < 54 {
		year += 100
	}
	born = time.Date(year, time.Month(month%50), day, 0, 0, 0, 0, time.UTC)
	if born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
		t.Fatalf("%q starts with a date of nobody born in the 100 years up to %s", got, fejktest.TestDay.Format("2006-01-02"))
	}
	return born, month > 50
}

func (m Module) rodneCisloIsOfTheLastHundredYears(t *testing.T) {
	m.eachRodneCislo(t, func(got string) { rodneCisloBirth(t, got) })
}

// `born` draws by birth year, so an age here is the difference of years.
func (m Module) rodneCisloFollowsTheAgeBands(t *testing.T, ages RodneCisloAges) {
	var under18, from18To64, from65To99 int
	m.eachRodneCislo(t, func(got string) {
		born, _ := rodneCisloBirth(t, got)
		age := fejktest.TestDay.Year() - born.Year()
		switch {
		case age < 18:
			under18++
		case age < 65:
			from18To64++
		default:
			from65To99++
		}
	})
	for _, band := range []struct {
		name string
		got  int
		want float64
	}{
		{"under 18", under18, ages.Under18},
		{"18 to 64", from18To64, ages.From18To64},
		{"65 to 99", from65To99, ages.From65To99},
	} {
		if share := 100 * float64(band.got) / rodneCisloDraws; share < band.want-1.5 || share > band.want+1.5 {
			t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band.name, share, band.want)
		}
	}
}

func (m Module) rodneCisloAgreesWithABoundSex(t *testing.T) {
	f := m.Generator(t)
	template := "{/" + m.Namespace + ".sex as s}{s.code}|{/" + m.Namespace + ".rodne-cislo.birth as b}{rodnecislo(s.sex-digit.digit,b)}"
	seen := map[string]bool{}
	fejktest.EachDraw(500, func() string { return fejktest.FakeTemplate(t, f, template) }, func(got string) {
		sex, number, _ := strings.Cut(got, "|")
		seen[sex] = true
		if _, woman := rodneCisloBirth(t, number); woman != (sex == "f") || !fejktest.ValidRodneCislo(number) {
			t.Fatalf("%q: want a valid number whose month has 50 added for a woman only", got)
		}
	})
	if !seen["m"] || !seen["f"] {
		t.Errorf("500 numbers drew the sexes %v, want both", seen)
	}
}
