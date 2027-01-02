package fejkdata

import (
	"errors"
	"fmt"
	"sync"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/invariant"
	"github.com/larvit/fejkdata/internal/mistakes"
	"github.com/larvit/fejkdata/internal/runplan"
)

// Emit is one template of a run. A run's template is a category that holds a record, named by its
// path in Template, unlike the inline template [NewTemplate] compiles. Count is how many records
// of it the run writes. Where Per names another template of the run, Count is how many it writes
// for each record of that one; [FakeRun] says which records those are.
type Emit struct {
	Template string
	Count    int
	Per      string
}

// ErrRun marks a run that [FakeRun], [Generator.WriteEach] or [Generator.FakeRowsEach] refuses
// before it loads the data: its emits or its dataset, or what its templates read of each other, can't make a run. FakeRun's
// doc lists each case.
var ErrRun = errors.New("fejkdata: the run's templates cannot be written")

type runError struct{ error }

func (e runError) Unwrap() error      { return e.error }
func (runError) Is(target error) bool { return target == ErrRun }

// FakeRun writes several linked templates in one run. A template is a category, rendered as
// [Generator.FakeRecord] renders it. It reads the rows another template of the run wrote through
// {/dataset.<template>}, a table of that template's columns whose format is its first column:
// {/dataset.customers as c} keeps one customer, and {c.id} and {c.name} read that row. The template
// read is the parent, and the one reading it the child. A child reads a "hidden" field of its
// parent the same way, as the column it would write, though the parent's records hold no column
// for it. Every template of a run draws its hidden fields for each record, after its columns.
//
// A child picks a row of its parent at random, each row as likely as the next. Where the parent's
// template holds a "weight" naming one of its columns or hidden fields, the child picks each row by
// the number that column holds, as a table's "weight" weighs its rows. An emit whose Per names its
// parent instead writes Count records for each record of that parent, in the parent's order: its
// record i, counted from 0, reads the parent's record i/Count wherever it reads the parent,
// whatever the weight. A read with a where clause or a unique draw still picks among all the
// parent's records.
//
// FakeRun calls write once per emit, with Count as the records to write in all: an emit of 5 per
// row of a parent of 100 arrives with Count 500. Each call of fake renders that template's next
// record. A child reads its parent's first Count records, the ones fake returns. FakeRun renders
// them once before the first write as well, and holds of each only the first column, the column a
// weight names and the columns a child reads. Where that leaves any record as one empty cell, it
// holds every column of that template's records. The emits come in the order given, save that a
// parent moves ahead of its first child. opts are those of [New]. A template draws from the seed
// and its own name, so its records stay the same whatever else the run names, and a {seq()} counts
// within one template. Each record draws from those and its number, so what one record draws
// doesn't change the next. Until a template's write returns, FakeRun draws its records on every CPU
// that runtime.GOMAXPROCS gives, before its fake asks for them, and the records don't depend on
// the number of CPUs.
//
// FakeRun loads the data once. A category that reads a template's rows loads when a template first
// reaches it. Where no template of the run reaches such a category, FakeRun checks only that it
// compiles: a reference in it that names nothing doesn't fail the run. A fake renders its own
// template's records, also after its write returned. The fake of an emit with a Per returns an
// error once it is called more than Count times, since no parent's record is left for that record.
//
// FakeRun returns an error before the first write in each of these cases. The error matches [ErrRun]
// where:
//   - emits is empty, or an emit names no category, a category twice or a count below 0;
//   - a template reads the rows of a template the run doesn't name;
//   - a template draws afresh from another template the run writes, as {/customers} does;
//     {/dataset.customers} reads the rows written instead;
//   - a template with a count in all above 0 reads the rows of one with count 0;
//   - a template reads its own rows, or two templates read each other's;
//   - an emit's Per names its own template, or one the run doesn't name;
//   - an emit's Per names a template that its own reads no row of;
//   - an emit's count in all is more than an int holds;
//   - the data holds a root entry named dataset.
//
// The error matches [ErrLoad] where the data fails to load, as it does where a child reads a column
// its parent lacks or a parent's weight column holds a text that is no weight. It is the error of
// [New] where opts are refused. After that, FakeRun returns the first error write returns, as it is.
//
// The list holds the warnings [Generator.Write] returns, for each emit in the order written, each
// naming its emit's template.
func FakeRun(emits []Emit, write func(e Emit, fake func() (*Record, error)) error, opts ...Option) (warnings []string, err error) {
	c, err := configOf(opts)
	if err != nil {
		return nil, err
	}
	err = invariant.Catch(func() error {
		r, err := newRun(c, planned(emits), nil)
		if r != nil {
			warnings = r.warnings
		}
		if err != nil {
			return err
		}
		return r.each(func(e runplan.Entry, records *runRecords) error {
			return write(Emit{Template: e.Name, Count: e.Count, Per: e.Per}, records.next)
		})
	})
	return warnings, err
}

