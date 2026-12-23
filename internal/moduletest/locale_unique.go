package moduletest

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
)

var (
	emailLocal    = regexp.MustCompile(`^[a-z0-9]+([._-][a-z0-9]+)*$`)
	emailDomain   = regexp.MustCompile(`^([a-z0-9-]+\.)+[a-z]+$`)
	usernameShape = `^[a-z0-9._-]{3,}$`
)

// uniqueValues writes rows rows of one unique column that reads path, and returns its values.
func (m Module) uniqueValues(t *testing.T, path string, rows int) []string {
	t.Helper()
	template := fmt.Sprintf(`{"columns":{"v":{"format":"{/%s}","unique":true}},"repeat":%d,"output":"csv"}`, path, rows)
	var out strings.Builder
	if _, err := m.Generator(t).Write(&out, template); err != nil {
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

func (m Module) assertUniqueRows(t *testing.T, rows int, reads ...string) {
	t.Helper()
	f := m.Generator(t)
	for _, read := range reads {
		var out strings.Builder
		_, err := f.Write(&out, `{"columns":{"n":{"format":"`+read+`","unique":true}},"repeat":`+strconv.Itoa(rows)+`,"output":"csv"}`)
		if lines := strings.Count(out.String(), "\n"); err != nil || lines != rows+1 {
			t.Errorf("a unique column of %s wrote %d lines, then %v; want a header and %d rows", read, lines, err, rows)
		}
	}
}

var errPoolBigEnough = errors.New("the load admitted the run")

// refusingWriter fails on its first write, so a run that the load admits ends at once.
type refusingWriter struct{}

func (refusingWriter) Write([]byte) (int, error) { return 0, errPoolBigEnough }

func millionUniqueRows(path string) string {
	return `{"columns":{"n":{"format":"{/` + path + `}","unique":true}},"repeat":1000000,"output":"csv"}`
}

func (m Module) assertTheLoadAdmitsAMillionUniqueRows(t *testing.T, path string) {
	t.Helper()
	if _, err := m.Generator(t).Write(refusingWriter{}, millionUniqueRows(path)); !errors.Is(err, errPoolBigEnough) {
		t.Errorf("a million unique rows of %s: %v, want the load to admit the run", path, err)
	}
}

func runsAMillionUsernames(l Locale) bool { return l.MillionUsernames }

var uniqueTests = []localeTest{
	{"EmailFillsAUniqueColumn", ships("email"), func(t *testing.T, l Locale) {
		for _, v := range l.uniqueValues(t, l.Namespace+".email", 500) {
			local, domain, ok := strings.Cut(v, "@")
			if !ok || !emailLocal.MatchString(local) || !emailDomain.MatchString(domain) {
				t.Fatalf("%s.email drew %q, want a lower-case ASCII local part, @ and a domain", l.Namespace, v)
			}
		}
	}},
	{"UsernameFillsAUniqueColumn", ships("username"), func(t *testing.T, l Locale) {
		pattern := usernameShape
		if l.Everyday != nil {
			pattern = l.Everyday.Username
		}
		re := regexp.MustCompile(pattern)
		for _, v := range l.uniqueValues(t, l.Namespace+".username", 500) {
			if !re.MatchString(v) {
				t.Fatalf("%s.username drew %q, want a match for %s", l.Namespace, v, pattern)
			}
		}
	}},
	{"UniqueColumnWritesFiveHundredStreets", ships("address"), func(t *testing.T, l Locale) {
		l.assertUniqueRows(t, 500, "{/"+l.Namespace+".address.street}")
	}},
	{"UniqueColumnWritesAThousandEmails", ships("email"), func(t *testing.T, l Locale) {
		l.assertUniqueRows(t, 1000, "{/"+l.Namespace+".email}")
	}},
	{"UniqueColumnWritesAThousandPersonsAndPersonsBesideTheirSex", ships("person"), func(t *testing.T, l Locale) {
		l.assertUniqueRows(t, 1000, "{/"+l.Namespace+".person}", "{/"+l.Namespace+".person as p}{p.sex}: {p}")
	}},
	{"EmailPoolHoldsAMillionRowsUnique", ships("email"), func(t *testing.T, l Locale) {
		l.assertTheLoadAdmitsAMillionUniqueRows(t, l.Namespace+".email")
	}},
	{"UsernamePoolHoldsAMillionRowsUnique", ships("username"), func(t *testing.T, l Locale) {
		l.assertTheLoadAdmitsAMillionUniqueRows(t, l.Namespace+".username")
	}},
	// A run the load admits can still fail where values the load counts apart print one text, such as the year 1990 and the four digits 1990.
	{"UsernameUniqueRunOfAMillionRows", runsAMillionUsernames, func(t *testing.T, l Locale) {
		for _, seed := range []uint64{1, 12} {
			t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
				t.Parallel()
				if _, err := l.Generator(t, fejkdata.WithSeed(seed)).Write(io.Discard, millionUniqueRows(l.Namespace+".username")); err != nil {
					t.Fatalf("a million unique %s.username rows from seed %d: %v", l.Namespace, seed, err)
				}
			})
		}
	}},
}
