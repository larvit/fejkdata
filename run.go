package fejkdata

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/larvit/fejkdata/internal/datafiles"
	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine"
	"github.com/larvit/fejkdata/internal/engine/tree"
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

// ErrRun marks a run that [FakeRun] refuses before it loads the data: its emits, or what its
// templates read of each other, can't make a run. FakeRun's doc lists each case.
var ErrRun = errors.New("fejkdata: the run's templates cannot be written")

type runError struct{ error }

func (e runError) Unwrap() error      { return e.error }
func (runError) Is(target error) bool { return target == ErrRun }

// FakeRun writes several linked templates in one run. A template is a category, rendered as
// [Generator.FakeRecord] renders it. It reads the rows another template of the run wrote through
// {/run.<template>}, a table of that template's columns whose format is its first column:
// {/run.customers as c} keeps one customer, and {c.id} and {c.name} read that row. The template
// read is the parent, and the one reading it the child. A child reads a "hidden" field of its
// parent the same way, as the column it would write, though the parent's records hold no column
// for it. Every template of a run draws its hidden fields for each record, after its columns.
//
// A child picks a row of its parent at random, each row as likely as the next. Where the parent's
// template holds a "weight" naming one of its columns or hidden fields, the child picks each row by
// the number that column holds, as a table's "weight" weighs its rows. An emit whose Per names its
// parent instead writes Count records for each record of that parent, in the parent's order: its
// record i, counted from 0, reads the parent's record i/Count wherever it reads the parent,
// whatever the weight. A read with a where clause or a distinct draw still picks among all the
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
// within one template.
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
//     {/run.customers} reads the rows written instead;
//   - a template with a count in all above 0 reads the rows of one with count 0;
//   - a template reads its own rows, or two templates read each other's;
//   - an emit's Per names its own template, or one the run doesn't name;
//   - an emit's Per names a template that its own reads no row of;
//   - an emit's count in all is more than an int holds;
//   - the data holds a root entry named run.
//
// The error matches [ErrLoad] where the data fails to load, as it does where a child reads a column
// its parent lacks or a parent's weight column holds a text that is no weight. It is the error of
// [New] where opts are refused. After that, FakeRun returns the first error write returns, as it is.
func FakeRun(emits []Emit, write func(e Emit, fake func() (*Record, error)) error, opts ...Option) error {
	r, err := newRun(emits, opts...)
	if err != nil {
		return err
	}
	return r.fake(write)
}

// newRun plans the run of emits and loads its data, returning any error of its options, plan or data.
func newRun(emits []Emit, opts ...Option) (*runOf, error) {
	c, err := configOf(opts)
	if err != nil {
		return nil, err
	}
	data, err := engine.Compile(c.sources)
	if err != nil {
		return nil, fmt.Errorf("fejkdata: %w", err)
	}
	compiled, unloaded := data.References()
	plan, err := runplan.New(planned(emits), categories(compiled), unloaded)
	if err != nil {
		return nil, runError{fmt.Errorf("fejkdata: %w", err)}
	}
	root, err := data.LoadHolding(plan.ReadsRows)
	if err != nil {
		return nil, fmt.Errorf("fejkdata: %w", err)
	}
	return &runOf{plan: plan, c: c, root: root}, nil
}