// newRun plans the run of entries over c's data and inline, the template of each entry written
// inline by its category, and loads it, returning any error of its plan or data. An error of
// inline is the template's, and matches no ErrLoad. Where an entry stops as its rows are made for
// another, the run comes back beside the error, since it holds the warnings.
func newRun(c config, entries []runplan.Entry, inline map[string]string) (*runOf, error) {
	data, err := engine.Compile(c.sources)
	if err != nil {
		return nil, fmt.Errorf("fejkdata: %w", err)
	}
	if err := data.Merge(entryFiles(inline)); err != nil {
		return nil, entryError{fmt.Errorf("fejkdata: %w", err), inline}
	}
	compiled, unloaded := data.References()
	plan, err := runplan.New(entries, categories(compiled), unloaded)
	if err != nil {
		return nil, runError{fmt.Errorf("fejkdata: %w", err)}
	}
	r := &runOf{plan: plan, c: c, inline: inline}
	if r.root, err = data.LoadHolding(r.held); err != nil {
		return nil, fmt.Errorf("fejkdata: %w", err)
	}
	return r, r.dryLoad()
}

// planned is emits as entries of a run, each named by the category it renders.
func planned(emits []Emit) []runplan.Entry {
	out := make([]runplan.Entry, len(emits))
	for i, e := range emits {
		out[i] = runplan.Entry{Name: e.Template, Category: e.Template, Count: e.Count, Per: e.Per}
	}
	return out
}

func categories(compiled []engine.CategoryReads) []runplan.Category {
	out := make([]runplan.Category, len(compiled))
	for i, c := range compiled {
		out[i] = runplan.Category(c)
	}
	return out
}

// runOf is a planned run, the config it draws with, and the data, loaded once for the whole run.
// A category that reads an entry's rows loads when an entry reaching it loads, after dryLoad has
// added those rows, and so does an entry written inline, so that dryLoad tells its mistakes from
// the data's. dryLoad loads every entry before any of its records is drawn, so the workers drawing
// them only read root.
type runOf struct {
	plan   runplan.Plan
	c      config
	root   tree.Folder
	inline map[string]string // the template of each entry written inline, by its category
	// warnings are the load's, of each entry in the plan's order.
	warnings []string
	read     int // the size of the rows added for other entries to read, as maxReadRows counts it
}

// held reports whether the load of the run's data holds back the category at path: an entry
// written inline, and each category that reads one or reads an entry's rows.
func (r *runOf) held(path string) bool {
	return r.isInline(path) || r.plan.ReadsRows(path) || r.plan.DrawsFrom(path, r.isInline)
}

func (r *runOf) isInline(category string) bool {
	_, written := r.inline[category]
	return written
}

// each calls write for each entry in the plan's order, with the reader of its records.
func (r *runOf) each(write func(e runplan.Entry, records *runRecords) error) error {
	for _, e := range r.plan.Entries {
		if err := r.written(e, write); err != nil {
			return err
		}
	}
	return nil
}

func (r *runOf) written(e runplan.Entry, write func(e runplan.Entry, records *runRecords) error) error {
	records := r.records(e, e.Count, false)
	defer records.stop()
	return write(e, records)
}

// runRecords reads one entry's records, from its first.
type runRecords struct {
	mu     sync.Mutex
	reader *rowReader
}

func (rs *runRecords) next() (*Record, error) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return invariant.Return(func() (*Record, error) {
		drawn, err := rs.reader.read()
		return drawn.record, err
	})
}

// stop ends the drawing ahead of the last record read. next still reads the records after it.
func (rs *runRecords) stop() {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	rs.reader.stop()
}

// records reads e's records, which are drawn on every CPU where count, the records its caller is
// to read, is more than one batch after the first record. The caller stops it once it has read them.
// It draws e's hidden fields after its columns, and keeps them as columns only where hidden is
// set: a child reads them in the rows dryLoad adds, and write doesn't get any. They are drawn with
// hidden set or not, so dryLoad's records of an entry are the ones write gets. Every entry draws
// them, read by a child or not, so its records stay the same whatever else the run names.
//
// Each call holds a draw state of its own, with counters from 0, and seeds it for each record from
// the seed, the entry's name and the record's number, as Write seeds a row. So its next, called
// after its write returned, still draws its own entry's records, and what one record draws doesn't
// move the next record's values.
func (r *runOf) records(e runplan.Entry, count int, hidden bool) *runRecords {
	seed := runplan.Seed(r.c.seed, e.Name)
	rows := rowRun{state: drawstate.New(seed, r.c.today), seed: seed, count: count, unique: r.unique(e, seed)}
	return &runRecords{reader: rows.reader(r.drawer(e, hidden, rows.unique))}
}

