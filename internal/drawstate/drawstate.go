// Package drawstate holds a generator's seeded randomness, its {seq()} counters, the date it
// treats as today and the buffers its renders write to.
package drawstate

import (
	"maps"
	"math/rand/v2"
	"sort"
	"time"
)

// State is one generator's draw state, kept across its renders.
type State struct {
	pcg      *rand.PCG
	rand     *rand.Rand
	counters map[string]uint64
	today    time.Time
	// fixed is, by a table's path, the row every draw over that whole table returns; see FixRow.
	fixed map[string]int
	// Text is the buffer a render writes its text to. Columns holds, for each column a record
	// wrote to Text, its index and then where its text ends in Text. Both outlive a render, so
	// the next one reuses the memory this one grew, unless the render package dropped Text for
	// growing too large.
	Text    []byte
	Columns []int
}

// New builds the state a seed and a date reproduce. It keeps the calendar day the date shows in its
// own location, stored as midnight UTC.
func New(seed uint64, today time.Time) *State {
	year, month, day := today.Date()
	return seeded(seed, time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}

func seeded(seed uint64, today time.Time) *State {
	pcg := rand.NewPCG(seed, seed^golden)
	return &State{pcg: pcg, rand: rand.New(pcg), counters: map[string]uint64{}, today: today}
}

const golden = 0x9e3779b97f4a7c15

// RunSeed draws the seed of one run of rows, which SeedRow takes.
func (s *State) RunSeed() uint64 { return s.rand.Uint64() }

// SeedRow makes s draw one row of a run: the row numbered row, of the run whose seed is run,
// whatever s drew before. So a run's rows can be drawn in any order, on any number of states,
// and one row's draws don't move the next row's. The seed is output number row of SplitMix64
// seeded with run, as java.util.SplittableRandom mixes it, so two rows of a run get two seeds.
func (s *State) SeedRow(run uint64, row int) {
	seed := mix(run + (uint64(row)+1)*golden)
	s.pcg.Seed(seed, mix(seed))
}

// SeedRedraw makes s draw row of the run again, as its attempt numbered attempt, from 1: a row
// whose unique column printed an earlier row's value. Each attempt seeds the row as SeedRow
// would in another run, so the bytes of a redrawn row depend on the run, the row and the
// attempt alone.
func (s *State) SeedRedraw(run uint64, row, attempt int) {
	s.SeedRow(mix(run^uint64(attempt)*redrawStream), row)
}

// redrawStream is odd, so each attempt gives SeedRedraw another run seed.
const redrawStream = 0xd1342543de82ef95

// DealRand draws the order a run deals the values of its column numbered column in: seeded from
// the run and the column, whatever any row drew.
func DealRand(run uint64, column int) *rand.Rand {
	seed := mix(run ^ (uint64(column)+1)*redrawStream)
	return rand.New(rand.NewPCG(seed, mix(seed)))
}

// Restore sets s's counters to counts, a copy Counts returned: the row drawn since is drawn again.
// It refills the map in place, since the generator that Rows hands it to counts on in it.
func (s *State) Restore(counts map[string]uint64) {
	clear(s.counters)
	maps.Copy(s.counters, counts)
}

func mix(z uint64) uint64 {
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// Worker is a state that draws rows of a run beside s, on a goroutine of its own: it has s's
// date, counters of its own, which CountFrom sets, and buffers of its own. Seed it with SeedRow
// before a draw.
func (s *State) Worker() *State { return seeded(0, s.today) }

// Rows is a state that draws the rows of a run in row order: it has s's date and counts on s's
// counters, and draws from a stream of its own, so the rows leave s's next draw where it was.
// Seed it with SeedRow before a draw.
func (s *State) Rows() *State {
	rows := seeded(0, s.today)
	rows.counters = s.counters
	return rows
}

// Steps is the model by which a run's rows are drawn ahead of the rows before them: every row
// moves the counters as the run's first row did. from holds each counter before that row, and by
// how far the row moved each one it moved, so a counter holds from + by × i before row i, whatever
// state draws that row. CountFrom sets a state's counters so, and CountsAt says whether a state
// still holds them after a row. A row after which it doesn't broke the model, and the rows drawn
// ahead of it are drawn again in order.
type Steps struct{ from, by map[string]uint64 }

// Counts is a copy of s's counters, for StepsSince to take after a row.
func (s *State) Counts() map[string]uint64 { return maps.Clone(s.counters) }

// StepsSince is the steps of the one row s drew since Counts returned before.
func (s *State) StepsSince(before map[string]uint64) Steps {
	by := map[string]uint64{}
	for key, count := range s.counters {
		if count != before[key] {
			by[key] = count - before[key]
		}
	}
	return Steps{from: before, by: by}
}

// CountFrom sets each counter that steps moves to what it holds before row, and leaves the others.
func (s *State) CountFrom(steps Steps, row int) {
	for key, by := range steps.by {
		s.counters[key] = steps.from[key] + uint64(row)*by
	}
}

// CountsAt is whether s holds the counters that CountFrom sets a Worker's to before row, and no
// other. A Worker that CountFrom set before one row, and for which CountsAt held after each row
// it drew, moved the counters in every row as the first row did, and moved no other counter.
func (s *State) CountsAt(steps Steps, row int) bool {
	if len(s.counters) != len(steps.by) {
		return false
	}
	for key, by := range steps.by {
		if s.counters[key] != steps.from[key]+uint64(row)*by {
			return false
		}
	}
	return true
}

func (s *State) IntN(n int) int { return s.rand.IntN(n) }

func (s *State) Float64() float64 { return s.rand.Float64() }

// Today is the date to treat as today, at midnight UTC.
func (s *State) Today() time.Time { return s.today }

// Weighted draws an index into cum, a running sum of weights of 0 or more with a positive total,
// with odds by weight, so an index of weight 0 is never drawn.
func (s *State) Weighted(cum []float64) int {
	total := cum[len(cum)-1]
	x := s.Float64() * total
	// x stays below total: a product of a float64 under 1 and a positive float64 rounds below it.
	return sort.Search(len(cum), func(i int) bool { return cum[i] > x })
}

// Seq advances the counter {seq(key)} reads, or {seq()} for an empty key, and returns it.
func (s *State) Seq(key string) uint64 {
	s.counters[key]++
	return s.counters[key]
}

// FixRow makes every draw over the whole table at path return row, until the next FixRow of that
// path. A run of linked templates calls it before each record of a template counted per row of
// its parent, with that record's parent row.
func (s *State) FixRow(path string, row int) {
	if s.fixed == nil {
		s.fixed = map[string]int{}
	}
	s.fixed[path] = row
}

// FixedRow is the row FixRow fixed for the table at path, if any.
func (s *State) FixedRow(path string) (row int, fixed bool) {
	if s.fixed == nil {
		return 0, false
	}
	row, fixed = s.fixed[path]
	return row, fixed
}
