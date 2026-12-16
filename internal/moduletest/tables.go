package moduletest

import (
	"encoding/json"
	"io/fs"
	"strconv"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

func ReadJSON[T any](t *testing.T, fsys fs.FS, path string) T {
	t.Helper()
	b, err := fs.ReadFile(fsys, path)
	if err != nil {
		t.Fatal(err)
	}
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return out
}

// NameCounts reads a names table, such as first-name, as the count of each name, per sex, or
// under "" where the table has no sex column.
func NameCounts(t *testing.T, fsys fs.FS, table string) map[string]map[string]int {
	t.Helper()
	out := map[string]map[string]int{}
	for _, row := range fejktest.TSVRows(t, fsys, table+".tsv") {
		n, err := strconv.Atoi(row["count"])
		if err != nil || n < 1 {
			t.Fatalf("%s row %v has no count", table, row)
		}
		sex := row["sex"]
		if out[sex] == nil {
			out[sex] = map[string]int{}
		}
		if _, dup := out[sex][row["name"]]; dup {
			t.Fatalf("%s holds %q twice for sex %q", table, row["name"], sex)
		}
		out[sex][row["name"]] = n
	}
	return out
}

func NameColumnSet(t *testing.T, fsys fs.FS, path string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, row := range fejktest.TSVRows(t, fsys, path) {
		out[row["name"]] = true
	}
	return out
}

// LastNameCounts reads a locale's last names as the count of each name, whether or not the table has a sex column.
func LastNameCounts(t *testing.T, fsys fs.FS) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, names := range NameCounts(t, fsys, "last-name") {
		for name, n := range names {
			out[name] = max(out[name], n)
		}
	}
	return out
}
