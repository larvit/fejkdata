package data_test

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

func hasCalendar(l shippedLocale) bool { return l.months != nil && l.weekdays != nil }

func hasEveryday(l shippedLocale) bool { return l.everyday != nil }

func (l shippedLocale) calendars() map[string][]string {
	return map[string][]string{"month": l.months, "weekday": l.weekdays}
}

func TestShippedCalendarsNameEveryMonthAndWeekdayByNumber(t *testing.T) {
	f := shipped(t, fejkdata.WithSeed(3))
	eachLocale(t, hasCalendar, func(t *testing.T, l shippedLocale) {
		for table, names := range l.calendars() {
			for i, want := range names {
				path := l.name + "." + table + "[" + strconv.Itoa(i+1) + "]"
				t.Run(path, func(t *testing.T) {
					if got := fejktest.Fake(t, f, path); got != want {
						t.Errorf("Fake(%q) = %q, want %q", path, got, want)
					}
				})
			}
		}
	})
}

func TestShippedCalendarsDrawEveryMonthAndWeekdayAlone(t *testing.T) {
	f := shipped(t, fejkdata.WithSeed(3))
	eachLocale(t, hasCalendar, func(t *testing.T, l shippedLocale) {
		for table, names := range l.calendars() {
			path := l.name + "." + table
			t.Run(path, func(t *testing.T) {
				got := sortedNamesDrawn(fejktest.TallyDraws(2000, func() string { return fejktest.Fake(t, f, path) }))
				want := slices.Clone(names)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					t.Errorf("%s drew %v in 2000 draws, want exactly %v", path, got, want)
				}
			})
		}
	})
}

func TestShippedEverydayCategoriesDrawTheirLocalShape(t *testing.T) {
	f := shipped(t, fejkdata.WithSeed(3))
	eachLocale(t, hasEveryday, func(t *testing.T, l shippedLocale) {
		e := l.everyday
		for category, pattern := range map[string]string{"price": e.price, "time": e.time, "url": e.url, "username": e.username} {
			path, re := l.name+"."+category, regexp.MustCompile(pattern)
			t.Run(path, func(t *testing.T) {
				fejktest.EachDraw(500, func() string { return fejktest.Fake(t, f, path) }, func(got string) {
					if !re.MatchString(got) {
						t.Fatalf("%s drew %q, want a match for %s", path, got, pattern)
					}
				})
			})
		}
	})
}

func TestShippedUrlsDrawTheLocalesOwnHostAndPathWords(t *testing.T) {
	f := shipped(t, fejkdata.WithSeed(3))
	eachLocale(t, hasEveryday, func(t *testing.T, l shippedLocale) {
		tld := strings.ToLower(l.name[len(l.name)-2:])
		path := l.name + ".url"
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
	})
}

func TestShippedColorsDrawHexAndTheLocalesOwnNames(t *testing.T) {
	f := shipped(t, fejkdata.WithSeed(3))
	hex := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	eachLocale(t, hasEveryday, func(t *testing.T, l shippedLocale) {
		path := l.name + ".color"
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
		for _, name := range l.everyday.colors {
			if seen[name] == 0 {
				t.Errorf("%s drew no %q in 6000 draws; drew %v", path, name, sortedNamesDrawn(seen))
			}
		}
	})
}

func TestShippedUsernamesAreDrawnInMoreThanOneShape(t *testing.T) {
	f := shipped(t, fejkdata.WithSeed(3))
	eachLocale(t, hasEveryday, func(t *testing.T, l shippedLocale) {
		path := l.name + ".username"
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
	})
}

// usernameTables gives the locale whose name tables l's username reads, with the fold that slugs their names, which it
// adds for en_US, nn_NO and sv_SE, as they set no emailFold.
func usernameTables(l shippedLocale) shippedLocale {
	switch l.name {
	case "en_US":
		l.emailFold = strings.NewReplacer()
	case "nn_NO":
		l.name, l.emailFold = "nb_NO", latinFolds
	case "sv_SE":
		l.emailFold = strings.NewReplacer("ä", "a", "ö", "o", "å", "a", "é", "e")
	}
	return l
}

func TestLocaleUsernameHoldsNamesFromTheTablesInTwoInFive(t *testing.T) {
	trailingDigits := regexp.MustCompile(`\d+$`)
	eachLocale(t, ships(t, "username"), func(t *testing.T, l shippedLocale) {
		tables := usernameTables(l)
		firsts, lasts := nameSlugs(t, tables, "first-name"), nameSlugs(t, tables, "last-name")
		stripListedWords(t, l.name+"/username.json", tables.emailFold, firsts)
		stripListedWords(t, l.name+"/username.json", tables.emailFold, lasts)
		f := shipped(t, fejkdata.WithSeed(9))
		var named, separated, numbered int
		fejktest.EachDraw(5000, func() string { return fejktest.Fake(t, f, l.name+".username") }, func(got string) {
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
			t.Errorf("%s.username held a first and a last name of the tables in %d of 5000 draws, want about 2000", l.name, named)
		}
		if separated < named/4 || numbered < named/2 {
			t.Errorf("%s.username drew %d names, %d with a separator and %d with a number, want many of each", l.name, named, separated, numbered)
		}
	})
}

// slugsBySex reads a locale's name table as the slugs of each sex's names.
func slugsBySex(t *testing.T, l shippedLocale, file string) (women, men map[string]bool) {
	t.Helper()
	women, men = map[string]bool{}, map[string]bool{}
	for _, row := range fejktest.TSVRows(t, l.name+"/"+file+".tsv") {
		slugs := women
		if row["sex"] == "m" {
			slugs = men
		}
		slugs[strings.ReplaceAll(l.emailFold.Replace(strings.ToLower(row["name"])), " ", "-")] = true
	}
	return women, men
}

func TestLithuanianAndLatvianUsernamesBearALastNameOfTheFirstNamesGender(t *testing.T) {
	f := shipped(t, fejkdata.WithSeed(3))
	eachLocale(t, func(l shippedLocale) bool { return l.name == "lt_LT" || l.name == "lv_LV" }, func(t *testing.T, l shippedLocale) {
		womenFirsts, menFirsts := slugsBySex(t, l, "first-name")
		womenLasts, menLasts := slugsBySex(t, l, "last-name")
		// A first name of both sexes, or a word the file spells out itself, doesn't tell the sex.
		for name := range womenFirsts {
			if menFirsts[name] {
				delete(womenFirsts, name)
				delete(menFirsts, name)
			}
		}
		stripListedWords(t, l.name+"/username.json", l.emailFold, womenFirsts)
		stripListedWords(t, l.name+"/username.json", l.emailFold, menFirsts)
		var women, men int
		fejktest.EachDraw(4000, func() string { return fejktest.Fake(t, f, l.name+".username") }, func(got string) {
			parts := strings.FieldsFunc(strings.TrimRight(got, "0123456789"), func(r rune) bool { return r == '.' || r == '_' })
			if len(parts) != 2 || !womenLasts[parts[1]] && !menLasts[parts[1]] {
				return
			}
			switch first, last := parts[0], parts[1]; {
			case womenFirsts[first]:
				women++
				if !womenLasts[last] {
					t.Fatalf("%s drew %q, a woman's first name with no woman's last name", l.name, got)
				}
			case menFirsts[first]:
				men++
				if !menLasts[last] {
					t.Fatalf("%s drew %q, a man's first name with no man's last name", l.name, got)
				}
			}
		})
		if women < 100 || men < 100 {
			t.Errorf("%s drew %d usernames of a woman's name and %d of a man's in 4000 draws, want many of each", l.name, women, men)
		}
	})
}
