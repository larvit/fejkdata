package tree

import "github.com/larvit/fejkdata/internal/grammar"

// PickKey is the key of one level a named pick keeps a draw at. A load numbers each key a name's
// pick can keep (PickSlots), so a render reads a slot and never a key.
//
// A level is one prefix of a read's path, and a read has one for each node it passes; a choice
// and the variant drawn from it, or a table and its row, share one. A level's key is its path from
// where the read starts, and PlacedRead says where that is. A load gives each read one key per
// level, in NamedLevels or FreshLevels.
//
// A name's addressed keys are the keys some read of it lands on or passes, from the level its
// binding lands on onward; a load gathers them in AddressedKeys. When a template a pick renders
// reads a field, the pick keeps that read's value only if the read's first-level key, put under
// the rendering template's key, is one of the name's addressed keys. LandsInPick decides this.
//
// In geo.SE.address, {.locality as l} binds l, and {l.street.name} passes the levels "", "street"
// and "street.name", the last of which is its key. With {l.name} and {l.postal-code.code}, l's
// addressed keys are those three, "name", "postal-code" and "postal-code.code".
type PickKey string

// Under puts rel beneath k, so PickKey("a").Under("b") is "a.b". Here k is the key of what renders
// and rel a key from a fresh read's levels. Such a key opens with the read's head, a field's name
// and never a selector or a "..", so the dot between them is the one KeyOf writes.
func (k PickKey) Under(rel PickKey) PickKey {
	if k == "" {
		return rel
	}
	return k + "." + rel
}

// KeyOf is the key of the level at path, the segments leading down to it from where a pick's keys
// start. It is the one function that spells a key from segments, so a key the name fence builds
// from a walk of the tree is the key a read's levels hold: a selector attaches to the name before
// it, as in "region[01].town".
func KeyOf(path []string) PickKey { return PickKey(grammar.JoinSegments(path)) }

// NamedLevels is the levels of a read through a name, whose path runs from its target's start: the
// key of that start, "", then the key of each longer prefix of path, shortest first.
func NamedLevels(path []string) []PickKey {
	levels := make([]PickKey, len(path)+1)
	for i := range levels {
		levels[i] = KeyOf(path[:i])
	}
	return levels
}

// FreshLevels is the levels of a fresh read of head and segs: the key of head, then the key of each
// longer path, shortest first. It has no "" level, since the template the read sits in is already
// rendering and head is the first node the read can draw.
func FreshLevels(head string, segs []string) []PickKey {
	return NamedLevels(append([]string{head}, segs...))[1:]
}

// AddressedKeys is every key the reads of each name land on or pass, from the name's own level,
// with the spelling of the first read reaching it.
func AddressedKeys(reads map[*NameBinding][]*Read, l *LoadFinds) map[*NameBinding]map[PickKey]string {
	keys := map[*NameBinding]map[PickKey]string{}
	for b, rs := range reads {
		keys[b] = map[PickKey]string{}
		for _, r := range rs {
			for _, key := range l.Binding(b).Target().Addressed(*r) {
				if _, seen := keys[b][key]; !seen {
					keys[b][key] = r.Spelling()
				}
			}
		}
	}
	return keys
}

// PlacedRead is a fresh read as a pick keys it: a read in a template the pick renders, with each
// of its levels moved under that template's key. It is the one rule that lines a fresh read's keys
// up with a named read's. The load places with it the reads a pick keeps (PickSlots.Place), and the
// name fence reads it.
//
// The two kinds of read share a key because of where their levels start. A named read starts at
// the node its name's target starts at, and may draw a variant there, so its levels start at that
// node, keyed "" (NamedLevels). A fresh read starts in the template it sits in, which is already
// rendering. The first node it can draw is its head, so its levels start at the head (FreshLevels).
// at is that template's path from the target's start, so moved under at, a fresh read's key spells
// the path a named read's does. Where p binds a category whose format reads {first}, the {first}
// that {p} renders at "" and the {p.first} beside it both key "first", and read one draw.
//
// first is the read's first level under the template's key; a read of the name must address it
// for the pick to keep the read. Levels is the keys the pick keeps the read's draws under; it keeps
// the read's value under the last of them.
type PlacedRead struct {
	at     PickKey
	levels []PickKey
}

// ReadAt places a, a fresh read in a template the pick renders, under at, that template's key.
func ReadAt(at PickKey, a Read) PlacedRead {
	return PlacedRead{at: at, levels: a.levels}
}

func (p PlacedRead) first() PickKey { return p.at.Under(p.levels[0]) }

// Levels is the read's levels, each moved under the template's key.
func (p PlacedRead) Levels() []PickKey {
	levels := make([]PickKey, len(p.levels))
	for i := range levels {
		levels[i] = p.at.Under(p.levels[i])
	}
	return levels
}

// LandsInPick reports whether a name's pick keeps a, a read in a template the pick renders under
// the key at; by is then the spelling of the read of the name that addresses a. The load's placing
// of a pick's reads (load's placeFreshReads) and the name fence both call it, so they agree on what
// a pick keeps. A reference draws afresh and a read through a name reads its own name's pick, so the
// pick keeps neither. The pick keeps any other read whose first level a read of the name addresses.
func LandsInPick(addressed map[PickKey]string, at PickKey, a Read) (by string, lands bool) {
	if grammar.IsRef(a.Head()) || a.Kind() == NamedRead {
		return "", false
	}
	by, lands = addressed[ReadAt(at, a).first()]
	return by, lands
}
