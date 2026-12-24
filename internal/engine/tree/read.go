package tree

import (
	"slices"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/grammar"
)

// Read is one read of a path or a name: one alternative of a {a|b} token, one operand of a builtin
// or one name of its where clause. It is split into the head, whose node `Template.StartOf` finds,
// and the tail of a dotted path into it.
type Read struct {
	spelling string // as written, for messages
	head     string
	tail     []string
	// levels is the key of each level the steps pass, down to the leaf; a step's At indexes it. A
	// fresh read's levels start at its head (FreshLevels), and a named read's at the start of its
	// name's target, keyed "" (NamedLevels).
	levels []PickKey
	// bound is how many segments the steps walk before tail. A fresh read's steps start at its
	// head, so it is 0. A named read's steps start where its name's target does, so it is the
	// length of that target's tail. So levels[bound+i] is the level that tail[:i] ends on.
	bound     int
	steps     []PathStep
	leaves    []Node        // every node the path may land on, one per variant it passes
	leafOdds  []float64     // the odds a draw lands on each of leaves; nil for a read built without them
	leafItems [][]DrawnItem // the items a draw picks on its way to each of leaves; nil for a read built without them
	kind      ReadKind
	named     *NameBinding // NamedRead: the binding of the name it reads through
	member    int          // NamedRead of a unique draw: the member it reads, counted from 1; 0 reads them joined
	slots     []int        // NamedRead: the slot of each level in the name's PickSlots
}

func (a Read) Head() string { return a.head }

func (a Read) Kind() ReadKind { return a.kind }

func (a Read) Leaves() []Node { return a.leaves }

// LeafOdds is the odds a draw lands on each of Leaves: the share of its item's weight in each
// choice the path passes, multiplied.
func (a Read) LeafOdds() []float64 { return a.leafOdds }

// DrawnItem is the item a draw picks of the choice a path passes at Level, an index of the
// read's Levels.
type DrawnItem struct {
	Level, Item int
}

// LeafItems is the items a draw picks on its way to each of Leaves, outermost choice first.
func (a Read) LeafItems() [][]DrawnItem { return a.leafItems }

// ThroughItems is a with items as its LeafItems.
func (a Read) ThroughItems(items [][]DrawnItem) Read {
	a.leafItems = items
	return a
}

func (a Read) Levels() []PickKey { return a.levels }

func (a Read) Member() int { return a.member }

func (a Read) Named() *NameBinding { return a.named }

// Slots is the slot of each of a's levels in the pick of the name a reads through.
func (a Read) Slots() []int { return a.slots }

// LeafSlot is the slot of a's last level, where the pick keeps what a's leaf renders.
func (a Read) LeafSlot() int { return LeafSlot(a.slots) }

func (a Read) Spelling() string { return a.spelling }

func (a Read) Steps() []PathStep { return a.steps }

// Bound is the level a named read's name holds: the last level of the name's target.
func (a Read) Bound() int { return a.bound }

// Tail is the segments written after the head. They count from the head for a fresh read and from
// the name for a named read, and bound says where they sit among the read's levels and steps.
func (a Read) Tail() []string { return a.tail }

// Addressed is the levels that a, a read through a name, addresses in the name's pick: the level
// the binding lands on, then each level of a's own tail. They run without a gap down to the level
// a lands on, so a level that no read addresses has no addressed level below it; the name fence's
// sharedDraw stops its walk on that.
func (a Read) Addressed() []PickKey { return a.levels[a.bound:] }

// ReadKind is how a render takes the value of a read, fixed at compile.
type ReadKind uint8

const (
	FreshRead ReadKind = iota // drawn afresh, unless a name's pick holds its level
	NamedRead                 // read through a name, kept in its pick
)

func NewRead(spelling, head string, tail []string, levels []PickKey, steps []PathStep, leaves []Node, leafOdds []float64) Read {
	return Read{spelling: spelling, head: head, tail: tail, levels: levels, steps: steps, leaves: leaves, leafOdds: leafOdds}
}

// ThroughName is a read through b's pick, of b's member where b draws unique members. bound is
// the length of the tail of b's target, which a's levels and steps pass before a's own tail. slots
// is the slot of each of a's levels, as b's PickSlots number them.
func (a Read) ThroughName(b *NameBinding, bound, member int, slots []int) Read {
	a.kind, a.named, a.bound, a.member, a.slots = NamedRead, b, bound, member, slots
	return a
}

// Key is the key of the leaf a lands on, the one key every way of writing this read shares.
func (a Read) Key() PickKey { return a.levels[len(a.levels)-1] }

// ReadsJoined is whether a reads the members of a unique draw joined, which is text whatever
// they are.
func (a Read) ReadsJoined() bool {
	return a.kind == NamedRead && a.named.Unique() != nil && a.member == 0
}

// Op is one compiled unit of a format string: a literal run, a path read with its alternatives,
// or a builtin already prepared with its args.
type Op struct {
	token        grammar.Token
	alternatives []Read // grammar.PathRead: the '|' alternatives, split into head and tail once
	call         builtinfunc.Call
	// operands are the fields the builtin reads, in the order its operands func fixed; a render
	// reads them before a call that has no draw. nil for a token that reads none.
	operands []Read
	// clause is the reads of the token's where clause, each once: its length's first, then not's,
	// not containing's and else's
	clause []Read
	// draw is what a token with a where or a unique clause, or a {reword()} call, prints in
	// place of a plain read or call; nil for any other token
	draw TokenDraw
}

// NewOp is the op of tok before its call and draw: the reads of its alternatives, its builtin's
// operands and its where clause's reads.
func NewOp(tok grammar.Token, alternatives, operands, clause []Read) Op {
	return Op{token: tok, alternatives: alternatives, operands: operands, clause: clause}
}

// WithCall is o with its builtin prepared.
func (o Op) WithCall(call builtinfunc.Call) Op {
	o.call = call
	return o
}

// WithDraw is o with the draw it prints in place of a plain read or call.
func (o Op) WithDraw(d TokenDraw) Op {
	o.draw = d
	return o
}

// AllReads is every read o holds: those of its alternatives, its builtin's operands and its
// clause's. Each points into o's slices, so the same read always yields the same pointer.
func (o *Op) AllReads() []*Read {
	found := make([]*Read, 0, len(o.alternatives)+len(o.operands)+len(o.clause))
	for _, group := range [][]Read{o.alternatives, o.operands, o.clause} {
		for i := range group {
			found = append(found, &group[i])
		}
	}
	return found
}

func (o *Op) Alternatives() []Read { return o.alternatives }

func (o *Op) AlternativeLeaves() []Node {
	var leaves []Node
	for _, a := range o.alternatives {
		leaves = append(leaves, a.Leaves()...)
	}
	return leaves
}

func (o *Op) Call() builtinfunc.Call { return o.call }

func (o *Op) Clause() []Read { return o.clause }

func (o *Op) Draw() TokenDraw { return o.draw }

func (o *Op) Operands() []Read { return o.operands }

func (o *Op) Token() grammar.Token { return o.token }

// TokenDraw is a token's draw, built at load once its paths resolve: a *ValueDraw, an
// *AlphabetDraw or a *RewordDraw, and no other.
type TokenDraw interface {
	isTokenDraw()
	// MayFallBack says whether a draw may print the where clause's fallback, or a path's empty
	// default, where the strings it reads leave no value.
	MayFallBack() bool
}

// JoinsMembers is whether the path read o prints a unique draw's members joined.
func (o *Op) JoinsMembers() bool {
	return o.token.Unique != nil || slices.ContainsFunc(o.alternatives, Read.ReadsJoined)
}
