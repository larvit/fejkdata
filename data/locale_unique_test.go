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

var (
	emailLocal    = regexp.MustCompile(`^[a-z0-9]+([._-][a-z0-9]+)*$`)
	emailDomain   = regexp.MustCompile(`^([a-z0-9-]+\.)+[a-z]+$`)
	usernameShape = `^[a-z0-9._]{3,}$`
)

func ships(t *testing.T, category string) func(l shippedLocale) bool {
	t.Helper()
	categories := shippedLocaleCategories(t)
	return func(l shippedLocale) bool { return slices.Contains(categories[l.name], category) }
}

// uniqueDraws draws path 500 times from one generator, and checks that the i-th draw is a stem, then `.i`, then the rest.
// Between draws it counts on the default counter and on the names `email` and `username`, which a template may use for
// a column of its own, and checks that path leaves them counting 1, 2, 3. check judges the stem and the rest.
func uniqueDraws(t *testing.T, path string, check func(stem, rest string)) {
	t.Helper()
	f := shipped(t, fejkdata.WithSeed(4))
	for i := 1; i <= 500; i++ {
		got := fejktest.Fake(t, f, path)
		at := strings.IndexByte(got, '@')
		if at < 0 {
			at = len(got)
		}
		stem, ok := strings.CutSuffix(got[:at], "."+strconv.Itoa(i))
		if !ok {
			t.Fatalf("draw %d of %s is %q, want its name to end in .%d", i, path, got, i)
		}
		check(stem, got[at:])
		counts := fejktest.FakeTemplate(t, f, "{seq()} {seq(email)} {seq(username)}")
		if n := strconv.Itoa(i); counts != n+" "+n+" "+n {
			t.Fatalf("after draw %d of %s, {seq()} {seq(email)} {seq(username)} printed %q, want %d each", i, path, counts, i)
		}
	}
}

func TestLocaleUniqueEmailIsTheLocalesEmailWithACount(t *testing.T) {
	eachLocale(t, ships(t, "email"), func(t *testing.T, l shippedLocale) {
		path := l.name + ".email.unique"
		uniqueDraws(t, path, func(stem, rest string) {
			domain, ok := strings.CutPrefix(rest, "@")
			if !emailLocal.MatchString(stem) || !ok || !emailDomain.MatchString(domain) {
				t.Fatalf("%s drew %q before its count and %q after, want a lower-case ASCII local part and @ and a domain", path, stem, rest)
			}
		})
	})
}

func TestLocaleUniqueUsernameIsTheLocalesUsernameWithACount(t *testing.T) {
	eachLocale(t, ships(t, "username"), func(t *testing.T, l shippedLocale) {
		pattern := usernameShape
		if l.everyday != nil {
			pattern = l.everyday.username
		}
		path, re := l.name+".username.unique", regexp.MustCompile(pattern)
		uniqueDraws(t, path, func(stem, rest string) {
			if !re.MatchString(stem) || rest != "" {
				t.Fatalf("%s drew %q before its count and %q after, want a match for %s and nothing after", path, stem, rest, pattern)
			}
		})
	})
}
