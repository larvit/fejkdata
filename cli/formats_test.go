package cli

import (
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata"
)

// writeError is the error Write returns for one record written under output, nil where it writes.
func writeError(t *testing.T, output string) error {
	t.Helper()
	f, err := fejkdata.New(fejkdata.WithDataFS(), fejkdata.WithSeed(1), fejkdata.WithToday(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)))
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Write(io.Discard, `{"columns":{"a":"x"},"output":`+output+`}`)
	return err
}

// The library names its formats in its load, in the constructors Write calls, in --format and in
// the npm package's types. This holds the four in step.
func TestTheRecordFormatsAreTheSameEverywhereTheyAreListed(t *testing.T) {
	err := writeError(t, `"none"`)
	if err == nil {
		t.Fatal(`output "none" wrote`)
	}
	listed := regexp.MustCompile(`output takes (.+), got "none"`).FindStringSubmatch(err.Error())
	if listed == nil {
		t.Fatalf("no formats listed in %q", err)
	}
	library := strings.Split(strings.ReplaceAll(listed[1], " or ", ", "), ", ")
	cli := append(recordFormatNames(), "text")
	slices.Sort(cli)
	if !slices.Equal(library, cli) {
		t.Errorf("--format takes %q, the library's output %q", cli, library)
	}

	for name, format := range recordFormats {
		if err := writeError(t, `"`+name+`"`); format.target == "" && err != nil {
			t.Errorf("Write under %s: %v", name, err)
		}
		if err := writeError(t, `{"`+name+`":{"table":"t"}}`); (err == nil) != (format.target != "") {
			t.Errorf("Write under %s with a table: %v, while --table names %q", name, err, format.target)
		}
	}

	types, err := os.ReadFile("../npm-package/index.d.ts")
	if err != nil {
		t.Fatal(err)
	}
	union := regexp.MustCompile(`format\?: (.*);`).FindSubmatch(types)
	if union == nil {
		t.Fatal("no format type in index.d.ts")
	}
	npm := strings.Split(strings.ReplaceAll(string(union[1]), `"`, ""), " | ")
	slices.Sort(npm)
	if !slices.Equal(library, npm) {
		t.Errorf("index.d.ts types format as %q, the library's output takes %q", npm, library)
	}
}
