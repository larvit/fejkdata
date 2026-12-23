package mistakes

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

var errA, errB, errC = errors.New("a"), errors.New("b"), errors.New("c")

func TestPrefixOfNoMistakeIsNone(t *testing.T) {
	if err := Prefix("x", nil); err != nil {
		t.Errorf("Prefix = %v, want nil", err)
	}
}

func TestPrefixLabelsOneMistake(t *testing.T) {
	err := Prefix("x", errA)
	if err.Error() != "x: a" || !errors.Is(err, errA) {
		t.Errorf("Prefix = %q, want %q that still wraps its mistake", err, "x: a")
	}
}

func TestPrefixLabelsEachMistakeOfAJoin(t *testing.T) {
	err := Prefix("x", errors.Join(errA, errors.Join(errB, errC)))
	if want := "x: a\nx: b\nx: c"; err.Error() != want {
		t.Errorf("Prefix = %q, want %q", err, want)
	}
	if !errors.Is(err, errC) {
		t.Errorf("Prefix = %v, want it to wrap each mistake", err)
	}
}

func upper(p Place) string { return strings.ToUpper(p.Root) + p.Within }

func TestPlaceSpellsTheFieldAndTheLine(t *testing.T) {
	for _, tc := range []struct {
		place Place
		want  string
	}{
		{Place{Root: "a.b"}, "a.b"},
		{Place{Root: "a.b"}.Field("c").Field(""), "a.b.c"},
		{Place{Root: "a.b"}.Field("c").Field("d").Line(3), "a.b.c.d, line 3"},
		{Place{Root: "a.b"}.Line(3), "a.b, line 3"},
		{Place{Root: "a.b", File: "a/b.json"}, "a/b.json"},
		{Place{}.Field("c"), "c"},
	} {
		if got := tc.place.String(); got != tc.want {
			t.Errorf("%#v = %q, want %q", tc.place, got, tc.want)
		}
	}
}

func TestPlacedMistakePrintsAndWraps(t *testing.T) {
	err := Place{Root: "a"}.Field("f").Errorf(": token {%s}: %w", "x", errA)
	if err.Error() != "a.f: token {x}: a" || !errors.Is(err, errA) {
		t.Errorf("Errorf = %q, want %q that wraps its mistake", err, "a.f: token {x}: a")
	}
	var placed *PlacedError
	if !errors.As(err, &placed) || placed.Place.Root != "a" {
		t.Errorf("Errorf = %#v, want a PlacedError at a", err)
	}
}

func TestLedMistakeOpensWithItsLead(t *testing.T) {
	if err := (Place{Root: "a"}).ErrorAfter("cycle: "); err.Error() != "cycle: a" || Spell(err, upper) != "cycle: A" {
		t.Errorf("ErrorAfter = %q, spelled %q; want %q and %q", err, Spell(err, upper), "cycle: a", "cycle: A")
	}
}

func TestPlacePrefixesEachMistakeOfAJoin(t *testing.T) {
	p := Place{Root: "a"}
	if err := p.Prefix(nil); err != nil {
		t.Errorf("Prefix = %v, want nil", err)
	}
	err := p.Prefix(errors.Join(errA, errB))
	if want := "a: a\na: b"; err.Error() != want || Spell(err, upper) != "A: a\nA: b" {
		t.Errorf("Prefix = %q, spelled %q; want each mistake after its place", err, Spell(err, upper))
	}
}

func TestSpellChangesPlacesAlone(t *testing.T) {
	inner := Place{Root: "b"}.Errorf(": quotes a and b")
	outer := Place{Root: "a"}.Errorf(": %w", inner)
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"no place", errA, "a"},
		{"nested", outer, "A: B: quotes a and b"},
		{"wrapped", fmt.Errorf("a b: %w; b", inner), "a b: B: quotes a and b; b"},
		{"joined twice", errors.Join(inner, inner), "B: quotes a and b\nB: quotes a and b"},
		{"two in one text", fmt.Errorf("%w, %w", inner, Place{Root: "c"}.Errorf(" c")), "B: quotes a and b, C c"},
		{"named", fmt.Errorf("the %w has a", Place{Root: "a"}.Name()), "the A has a"},
		{"named and quoted", inner.(*PlacedError).Place.Errorf(": %w or %w, a", Place{Root: "a"}.Quoted("/"), Place{Root: `b"`}.Quoted("")), `B: "/A" or "B\"", a`},
	} {
		if got := Spell(tc.err, upper); got != tc.want {
			t.Errorf("%s: Spell = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestInAsksEveryPlace(t *testing.T) {
	is := func(root string) func(Place) bool { return func(p Place) bool { return p.Root == root } }
	err := fmt.Errorf("x: %w", errors.Join(errA, Place{Root: "a"}.Errorf(": %w", Place{Root: "b"}.Errorf(": m"))))
	for root, want := range map[string]bool{"a": true, "b": true, "m": false} {
		if got := In(err, is(root)); got != want {
			t.Errorf("In(%s) = %v, want %v", root, got, want)
		}
	}
	if In(Place{Root: "c"}.Errorf(": %w", Place{Root: "a"}.Name()), is("a")) {
		t.Error("In matches a place the mistake only names, want only where it is")
	}
	if In(nil, is("a")) {
		t.Error("In(nil) = true, want false")
	}
}
