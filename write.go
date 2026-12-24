package fejkdata

import (
	"bufio"
	"fmt"
	"io"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine"
	"github.com/larvit/fejkdata/internal/invariant"
)

// Write writes template to w as the template itself says. Its top "repeat" is how many rows it
// writes, 1 where it has none, and MaxRepeat doesn't cap it: the rows are streamed. Its "output"
// names the formatter: "text", the default, writes each render with the template's "separator"
// between two, and a record format, such as "csv" or {"sql":{"table":"app.users"}}, writes each
// row as a record, as a RecordWriter of that format does.
//
// A template that is one reference from the root and nothing else, as {"format":"{/users}"}, is
// the record that path names under a record format. With no table, "sql" and "pgcopy" write such
// a template to the path's last name, here users, and any other template to records. A template
// that fails to load, or that is no record under a record format, fails before anything is
// written.
//
// The rows are drawn on every CPU that runtime.GOMAXPROCS gives, and written to w from the
// calling goroutine. A row draws from a seed made of the generator's next draw and the row's
// number, so the bytes don't depend on the number of CPUs. Write holds the generator until it
// returns: a call from another goroutine waits for it.
//
// The list Write returns holds a warning for each column that carries "unique" and joins several
// drawn parts, as a first name beside a last one. Two rows may join different parts to one text.
// The load doesn't look for such texts, so a run it accepts may still stop before its last row,
// with an error that matches [ErrTooManyRows]. The warning comes in a run of any length, and
// beside that error too. A run of two rows or more also warns about a column that prints more text
// than the load compares. A column gets no warning where a {seq()} in its format makes each value
// new, where its values are few enough to deal each out once, or where the formatter is "text".
func (f *Generator) Write(w io.Writer, template string) (warnings []string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	err = invariant.Catch(func() (err error) {
		warnings, err = f.write(w, template)
		return err
	})
	return warnings, err
}

func (f *Generator) write(w io.Writer, template string) ([]string, error) {
	run, err := engine.LoadRun(&f.root, template, "template")
	if err != nil {
		return nil, fmt.Errorf("fejkdata: %w", err)
	}
	rows := rowRun{state: f.drawState.Rows(), seed: f.drawState.RunSeed(), count: run.Repeat}
	if run.Output.Formatter == "text" {
		return nil, rows.writeText(w, run)
	}
	record, unique, err := f.recordSource(run, rows.seed)
	if err != nil {
		return nil, err
	}
	warnings, err := unique.refuse(run.Repeat)
	if err != nil {
		return nil, err
	}
	rows.unique = unique
	format, err := recordFormatOf(run.Output, run.Reference)
	if err != nil {
		return warnings, err
	}
	return warnings, rows.writeRecords(NewRecordWriter(w, format), record)
}

// FakeRows draws the records Write writes for template under a record format, one per call and
// in row order: record n is row n's, whatever the template's "repeat" and "output". It takes
// the generator's next draw as Write does, so Write on a generator of the same seed writes these records.
// A template that is no record fails with ErrNoColumns.
//
// A column that carries "unique" holds a value no earlier record of the call holds. The
// function returned fails once such a column has no value left, with an error that matches
// ErrTooManyRows, since it reads no row count that the load could refuse.
// The list holds the warnings Write returns for a run of one row.
func (f *Generator) FakeRows(template string) (fake func() (*Record, error), warnings []string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	err = invariant.Catch(func() (err error) {
		fake, warnings, err = f.fakeRows(template)
		return err
	})
	return fake, warnings, err
}

func (f *Generator) fakeRows(template string) (func() (*Record, error), []string, error) {
	run, err := engine.LoadRun(&f.root, template, "template")
	if err != nil {
		return nil, nil, fmt.Errorf("fejkdata: %w", err)
	}
	rows := rowRun{state: f.drawState.Rows(), seed: f.drawState.RunSeed(), count: 1}
	record, unique, err := f.recordSource(run, rows.seed)
	if err != nil {
		return nil, nil, err
	}
	rows.unique = unique
	reader := rows.reader(rows.recordRow(record, func(*Record) string { return "" }))
	return func() (*Record, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		return invariant.Return(func() (*Record, error) {
			drawn, err := reader.read()
			return drawn.record, err
		})
	}, unique.countedWarnings(), nil
}

