package moduletest

import (
	"regexp"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const fewestNames = 200

var (
	letteredName = regexp.MustCompile(`^(St\. )?('t )?([\pL]')?[\pL]{2,}([ '-]('t )?([\pL]')?[\pL]{2,})*$`)
	otherSex     = map[string]string{"f": "m", "m": "f"}
)

func hasNames(l Locale) bool { return l.Names != nil }

func countsBearers(l Locale) bool { return l.CountedBearers }

func hasPerson(l Locale) bool { return l.Person != nil }

type DrawnPerson struct{ Raw, Sex, Prefix, First, Last, Whole string }

func (m Module) EachPerson(t *testing.T, check func(p DrawnPerson)) {
	t.Helper()
	f := m.Generator(t)
	fejktest.EachDraw(2000, func() string {
		return fejktest.FakeTemplate(t, f, "{/"+m.Namespace+".person as p}{p.sex}|{p.prefix}|{p.first}|{p.last}|{p}")
	}, func(got string) {
		cells := strings.Split(got, "|")
		if len(cells) != 5 {
			t.Fatalf("%q does not hold five cells", got)
		}
		check(DrawnPerson{got, cells[0], cells[1], cells[2], cells[3], cells[4]})
	})
}

var personTests = []localeTest{
	{"FirstNamesHoldTheSexesFAndM", hasNames, func(t *testing.T, l Locale) {
		first := NameCounts(t, l.FS, "first-name")
		if len(first) != 2 || first["f"] == nil || first["m"] == nil {
			t.Errorf("first-name.tsv holds sexes %v, want f and m", first)
		}
	}},
	{"FirstNameOfOneSexIsNoRowUnderTheOther", hasNames, func(t *testing.T, l Locale) {
		first := NameCounts(t, l.FS, "first-name")
		for name, sex := range l.Names.OfOneSex {
			t.Run(name, func(t *testing.T) {
				if first[sex][name] == 0 || first[otherSex[sex]][name] != 0 {
					t.Errorf("%s is not a name of sex %q alone", name, sex)
				}
			})
		}
	}},
	{"FirstNameOfBothSexesIsARowUnderEach", hasNames, func(t *testing.T, l Locale) {
		first := NameCounts(t, l.FS, "first-name")
		for _, name := range l.Names.OfBothSexes {
			t.Run(name, func(t *testing.T) {
				if first["f"][name] == 0 || first["m"][name] == 0 {
					t.Errorf("%s is borne by girls and boys, want a row under each sex", name)
				}
			})
		}
	}},
	{"NameTablesHoldTwoHundredNamesOrMore", hasNames, func(t *testing.T, l Locale) {
		first, last := NameCounts(t, l.FS, "first-name"), LastNameCounts(t, l.FS)
		for what, got := range map[string]map[string]int{"girls": first["f"], "boys": first["m"], "last names": last} {
			t.Run(what, func(t *testing.T) {
				if len(got) < fewestNames {
					t.Errorf("%d names, want %d or more", len(got), fewestNames)
				}
			})
		}
	}},
	{"NamesAreLetters", hasNames, func(t *testing.T, l Locale) {
		for _, file := range []string{"first-name", "last-name"} {
			t.Run(file, func(t *testing.T) {
				for name := range NameColumnSet(t, l.FS, file+".tsv") {
					if !letteredName.MatchString(name) {
						t.Errorf("%s holds %q, which is not a name in letters", file, name)
					}
				}
			})
		}
	}},
	{"PersonHasAFirstNameOfItsSex", hasPerson, func(t *testing.T, l Locale) {
		bySex := NameCounts(t, l.FS, "first-name")
		first := map[string]map[string]int{}
		for sex, word := range l.Person.SexWords {
			first[word] = bySex[sex]
		}
		l.EachPerson(t, func(p DrawnPerson) {
			if first[p.Sex][p.First] == 0 {
				t.Fatalf("%q: %q is not a first name shipped for the sex %q", p.Raw, p.First, p.Sex)
			}
		})
	}},
	{"PersonHasAShippedLastName", hasPerson, func(t *testing.T, l Locale) {
		last := LastNameCounts(t, l.FS)
		l.EachPerson(t, func(p DrawnPerson) {
			if l.Person.TwoLastNames {
				if !isTwoNames(last, p.Last) {
					t.Fatalf("%q: %q is not two shipped last names", p.Raw, p.Last)
				}
			} else if last[p.Last] == 0 {
				t.Fatalf("%q: %q is not a shipped last name", p.Raw, p.Last)
			}
		})
	}},
	{"PersonIsItsPrefixFirstNameAndLastName", hasPerson, func(t *testing.T, l Locale) {
		l.EachPerson(t, func(p DrawnPerson) {
			want := p.Prefix + p.First + " " + p.Last
			if l.Person.LastNameFirst {
				want = p.Prefix + p.Last + " " + p.First
			}
			if p.Whole != want {
				t.Fatalf("%q: the person is not its prefix, first name and last name, in the order its locale writes them", p.Raw)
			}
		})
	}},
	{"PersonMostlyBearsNoTitle", hasPerson, func(t *testing.T, l Locale) {
		prefixes := map[string]int{}
		l.EachPerson(t, func(p DrawnPerson) { prefixes[p.Prefix]++ })
		for _, title := range l.Person.Titles {
			if prefixes[title+" "] == 0 {
				t.Errorf("no person of 2000 bears the title %q", title)
			}
		}
		if prefixes[""] < 1800 || len(prefixes) != len(l.Person.Titles)+1 {
			t.Errorf("prefixes over 2000 persons = %q, want a few of %q beside many with none", prefixes, l.Person.Titles)
		}
	}},
	{"SexAndTitleAreSelectable", hasPerson, func(t *testing.T, l Locale) {
		f := l.Generator(t)
		want := map[string]string{}
		for sex, word := range l.Person.SexWords {
			want["{/"+l.Namespace+".sex["+sex+"]}"] = word
		}
		for _, title := range l.Person.Titles {
			want["{/"+l.Namespace+".title["+title+"]}"] = title
		}
		for tmpl, want := range want {
			t.Run(tmpl, func(t *testing.T) {
				if got, _, err := f.FakeTemplate(tmpl); err != nil || got != want {
					t.Errorf("FakeTemplate(%q) = %q, %v, want %q", tmpl, got, err, want)
				}
			})
		}
	}},
	{"NameTablesOfCountedBearersHoldNoNameUnderFiveBearers", countsBearers, func(t *testing.T, l Locale) {
		for _, file := range []string{"first-name", "last-name"} {
			for sex, names := range NameCounts(t, l.FS, file) {
				for name, n := range names {
					if n < 5 {
						t.Errorf("%s %q of sex %q is borne by %d, want at least 5", file, name, sex, n)
					}
				}
			}
		}
	}},
	{"NameTablesOfCountedBearersHoldUnder60000RowsEach", countsBearers, func(t *testing.T, l Locale) {
		for _, file := range []string{"first-name", "last-name"} {
			var rows int
			for _, names := range NameCounts(t, l.FS, file) {
				rows += len(names)
			}
			if rows > 60000 {
				t.Errorf("%s holds %d rows, want 60,000 or fewer so a person's two tables load in under 100 ms", file, rows)
			}
		}
	}},
}

// isTwoNames reports whether last is two names of the table with a space between them. Either name
// may itself contain a space.
func isTwoNames(table map[string]int, last string) bool {
	for i, r := range last {
		if r == ' ' && table[last[:i]] > 0 && table[last[i+1:]] > 0 {
			return true
		}
	}
	return false
}
