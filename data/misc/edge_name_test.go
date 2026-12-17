package misc_test

import (
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// drawnEdgeNames is every name and the belief it breaks that a path draws over many draws.
func drawnEdgeNames(t *testing.T, path string) map[string]string {
	t.Helper()
	out := map[string]string{}
	f := module.Generator(t, fejkdata.WithSeed(1))
	for range 400 {
		got := fejktest.FakeTemplate(t, f, "{/"+path+" as n}{n}\t{n.breaks}")
		name, breaks, ok := strings.Cut(got, "\t")
		if !ok {
			t.Fatalf("%s drew %q, want a name, a tab and the belief it breaks", path, got)
		}
		out[name] = breaks
	}
	return out
}

func refusedAsAName(name string) bool {
	return strings.TrimSpace(name) == "" || !strings.ContainsFunc(name, unicode.IsLetter) || strings.ContainsAny(name, "<>")
}

func TestMiscEdgeNameDrawsNamesAFormShouldAcceptEachWithTheBeliefItBreaks(t *testing.T) {
	names := drawnEdgeNames(t, "misc.edge-name")
	if len(names) != 26 {
		t.Errorf("misc.edge-name drew %d names over 400 draws, want its 26 rows", len(names))
	}
	for name, breaks := range names {
		if refusedAsAName(name) {
			t.Errorf("misc.edge-name drew %q, which a plain validator refuses", name)
		}
		if strings.TrimSpace(breaks) == "" {
			t.Errorf("misc.edge-name drew %q with no belief it breaks", name)
		}
	}
}

func holdsWord(name string, words ...string) bool {
	return slices.ContainsFunc(strings.Fields(name), func(w string) bool { return slices.Contains(words, w) })
}

func TestMiscEdgeNameHoldsEachOddShape(t *testing.T) {
	names := drawnEdgeNames(t, "misc.edge-name")
	shapes := map[string]func(string) bool{
		"a single name":               func(n string) bool { return !strings.Contains(n, " ") },
		"one letter":                  func(n string) bool { return utf8.RuneCountInString(n) == 1 },
		"O'Brien":                     func(n string) bool { return strings.Contains(n, "O'Brien") },
		"O’Brien":                     func(n string) bool { return strings.Contains(n, "O’Brien") },
		"St. John":                    func(n string) bool { return strings.Contains(n, "St. John") },
		"de la Cruz":                  func(n string) bool { return strings.Contains(n, "de la Cruz") },
		"a hyphenated double surname": func(n string) bool { return n == "Idris Vance-Okafor" },
		"a spaced double surname":     func(n string) bool { return n == "Idris Vance Okafor" },
		"two Spanish surnames":        func(n string) bool { return n == "María José Quintana Robledo" },
		"family name first":           func(n string) bool { return n == "Nagy Borbála" },
		"Last, First":                 func(n string) bool { return strings.Contains(n, ", ") },
		"Null":                        func(n string) bool { return holdsWord(n, "Null") },
		"True":                        func(n string) bool { return holdsWord(n, "True") },
		"Test":                        func(n string) bool { return holdsWord(n, "Test") },
		"a digit":                     func(n string) bool { return strings.ContainsFunc(n, unicode.IsDigit) },
		"an inner capital":            func(n string) bool { return holdsWord(n, "McAllister") },
		"equal first and last names":  func(n string) bool { f := strings.Fields(n); return len(f) == 2 && f[0] == f[1] },
		"a suffix":                    func(n string) bool { return strings.HasSuffix(n, " Jr.") },
		"all capitals":                func(n string) bool { return n == strings.ToUpper(n) && utf8.RuneCountInString(n) > 1 },
		"all lower case":              func(n string) bool { return n == strings.ToLower(n) },
		"over 100 characters":         func(n string) bool { return utf8.RuneCountInString(n) > 100 },
	}
	var drawn []string
	for name := range names {
		drawn = append(drawn, name)
	}
	for shape, holds := range shapes {
		if !slices.ContainsFunc(drawn, holds) {
			t.Errorf("misc.edge-name drew no name with %s", shape)
		}
	}
}

func TestMiscEdgeNameInvalidDrawsNamesAValidatorShouldRefuseEachWithTheBeliefItBreaks(t *testing.T) {
	names := drawnEdgeNames(t, "misc.edge-name-invalid")
	if len(names) != 5 {
		t.Errorf("misc.edge-name-invalid drew %d names over 400 draws, want its 5 rows", len(names))
	}
	accepted := drawnEdgeNames(t, "misc.edge-name")
	for name, breaks := range names {
		if !refusedAsAName(name) {
			t.Errorf("misc.edge-name-invalid drew %q, which a plain validator accepts", name)
		}
		if strings.TrimSpace(breaks) == "" {
			t.Errorf("misc.edge-name-invalid drew %q with no belief it breaks", name)
		}
		if _, ok := accepted[name]; ok {
			t.Errorf("misc.edge-name-invalid and misc.edge-name both draw %q", name)
		}
	}
}

func TestMiscEdgeNameScriptHoldsAHandfulOfNamesInEachScriptWithARomanizedSpelling(t *testing.T) {
	scripts := map[string]*unicode.RangeTable{
		"Han": unicode.Han, "Arabic": unicode.Arabic, "Cyrillic": unicode.Cyrillic, "Greek": unicode.Greek,
		"Hebrew": unicode.Hebrew, "Devanagari": unicode.Devanagari, "Thai": unicode.Thai,
	}
	f := module.Generator(t, fejkdata.WithSeed(1))
	drawn := map[string]map[string]bool{}
	for range 1000 {
		got := fejktest.FakeTemplate(t, f, "{/misc.edge-name-script as n}{n.script}\t{n}\t{n.romanized}")
		cells := strings.Split(got, "\t")
		if len(cells) != 3 {
			t.Fatalf("misc.edge-name-script drew %q, want a script, a name and its romanized spelling", got)
		}
		script, name, romanized := cells[0], cells[1], cells[2]
		letters, ok := scripts[script]
		if !ok {
			t.Fatalf("misc.edge-name-script drew %q in the script %q, want one of the seven", name, script)
		}
		if strings.ContainsFunc(name, func(r rune) bool { return unicode.IsLetter(r) && !unicode.Is(letters, r) }) {
			t.Errorf("misc.edge-name-script drew %q as %s", name, script)
		}
		if romanized == "" || strings.ContainsFunc(romanized, func(r rune) bool { return !unicode.Is(unicode.Latin, r) && !strings.ContainsRune(" '-", r) }) {
			t.Errorf("misc.edge-name-script drew %q romanized %q, want Latin letters", name, romanized)
		}
		if drawn[script] == nil {
			drawn[script] = map[string]bool{}
		}
		drawn[script][name] = true
	}
	for script := range scripts {
		if len(drawn[script]) < 5 {
			t.Errorf("misc.edge-name-script drew %d names in %s, want a handful, at least 5", len(drawn[script]), script)
		}
	}
}
