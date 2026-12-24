package fejkdata

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"sync"
	"time"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/datafiles"
	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/invariant"
	"github.com/larvit/fejkdata/internal/runplan"
)

// MaxRepeat caps a template's repeat, and caps the renders nested repeats multiply to
// along any one path. The repeat that [Generator.Write] streams, or [Generator.WriteEach] in a
// dataset entry, is capped by [MaxRunRepeat] instead. A dataset may write more rows than that in all.
const MaxRepeat = engine.MaxRepeat

// A bench of three readers seated as the README's Go audience ranked the name MaxRunRepeat over
// MaxRowCount, MaxRows and MaxTopRepeat. Two of the three ranked it first. Valid while no later
// bench of that audience ranks another first.

// MaxRunRepeat is the highest "repeat" that [Generator.Write] takes at the top of a template, and
// [Generator.WriteEach] in an entry of its dataset. A JSON number is read as a float64, which
// holds each whole number up to it exactly.
const MaxRunRepeat = engine.MaxRunRepeat

// Fails to compile where uint is narrower than 64 bits: docs/decisions.md#64-bit-targets-only
var _ [^uint(0)>>63 - 1]struct{}

// Generator generates fake data from a namespace tree. Create one with [New].
// It is safe for concurrent use; a sequence is reproducible only when drawn
// from one goroutine.
type Generator struct {
	// mu guards drawState, structs and root, which gains an indexed category on the
	// first call reaching it.
	mu        sync.Mutex
	drawState *drawstate.State
	root      tree.Folder // the categories as the node a path walks from, owned here so a walk allocates none
	structs   map[reflect.Type]structResult
	c         config // what New was given, which WriteEach and FakeRowsEach load a run of its own from
}

type config struct {
	seed       uint64
	seeded     bool
	today      time.Time
	sources    []datafiles.Source
	nilModules error
	// dataGiven is whether a data option was passed, even WithDataFS(), which loads none.
	dataGiven bool
}

// Option configures a [Generator].
type Option func(*config)

// WithSeed seeds the generator, as [New] requires: two generators with the same seed, date,
// data and versions emit identical sequences. For a new seed each run, set
// seed := rand.Uint64() (math/rand/v2), and log it to replay the run.
func WithSeed(seed uint64) Option {
	return func(c *config) { c.seed, c.seeded = seed, true }
}

// WithToday gives the date to treat as today, as [New] requires. Ages in {born(min,max,layout)}
// count from it, as does `today` in a date(from,to,layout) bound. It uses the calendar day the value shows in its own location and ignores the time
// of day; [New] refuses a year outside 1000 to 9999. Give time.Now() for the current date, or a
// fixed day to repeat a run's output on a later day.
func WithToday(today time.Time) Option {
	return func(c *config) { c.today = today }
}

// WithDataPath layers a data directory over what is loaded before it. Repeat it to
// layer several; the last wins a name clash.
func WithDataPath(dir string) Option {
	return func(c *config) {
		c.sources, c.dataGiven = append(c.sources, datafiles.Dir(dir)), true
	}
}

// WithDataFS layers modules, each a data tree held in an [fs.FS], over what is loaded
// before them, in order. A module may be a data package's FS, such as one of
// github.com/larvit/fejkdata/data's Modules, or an embed.FS of your own. WithDataFS()
// loads no data.
func WithDataFS(modules ...fs.FS) Option {
	return func(c *config) {
		for i, fsys := range modules {
			if fsys == nil {
				c.nilModules = errors.Join(c.nilModules, fmt.Errorf("fejkdata: WithDataFS module %d is nil", i+1))
				continue
			}
			c.sources = append(c.sources, datafiles.FS(fsys))
		}
		c.dataGiven = true
	}
}

var errNoSeed = errors.New(`fejkdata: no seed: add fejkdata.WithSeed(n), where the same n repeats a run's output; for a new seed each run, set n := rand.Uint64() (import "math/rand/v2") and log n to replay the run`)

