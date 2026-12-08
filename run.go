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
// of it the run writes.
type Emit struct {
	Template string
	Count    int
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
// for it. So every template of a run draws its hidden fields for each record, after its columns.
//
// FakeRun calls write once per emit, and each call of fake renders that template's next record.
// A child reads its parent's first Count records, the ones fake returns. FakeRun renders them once
// before the first write as well. The emits come in the order given, save that a parent moves ahead
// of its first child. opts are those of [New]. A template draws from the seed and its own name, so
// its records stay the same whatever else the run names, and a {seq()} counts within one template.
//
// FakeRun loads the data once. A category that reads a template's rows loads when a template first
// reaches it. Where no template of the run reaches such a category, FakeRun checks only that it
// compiles: a reference in it that names nothing doesn't fail the run. A fake renders its own
// template's records, also after its write returned.
//
// FakeRun returns an error before the first write in each of these cases. The error matches [ErrRun]
// where:
//   - emits is empty, or an emit names no category, a category twice or a count below 0;
//   - a template reads the rows of a template the run doesn't name;
//   - a template draws afresh from another template the run writes, as {/customers} does;
//     {/run.customers} reads the rows written instead;
//   - a template with a count above 0 reads the rows of one with count 0;
//   - a template reads its own rows, or two templates read each other's;
//   - the data holds a root entry named run.
//
// The error matches [ErrLoad] where the data fails to load, as it does where a child reads a column
// its parent lacks, and it is the error of [New] where opts are refused. After that, FakeRun returns
// the first error write returns, as it is.
func FakeRun(emits []Emit, write func(e Emit, fake func() (*Record, error)) error, opts ...Option) error {
	c, err := configOf(opts)
	if err != nil {
		return err
	}
	data, err := engine.Compile(c.sources)
	if err != nil {
		return fmt.Errorf("fejkdata: %w", err)
	}
	compiled, unloaded := data.References()
	plan, err := runplan.New(planned(emits), categories(compiled), unloaded)
	if err != nil {
		return runError{fmt.Errorf("fejkdata: %w", err)}
	}
	root, err := data.LoadHolding(plan.ReadsRows)
	if err != nil {
		return fmt.Errorf("fejkdata: %w", err)
	}
	return (&runOf{plan: plan, c: c, root: root}).fake(write)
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
		if err := write(e, r.records(e.Template)); err != nil {
			return err
		}
	}
	return nil
}

// records returns a function that renders template's next record on each call, from its first,
// as write gets it: without the hidden fields that rows draws after its columns.
func (r *runOf) records(template string) func() (*Record, error) {
	rows := r.rows(template)
	return func() (*Record, error) {
		record, written, err := rows()
		if err != nil {
			return nil, err
		}
		record.columns = record.columns[:written]
		return record, nil
	}
}

// rows returns a function that renders template's next record on each call, from its first, as a
// child reads it: its written columns, then its hidden fields as columns. It also returns how
// many columns are written. Every template draws its hidden fields, read or not, so its records
// stay the same whatever else the run names.
//
// Each such function holds a draw state of its own, made from the seed and the template's name: so
// dryLoad's records of a template are the ones write gets, and a function called after its write
// returned still draws its own template's records.
func (r *runOf) rows(template string) func() (record *Record, written int, err error) {
	state := drawstate.New(runplan.Seed(r.c.seed, template), r.c.today)
	return func() (*Record, int, error) {
		r.mu.Lock()
		defer r.mu.Unlock()
		record, err := engine.RecordAt(state, &r.root, template)
		if err != nil {
			return nil, 0, fmt.Errorf("fejkdata: %w", err)
		}
		return renderRecord(state, record.WithHidden()), record.WrittenCount(), nil
	}
}

// dryLoad renders the rows of each template a child reads, and one record of any other, so data
// that fails to load fails before the first record is written. It adds those rows to the data, as
// the table their children read.
func (r *runOf) dryLoad() error {
	for _, planned := range r.plan.Emits {
		e := Emit(planned)
		fake := r.rows(e.Template)
		if !r.plan.IsRead(e.Template) {
			if _, _, err := fake(); err != nil {
				return err
			}
			continue
		}
		tsv, err := rowsOf(e, fake)
		if err != nil {
			return err
		}
		if err := r.addRows(e.Template, tsv); err != nil {
			return err
		}
	}
	return nil
}

// addRows adds the rows template wrote to the data, as the table its children read, and tells
// that table which field of template wrote each column.
func (r *runOf) addRows(template, tsv string) error {
	if err := engine.Add(&r.root, datafiles.Files(runplan.Table(template, tsv))); err != nil {
		return fmt.Errorf("fejkdata: %w", err)
	}
	engine.WrittenBy(&r.root, runplan.TablePath(template), template)
	return nil
}

// rowsOf renders e's Count records with fake, as the TSV of the rows a child reads, under their
// header. A table can't be empty, so at count 0 rowsOf renders one record.
func rowsOf(e Emit, fake func() (*Record, int, error)) (string, error) {
	var tsv strings.Builder
	for i := 0; i < max(e.Count, 1); i++ {
		record, _, err := fake()
		if err != nil {
			return "", err
		}
		if i == 0 {
			tsv.WriteString(record.TSVHeader() + "\n")
		}
		line := record.TSVLine()
		if line == "" {
			return "", fmt.Errorf("fejkdata: %s: record %d holds one column, empty or null, which no child can read as a row; give %s a second column", e.Template, i+1, e.Template)
		}
		tsv.WriteString(line + "\n")
	}
	return tsv.String(), nil
}
