package moduletest

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

func hasCalendar(l Locale) bool { return l.Months != nil && l.Weekdays != nil }

func gendersLastNames(l Locale) bool { return l.Names != nil && l.Names.LastNamesOfOneSex }

func hasEveryday(l Locale) bool { return l.Everyday != nil }

func (l Locale) calendars() map[string][]string {
	return map[string][]string{"month": l.Months, "weekday": l.Weekdays}
}

func (l Locale) usernameTables() NameTables {
	if l.UsernameNames != nil {
		return *l.UsernameNames
	}
	return NameTables{l.FS, l.EmailFold}
}

// slugsBySex reads a name table as the slugs of each sex's names.
func (n NameTables) slugsBySex(t *testing.T, file string) (women, men map[string]bool) {
	t.Helper()
	women, men = map[string]bool{}, map[string]bool{}
	for _, row := range fejktest.TSVRows(t, n.FS, file+".tsv") {
		slugs := women
		if row["sex"] == "m" {
			slugs = men
		}
		slugs[n.slug(row["name"])] = true
	}
	return women, men
}

var everydayTests = []localeTest{
	{"CalendarsNameEveryMonthAndWeekdayByNumber", hasCalendar, func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(3))
		for table, names := range l.calendars() {
			for i, want := range names {
				path := l.Namespace + "." + table + "[" + strconv.Itoa(i+1) + "]"
				t.Run(path, func(t *testing.T) {
					if got := fejktest.Fake(t, f, path); got != want {
						t.Errorf("Fake(%q) = %q, want %q", path, got, want)
					}
				})
			}
		}
	}},
	{"CalendarsDrawEveryMonthAndWeekdayAlone", hasCalendar, func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(3))
		for table, names := range l.calendars() {
			path := l.Namespace + "." + table
			t.Run(path, func(t *testing.T) {
				got := SortedNamesDrawn(fejktest.TallyDraws(2000, func() string { return fejktest.Fake(t, f, path) }))
				want := slices.Clone(names)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					t.Errorf("%s drew %v in 2000 draws, want exactly %v", path, got, want)
				}
			})
		}
	}},
	{"EverydayCategoriesDrawTheirLocalShape", hasEveryday, func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(3))
		e := l.Everyday
		for category, pattern := range map[string]string{"price": e.Price, "time": e.Time, "url": e.URL, "username": e.Username} {
			path, re := l.Namespace+"."+category, regexp.MustCompile(pattern)
			t.Run(path, func(t *testing.T) {
				fejktest.EachDraw(500, func() string { return fejktest.Fake(t, f, path) }, func(got string) {
					if !re.MatchString(got) {
						t.Fatalf("%s drew %q, want a match for %s", path, got, pattern)
					}
				})
			})
		}
	}},
	{"UrlsDrawTheLocalesOwnHostAndPathWords", hasEveryday, func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(3))
		tld := strings.ToLower(l.Namespace[len(l.Namespace)-2:])
		path := l.Namespace + ".url"
		var local, deep int
		fejktest.EachDraw(600, func() string { return fejktest.Fake(t, f, path) }, func(got string) {
			if strings.Contains(got, "example."+tld) {
				local++
			}
			if strings.Count(got, "/") == 4 {
				deep++
			}
		})
		if local == 0 || deep == 0 {
			t.Errorf("%s drew %d hosts under .%s and %d two-segment paths in 600 draws, want some of each", path, local, tld, deep)
		}
	}},
	{"ColorsDrawHexAndTheLocalesOwnNames", hasEveryday, func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(3))
		hex := regexp.MustCompile(`^#[0-9a-f]{6}$`)
		path := l.Namespace + ".color"
		seen := fejktest.TallyDraws(6000, func() string { return fejktest.Fake(t, f, path) })
		var hexes int
		for got, n := range seen {
			if hex.MatchString(got) {
				hexes += n
			}
		}
		if hexes < 2000 || hexes > 5000 {
			t.Errorf("%s drew %d hex colours in 6000 draws, want about two thirds", path, hexes)
		}
		for _, name := range l.Everyday.Colors {
			if seen[name] == 0 {
				t.Errorf("%s drew no %q in 6000 draws; drew %v", path, name, SortedNamesDrawn(seen))
			}
		}
	}},
	{"UsernamesAreDrawnInMoreThanOneShape", hasEveryday, func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(3))
		path := l.Namespace + ".username"
		seen := fejktest.TallyDraws(1000, func() string { return fejktest.Fake(t, f, path) })
		var dotted, digits int
		for got := range seen {
			if strings.ContainsAny(got, "._") {
				dotted++
			}
			if strings.ContainsAny(got, "0123456789") {
				digits++
			}
		}
		if len(seen) < 300 || dotted == 0 || digits == 0 {
			t.Errorf("%s drew %d usernames, %d with a separator and %d with a digit in 1000 draws, want many of each", path, len(seen), dotted, digits)
		}
	}},
	{"UsernameHoldsNamesFromTheTablesInTwoInFive", ships("username"), func(t *testing.T, l Locale) {
		trailingDigits := regexp.MustCompile(`\d+$`)
		tables := l.usernameTables()
		firsts, lasts := tables.slugs(t, "first-name"), tables.slugs(t, "last-name")
		stripListedWords(t, l.FS, "username.json", tables.Fold, firsts)
		stripListedWords(t, l.FS, "username.json", tables.Fold, lasts)
		f := l.Generator(t, fejkdata.WithSeed(9))
		var named, separated, numbered int
		fejktest.EachDraw(5000, func() string { return fejktest.Fake(t, f, l.Namespace+".username") }, func(got string) {
			stem := trailingDigits.ReplaceAllString(got, "")
			last := lastNameInEmail(stem, firsts, lasts)
			if last == "" {
				return
			}
			named++
			if stem != got {
				numbered++
			}
			if first := strings.TrimSuffix(stem, last); strings.HasSuffix(first, ".") || strings.HasSuffix(first, "_") {
				separated++
			}
		})
		// The name entry weighs 2 of the 5, less the few names the test's fold leaves unmatched.
		if named < 5000/3 {
			t.Errorf("%s.username held a first and a last name of the tables in %d of 5000 draws, want about 2000", l.Namespace, named)
		}
		if separated < named/4 || numbered < named/2 {
			t.Errorf("%s.username drew %d names, %d with a separator and %d with a number, want many of each", l.Namespace, named, separated, numbered)
		}
	}},
	{"UsernamesBearALastNameOfTheFirstNamesGender", gendersLastNames, func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(3))
		tables := l.usernameTables()
		womenFirsts, menFirsts := tables.slugsBySex(t, "first-name")
		womenLasts, menLasts := tables.slugsBySex(t, "last-name")
		// A first name of both sexes, or a word the file spells out itself, doesn't tell the sex.
		for name := range womenFirsts {
			if menFirsts[name] {
				delete(womenFirsts, name)
				delete(menFirsts, name)
			}
		}
		stripListedWords(t, l.FS, "username.json", l.EmailFold, womenFirsts)
		stripListedWords(t, l.FS, "username.json", l.EmailFold, menFirsts)
		var women, men int
		fejktest.EachDraw(4000, func() string { return fejktest.Fake(t, f, l.Namespace+".username") }, func(got string) {
			parts := strings.FieldsFunc(strings.TrimRight(got, "0123456789"), func(r rune) bool { return r == '.' || r == '_' })
			if len(parts) != 2 || !womenLasts[parts[1]] && !menLasts[parts[1]] {
				return
			}
			switch first, last := parts[0], parts[1]; {
			case womenFirsts[first]:
				women++
				if !womenLasts[last] {
					t.Fatalf("%s drew %q, a woman's first name with no woman's last name", l.Namespace, got)
				}
			case menFirsts[first]:
				men++
				if !menLasts[last] {
					t.Fatalf("%s drew %q, a man's first name with no man's last name", l.Namespace, got)
				}
			}
		})
		if women < 100 || men < 100 {
			t.Errorf("%s drew %d usernames of a woman's name and %d of a man's in 4000 draws, want many of each", l.Namespace, women, men)
		}
	}},
}
