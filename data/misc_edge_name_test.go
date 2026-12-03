package data_test

import (
	"strings"
	"testing"
	"unicode"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// drawnEdgeNames is every name and the belief it breaks that a path draws over many draws.
func drawnEdgeNames(t *testing.T, path string) map[string]string {
	t.Helper()
	out := map[string]string{}
	f := shipped(t, fejkdata.WithSeed(1))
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
	if len(names) != 10 {
		t.Errorf("misc.edge-name drew %d names over 400 draws, want its 10 rows", len(names))
	}
	var mononym, apostrophe bool
	for name, breaks := range names {
		if refusedAsAName(name) {
			t.Errorf("misc.edge-name drew %q, which a plain validator refuses", name)
		}
		if strings.TrimSpace(breaks) == "" {
			t.Errorf("misc.edge-name drew %q with no belief it breaks", name)
		}
		mononym = mononym || !strings.Contains(name, " ")
		apostrophe = apostrophe || strings.Contains(name, "'")
	}
	if !mononym || !apostrophe {
		t.Errorf("misc.edge-name drew a name with no space: %v, and one with an apostrophe: %v; want both", mononym, apostrophe)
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
