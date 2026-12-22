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
	tests := []struct{ name, stdin string }{
		{"a template", "{/item}"},
		{"an entry of a dataset", `{ "output": "csv", "dataset": { "entry": { "repeat": 2, "columns": { "a": "{/item}" } } } }`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			module := panickingModule{fstest.MapFS{
				".fejkdata.json": {Data: []byte(`{ "index": { "item": { "paths": [] } } }`)},
				"item.json":      {Data: []byte(`["a"]`)},
			}}
			got := Execute([]string{"--seed", "1", "--today", "2026-01-15"}, strings.NewReader(test.stdin), io.Discard, module)
			if got.ExitCode != 1 || got.Stage != StageInternal || !errors.Is(got.Err, fejkdata.ErrInternal) {
				t.Fatalf("Execute = exit %d, stage %q, error %v; want exit 1, stage %q and an error matching ErrInternal", got.ExitCode, got.Stage, got.Err, StageInternal)
			}
			if !strings.HasPrefix(got.Message(), "fejkdata: internal error: ") || !strings.Contains(got.Advice, "not of your template") {
				t.Errorf("Message() = %q, Advice = %q, want the message of the library's error and advice that it is not the template's fault", got.Message(), got.Advice)
			}
		})
	}
}

func TestIsEntryMistake(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"no error", nil, false},
		{"a mistake of the template", errors.New("fejkdata: a column has no name"), true},
		{"data that fails to load", fejkdata.ErrLoad, false},
		{"a broken invariant", fejkdata.ErrInternal, false},
		{"an entry with no columns", fejkdata.ErrNoColumns, false},
	}
	for _, test := range tests {
		if got := isEntryMistake(test.err); got != test.want {
			t.Errorf("isEntryMistake(%s) = %v, want %v", test.name, got, test.want)
		}
	}
}

func TestABrokenInvariantJoinedWithAMistakeStaysAFaultOfFejkdata(t *testing.T) {
	for _, mistake := range []error{fejkdata.ErrTooManyRows, fejkdata.ErrRun} {
		joined := errors.Join(fejkdata.ErrInternal, mistake)
		got := (&entryWriters{}).closed(joined)
		if _, misuse := got.(inputError); misuse {
			t.Errorf("closed(ErrInternal and %v) is misuse, want the error left as a fault of fejkdata", mistake)
		}
	}
	if _, misuse := (&entryWriters{}).closed(fejkdata.ErrTooManyRows).(inputError); !misuse {
		t.Error("closed(ErrTooManyRows) is not misuse, want it kept as misuse")
	}
}

func TestAdviceForABrokenInvariantIsNotReplacedByTheAdviceForNoColumns(t *testing.T) {
	got := failure("fejkdata", errors.Join(fejkdata.ErrInternal, fejkdata.ErrNoColumns))
	if got.Stage != StageInternal || got.Advice != internalAdvice {
		t.Errorf("failure = stage %q, advice %q, want stage %q and the advice to report it", got.Stage, got.Advice, StageInternal)
	}
	if got := failure("fejkdata", fejkdata.ErrNoColumns); got.Advice != quotesAdvice {
		t.Errorf("failure(ErrNoColumns).Advice = %q, want %q", got.Advice, quotesAdvice)
	}
}