func (rows rowRun) writeText(w io.Writer, run engine.Run) error {
	out, written := bufio.NewWriter(w), 0
	err := rows.write(func(s *drawstate.State, _ int) (row, error) {
		return row{line: run.Template.Draw(s)}, nil
	}, func(r row) error {
		if written++; written > 1 {
			out.WriteString(run.Separator)
		}
		_, err := out.WriteString(r.line)
		return err
	})
	if err != nil {
		return err
	}
	return out.Flush()
}

// recordSource draws run's records: the record its lone reference names, or else its own
// columns. Write holds f.mu while it calls the function returned, on several goroutines at once:
// LoadRun loaded what the reference reaches, so RecordAt only reads f.root.
//
// It also returns what keeps the records' unique columns apart in a run of seed, nil for none.
// Every row of a lone reference draws the same record's columns, so one walk to it names them.
func (f *Generator) recordSource(run engine.Run, seed uint64) (func(*drawstate.State) (*Record, error), *uniqueRows, error) {
	if run.Reference != "" {
		probe := f.drawState.Worker()
		probe.SeedRow(seed, 0)
		record, err := engine.RecordAt(probe, &f.root, run.Reference)
		if err != nil {
			return nil, nil, fmt.Errorf("fejkdata: %w", err)
		}
		return func(s *drawstate.State) (*Record, error) {
			record, err := engine.RecordAt(s, &f.root, run.Reference)
			if err != nil {
				return nil, fmt.Errorf("fejkdata: %w", err)
			}
			return renderRecord(s, record), nil
		}, newUniqueRows(record, seed, ""), nil
	}
	record, err := run.Template.Record()
	if err != nil {
		return nil, nil, fmt.Errorf("fejkdata: %w", err)
	}
	return func(s *drawstate.State) (*Record, error) { return renderRecord(s, record), nil }, newUniqueRows(record, seed, ""), nil
}

var outputFormats = map[string]func(settings map[string]string, table string) RecordFormat{
	"csv":    func(settings map[string]string, _ string) RecordFormat { return CSV{NullText: settings["null-text"]} },
	"json":   func(map[string]string, string) RecordFormat { return JSON{} },
	"ndjson": func(map[string]string, string) RecordFormat { return NDJSON{} },
	"pgcopy": func(_ map[string]string, table string) RecordFormat { return PGCopy{Table: table} },
	"sql":    func(_ map[string]string, table string) RecordFormat { return SQL{Table: table} },
	"tsv":    func(map[string]string, string) RecordFormat { return TSV{} },
}

// recordFormatOf is the record format o names. reference is the path the template reads where
// it is a lone reference, whose last name is the table where o names none. It refuses a
// "null-text" that csv would quote, which a reader loads as a value, not a null.
func recordFormatOf(o engine.Output, reference string) (RecordFormat, error) {
	format, writesRecords := outputFormats[o.Formatter]
	if !writesRecords {
		return nil, fmt.Errorf("fejkdata: output %q writes no record", o.Formatter)
	}
	if null := o.Settings["null-text"]; null != "" && csvQuotes(null) {
		return nil, fmt.Errorf(`fejkdata: output's "null-text" is %q, which csv would quote, and a quoted field loads as text; use one with no comma, quote, line break or leading space, and not \.`, null)
	}
	return format(o.Settings, tableOf(o, reference)), nil
}

func tableOf(o engine.Output, reference string) string {
	if table, named := o.Settings["table"]; named {
		return table
	}
	if reference != "" {
		return PathName(reference)
	}
	return "records"
}

// writeRecords writes rows' records to out and closes it. For none it still draws one: a
// header's columns come from it, and a lone reference to nothing fails as it would with records.
func (rows rowRun) writeRecords(out *RecordWriter, record func(*drawstate.State) (*Record, error)) error {
	if rows.count == 0 {
		rows.state.SeedRow(rows.seed, 0)
		r, err := record(rows.state)
		if err != nil {
			return err
		}
		if err := out.WriteHeader(r); err != nil {
			return err
		}
	}
	err := rows.write(rows.recordRow(record, out.framing.line), func(r row) error { return out.writeLine(r.record, r.line) })
	if err != nil {
		return err
	}
	return out.Close()
}

// recordRow draws a row as record's record, with its unique columns placed, and the line of it.
func (rows rowRun) recordRow(record func(*drawstate.State) (*Record, error), line func(*Record) string) drawRow {
	return func(s *drawstate.State, i int) (row, error) {
		r, err := record(s)
		if err != nil {
			return row{}, err
		}
		unique, err := rows.unique.place(r, i)
		if err != nil {
			return row{}, err
		}
		return row{line: line(r), record: r, unique: unique}, nil
	}
}
