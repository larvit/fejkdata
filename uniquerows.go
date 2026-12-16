package fejkdata

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"sync"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine"
)

// uniqueRows keeps the columns of one run's rows that carry "unique" apart: no two rows of the
// run print one value in such a column. A column whose values are listed is dealt: row i takes
// value i of a shuffle. Any other is drawn as it would be without "unique", and a row that
// prints an earlier row's value is drawn again whole, by the run's rowReader.
type uniqueRows struct {
	seed    uint64
	entry   string // the emit or dataset entry the rows are, which an error names; "" under Write and FakeRows
	dealt   []*dealtColumn
	redrawn []*redrawnColumn
}

type dealtColumn struct {
	engine.UniqueColumn
	deal  sync.Once
	order []string // Values as the run deals them, built by the first row drawn
}

// redrawnColumn holds a 64-bit hash of each value the rows read so far printed. Two values of
// one hash only cost a redraw, since the row is then drawn again as for an equal value.
type redrawnColumn struct {
	engine.UniqueColumn
	seen hashSet
}

// hashSet is a set of 64-bit hashes, kept in a table of 8 bytes a slot that is at most three
// quarters full and doubles when it would pass that: 11 to 22 bytes a hash, and 32 while it
// copies into the doubled table. A Go map keeps more than
// the eight bytes of each key, which is why the set is not one.
type hashSet struct {
	slots []uint64 // a power of two of them; 0 is an empty slot
	held  int
	zero  bool // the set holds the hash 0, which no slot can
}

func (s *hashSet) has(h uint64) bool {
	if h == 0 {
		return s.zero
	}
	if len(s.slots) == 0 {
		return false
	}
	return s.slots[s.slot(h)] == h
}

// slot is where h is, or the empty slot it goes to. The table is never full, so the walk ends.
func (s *hashSet) slot(h uint64) int {
	mask := len(s.slots) - 1
	at := int(h*0x9e3779b97f4a7c15>>32) & mask
	for s.slots[at] != 0 && s.slots[at] != h {
		at = (at + 1) & mask
	}
	return at
}

func (s *hashSet) add(h uint64) {
	if h == 0 {
		s.zero = true
		return
	}
	if 4*(s.held+1) > 3*len(s.slots) {
		s.grow()
	}
	if at := s.slot(h); s.slots[at] == 0 {
		s.slots[at] = h
		s.held++
	}
}

func (s *hashSet) grow() {
	old := s.slots
	s.slots = make([]uint64, max(16, 2*len(old)))
	for _, h := range old {
		if h != 0 {
			s.slots[s.slot(h)] = h
		}
	}
}

// redraws is how often a row is drawn again before the run gives up on it. By the odds the load
// weighs, a row of a run that passed refuse finds a new value in at least one draw in four, so it
// fails this often with odds below 1 in 10^12. A row that fails anyway draws from values the load
// counted apart though they print one text, or weighed more evenly than a draw takes them.
const redraws = 100

// heldOdds is the most of a draw that the values of a run's earlier rows may hold in a redrawn
// column, by the odds the load weighs. A larger share would raise a row's odds of failing every
// redraw above the 1 in 10^12 that redraws states. A smaller one would refuse more runs that finish.
const heldOdds = 0.75

const seqFix = "add {seq()} to the column's format, which makes every value new"

// ErrTooManyRows marks a run that asks a unique column for more rows than the column has
// values for, or than a row drawn again finds a new value for in at least one draw in four. A run
// of a known row count stops before it writes anything. Any other run, such
// as FakeRows draws, stops at the row that has no value left. So does a run where a row drawn
// again finds no new value.
var ErrTooManyRows = errors.New("fejkdata: a unique column has too few values for the run's rows")

type tooManyRows struct{ error }

func (tooManyRows) Is(target error) bool { return target == ErrTooManyRows }

// newUniqueRows is nil for a record with no unique column.
func newUniqueRows(record engine.Record, seed uint64, entry string) *uniqueRows {
	u := &uniqueRows{seed: seed, entry: entry}
	for _, c := range record.UniqueColumns() {
		if c.Values != nil {
			u.dealt = append(u.dealt, &dealtColumn{UniqueColumn: c})
		} else {
			u.redrawn = append(u.redrawn, &redrawnColumn{UniqueColumn: c})
		}
	}
	if len(u.dealt)+len(u.redrawn) == 0 {
		return nil
	}
	return u
}

// refuse is the error of a run of rows rows that some column has too few values for, naming
// each such column: a dealt column prints each value once, and a redrawn one takes rows while the
// values of the earlier rows can't hold more than heldOdds of a draw.
func (u *uniqueRows) refuse(rows int) error {
	if u == nil {
		return nil
	}
	var short []error
	for _, c := range u.dealt {
		if rows > len(c.Values) {
			short = append(short, fmt.Errorf("column %q is unique and prints %d values, and the run asks for %d rows; ask for fewer, or %s", c.Name, len(c.Values), rows, seqFix))
		}
	}
	for _, c := range u.redrawn {
		if err := c.refuse(rows); err != nil {
			short = append(short, err)
		}
	}
	if short == nil {
		return nil
	}
	return u.tooMany(errors.Join(short...))
}

