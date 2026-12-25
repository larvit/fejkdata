package fejkdata

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var decisionParts = []struct {
	name    string
	pattern *regexp.Regexp
}{
	{"goal", regexp.MustCompile(`\b[Gg]oals? \d|[Cc]ode health|[Pp]rocess health`)},
	{"date", regexp.MustCompile(`\b20\d\d-\d\d-\d\d\b`)},
	{"author", regexp.MustCompile(`20\d\d-\d\d-\d\d[^.]{0,80}?\b([Ll]illeman|maintainer|agent|chunk|larv-review)\b`)},
	{"premise, as \"Valid while …\"", regexp.MustCompile(`[Vv]alid (while|until)\b`)},
}

// decisionGaps names each part a decision log's entry lacks.
func decisionGaps(log string) []string {
	var gaps []string
	for _, entry := range strings.Split(log, "\n## ")[1:] {
		title, body, _ := strings.Cut(entry, "\n")
		text := strings.Join(strings.Fields(body), " ")
		for _, part := range decisionParts {
			if !part.pattern.MatchString(text) {
				gaps = append(gaps, title+": no "+part.name)
			}
		}
	}
	return gaps
}

func TestDecisionGapsNamesEveryMissingPart(t *testing.T) {
	log := "# Decisions\n\n## Whole\n\n2026-01-02, the maintainer. Goal 5. Valid\nwhile x.\n" +
		"\n## Cheaper\n\n2026-01-02, the maintainer. Process health. Valid while x.\n" +
		"\n## Unreasoned\n\n2026-01-02, the maintainer. Valid while x.\n" +
		"\n## Principled\n\n2026-01-02, the maintainer. Applies KISS, a technical principle. Valid while x.\n" +
		"\n## Unsigned\n\n2026-01-02. Code health. A chunk. Valid until x.\n" +
		"\n## Undated\n\nThe maintainer. Goal 5. Valid while x.\n" +
		"\n## Unpremised\n\n2026-01-02, the maintainer. Goal 5.\n" +
		"\n## Processed\n\n2026-01-02, a chunk. Serves process health. Valid while x.\n"
	want := []string{
		"Unreasoned: no goal", "Principled: no goal", "Unsigned: no author",
		"Undated: no date", "Undated: no author", "Unpremised: no premise, as \"Valid while …\"",
	}
	if got := decisionGaps(log); !slices.Equal(got, want) {
		t.Errorf("decisionGaps = %q, want %q", got, want)
	}
}

func TestEveryDecisionGivesItsGoalDateAuthorAndPremise(t *testing.T) {
	log, err := os.ReadFile("docs/decisions.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, gap := range decisionGaps(string(log)) {
		t.Error("docs/decisions.md: " + gap)
	}
}
