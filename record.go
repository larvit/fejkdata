package fejkdata

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine"
	"github.com/larvit/fejkdata/internal/invariant"
)

// Column is one rendered column of a record: its Name, its DataType and its Value, the
// rendered text, which a serializer quotes for DataTypeString and writes bare for any other
// datatype. A Null column has no Value. A record's Values share the memory of its row, so to
// keep one Value without the rest, keep strings.Clone(Value).
type Column = engine.Column

// Record is one record rendered from a template: every direct field is a column. A template's
// columns come in the order it lists its fields, and a table's in the order of its header. Each
// {…} draws afresh, while a pick bound by {x as n} is drawn once for the whole record.
type Record struct {
	columns []Column
}

// Columns returns a copy of the record's columns, in the order Record's doc gives.
func (r *Record) Columns() []Column {
	return append([]Column(nil), r.columns...)
}

// JSON renders the record as one JSON object.
func (r *Record) JSON() string {
	var b strings.Builder
	b.WriteByte('{')
	for i, c := range r.columns {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(jsonString(c.Name))
		b.WriteByte(':')
		b.WriteString(literal(c, jsonString, "null"))
	}
	b.WriteByte('}')
	return b.String()
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// CSVHeader renders the column names as one CSV header line.
func (r *Record) CSVHeader() string {
	fields := make([]string, len(r.columns))
	for i, c := range r.columns {
		fields[i] = csvField(c.Name)
	}
	return strings.Join(fields, ",")
}

// CSVLine renders the column values as one CSV row: a null column an empty field and an
// empty string "", the convention PostgreSQL's COPY reads a null by. A record of one null
// column is a blank line, which COPY reads as null and most CSV readers skip.
func (r *Record) CSVLine() string { return r.csvLine("") }

// csvLine is CSVLine with a null column written as text, and any other value equal to text
// quoted, so a reader keeps it as a value.
func (r *Record) csvLine(text string) string {
	var b strings.Builder
	b.Grow(r.csvSize(text))
	for i, c := range r.columns {
		if i > 0 {
			b.WriteByte(',')
		}
		writeCSVValue(&b, c, text)
	}
	return b.String()
}

// csvSize bounds the length of r's CSV line where neither a value nor text holds a quote to double: each value,
// or text where that is longer, in quotes and followed by a comma.
func (r *Record) csvSize(text string) int {
	n := 0
	for _, c := range r.columns {
		n += max(len(c.Value), len(text)) + 3
	}
	return n
}

// writeCSVValue writes c as one CSV field: a null as text and a string as itself, each quoted
// where csvQuotes says; a value equal to text in quotes; and any other value as it is.
func writeCSVValue(b *strings.Builder, c Column, text string) {
	switch {
	case c.Null:
		if text != "" {
			writeCSVField(b, text)
		}
	case c.Value == text:
		writeCSVQuoted(b, c.Value)
	case c.DataType == DataTypeString:
		writeCSVField(b, c.Value)
	default:
		b.WriteString(c.Value)
	}
}

// csvField quotes a field where encoding/csv would, which the CLI's --null-text check relies on, and
// an empty one too.
func csvField(s string) string {
	if !csvQuotes(s) {
		return s
	}
	var b strings.Builder
	writeCSVQuoted(&b, s)
	return b.String()
}

func writeCSVField(b *strings.Builder, s string) {
	if csvQuotes(s) {
		writeCSVQuoted(b, s)
		return
	}
	b.WriteString(s)
}

// csvQuotes reports whether s takes quotes: where encoding/csv would quote it, and where it is
// empty, which PostgreSQL's COPY would read as a null.
func csvQuotes(s string) bool {
	first, _ := utf8.DecodeRuneInString(s)
	return s == "" || s == `\.` || strings.ContainsAny(s, "\",\r\n") || unicode.IsSpace(first)
}

// writeCSVQuoted writes s in quotes, with each quote in it doubled.
func writeCSVQuoted(b *strings.Builder, s string) {
	b.WriteByte('"')
	for i := strings.IndexByte(s, '"'); i >= 0; i = strings.IndexByte(s, '"') {
		b.WriteString(s[:i+1])
		b.WriteByte('"')
		s = s[i+1:]
	}
	b.WriteString(s)
	b.WriteByte('"')
}

// TSVHeader renders the column names as one tab-separated line, the header of a table.
func (r *Record) TSVHeader() string {
	names := make([]string, len(r.columns))
	for i, c := range r.columns {
		names[i] = tsvCell(c.Name)
	}
	return strings.Join(names, "\t")
}

// TSVLine renders the column values as one table row. A null column and an empty string are an empty
// cell, a brace is doubled, as a table cell reads braces as tokens, and a tab, CR or LF is a space.
func (r *Record) TSVLine() string {
	cells := make([]string, len(r.columns))
	for i, c := range r.columns {
		cells[i] = literal(c, tsvCell, "")
	}
	return strings.Join(cells, "\t")
}

// tsvCell spells a tab or line break as a space, as a table has no escape for one and a render must not fail mid-run.
func tsvCell(s string) string { return tsvCellEscapes.Replace(s) }

var tsvCellEscapes = strings.NewReplacer("{", "{{", "}", "}}", "\t", " ", "\r", " ", "\n", " ")

// PGCopyHeader renders the statement that starts a COPY of the records' rows into table, with the
// columns in double quotes. Each dot in table splits it into names quoted one by one, so
// auth.users is "auth"."users". Follow it with each record's PGCopyLine on a line of its own,
// then a line of \.
func (r *Record) PGCopyHeader(table string) string {
	cols := make([]string, len(r.columns))
	for i, c := range r.columns {
		cols[i] = quoteIdent(c.Name)
	}
	return fmt.Sprintf("COPY %s (%s) FROM STDIN;", quoteTable(table), strings.Join(cols, ", "))
}

// PGCopyLine renders the column values as one row of PostgreSQL's COPY text: tab-separated, a null
// column \N, and a backslash, tab, CR, LF or NUL in a value escaped. COPY decodes an escaped NUL and
// refuses it, naming the line, where a raw one makes psql cut the row short.
func (r *Record) PGCopyLine() string {
	cells := make([]string, len(r.columns))
	for i, c := range r.columns {
		cells[i] = literal(c, pgCopyCell, `\N`)
	}
	return strings.Join(cells, "\t")
}

var pgCopyEscapes = strings.NewReplacer(`\`, `\\`, "\t", `\t`, "\r", `\r`, "\n", `\n`, "\x00", `\000`)

func pgCopyCell(s string) string { return pgCopyEscapes.Replace(s) }

// SQLInsert renders the record as one INSERT statement into table, identifiers in ANSI
// double quotes, as SQLInsertHeader writes them.
func (r *Record) SQLInsert(table string) string {
	return r.SQLInsertHeader(table) + " " + r.SQLValues() + ";"
}

// SQLInsertHeader renders the start of an INSERT into table, up to and including VALUES. Each dot
// in table splits it into names quoted one by one, so auth.users is "auth"."users". Follow it
// with records' SQLValues, a comma between each, and a semicolon.
func (r *Record) SQLInsertHeader(table string) string {
	cols := make([]string, len(r.columns))
	for i, c := range r.columns {
		cols[i] = quoteIdent(c.Name)
	}
	return fmt.Sprintf("INSERT INTO %s (%s) VALUES", quoteTable(table), strings.Join(cols, ", "))
}

// SQLValues renders the record as one row of a VALUES list.
func (r *Record) SQLValues() string {
	vals := make([]string, len(r.columns))
	for i, c := range r.columns {
		vals[i] = literal(c, sqlString, "NULL")
	}
	return "(" + strings.Join(vals, ", ") + ")"
}

func sqlString(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

func quoteTable(table string) string {
	parts := strings.Split(table, ".")
	for i, p := range parts {
		parts[i] = quoteIdent(p)
	}
	return strings.Join(parts, ".")
}

// literal writes a string column quoted, a proven typed one bare, and a null as nullText.
func literal(c Column, quote func(string) string, nullText string) string {
	switch {
	case c.Null:
		return nullText
	case c.DataType == DataTypeString:
		return quote(c.Value)
	}
	return c.Value
}

// FakeRecord renders a path as one record: the template it names, with each direct
// field drawn as a column. Only a category-level template is a record — a path
// that descends into a field, or that names a folder or a choice, is an error.
func (f *Generator) FakeRecord(path string) (*Record, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return invariant.Return(func() (*Record, error) {
		record, err := engine.RecordAt(f.drawState, &f.root, path)
		if err != nil {
			return nil, fmt.Errorf("fejkdata: %w", err)
		}
		return renderRecord(f.drawState, record), nil
	})
}

// RecordTemplate is an inline record compiled, referenced and validated once,
// ready to render many times with [RecordTemplate.Fake].
type RecordTemplate struct {
	g      *Generator
	record engine.Record
}

// Fake renders the record, one pick of each name across its columns. Its error matches
// [ErrInternal] where the library broke one of its own invariants, and is nil otherwise.
func (t *RecordTemplate) Fake() (*Record, error) {
	t.g.mu.Lock()
	defer t.g.mu.Unlock()
	return invariant.Return(func() (*Record, error) { return renderRecord(t.g.drawState, t.record), nil })
}

// NewRecordTemplate compiles an inline record — a JSON object with a format and
// fields — and resolves its references against the loaded tree.
//
// A record with a column that carries "unique" is refused: each Fake is a draw of its own,
// and returns no error for a column with no value left. FakeRows draws such records. So the
// list of warnings is empty: each warning so far is about such a column.
func (f *Generator) NewRecordTemplate(input string) (*RecordTemplate, []string, error) {
	t, warnings, err := f.newRecordTemplate(input)
	if err != nil {
		return nil, nil, err
	}
	err = invariant.Catch(func() error {
		var refused []error
		for _, column := range t.record.UniqueColumns() {
			refused = append(refused, fmt.Errorf("fejkdata: column %q is unique, and RecordTemplate.Fake returns no error to say that the column has no value left; draw the records with FakeRows", column.Name))
		}
		return errors.Join(refused...)
	})
	if err != nil {
		return nil, nil, err
	}
	return t, warnings, nil
}

func (f *Generator) newRecordTemplate(input string) (*RecordTemplate, []string, error) {
	t, warnings, err := f.NewTemplate(input)
	if err != nil {
		return nil, nil, err
	}
	r, err := invariant.Return(func() (*RecordTemplate, error) {
		record, err := t.template.Record()
		if err != nil {
			return nil, fmt.Errorf("fejkdata: %w", err)
		}
		return &RecordTemplate{g: f, record: record}, nil
	})
	return r, warnings, err
}

// FakeRecordTemplate compiles and renders an inline record in one call. One record alone
// holds no second value, so a column that carries "unique" draws as any other. The
// list holds NewTemplate's warnings, about the runs that would write the record.
func (f *Generator) FakeRecordTemplate(input string) (*Record, []string, error) {
	t, warnings, err := f.newRecordTemplate(input)
	if err != nil {
		return nil, nil, err
	}
	record, err := t.Fake()
	return record, warnings, err
}

// ErrNoColumns matches the error for a record with no fields, naming a choice or holding every
// field in "hidden". FakeRecord's error also names the one-column record to write instead.
var ErrNoColumns = engine.ErrNoColumns

// renderRecord draws r.
func renderRecord(s *drawstate.State, r engine.Record) *Record {
	out := &Record{columns: make([]Column, r.ColumnCount())}
	r.Draw(s, func(i int, c engine.Column) { out.columns[i] = c })
	return out
}
