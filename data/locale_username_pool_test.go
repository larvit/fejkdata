package data_test

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"testing"
)

// poolOfUsername is what the load counts of a unique column that reads path, which it names in the
// refusal of a run asking for far more rows than any pool holds.
func poolOfUsername(t *testing.T, path string) float64 {
	t.Helper()
	template := fmt.Sprintf(`{"columns":{"u":{"format":"{/%s}","unique":true}},"repeat":1000000000000,"output":"csv"}`, path)
	err := shipped(t).Write(io.Discard, template)
	if err == nil {
		t.Fatalf("a run of 10^12 rows of %s was not refused", path)
	}
	m := regexp.MustCompile(`prints (?:at most )?(\d+) values`).FindStringSubmatch(err.Error())
	if m == nil {
		t.Fatalf("the refusal %q names no count of values", err)
	}
	n, _ := strconv.ParseFloat(m[1], 64)
	return n
}

// A million rows is the README's first example, and a unique column takes at most half its pool.
func TestLocaleUsernamePoolHoldsTwoMillionValues(t *testing.T) {
	const want = 2_000_000
	eachLocale(t, ships(t, "username"), func(t *testing.T, l shippedLocale) {
		if got := poolOfUsername(t, l.name+".username"); got < want {
			t.Errorf("%s.username counts %.0f values, want at least %d so that a million rows can be unique", l.name, got, want)
		}
	})
}
