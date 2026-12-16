package data_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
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

// uniqueValues writes rows rows of one unique column that reads path, and returns its values.
func uniqueValues(t *testing.T, path string, rows int) []string {
	t.Helper()
	template := fmt.Sprintf(`{"columns":{"v":{"format":"{/%s}","unique":true}},"repeat":%d,"output":"csv"}`, path, rows)
	var out strings.Builder
	if err := shipped(t).Write(&out, template); err != nil {
		t.Fatalf("a unique column of %s, %d rows: %v", path, rows, err)
	}
	values := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")[1:]
	if len(values) != rows {
		t.Fatalf("a unique column of %s wrote %d rows, want %d", path, len(values), rows)
	}
	seen := map[string]bool{}
	for _, v := range values {
		if seen[v] {
			t.Fatalf("a unique column of %s wrote %q twice", path, v)
		}
		seen[v] = true
	}
	return values
}

// TestLocaleUniqueColumnWritesAThousandRows writes a unique column of 1 000 rows of each locale's
// street, email and person, and of a person's sex beside the whole person: each holds far more
// values than that.
func TestLocaleUniqueColumnWritesAThousandRows(t *testing.T) {
	t.Parallel()
	for category, reads := range map[string][]string{
		"address": {"{/%s.address.street}"},
		"email":   {"{/%s.email}"},
		"person":  {"{/%s.person}", "{/%s.person as p}{p.sex}: {p}"},
	} {
		t.Run(category, func(t *testing.T) {
			eachLocale(t, ships(t, category), func(t *testing.T, l shippedLocale) {
				t.Parallel()
				f := shipped(t)
				for _, read := range reads {
					read = fmt.Sprintf(read, l.name)
					var out strings.Builder
					err := f.Write(&out, `{"columns":{"n":{"format":"`+read+`","unique":true}},"repeat":1000,"output":"csv"}`)
					if lines := strings.Count(out.String(), "\n"); err != nil || lines != 1001 {
						t.Errorf("a unique column of %s wrote %d lines, then %v; want a header and 1000 rows", read, lines, err)
					}
				}
			})
		})
	}
}

func TestLocaleEmailFillsAUniqueColumn(t *testing.T) {
	t.Parallel()
	eachLocale(t, ships(t, "email"), func(t *testing.T, l shippedLocale) {
		for _, v := range uniqueValues(t, l.name+".email", 500) {
			local, domain, ok := strings.Cut(v, "@")
			if !ok || !emailLocal.MatchString(local) || !emailDomain.MatchString(domain) {
				t.Fatalf("%s.email drew %q, want a lower-case ASCII local part, @ and a domain", l.name, v)
			}
		}
	})
}

func TestLocaleUsernameFillsAUniqueColumn(t *testing.T) {
	eachLocale(t, ships(t, "username"), func(t *testing.T, l shippedLocale) {
		pattern := usernameShape
		if l.everyday != nil {
			pattern = l.everyday.username
		}
		re := regexp.MustCompile(pattern)
		for _, v := range uniqueValues(t, l.name+".username", 500) {
			if !re.MatchString(v) {
				t.Fatalf("%s.username drew %q, want a match for %s", l.name, v, pattern)
			}
		}
	})
}
