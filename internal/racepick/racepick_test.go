package racepick

import (
	"slices"
	"strings"
	"testing"
)

func TestParseReadsATestPerLine(t *testing.T) {
	got := parse("# the run's tests\n\n. TestA\n./cli TestB\n")
	want := []Pick{{".", "TestA"}, {"./cli", "TestB"}}
	if !slices.Equal(got, want) {
		t.Errorf("parse = %v, want %v", got, want)
	}
}

func TestTestOfNamesTheTestAFrameIsIn(t *testing.T) {
	for function, want := range map[string]Pick{
		"github.com/larvit/fejkdata.TestA":                  {".", "TestA"},
		"github.com/larvit/fejkdata_test.TestA.func1":       {".", "TestA"},
		"github.com/larvit/fejkdata/cli.TestB.func2.1":      {"./cli", "TestB"},
		"github.com/larvit/fejkdata/data/en_US_test.TestC":  {"./data/en_US", "TestC"},
		"github.com/larvit/fejkdata.(*Generator).Fake":      {},
		"github.com/larvit/fejkdata.inEightGoroutines":      {},
		"example.com/other.TestA":                           {},
		"main.TestA":                                        {},
		"github.com/larvit/fejkdata/cmd/fejkdata.TestMain":  {},
		"github.com/larvit/fejkdata/internal/rows.helperOf": {},
	} {
		got, ok := testOf(function)
		if got != want || ok != (want != Pick{}) {
			t.Errorf("testOf(%q) = %v, %t, want %v", function, got, ok, want)
		}
	}
}

func TestRefusalEndsARunWithoutAListedTestInItsStack(t *testing.T) {
	picks := []Pick{{".", "TestListed"}}
	for name, c := range map[string]struct {
		functions []string
		want      string
	}{
		"listed":                     {[]string{Module + ".drawAhead", Module + ".TestListed.func1", "testing.tRunner"}, ""},
		"unlisted":                   {[]string{Module + ".drawAhead", Module + "/cli.TestNew", "testing.tRunner"}, `add "./cli TestNew" to internal/racepick/tests.txt; the run ends here, so more tests may be missing`},
		"a goroutine without a test": {[]string{Module + ".drawAhead", Module + ".inEightGoroutines.func1"}, "no test in its stack"},
		"a shared locale test": {
			[]string{Module + ".drawAhead", Module + "/internal/moduletest.ProveLocale.func1", "testing.tRunner"},
			`add "./data/en_US TestModule"`,
		},
	} {
		got := refusal(c.functions, picks)
		if (got == "") != (c.want == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: refusal = %q, want %q", name, got, c.want)
		}
	}
}

func TestRefusalPassesASharedLocaleTestWhereItsPickIsListed(t *testing.T) {
	stack := []string{Module + ".drawAhead", Module + "/internal/moduletest.ProveLocale.func1", "testing.tRunner"}
	if got := refusal(stack, []Pick{{"./data/en_US", "TestModule"}}); got != "" {
		t.Errorf("refusal = %q, want none", got)
	}
}

func TestPicksListsEachTestOnce(t *testing.T) {
	seen := map[Pick]bool{}
	for _, p := range Picks() {
		if seen[p] {
			t.Errorf("tests.txt lists %s %s twice", p.Dir, p.Test)
		}
		seen[p] = true
	}
	if len(seen) == 0 {
		t.Error("tests.txt lists no test")
	}
}
