package moduletest

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

const reservedDraws = 6000

var exampleEmail = regexp.MustCompile(`^[a-z0-9]+([._-][a-z0-9]+)*@([a-z0-9-]+\.)*example\.(com|org|net)$`)

var reservedHost = regexp.MustCompile(`^https://([a-z]+\.)?example\.(com|org|net)` + URLPath + `$`)

func hasEmail(l Locale) bool { return l.EmailFold != nil }

// NameTables is where a locale's first-name and last-name tables lie, with the fold that turns
// their names, in lower case, into the ASCII its emails and usernames hold.
type NameTables struct {
	FS   fs.FS
	Fold *strings.Replacer
}

func (n NameTables) slug(name string) string {
	return strings.ReplaceAll(n.Fold.Replace(strings.ToLower(name)), " ", "-")
}

func (n NameTables) slugs(t *testing.T, file string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for name := range NameColumnSet(t, n.FS, file+".tsv") {
		out[n.slug(name)] = true
	}
	return out
}

// stripListedWords drops from names every word the file spells out itself, since a form built of such words,
// "malin" and "renard" in a playful address, does not draw a name from the table.
func stripListedWords(t *testing.T, fsys fs.FS, file string, fold *strings.Replacer, names map[string]bool) {
	t.Helper()
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case string:
			delete(names, fold.Replace(strings.ToLower(v)))
		case []any:
			for _, e := range v {
				walk(e)
			}
		case map[string]any:
			for _, e := range v {
				walk(e)
			}
		}
	}
	walk(ReadJSON[any](t, fsys, file))
}

// lastNameInEmail returns the last name an address's local part spells after a first name, or "".
func lastNameInEmail(local string, firsts, lasts map[string]bool) string {
	for cut := 1; cut < len(local); cut++ {
		right := strings.TrimLeft(local[cut:], "._-")
		if firsts[strings.TrimRight(local[:cut], "._-")] && lasts[right] {
			return right
		}
	}
	return ""
}

func assertReservedShare(t *testing.T, l Locale, category string, reserved *regexp.Regexp, want float64) {
	t.Helper()
	f, path := l.Generator(t, fejkdata.WithSeed(4)), l.Namespace+"."+category
	var drawn int
	fejktest.EachDraw(reservedDraws, func() string { return fejktest.Fake(t, f, path) }, func(got string) {
		if reserved.MatchString(got) {
			drawn++
		}
	})
	AssertShare(t, path+" at example.com, example.org or example.net", drawn, reservedDraws, want)
}

var emailTests = []localeTest{
	{"EmailIsAsciiAtADomainNobodyCanRegister", hasEmail, func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(4))
		fejktest.EachDraw(500, func() string { return fejktest.Fake(t, f, l.Namespace+".email") }, func(got string) {
			if !exampleEmail.MatchString(got) {
				t.Fatalf("email %q is not lower-case ASCII at example.com, example.org or example.net", got)
			}
		})
	}},
	{"EmailsAreMostlyDistinct", hasEmail, func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(4))
		seen := fejktest.TallyDraws(5000, func() string { return fejktest.Fake(t, f, l.Namespace+".email") })
		if len(seen) < 4000 {
			t.Errorf("5000 emails drew %d distinct, want 4000 or more", len(seen))
		}
	}},
	{"EmailHoldsAFirstAndALastNameInHalfItsAddresses", hasEmail, func(t *testing.T, l Locale) {
		trailingDigits := regexp.MustCompile(`\d+$`)
		tables := NameTables{l.FS, l.EmailFold}
		firsts, lasts := tables.slugs(t, "first-name"), tables.slugs(t, "last-name")
		stripListedWords(t, l.FS, "email.json", l.EmailFold, firsts)
		stripListedWords(t, l.FS, "email.json", l.EmailFold, lasts)
		f := l.Generator(t, fejkdata.WithSeed(9))
		seen := fejktest.TallyDraws(5000, func() string {
			local, _, _ := strings.Cut(fejktest.Fake(t, f, l.Namespace+".email"), "@")
			return lastNameInEmail(trailingDigits.ReplaceAllString(local, ""), firsts, lasts)
		})
		named := 5000 - seen[""]
		delete(seen, "")
		AssertShare(t, "addresses holding a first and a last name", named, 5000, 0.5)
		if len(seen) < 40 {
			t.Errorf("5000 emails held %d distinct last names, want 40 or more", len(seen))
		}
	}},
	{"EmailHasAReservedPathThatDrawsOnlyDomainsNobodyCanRegister", ships("email"), func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(4))
		fejktest.EachDraw(500, func() string { return fejktest.Fake(t, f, l.Namespace+".email.reserved") }, func(got string) {
			if !exampleEmail.MatchString(got) {
				t.Fatalf("%s.email.reserved drew %q, want lower-case ASCII at example.com, example.org or example.net", l.Namespace, got)
			}
		})
	}},
	{"URLHasAReservedPathThatDrawsOnlyDomainsNobodyCanRegister", ships("url"), func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(4))
		fejktest.EachDraw(500, func() string { return fejktest.Fake(t, f, l.Namespace+".url.reserved") }, func(got string) {
			if !reservedHost.MatchString(got) {
				t.Fatalf("%s.url.reserved drew %q, want a host at example.com, example.org or example.net", l.Namespace, got)
			}
		})
	}},
	{"URLKeepsItsMixOfReservedAndRegistrableDomainsByDefault", func(l Locale) bool { return l.ReservedURLs != 0 }, func(t *testing.T, l Locale) {
		assertReservedShare(t, l, "url", reservedHost, l.ReservedURLs)
	}},
	{"EmailKeepsItsMixOfReservedAndRegistrableDomainsByDefault", func(l Locale) bool { return l.ReservedEmails != 0 }, func(t *testing.T, l Locale) {
		assertReservedShare(t, l, "email", exampleEmail, l.ReservedEmails)
	}},
}
