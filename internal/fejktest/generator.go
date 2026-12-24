// Package fejktest holds what the tests of fejkdata and of its shipped data share. It imports
// no fejkdata package, so the root's own tests may import it.
package fejktest

import (
	"testing"
	"time"
)

// TestDay is the date every test generator takes as today.
var TestDay = DayOf(2026, 1, 15)

// Faker is what a fejkdata Generator offers a test.
type Faker interface {
	Fake(path string) (string, error)
	FakeTemplate(src string) (string, []string, error)
}

// Fake generates a value, failing the test on error.
func Fake(t *testing.T, f Faker, path string) string {
	t.Helper()
	s, err := f.Fake(path)
	if err != nil {
		t.Fatalf("Fake(%q): %v", path, err)
	}
	return s
}

// FakeTemplate renders an inline template against a loaded generator, so its
// references resolve.
func FakeTemplate(t *testing.T, f Faker, s string) string {
	t.Helper()
	got, _, err := f.FakeTemplate(s)
	if err != nil {
		t.Fatalf("FakeTemplate(%s) = %v", s, err)
	}
	return got
}

// DrawTemplate compiles s once, failing the test on error, and returns its draw. A test that
// draws one template many times uses it, since a compile costs far more than a draw.
func DrawTemplate[T interface{ Fake() (string, error) }](t *testing.T, f interface {
	NewTemplate(src string) (T, []string, error)
}, s string) func() string {
	t.Helper()
	compiled, _, err := f.NewTemplate(s)
	if err != nil {
		t.Fatalf("NewTemplate(%s) = %v", s, err)
	}
	return Drawn(t, compiled.Fake)
}

func DayOf(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