// unique is what keeps the unique columns of e's records apart, nil for none. It is nil too
// for an entry that fails to load, whose first record then fails with the load's error.
func (r *runOf) unique(e runplan.Entry, seed uint64) *uniqueRows {
	record, err := engine.RecordAt(drawstate.New(0, r.c.today), &r.root, e.Category)
	if err != nil {
		return nil
	}
	if parent := r.plan.Per(e.Name); parent != "" {
		return uniqueRowsOf(record.UniqueColumnsPer(&r.root, runplan.TablePath(parent), r.plan.Each(e.Name)), seed, e.Name)
	}
	return newUniqueRows(record, seed, e.Name)
}

func (r *runOf) drawer(e runplan.Entry, hidden bool, unique *uniqueRows) drawRow {
	parent, each := r.plan.Per(e.Name), r.plan.Each(e.Name)
	parents := r.tableRows(parent)
	return func(s *drawstate.State, i int) (row, error) {
		if each > 0 {
			if i/each >= parents {
				return row{}, fmt.Errorf("fejkdata: %s holds %d records for each of the %d of %s, and its fake was called for one more", e.Name, each, parents, parent)
			}
			// Each read of the parent's table in this record takes this row, in place of a draw.
			s.FixRow(runplan.TablePath(parent), i/each)
		}
		record, err := engine.RecordAt(s, &r.root, e.Category)
		if err != nil {
			return row{}, fmt.Errorf("fejkdata: %w", err)
		}
		drawn := renderRecord(s, record.WithHidden())
		placed, err := unique.place(drawn, i)
		if err != nil {
			return row{}, err
		}
		if !hidden {
			drawn.columns = drawn.columns[:record.WrittenCount()]
		}
		return row{record: drawn, unique: placed}, nil
	}
}

// tableRows is the rows that the table of entry's records holds: its count in all, or 1 at count
// 0, since a table can't be empty.
func (r *runOf) tableRows(entry string) int {
	for _, e := range r.plan.Entries {
		if e.Name == entry {
			return max(e.Count, 1)
		}
	}
	return 1
}

// load loads what e's records reach, so the workers that draw them only read root.
func (r *runOf) load(e runplan.Entry) error {
	if _, err := engine.RecordAt(drawstate.New(0, r.c.today), &r.root, e.Category); err != nil {
		return fmt.Errorf("fejkdata: %w", err)
	}
	return nil
}

// dryLoad takes one entry at a time, so data that fails to load fails before the first record is
// written. It goes in the order the entries are written, which loads an entry after those whose rows
// it reads were added. A mistake in an entry written inline is reported as that entry's, with the
// mistake of each other such entry. An entry that needs the rows of a mistaken one is left unread:
// its own mistakes show once that one is fixed.
func (r *runOf) dryLoad() error {
	var found entryMistakes
	left := map[string]bool{}
	for _, e := range r.plan.Entries {
		if r.plan.Needs(e, left) {
			left[e.Name] = true
			continue
		}
		mistake, err := r.tryEntry(e)
		if err != nil {
			return err
		}
		if mistake != nil {
			left[e.Name] = true
			found = append(found, entryMistake(e, r.inline, mistake))
		}
	}
	return found.asError()
}

// tryEntry loads e and draws from it. A failure that is a mistake in e's own template, written
// inline, is mistake, and any other is err. Two failures aren't e's own: errReadRows, and the load
// error of data that e reaches. That error carries no place in an entry written inline.
func (r *runOf) tryEntry(e runplan.Entry) (mistake, err error) {
	inline := r.isInline(e.Category)
	if err := r.load(e); err != nil {
		var none engine.NoColumnsError
		inEntry := func(at mistakes.Place) bool { return r.isInline(at.Root) }
		if inline && (errors.As(err, &none) || mistakes.In(err, inEntry)) {
			return err, nil
		}
		return nil, err
	}
	err = r.drawAhead(e)
	if inline && !errors.Is(err, errReadRows) {
		return err, nil
	}
	return nil, err
}

// drawAhead draws from e, which is loaded, before the run's first record. Where a child reads e, it
// renders all of e's rows and adds them to the data, as the table that child's load reads. Otherwise
// it renders one record.
func (r *runOf) drawAhead(e runplan.Entry) error {
	unique := r.unique(e, 0)
	warnings, err := unique.refuse(e.Count)
	if err != nil {
		return err
	}
	r.warnings = append(r.warnings, warnings...)
	if r.plan.IsRead(e) {
		return r.addRows(e)
	}
	_, err = r.records(e, 1, true).next()
	return err
}
