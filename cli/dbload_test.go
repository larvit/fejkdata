package cli

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// `docker compose run --rm dbload` runs these tests against a PostgreSQL and a MySQL. They load
// every odd value from each record format a database reads: sql, pgcopy, csv, tsv and ndjson.
// json holds the strings ndjson does, in one array.

// oddValues are the shipped paths of odd values, each with the file holding them: a TSV and the
// column the path prints, or a JSON list.
var oddValues = []struct{ path, file, column string }{
	{"misc.edge-string", "edge-string.tsv", "string"},
	{"misc.edge-string-control", "edge-string-control.json", ""},
	{"misc.edge-name", "edge-name.tsv", "name"},
	{"misc.edge-name-invalid", "edge-name-invalid.tsv", "name"},
	{"misc.edge-name-script", "edge-name-script.tsv", "name"},
}

type database struct {
	name    string
	formats []string
	// holdsNUL says whether a text column takes a NUL.
	holdsNUL bool
	load     func(t *testing.T, format, records string) error
	rows     func(t *testing.T) []string
}

var databases = []database{
	{"postgresql", []string{"sql", "pgcopy", "csv", "tsv", "ndjson"}, false, loadPostgres, postgresRows},
	{"mysql", []string{"sql", "csv", "tsv", "ndjson"}, true, loadMySQL, mysqlRows},
}

func needDatabases(t *testing.T) {
	t.Helper()
	if os.Getenv("DBLOAD") == "" {
		t.Skip("docker compose run --rm dbload runs this test")
	}
}

// drawnEveryValue is every value the path prints, each once. Its draws are weighted, so it draws
// until it holds as many as the file does.
func drawnEveryValue(t *testing.T, path, file, column string) []string {
	t.Helper()
	code, out, stderr := runOut(`{"columns":{"v":"{/`+path+`}"}}`, "--seed", "1", "--format", "ndjson", "--repeat", "200000")
	if code != 0 {
		t.Fatalf("%s: exit %d: %s", path, code, stderr)
	}
	drawn := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		var row struct{ V string }
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatalf("%s: %q: %v", path, line, err)
		}
		drawn[row.V] = true
	}
	if want := valuesIn(t, file, column); len(drawn) != want {
		t.Fatalf("%s: drew %d values of %d", path, len(drawn), want)
	}
	values := make([]string, 0, len(drawn))
	for v := range drawn {
		values = append(values, v)
	}
	slices.Sort(values)
	return values
}

// valuesIn counts the distinct values of a shipped file: of one column of a TSV, or of a JSON list.
func valuesIn(t *testing.T, file, column string) int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "data", "misc", file))
	if err != nil {
		t.Fatal(err)
	}
	distinct := map[string]bool{}
	if column == "" {
		var list []string
		if err := json.Unmarshal(data, &list); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for _, v := range list {
			distinct[v] = true
		}
		return len(distinct)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	at := slices.Index(strings.Split(lines[0], "\t"), column)
	if at < 0 {
		t.Fatalf("%s: no column %q", file, column)
	}
	for _, line := range lines[1:] {
		distinct[strings.Split(line, "\t")[at]] = true
	}
	return len(distinct)
}

// recordsOf is the CLI's output of the values in the format, a row each under an id from 1, and
// the value each id holds.
func recordsOf(t *testing.T, format string, values []string) (string, map[int]string) {
	t.Helper()
	literal := make([]string, len(values))
	for i, v := range values {
		literal[i] = strings.NewReplacer("{", "{{", "}", "}}").Replace(v)
	}
	record, err := json.Marshal(map[string]any{
		"columns": map[string]any{"id": "{seq()}", "v": map[string]any{"format": "{c}", "c": literal, "unique": true}},
		"repeat":  len(values),
	})
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"--seed", "1", "--format", format}
	switch format {
	case "sql", "pgcopy":
		args = append(args, "--table", "t")
	case "csv":
		args = append(args, "--null-text", "NULL")
	}
	code, out, stderr := runOut(string(record), args...)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	_, reference, _ := runOut(string(record), "--seed", "1", "--format", "ndjson")
	want := map[int]string{}
	for _, line := range strings.Split(strings.TrimSuffix(reference, "\n"), "\n") {
		var row struct {
			ID json.Number
			V  string
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		id, err := strconv.Atoi(row.ID.String())
		if err != nil {
			t.Fatal(err)
		}
		if format == "tsv" {
			row.V = strings.NewReplacer("{", "{{", "}", "}}", "\t", " ", "\r", " ", "\n", " ").Replace(row.V)
		}
		want[id] = row.V
	}
	return out, want
}

func TestDBLoadKeepsEveryOddValue(t *testing.T) {
	needDatabases(t)
	for _, odd := range oddValues {
		values := drawnEveryValue(t, odd.path, odd.file, odd.column)
		for _, db := range databases {
			carried := values
			if !db.holdsNUL {
				carried = slices.DeleteFunc(slices.Clone(values), hasNUL)
			}
			for _, format := range db.formats {
				t.Run(db.name+"/"+format+"/"+odd.path, func(t *testing.T) {
					records, want := recordsOf(t, format, carried)
					if err := db.load(t, format, records); err != nil {
						t.Fatal(err)
					}
					compareRows(t, db.rows(t), want)
				})
			}
		}
	}
}

func hasNUL(v string) bool { return strings.ContainsRune(v, 0) }

