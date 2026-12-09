package fejkdata

import (
	"errors"
	"fmt"
	"github.com/larvit/fejkdata/internal/datafiles"
	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine"
	"github.com/larvit/fejkdata/internal/runplan"
	"strings"
)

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
