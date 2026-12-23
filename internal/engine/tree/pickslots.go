package tree

import (
	"slices"

	"github.com/larvit/fejkdata/internal/invariant"
)

// PickSlots numbers every key one name's pick can keep a draw under, so a render keeps the pick's
// draws in a slice a slot indexes, and builds no key. Slot 0 is the key "", where the name's target
// starts.
//
// A load fills it in two steps, and no render changes it:
//  1. Number, as the load compiles each read through the name, whose levels are fixed keys.
//  2. Place, as the load walks what the pick renders (load's placeFreshReads): a fresh read in a
//     template the pick renders is keyed under that template's key, so one read has a slot per
//     template slot it renders at.
type PickSlots struct {
	keys   []PickKey
	byKey  map[PickKey]int
	placed [][]placedRead // by the slot of the template rendering, the fresh reads the pick keeps there
}

// placedRead is a fresh read the pick keeps at one template slot: key is the read's own key, which
// tells it from the template's other reads, and slots the slot of each of its levels there.
type placedRead struct {
	key   PickKey
	slots []int
}

func NewPickSlots() *PickSlots {
	return &PickSlots{keys: []PickKey{""}, byKey: map[PickKey]int{"": 0}, placed: [][]placedRead{nil}}
}

// LeafSlot is the last of slots, a read's slot per level: the slot of the level the read's leaf
// renders at.
func LeafSlot(slots []int) int { return slots[len(slots)-1] }

// Len is how many slots a pick of the name holds.
func (p *PickSlots) Len() int { return len(p.keys) }

// Key is the key that the load numbered slot.
func (p *PickSlots) Key(slot int) PickKey { return p.keys[slot] }

// Number is the slot of each of levels, numbering a key on first sight.
func (p *PickSlots) Number(levels []PickKey) []int {
	slots := make([]int, len(levels))
	for i, key := range levels {
		slot, seen := p.byKey[key]
		if !seen {
			slot = len(p.keys)
			p.keys, p.placed, p.byKey[key] = append(p.keys, key), append(p.placed, nil), slot
		}
		slots[i] = slot
	}
	return slots
}

// Place numbers the levels of a, a fresh read the pick keeps in a template rendering at slot at,
// and returns their slots, which Placed then finds.
func (p *PickSlots) Place(at int, a Read) []int {
	if slots, placed := p.Placed(at, a); placed {
		return slots
	}
	slots := p.Number(ReadAt(p.keys[at], a).Levels())
	p.placed[at] = append(p.placed[at], placedRead{key: a.Key(), slots: slots})
	return slots
}

// Keeps is whether a render at slot at keeps a draw at any of slots: under a read the load placed
// there, or placed where the leaf of such a read renders.
func (p *PickSlots) Keeps(at int, slots []int) bool {
	return p.keeps(at, slots, make([]bool, len(p.keys)))
}

// keeps is Keeps, walking each slot once: two placed reads may lead to one slot.
func (p *PickSlots) keeps(at int, slots []int, seen []bool) bool {
	if seen[at] {
		return false
	}
	seen[at] = true
	for _, r := range p.placed[at] {
		if slices.ContainsFunc(r.slots, func(s int) bool { return slices.Contains(slots, s) }) || p.keeps(LeafSlot(r.slots), slots, seen) {
			return true
		}
	}
	return false
}

// Placed is the slot of each level of a, a fresh read in a template rendering at slot at, and
// whether the pick keeps a there: it keeps the reads its load placed.
func (p *PickSlots) Placed(at int, a Read) (slots []int, kept bool) {
	key := a.Key()
	for _, r := range p.placed[at] {
		if r.key == key {
			if len(r.slots) != len(a.levels) {
				panic(invariant.Broken("read %q has %d levels where a read placed under its key %q has %d", a.spelling, len(a.levels), key, len(r.slots)))
			}
			return r.slots, true
		}
	}
	return nil, false
}