var errNoToday = errors.New(`fejkdata: no date: add fejkdata.WithToday(day), the date to treat as today; give time.Now() for the current date, or a fixed day to repeat a run's output on a later day`)

var errNoData = errors.New(`fejkdata: no data: add fejkdata.WithDataFS(data.Modules()...) (import "github.com/larvit/fejkdata/data") for all shipped data, WithDataFS/WithDataPath for your own, or WithDataFS() for none`)

// ErrLoad marks data that fails to load: in New, or on the first call reaching a category
// of an indexed source.
var ErrLoad = engine.ErrLoad

// ErrInternal marks a broken invariant: a state that fejkdata's own code should never reach. It is a fault of fejkdata, never of the template or the data, and
// no call panics for it. The error says what broke; a report of it helps fix it.
var ErrInternal = invariant.Err

func configOf(opts []Option) (config, error) {
	var c config
	for _, opt := range opts {
		opt(&c)
	}
	return c, c.misuse()
}

// New builds a generator from the options' sources, merged in order with the last
// winning a name clash; it fails where no [WithSeed] gives the seed, no [WithToday] the
// date, or no [WithDataFS] or [WithDataPath] names the data to load. Each JSON file
// becomes a category named after the file (address.json -> "address") and each
// subdirectory a namespace segment.
// It errors on a missing directory, invalid JSON or invalid data. Given only
// WithDataFS() with no modules, New loads no data, and the generator renders templates
// that read none. A source whose .fejkdata.json carries an index, as each shipped
// module's does, loads each category on the first call reaching it. Data failing to
// load, in New or on that first call, gives an error matching [ErrLoad]. A category that reads
// the rows of a dataset, at /dataset, loads on the first call reaching it too: only
// [Generator.WriteEach], [Generator.FakeRowsEach] and [FakeRun] hold such rows, so any other call reaching it fails, and [Generator.List] leaves it out.
// Where the data itself holds a root category or folder named dataset, a read of /dataset reads
// that data, so New loads such a category as any other.
func New(opts ...Option) (*Generator, error) {
	c, err := configOf(opts)
	if err != nil {
		return nil, err
	}
	return invariant.Return(func() (*Generator, error) {
		data, err := engine.Compile(c.sources)
		if err != nil {
			return nil, fmt.Errorf("fejkdata: %w", err)
		}
		var readsRows map[string]bool
		if !data.HoldsRoot("dataset") {
			readsRows = runplan.RowReaders(categories(data.Reads()))
		}
		root, err := data.LoadHolding(func(path string) bool { return readsRows[path] })
		if err != nil {
			return nil, fmt.Errorf("fejkdata: %w", err)
		}
		return &Generator{drawState: drawstate.New(c.seed, c.today), root: root, c: c}, nil
	})
}

// List returns the sorted dotted paths Fake renders: each category and every field,
// column and linked table below it, a direct descent at a time, listing a level
// carrying a repeat but nothing below it. A field in a template's "hidden" is left out, though Fake
// still renders it. A choice consumes no segment, so a path
// continues through one only where every variant carries it. The error matches ErrInternal where
// fejkdata's own code broke an invariant, and is nil otherwise.
func (f *Generator) List() ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return invariant.Return(func() ([]string, error) { return engine.List(&f.root), nil })
}

// misuse names every mistake in the options, before any data loads.
func (c config) misuse() error {
	var err error
	if !c.dataGiven {
		err = errNoData
	}
	if !c.seeded {
		err = errors.Join(err, errNoSeed)
	}
	if c.today.IsZero() {
		err = errors.Join(err, errNoToday)
	} else if year := c.today.Year(); year < 1000 || year > 9999 {
		err = errors.Join(err, fmt.Errorf("fejkdata: WithToday: year %d is outside 1000 to 9999", year))
	}
	return errors.Join(err, c.nilModules)
}

// Builtins returns each way a template may call a function, sorted, with its args named,
// such as hex(n) for {hex(8)}. The list is the same in every program.
func Builtins() []string { return builtinfunc.Calls() }
