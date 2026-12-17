package tree

import (
	"slices"
	"testing"
)

func freshRead(head string, tail ...string) Read {
	return NewRead("", head, tail, FreshLevels(head, tail), nil, nil, nil)
}

func TestPickSlotsNumberAKeyOnceHoweverItIsReached(t *testing.T) {
	s := NewPickSlots()
	if got := s.Number(NamedLevels([]string{"home", "city"})); !slices.Equal(got, []int{0, 1, 2}) {
		t.Fatalf(`Number("", "home", "home.city") = %v, want [0 1 2]`, got)
	}
	if got := s.Number(NamedLevels([]string{"home"})); !slices.Equal(got, []int{0, 1}) {
		t.Errorf(`Number("", "home") a second time = %v, want [0 1]`, got)
	}
	if got := s.Place(1, freshRead("city")); !slices.Equal(got, []int{2}) {
		t.Errorf(`Place of {city} at "home" = %v, want [2], the slot of "home.city"`, got)
	}
	if got := s.Place(0, freshRead("home", "street")); !slices.Equal(got, []int{1, 3}) {
		t.Errorf(`Place of {home.street} at "" = %v, want [1 3]`, got)
	}
	if s.Len() != 4 || s.Key(3) != "home.street" {
		t.Errorf("Len() = %d and Key(3) = %q, want 4 and home.street", s.Len(), s.Key(3))
	}
}

func TestPickSlotsPlacedFindsOnlyAReadPlacedAtThatSlot(t *testing.T) {
	s := NewPickSlots()
	s.Number(NamedLevels([]string{"home", "city"}))
	s.Place(1, freshRead("city"))
	if got, kept := s.Placed(1, freshRead("city")); !kept || !slices.Equal(got, []int{2}) {
		t.Errorf(`Placed of {city} at "home" = %v, %v, want [2], true`, got, kept)
	}
	if _, kept := s.Placed(0, freshRead("city")); kept {
		t.Errorf(`Placed of {city} at "" is kept, though no read was placed there`)
	}
	if _, kept := s.Placed(1, freshRead("street")); kept {
		t.Errorf(`Placed of {street} at "home" is kept, though only {city} was placed there`)
	}
}

func TestKeyOfSpellsEachLevelAsNamedLevelsDoes(t *testing.T) {
	path := []string{"region", "[01]", "town", "..", "name"}
	levels := NamedLevels(path)
	for i := range levels {
		if got := KeyOf(path[:i]); got != levels[i] {
			t.Errorf("KeyOf(%q) = %q, want the level %q", path[:i], got, levels[i])
		}
	}
	if got, want := KeyOf(path), PickKey("region[01].town..name"); got != want {
		t.Errorf("KeyOf(%q) = %q, want %q", path, got, want)
	}
}