// refuse is the error of a run of rows rows, where the values of its earlier rows could hold more
// than heldOdds of a draw of c.
func (c *redrawnColumn) refuse(rows int) error {
	if rows <= 1 {
		return nil
	}
	// The factor forgives the rounding of odds added up, which can leave a share a hair short.
	most := math.Floor(c.Likeliest(heldOdds)*(1+1e-9)) + 1
	if float64(rows) <= most {
		return nil
	}
	why := "its likeliest value is drawn in more than three draws in four, so a row after it would find a new value in fewer than one draw in four"
	if most > 1 {
		why = fmt.Sprintf("its %s likeliest values are drawn in more than three draws in four, so a row after them would find a new value in fewer than one draw in four", wholeNumber(most))
	}
	if math.IsInf(c.Paths, 1) {
		return fmt.Errorf("column %q is unique, a run takes at most %s of its values, and the run asks for %d rows: %s; ask for fewer, or %s", c.Name, wholeNumber(most), rows, why, seqFix)
	}
	return fmt.Errorf("column %q is unique and prints at most %s values, of which a run takes at most %s, and the run asks for %d rows: %s; ask for fewer, or %s",
		c.Name, wholeNumber(c.Paths), wholeNumber(most), rows, why, seqFix)
}

func wholeNumber(n float64) string { return strconv.FormatFloat(n, 'f', 0, 64) }

// tooMany is err, which matches ErrTooManyRows and names the rows' entry where they have one.
func (u *uniqueRows) tooMany(err error) error {
	if u.entry == "" {
		return tooManyRows{fmt.Errorf("fejkdata: %w", err)}
	}
	return tooManyRows{fmt.Errorf("fejkdata: %s: %w", u.entry, err)}
}

// place gives r, row i's record, its value in each dealt column, and returns the hash of its
// value in each redrawn one, for admit. It fails where a dealt column has no value left.
func (u *uniqueRows) place(r *Record, i int) ([]uint64, error) {
	if u == nil {
		return nil, nil
	}
	for _, c := range u.dealt {
		order := c.dealing(u.seed)
		if i >= len(order) {
			return nil, u.tooMany(fmt.Errorf("column %q is unique and prints %d values, so it has none left for row %d; %s", c.Name, len(order), i+1, seqFix))
		}
		r.columns[c.Index].Value = order[i]
	}
	keys := make([]uint64, len(u.redrawn))
	for j, c := range u.redrawn {
		keys[j] = valueHash(r.columns[c.Index])
	}
	return keys, nil
}

// admit records the values place hashed into keys, and returns nil, where no earlier row
// printed any of them. Otherwise it records none, and returns a column an earlier row
// printed this row's value in. Only the goroutine reading the rows in order calls it.
func (u *uniqueRows) admit(keys []uint64) *redrawnColumn {
	if u == nil {
		return nil
	}
	for j, c := range u.redrawn {
		if c.seen.has(keys[j]) {
			return c
		}
	}
	for j, c := range u.redrawn {
		c.seen.add(keys[j])
	}
	return nil
}

// dealing is c's values in the order the run deals them: a draw by weight without replacement,
// as each value's exponential clock, running at its odds, rings (Efraimidis and Spirakis,
// "Weighted random sampling with a reservoir", 2006).
func (c *dealtColumn) dealing(seed uint64) []string {
	c.deal.Do(func() {
		rnd := drawstate.DealRand(seed, c.Index)
		rings := make([]float64, len(c.Values))
		c.order = make([]string, len(c.Values))
		for i := range rings {
			rings[i] = rnd.ExpFloat64() / c.Odds[i]
		}
		copy(c.order, c.Values)
		sort.Stable(dealOrder{c.order, rings})
	})
	return c.order
}

type dealOrder struct {
	values []string
	rings  []float64
}

func (d dealOrder) Len() int           { return len(d.values) }
func (d dealOrder) Less(i, j int) bool { return d.rings[i] < d.rings[j] }
func (d dealOrder) Swap(i, j int) {
	d.values[i], d.values[j] = d.values[j], d.values[i]
	d.rings[i], d.rings[j] = d.rings[j], d.rings[i]
}

// valueHash is the FNV-1a hash of c's text. It is the same in every process, so a run's bytes
// don't depend on a hash's seed. A null item that a unique column reads arrives as an empty
// text, so c is never a null here.
func valueHash(c Column) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(c.Value); i++ {
		h = (h ^ uint64(c.Value[i])) * 1099511628211
	}
	return h
}

// spent is the error of row i, which printed an earlier row's value in c in every redraw.
func (u *uniqueRows) spent(c *redrawnColumn, i int) error {
	return u.tooMany(fmt.Errorf("column %q is unique, and row %d printed a value of an earlier row in each of %d draws: the values no row has printed are too few, or too unlikely, for a draw to find one; ask for fewer rows, or %s", c.Name, i+1, redraws+1, seqFix))
}