func planned(emits []Emit) []runplan.Emit {
	out := make([]runplan.Emit, len(emits))
	for i, e := range emits {
		out[i] = runplan.Emit(e)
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
// A category that reads a template's rows loads on the first render reaching it, after dryLoad has
// added those rows.
type runOf struct {
	plan runplan.Plan
	c    config
	// mu guards root, which gains a category on the first render reaching it.
	mu   sync.Mutex
	root tree.Folder
}

func (r *runOf) fake(write func(e Emit, fake func() (*Record, error)) error) error {
	if err := r.dryLoad(); err != nil {
		return err
	}
	for _, planned := range r.plan.Emits {
		e := Emit(planned)
		if err := write(e, r.records(e.Template, false)); err != nil {
			return err
		}
	}
	return nil
}

// records returns a function that renders template's next record on each call, from its first.
// It draws the template's hidden fields after its columns, and keeps them as columns only where
// hidden is set: a child reads them in the rows dryLoad adds, and write doesn't get any. They are
// drawn with hidden set or not, so dryLoad's records of a template are the ones write gets. Every
// template draws them, read by a child or not, so its records stay the same whatever else the run
// names.
//
// Each such function holds a draw state of its own, made from the seed and the template's name,
// so a function called after its write returned still draws its own template's records.
func (r *runOf) records(template string, hidden bool) func() (*Record, error) {
	state := drawstate.New(runplan.Seed(r.c.seed, template), r.c.today)
	parent, each, drawn := r.plan.Per(template), r.plan.Each(template), 0
	parents := r.tableRows(parent)
	return func() (*Record, error) {
		r.mu.Lock()
		defer r.mu.Unlock()
		if each > 0 {
			if drawn/each >= parents {
				return nil, fmt.Errorf("fejkdata: %s holds %d records for each of the %d of %s, and its fake was called for one more", template, each, parents, parent)
			}
			state.FixRow(runplan.TablePath(parent), drawn/each)
			drawn++
		}
		record, err := engine.RecordAt(state, &r.root, template)
		if err != nil {
			return nil, fmt.Errorf("fejkdata: %w", err)
		}
		drawn := renderRecord(state, record.WithHidden())
		if !hidden {
			drawn.columns = drawn.columns[:record.WrittenCount()]
		}
		return drawn, nil
	}
}

// tableRows is the rows that the table of template's records holds: its count in all, or 1 at count
// 0, since a table can't be empty.
func (r *runOf) tableRows(template string) int {
	for _, e := range r.plan.Emits {
		if e.Template == template {
			return max(e.Count, 1)
		}
	}
	return 1
}

// dryLoad renders the rows of each template a child reads, and one record of any other, so data
// that fails to load fails before the first record is written. It adds those rows to the data, as
// the table their children read.
func (r *runOf) dryLoad() error {
	for _, planned := range r.plan.Emits {
		e := Emit(planned)
		fake := r.records(e.Template, true)
		if !r.plan.IsRead(e.Template) {
			if _, err := fake(); err != nil {
				return err
			}
			continue
		}
		if err := r.addRows(e, fake); err != nil {
			return err
		}
	}
	return nil
}

// addRows renders e's rows with fake and adds them to the data, as the table e's children read.
// It tells that table which field of e's template wrote each column, and to weigh its rows by the
// column that template's "weight" names. At count 0 the table weighs no row: it holds one record
// that no child reads, whose weight may be 0.
func (r *runOf) addRows(e Emit, fake func() (*Record, error)) error {
	weight, err := r.rowWeight(e.Template)
	if err != nil {
		return err
	}
	if e.Count == 0 {
		weight = ""
	}
	tsv, err := r.rowsOf(e, fake, weight)
	if err != nil {
		return err
	}
	if err := engine.Add(&r.root, datafiles.Files(runplan.Table(e.Template, tsv, weight))); err != nil {
		return tableError(e.Template, weight, err)
	}
	engine.WrittenBy(&r.root, runplan.TablePath(e.Template), e.Template)
	return nil
}

// tableError is the error of a run for err, which the table of template's records failed to load
// with. That table's file is one the run made, so where the template weighs its rows, tableError
// names the template and its weight column, and says which record a line of the table is.
func tableError(template, weight string, err error) error {
	if weight == "" {
		return fmt.Errorf("fejkdata: %w", err)
	}
	return fmt.Errorf("fejkdata: %s weighs its records by %s, which must hold a number of 0 or more in each and more than 0 in one; in the table of its records, line 2 is the first record: %w", template, weight, err)
}

// rowWeight is the header cell of the column template's "weight" names, empty where it names none.
func (r *runOf) rowWeight(template string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, err := engine.RecordAt(drawstate.New(0, r.c.today), &r.root, template)
	if err != nil {
		return "", fmt.Errorf("fejkdata: %w", err)
	}
	return tsvCell(record.RowWeight()), nil
}

// rowsOf renders e's Count records with fake, as the TSV of the rows a child reads, under their
// header. It keeps the columns the plan keeps, the first column too, since that is the table's
// format, and the one whose header cell is weight, which the table weighs its rows by. A TSV holds
// no row whose only cell is empty. Where the kept columns leave a record as one empty cell, rowsOf
// renders the records again with every column.
func (r *runOf) rowsOf(e Emit, fake func() (*Record, error), weight string) (string, error) {
	tsv, err := rowsKeeping(e, fake, func(i int, name string) bool {
		return i == 0 || tsvCell(name) == weight || r.plan.Keeps(e.Template, tsvCell(name))
	})
	if errors.As(err, &emptyRowError{}) {
		return rowsKeeping(e, r.records(e.Template, true), func(int, string) bool { return true })
	}
	return tsv, err
}

// emptyRowError names a record whose kept columns are one empty cell.
type emptyRowError struct {
	template string
	record   int
}

func (e emptyRowError) Error() string {
	return fmt.Sprintf("fejkdata: %s: record %d holds one column, empty or null, which no child can read as a row; give %s a second column", e.template, e.record, e.template)
}

// rowsKeeping is rowsOf's TSV, holding each column for which keep, given its place and name,
// returns true. A table can't be empty, so at count 0 it renders one record.
func rowsKeeping(e Emit, fake func() (*Record, error), keep func(i int, name string) bool) (string, error) {
	var tsv strings.Builder
	for i := 0; i < max(e.Count, 1); i++ {
		record, err := fake()
		if err != nil {
			return "", err
		}
		record = keeping(record, keep)
		if i == 0 {
			tsv.WriteString(record.TSVHeader() + "\n")
		}
		line := record.TSVLine()
		if line == "" {
			return "", emptyRowError{e.Template, i + 1}
		}
		tsv.WriteString(line + "\n")
	}
	return tsv.String(), nil
}

func keeping(record *Record, keep func(i int, name string) bool) *Record {
	kept := &Record{}
	for i, c := range record.columns {
		if keep(i, c.Name) {
			kept.columns = append(kept.columns, c)
		}
	}
	return kept
}
