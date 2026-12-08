package fejkdata

import (
	"bufio"
	"fmt"
	"io"

	"github.com/larvit/fejkdata/internal/engine"
)

// Write writes template to w as the template itself says. Its top "repeat" is how many rows it
// writes, 1 where it has none, and MaxRepeat doesn't cap it: the rows are streamed. Its "output"
// names the formatter: "text", the default, writes each render with the template's "separator"
// between two, and a record format, such as "csv" or {"sql":{"table":"app.users"}}, writes each
// row as a record, as a RecordWriter of that format does. "sql" and "pgcopy" with no table write
// to the one named as the last name of the path a lone reference reads, or else to records.
//
// A template that is one reference from the root and nothing else, as {"format":"{/users}"}, is
// the record that path names under a record format. A template that fails to load, or that is no
// record under a record format, fails before anything is written.
func (f *Generator) Write(w io.Writer, template string) error {
	f.mu.Lock()
	run, err := engine.LoadRun(&f.root, template, "template")
	f.mu.Unlock()
	if err != nil {
		return fmt.Errorf("fejkdata: %w", err)
	}
	if run.Output.Formatter == "text" {
		return f.writeText(w, run)
	}
	record, err := f.recordSource(run)
	if err != nil {
		return err
	}
	return writeRecords(NewRecordWriter(w, recordFormatOf(run.Output, run.Reference)), record, run.Repeat)
}

func (f *Generator) writeText(w io.Writer, run engine.Run) error {
	t := Template{g: f, template: run.Template}
	out := bufio.NewWriter(w)
	for i := 0; i < run.Repeat; i++ {
		if i > 0 {
			out.WriteString(run.Separator)
		}
		if _, err := out.WriteString(t.Fake()); err != nil {
			return err
		}
	}
	return out.Flush()
}

// recordSource draws run's records: the record its lone reference names, or else its own columns.
func (f *Generator) recordSource(run engine.Run) (func() (*Record, error), error) {
	if run.Reference != "" {
		return func() (*Record, error) { return f.FakeRecord(run.Reference) }, nil
	}
	record, err := run.Template.Record()
	if err != nil {
		return nil, fmt.Errorf("fejkdata: %w", err)
	}
	t := &RecordTemplate{g: f, record: record}
	return func() (*Record, error) { return t.Fake(), nil }, nil
}

// recordFormatOf is the record format o names. reference is the path the template reads where
// it is a lone reference, whose last name is the table where o names none.
func recordFormatOf(o engine.Output, reference string) RecordFormat {
	switch o.Formatter {
	case "csv":
		return CSV{NullText: o.Settings["null-text"]}
	case "tsv":
		return TSV{}
	case "json":
		return JSON{}
	case "ndjson":
		return NDJSON{}
	case "sql":
		return SQL{Table: tableOf(o, reference)}
	}
	return PGCopy{Table: tableOf(o, reference)}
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

// writeRecords writes n records to out and closes it. For none it still draws one: a header's
// columns come from it, and a lone reference to nothing fails as it would with records.
func writeRecords(out *RecordWriter, record func() (*Record, error), n int) error {
	if n == 0 {
		r, err := record()
		if err != nil {
			return err
		}
		if err := out.WriteHeader(r); err != nil {
			return err
		}
	}
	for i := 0; i < n; i++ {
		r, err := record()
		if err != nil {
			return err
		}
		if err := out.Write(r); err != nil {
			return err
		}
	}
	return out.Close()
}
