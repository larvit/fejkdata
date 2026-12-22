package cli

import (
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/invariant"
)

// panickingModule is a module whose category "item" panics with a broken invariant on its first reach,
// standing for any code of the library that reaches a state the load should have ruled out.
type panickingModule struct{ fs.FS }

func (p panickingModule) Open(name string) (fs.File, error) {
	if name == "item.json" {
		panic(invariant.Broken("a test reached a state the load rules out"))
	}
	return p.FS.Open(name)
}

func TestExecuteReportsABrokenInvariantAsAFaultOfFejkdata(t *testing.T) {
	module := panickingModule{fstest.MapFS{
		".fejkdata.json": {Data: []byte(`{ "index": { "item": { "paths": [] } } }`)},
		"item.json":      {Data: []byte(`["a"]`)},
	}}
	got := Execute([]string{"--seed", "1", "--today", "2026-01-15"}, strings.NewReader("{/item}"), io.Discard, module)
	if got.ExitCode != 1 || got.Stage != StageInternal || !errors.Is(got.Err, fejkdata.ErrInternal) {
		t.Fatalf("Execute = exit %d, stage %q, error %v; want exit 1, stage %q and an error matching ErrInternal", got.ExitCode, got.Stage, got.Err, StageInternal)
	}
	if !strings.HasPrefix(got.Message(), "fejkdata: internal error: ") || !strings.Contains(got.Advice, "not of your template") {
		t.Errorf("Message() = %q, Advice = %q, want the message of the library's error and advice that it is not the template's fault", got.Message(), got.Advice)
	}
}
