package fejkdata

import (
	"bufio"
	"errors"
	"io"
)

// RecordFormat is a format a RecordWriter writes, with its options: CSV, JSON, NDJSON, PGCopy,
// SQL or TSV.
type RecordFormat interface {
	framing() recordFraming
}

// CSV writes a header line, then a line per record, as Record.CSVLine does. With a NullText, a
// null column is written as that text, and any other value equal to it quoted, so a reader keeps
// it as a value: MySQL's LOAD DATA reads an unquoted NULL as null. A NullText that encoding/csv
// would quote, such as one holding a comma, is written quoted too, and a reader then takes it for
// a value, not a null. So give one that encoding/csv leaves unquoted, such as NULL or \N.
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
// Server refuses a VALUES list above 1000 rows (error 10738). Each dot in Table splits it into
// names quoted one by one, so auth.users is "auth"."users".
type SQL struct {
	Table string
}

const sqlStatementRows = 1000

// PGCopy writes one PostgreSQL COPY block into Table: its statement, a line per record and the
// \. that ends it. Each dot in Table splits it into names quoted one by one, so auth.users is
// "auth"."users".
type PGCopy struct {
	Table string
}

// recordFraming is what a format writes around its records' lines, so that one RecordWriter frames
// every format. A format's option is a field of its value, such as CSV's NullText, so a new option is
// a minor: it adds a field, and no method to Record. Valid while every framing can be told from the
// count of records written so far.
type recordFraming struct {
	header      func(*Record) string // before the first line, and before each statement's first
	headerAlone bool                 // whether WriteHeader may write the header with no record after it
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
	state   writerState
	lines   int
}

// writerState is how far a RecordWriter's output has come.
type writerState int

const (
	writerEmpty  writerState = iota // nothing written
	writerHeaded                    // the header WriteHeader wrote, and no record
	writerLined                     // one record or more
	writerClosed
)

var errWriterClosed = errors.New("fejkdata: the RecordWriter is closed")

// NewRecordWriter returns a writer of format to w. It buffers, so nothing is sure to reach w
// before Close.
func NewRecordWriter(w io.Writer, format RecordFormat) *RecordWriter {
	return &RecordWriter{out: bufio.NewWriter(w), framing: format.framing()}
}

// Write writes r as the next record, after the format's header where r is the first.
// After Close it fails.
func (w *RecordWriter) Write(r *Record) error {
	if w.state == writerClosed {
		return errWriterClosed
	}
	return w.writeLine(r, w.framing.line(r))
}

// writeLine writes line, the line of r that the format's framing makes, as the next record.
func (w *RecordWriter) writeLine(r *Record, line string) error {
	w.out.WriteString(w.before(r))
	w.state = writerLined
	w.lines++
	_, err := w.out.WriteString(line)
	return err
}

// before is what stands between what is written so far and r's line.
func (w *RecordWriter) before(r *Record) string {
	f := w.framing
	switch {
	case w.state == writerHeaded:
		return ""
	case w.state == writerEmpty:
		return f.firstHeader(r)
	case f.statement > 0 && w.lines%f.statement == 0:
		return f.next + f.header(r)
	}
	return f.separator
}

func (f recordFraming) firstHeader(r *Record) string {
	if f.header == nil {
		return ""
	}
	return f.header(r)
}

// WriteHeader writes the header of CSV or TSV from r's columns without writing r, for a file
// that holds no record. Write writes the header itself, so WriteHeader is needed only then; a
// header is never written twice. Under any other format it doesn't write anything: an INSERT or
// a COPY statement with no row after it is not valid output. After Close it fails.
func (w *RecordWriter) WriteHeader(r *Record) error {
	if w.state == writerClosed {
		return errWriterClosed
	}
	if !w.framing.headerAlone || w.state != writerEmpty {
		return nil
	}
	w.state = writerHeaded
	_, err := w.out.WriteString(w.framing.header(r))
	return err
}

// Close ends the output, such as with the ] of JSON, and writes what is buffered. It doesn't
// close the io.Writer. Where no record was written, JSON's output is [], and every other format
// has only the header WriteHeader wrote, if any. A second Close doesn't write anything.
func (w *RecordWriter) Close() error {
	if w.state == writerClosed {
		return nil
	}
	w.out.WriteString(w.ending())
	w.state = writerClosed
	return w.out.Flush()
}

func (w *RecordWriter) ending() string {
	switch w.state {
	case writerLined:
		return w.framing.end
	case writerEmpty:
		return w.framing.empty
	}
	return ""
}