func TestDBLoadPostgreSQLRefusesANUL(t *testing.T) {
	needDatabases(t)
	withNUL := slices.DeleteFunc(drawnEveryValue(t, "misc.edge-string-control", "edge-string-control.json", ""), func(v string) bool { return !hasNUL(v) })
	if len(withNUL) == 0 {
		t.Fatal("no value of misc.edge-string-control holds a NUL")
	}
	for _, format := range []string{"sql", "pgcopy"} {
		t.Run(format, func(t *testing.T) {
			records, _ := recordsOf(t, format, withNUL)
			// psql cuts a raw NUL off with the rest of its line, so a sql file fails on the statement after it.
			if err := loadPostgres(t, format, records+"SELECT 1;\n"); err == nil {
				t.Error("PostgreSQL took a NUL")
			}
		})
	}
}

// compareRows holds rows, each `<id> <hex of the value>`, to the values by id.
func compareRows(t *testing.T, rows []string, want map[int]string) {
	t.Helper()
	if len(rows) != len(want) {
		t.Errorf("%d rows came back, want %d", len(rows), len(want))
	}
	for _, row := range rows {
		id, digits, _ := strings.Cut(row, " ")
		n, err := strconv.Atoi(id)
		if err != nil {
			t.Fatalf("row %q: %v", row, err)
		}
		got, err := hex.DecodeString(digits)
		if err != nil {
			t.Errorf("row %d came back as %q, want %q", n, digits, want[n])
		} else if string(got) != want[n] {
			t.Errorf("row %d came back as %q, want %q", n, got, want[n])
		}
	}
}

func client(stdin string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var out, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		return out.String(), &clientError{name, err, stderr.String()}
	}
	return out.String(), nil
}

type clientError struct {
	client string
	err    error
	stderr string
}

func (e *clientError) Error() string { return e.client + ": " + e.err.Error() + ": " + e.stderr }

func psql(stdin string, args ...string) (string, error) {
	return client(stdin, "psql", append([]string{"-X", "-q", "-A", "-t", "-v", "ON_ERROR_STOP=1"}, args...)...)
}

var postgresCopies = map[string]string{
	"csv":    `\copy t FROM pstdin WITH (FORMAT csv, HEADER, NULL 'NULL')`,
	"tsv":    `\copy t FROM pstdin WITH (HEADER)`,
	"ndjson": `\copy j FROM pstdin WITH (FORMAT csv, DELIMITER E'\x02', QUOTE E'\x01')`,
}

func loadPostgres(t *testing.T, format, records string) error {
	t.Helper()
	if _, err := psql("DROP TABLE IF EXISTS t, j; CREATE TABLE t (id int, v text); CREATE TABLE j (doc text);"); err != nil {
		t.Fatal(err)
	}
	copying, ok := postgresCopies[format]
	if !ok {
		_, err := psql(records)
		return err
	}
	if format == "tsv" {
		// COPY's text format reads a backslash as an escape, which tsv doesn't write, and no
		// byte is free to quote a csv read of it: the odd values hold every control character.
		records = strings.ReplaceAll(records, `\`, `\\`)
	}
	if _, err := psql(records, "-c", copying); err != nil {
		return err
	}
	_, err := psql("INSERT INTO t SELECT (doc::jsonb->>'id')::int, doc::jsonb->>'v' FROM j;")
	return err
}

func postgresRows(t *testing.T) []string {
	t.Helper()
	out, err := psql("SELECT id || ' ' || coalesce(encode(convert_to(v, 'UTF8'), 'hex'), 'NULL') FROM t ORDER BY id;")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(out, "\n"), "\n")
}

func mysql(stdin string, args ...string) (string, error) {
	return client(stdin, "mysql", append([]string{"-uroot", "--skip-ssl", "--default-character-set=utf8mb4", "--local-infile=1", "--binary-mode", "-N", "-B", "fejkdata"}, args...)...)
}

var mysqlLoads = map[string]string{
	"csv":    `FIELDS TERMINATED BY ',' OPTIONALLY ENCLOSED BY '"' ESCAPED BY '' LINES TERMINATED BY '\n' IGNORE 1 LINES`,
	"tsv":    `FIELDS TERMINATED BY '\t' ESCAPED BY '' LINES TERMINATED BY '\n' IGNORE 1 LINES`,
	"ndjson": `FIELDS TERMINATED BY '\0' ESCAPED BY '' LINES TERMINATED BY '\n' (@doc) SET id = JSON_UNQUOTE(JSON_EXTRACT(@doc, '$.id')), v = JSON_UNQUOTE(JSON_EXTRACT(@doc, '$.v'))`,
}

func loadMySQL(t *testing.T, format, records string) error {
	t.Helper()
	if _, err := mysql("DROP TABLE IF EXISTS t; CREATE TABLE t (id int, v longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin);"); err != nil {
		t.Fatal(err)
	}
	if format == "sql" {
		_, err := mysql(records, "--init-command=SET SESSION sql_mode = CONCAT(@@sql_mode, ',ANSI_QUOTES,NO_BACKSLASH_ESCAPES')")
		return err
	}
	file := filepath.Join(t.TempDir(), "records")
	if err := os.WriteFile(file, []byte(records), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := mysql("LOAD DATA LOCAL INFILE '" + file + "' INTO TABLE t CHARACTER SET utf8mb4 " + mysqlLoads[format] + ";")
	return err
}

func mysqlRows(t *testing.T) []string {
	t.Helper()
	out, err := mysql("SELECT CONCAT(id, ' ', COALESCE(HEX(v), 'NULL')) FROM t ORDER BY id;")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(out, "\n"), "\n")
}
