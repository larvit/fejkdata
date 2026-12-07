package data_test

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

var (
	emailLocal  = regexp.MustCompile(`^[a-z0-9]+([._-][a-z0-9]+)*$`)
	emailDomain = regexp.MustCompile(`^([a-z0-9-]+\.)+[a-z]+$`)
)

// uniqueDraws draws path 500 times from one generator, and checks that the i-th draw is a stem, then `.i`, then the rest.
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
	}
}

func TestLocaleUniqueEmailIsTheLocalesEmailWithACount(t *testing.T) {
	eachLocale(t, hasEmail, func(t *testing.T, l shippedLocale) {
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
	eachLocale(t, hasEveryday, func(t *testing.T, l shippedLocale) {
		path, re := l.name+".username.unique", regexp.MustCompile(l.everyday.username)
		uniqueDraws(t, path, func(stem, rest string) {
			if !re.MatchString(stem) || rest != "" {
				t.Fatalf("%s drew %q before its count and %q after, want a match for %s and nothing after", path, stem, rest, l.everyday.username)
			}
		})
	})
}
