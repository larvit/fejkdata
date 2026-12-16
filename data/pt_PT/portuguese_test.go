package ptpt_test

import (
	"testing"

	ptpt "github.com/larvit/fejkdata/data/pt_PT"
	"github.com/larvit/fejkdata/internal/moduletest"
)

func TestPortugueseFirstNamesTheRegisterCountsWeighByItsCounts(t *testing.T) {
	first := moduletest.NameCounts(t, ptpt.FS, "first-name")
	for sex, want := range map[string]map[string]int{
		"f": {"Maria": 38074, "Leonor": 10049, "Matilde": 9718, "Olívia": 438},
		"m": {"Francisco": 11624, "João": 10405, "Santiago": 9604, "José": 636},
	} {
		for name, count := range want {
			if got := first[sex][name]; got != count {
				t.Errorf("%q weighs %d, want %d", name, got, count)
			}
		}
	}
}

func TestPortugueseRecalledFirstNamesWeighNoMoreThanTheSmallestCount(t *testing.T) {
	first := moduletest.NameCounts(t, ptpt.FS, "first-name")
	// The register's smallest summed count per sex, and how many names it counts.
	for sex, c := range map[string]struct{ smallest, published int }{"f": {438, 26}, "m": {636, 24}} {
		above := 0
		for _, count := range first[sex] {
			if count > c.smallest {
				above++
			}
		}
		if above != c.published-1 {
			t.Errorf("sex %s: %d names weigh more than %d, want the register's %d", sex, above, c.smallest, c.published-1)
		}
	}
}

func TestPortugueseLastNamesAreTheSameForBothSexes(t *testing.T) {
	if sexes := moduletest.NameCounts(t, ptpt.FS, "last-name"); len(sexes) != 1 || sexes[""] == nil {
		t.Errorf("last-name.tsv has names under the sexes %v, want one table with no sex", sexes)
	}
}
