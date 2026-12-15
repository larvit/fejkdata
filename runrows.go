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

// addRows renders e's rows and adds them to the data, as the table e's children read.
// It tells that table which field of e's template wrote each column, and to weigh its rows by the
// column that template's "weight" names. At count 0 the table weighs no row: it holds one record
// that no child reads, whose weight may be 0.
func (r *runOf) addRows(e runplan.Emit) error {
	weight, err := r.rowWeight(e.Category)
	if err != nil {
		return err
	}
	if e.Count == 0 {
		weight = ""
	}
	tsv, err := r.rowsOf(e, weight)
	if err != nil {
		return err
	}
	if err := engine.Add(&r.root, datafiles.Files(runplan.Table(e.Name, tsv, weight))); err != nil {
		return tableError(e.Name, weight, err)
	}
	engine.WrittenBy(&r.root, runplan.TablePath(e.Name), e.Category)
	return nil
}

// tableError is the error of a run for err, which the table of entry's records failed to load
// with. That table's file is one the run made, so where the entry weighs its rows, tableError
// names the entry and its weight column, and says which record a line of the table is.
func tableError(entry, weight string, err error) error {
	if weight == "" {
		return fmt.Errorf("fejkdata: %w", err)
	}
	return fmt.Errorf("fejkdata: %s weighs its records by %s, which must hold a number of 0 or more in each and more than 0 in one; in the table of its records, line 2 is the first record: %w", entry, weight, err)
}

// rowWeight is the header cell of the column that the "weight" of the record at category names,
// empty where it names none.
func (r *runOf) rowWeight(category string) (string, error) {
	record, err := engine.RecordAt(drawstate.New(0, r.c.today), &r.root, category)
	if err != nil {
		return "", fmt.Errorf("fejkdata: %w", err)
	}
	return tsvCell(record.RowWeight()), nil
}

// rowsOf renders e's Count records, as the TSV of the rows a child reads, under their
// header. It keeps the columns the plan keeps, the first column too, since that is the table's
// format, and the one whose header cell is weight, which the table weighs its rows by. A TSV holds
// no row whose only cell is empty. Where the kept columns leave a record as one empty cell, rowsOf
// renders the records again with every column.
func (r *runOf) rowsOf(e runplan.Emit, weight string) (string, error) {
	tsv, err := r.rowsKeeping(e, func(i int, name string) bool {
		return i == 0 || tsvCell(name) == weight || r.plan.Keeps(e.Name, tsvCell(name))
	})
	if errors.As(err, &emptyRowError{}) {
		return r.rowsKeeping(e, func(int, string) bool { return true })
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
func (r *runOf) rowsKeeping(e runplan.Emit, keep func(i int, name string) bool) (string, error) {
	records := r.records(e, max(e.Count, 1), true)
	defer records.stop()
	var tsv strings.Builder
	size := readSize{r.read, maxReadRows}
	for i := 0; i < max(e.Count, 1); i++ {
		record, err := records.next()
		if err != nil {
			return "", err
		}
		record = keeping(record, keep)
		if i == 0 {
			tsv.WriteString(record.TSVHeader() + "\n")
		}
		line := record.TSVLine()
		if line == "" {
			return "", emptyRowError{e.Name, i + 1}
		}
		if !size.add(line, len(record.columns)) {
			return "", fmt.Errorf("fejkdata: %w, reached in %s; give it fewer rows, or shorter values in the columns they read", errReadRows, e.Name)
		}
		tsv.WriteString(line + "\n")
	}
	r.read = size.total
	return tsv.String(), nil
}

// errReadRows is the error of a run whose templates read more than maxReadRows of each other's rows.
var errReadRows = errors.New("the rows the templates read of each other pass 512 MB, counting 32 bytes a cell beside its text")

// readSize is the size of the rows a run's templates read of each other, and the most it may be.
type readSize struct{ total, most int }

// add counts a row of cells cells, and reports whether the rows still fit.
func (s *readSize) add(line string, cells int) bool {
	s.total += len(line) + readCellCost*cells
	return s.total <= s.most
}

// readCellCost is what maxReadRows counts for a cell beside its text: the table indexes each one.
const readCellCost = 32

func keeping(record *Record, keep func(i int, name string) bool) *Record {
	kept := &Record{}
	for i, c := range record.columns {
		if keep(i, c.Name) {
			kept.columns = append(kept.columns, c)
		}
	}
	return kept
}
