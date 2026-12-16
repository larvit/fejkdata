package moduletest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// EnglishTitleAgreesWithSex checks a locale whose title holds only Dr, under both sexes, and Mr, Mrs, Ms and Miss:
// one person's title and sex agree, and each title is drawn.
func (m Module) EnglishTitleAgreesWithSex(t *testing.T) {
	seen := m.sexesDrawnByEnglishTitle(t)
	for title, want := range map[string][]string{"": {"female", "male"}, "Dr": {"female", "male"}, "Mr": {"male"}, "Mrs": {"female"}, "Ms": {"female"}, "Miss": {"female"}} {
		if got := tree.SortedNames(seen[title]); !slices.Equal(got, want) {
			t.Errorf("%s.person drew the title %q for the sexes %q, want %q", m.Namespace, title, got, want)
		}
		delete(seen, title)
	}
	if len(seen) > 0 {
		t.Errorf("%s.person drew the titles %q, want only Dr, Mr, Mrs, Ms and Miss", m.Namespace, tree.SortedNames(seen))
	}
}

func (m Module) sexesDrawnByEnglishTitle(t *testing.T) map[string]map[string]bool {
	t.Helper()
	f := m.Generator(t, fejkdata.WithSeed(4))
	seen := map[string]map[string]bool{}
	fejktest.EachDraw(4000, func() string {
		return fejktest.FakeTemplate(t, f, "{/"+m.Namespace+".person as p}{p.prefix}|{p.sex}")
	}, func(got string) {
		title, sex, _ := strings.Cut(got, "|")
		title = strings.TrimSpace(title)
		if seen[title] == nil {
			seen[title] = map[string]bool{}
		}
		seen[title][sex] = true
	})
	return seen
}

// EnglishSexIsSelectable checks that the same locale's sex and title tables are selected by their keys.
func (m Module) EnglishSexIsSelectable(t *testing.T) {
	f := m.Generator(t)
	for format, want := range map[string]string{"{/%s.sex[f]}": "female", "{/%s.sex[m]}": "male", "{/%s.sex[f].title[Mrs]}": "Mrs", "{/%s.sex[m].title[Mr]}": "Mr"} {
		tmpl := fmt.Sprintf(format, m.Namespace)
		if got := fejktest.FakeTemplate(t, f, tmpl); got != want {
			t.Errorf("FakeTemplate(%q) = %q, want %q", tmpl, got, want)
		}
	}
}
