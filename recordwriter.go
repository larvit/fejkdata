package fejkdata

import (
	"bufio"
	"io"
)

// RecordFormat is a format a RecordWriter writes, with its options: CSV, TSV, JSON, NDJSON, SQL
// or PGCopy.
type RecordFormat interface {
	framing() recordFraming
}

// CSV writes a header line, then a line per record, as Record.CSVLine does. With a NullText, a
// null column is written as that text, and any other value equal to it quoted, so a reader keeps
// it as a value: MySQL's LOAD DATA reads an unquoted NULL as null. A NullText that encoding/csv
// would quote is written quoted too.
type CSV struct {
	NullText string
}

// TSV writes a header line, then a line per record, as Record.TSVLine does.
type TSV struct{}

// JSON writes the records as one array, an object per line.
type JSON struct{}

// NDJSON writes one JSON object per line.
type NDJSON struct{}

// SQL writes INSERT statements into Table, one per line, each holding up to 1000 records: SQL
// Server refuses a VALUES list above 1000 rows (error 10738).
type SQL struct {
	Table string
}

const sqlStatementRows = 1000

// PGCopy writes one PostgreSQL COPY block into Table: its statement, a line per record and the
// \. that ends it.
type PGCopy struct {
	Table string
}

// recordFraming is what a format writes around its records' lines.
type recordFraming struct {
	header      func(*Record) string // before the first line, and before each statement's first
	headerAlone bool                 // whether the header holds without a record after it
	line        func(*Record) string
	separator   string // between two lines
	statement   int    // lines per statement, 0 where the output is one
	next        string // between two statements, before the header
	end         string // after the last line
	empty       string // the whole output where no record and no header was written
}

func (f CSV) framing() recordFraming {
	return recordFraming{
		header:      func(r *Record) string { return r.CSVHeader() + "\n" },
		headerAlone: true,
		line:        func(r *Record) string { return r.csvLine(f.NullText) },
		separator:   "\n",
		end:         "\n",
	}
}

func (TSV) framing() recordFraming {
	return recordFraming{
		header:      func(r *Record) string { return r.TSVHeader() + "\n" },
		headerAlone: true,
		line:        (*Record).TSVLine,
		separator:   "\n",
		end:         "\n",
	}
}

func (JSON) framing() recordFraming {
	return recordFraming{
		header:    func(*Record) string { return "[\n" },
		line:      (*Record).JSON,
		separator: ",\n",
		end:       "\n]\n",
		empty:     "[]\n",
	}
}

func (NDJSON) framing() recordFraming {
	return recordFraming{line: (*Record).JSON, separator: "\n", end: "\n"}
}

func (f SQL) framing() recordFraming {
	return recordFraming{
		header:    func(r *Record) string { return r.SQLInsertHeader(f.Table) + " " },
		line:      (*Record).SQLValues,
		separator: ",",
		statement: sqlStatementRows,
		next:      ";\n",
		end:       ";\n",
	}
}

func (f PGCopy) framing() recordFraming {
	return recordFraming{
		header:    func(r *Record) string { return r.PGCopyHeader(f.Table) + "\n" },
		line:      (*Record).PGCopyLine,
		separator: "\n",
		end:       "\n\\.\n",
	}
}

// RecordWriter writes records in one format, as the CLI's --format does. Its output is whole
// only after Close.
type RecordWriter struct {
	out     *bufio.Writer
	framing recordFraming
	lines   int
	headed  bool
}

// NewRecordWriter returns a writer of format to w. It buffers, so nothing is sure to reach w
// before Close.
func NewRecordWriter(w io.Writer, format RecordFormat) *RecordWriter {
	return &RecordWriter{out: bufio.NewWriter(w), framing: format.framing()}
}

// Write writes r as the next record, after the format's header where r is the first.
func (w *RecordWriter) Write(r *Record) error {
	w.out.WriteString(w.before(r))
	w.lines++
	_, err := w.out.WriteString(w.framing.line(r))
	return err
}

// before is what stands between the previous line, if any, and r's.
func (w *RecordWriter) before(r *Record) string {
	f := w.framing
	switch {
	case w.lines == 0:
		return w.firstHeader(r)
	case f.statement > 0 && w.lines%f.statement == 0:
		return f.next + f.header(r)
	}
	return f.separator
}

func (w *RecordWriter) firstHeader(r *Record) string {
	if w.headed || w.framing.header == nil {
		return ""
	}
	w.headed = true
	return w.framing.header(r)
}

// WriteHeader writes the header of CSV or TSV from r's columns without writing r, for a file
// that holds no record. Write writes the header itself, so WriteHeader is needed only then; a
// header is never written twice. It does nothing under any other format, whose header means
// nothing without a record.
func (w *RecordWriter) WriteHeader(r *Record) error {
	if !w.framing.headerAlone || w.lines > 0 {
		return nil
	}
	_, err := w.out.WriteString(w.firstHeader(r))
	return err
}

// Close ends the output, such as with the ] of JSON, and writes what is buffered. It doesn't
// close the io.Writer. Where no record was written it writes [] for JSON, and nothing more
// under any other format.
func (w *RecordWriter) Close() error {
	switch {
	case w.lines > 0:
		w.out.WriteString(w.framing.end)
	case !w.headed:
		w.out.WriteString(w.framing.empty)
	}
	return w.out.Flush()
}
