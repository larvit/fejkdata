package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/larvit/fejkdata"
)

type refusingWriter struct{}

func (refusingWriter) Write([]byte) (int, error) { return 0, errors.New("the disk is full") }

func TestExecuteNamesTheStageAFailureComesFrom(t *testing.T) {
	broken := []fs.FS{fstest.MapFS{"pet.json": {Data: []byte(`{"format":`)}}}
	const help = "try 'fejkdata --help'"
	const quotes = "wrap that JSON in single quotes, which keep a shell from expanding its braces"
	day := []string{"--seed", "1", "--today", "2026-01-15"}
	for name, c := range map[string]struct {
		args     []string
		stdin    io.Reader
		stdout   io.Writer
		modules  []fs.FS
		exitCode int
		stage    Stage
		advice   string
		message  string
	}{
		"a flag's bad value":                     {[]string{"--seed", "-1"}, strings.NewReader("x"), io.Discard, shipped, 2, StageArguments, help, `fejkdata: --seed needs an unsigned integer, got "-1"`},
		"an unknown format":                      {append([]string{"--format", "bogus"}, day...), strings.NewReader("x"), io.Discard, shipped, 2, StageArguments, help, "fejkdata: --format"},
		"nothing piped in":                       {day, nil, io.Discard, shipped, 2, StageTemplate, help, "fejkdata: the template comes from stdin"},
		"a template that does not compile":       {day, strings.NewReader("{/xx_XX.person}"), io.Discard, shipped, 2, StageTemplate, help, "fejkdata: "},
		"a lone reference with no columns":       {append([]string{"--format", "csv"}, day...), strings.NewReader("{/sv_SE.time}"), io.Discard, shipped, 1, StageTemplate, quotes, "fejkdata: "},
		"an --emit template with no columns":     {append([]string{"--emit", "sv_SE.time=1", "--format", "sql"}, day...), nil, io.Discard, shipped, 1, StageTemplate, quotes, "fejkdata: sv_SE.time has no fields"},
		"--repeat beside --emit":                 {append([]string{"--emit", "a=1", "--repeat", "3", "--format", "csv"}, day...), nil, io.Discard, shipped, 2, StageArguments, help, "fejkdata: --repeat"},
		"--out-dir with no dataset":              {append([]string{"--out-dir", "x"}, day...), nil, io.Discard, shipped, 2, StageArguments, help, "fejkdata: --out-dir"},
		"two entries in one csv stream":          {append([]string{"--emit", "a=1", "--emit", "b=1", "--format", "csv"}, day...), nil, io.Discard, shipped, 2, StageArguments, help, "fejkdata: --format csv cannot hold"},
		"--emit with no record format":           {append([]string{"--emit", "a=1"}, day...), nil, io.Discard, shipped, 2, StageArguments, help, "fejkdata: --emit writes records"},
		"a lone reference to nothing":            {append([]string{"--format", "json"}, day...), strings.NewReader("{/nope}"), io.Discard, shipped, 1, StageTemplate, "", "fejkdata: "},
		"data that fails to load":                {day, strings.NewReader("x"), io.Discard, broken, 1, StageLoad, "", "fejkdata: "},
		"a stdout that refuses the renders":      {day, strings.NewReader("x"), refusingWriter{}, shipped, 1, StageOutput, "", "fejkdata: the disk is full"},
		"a stdout that refuses an object's rows": {day, strings.NewReader(`{"format":"x","repeat":100000}`), refusingWriter{}, shipped, 1, StageOutput, "", "fejkdata: the disk is full"},
		"a stdout that refuses the list":         {append([]string{"--list"}, day...), nil, refusingWriter{}, shipped, 1, StageOutput, "", "fejkdata: the disk is full"},
		"a stdout that refuses the help":         {[]string{"--help"}, nil, refusingWriter{}, shipped, 1, StageOutput, "", "fejkdata: the disk is full"},
		"a stdout that refuses the version":      {[]string{"--version"}, nil, refusingWriter{}, shipped, 1, StageOutput, "", "fejkdata: the disk is full"},
	} {
		t.Run(name, func(t *testing.T) {
			got := Execute(c.args, c.stdin, c.stdout, c.modules...)
			if got.ExitCode != c.exitCode || got.Stage != c.stage || got.Advice != c.advice || got.Err == nil {
				t.Errorf("Execute = exit %d, stage %q, advice %q, error %v; want exit %d, stage %q, advice %q and an error", got.ExitCode, got.Stage, got.Advice, got.Err, c.exitCode, c.stage, c.advice)
			}
			if !strings.HasPrefix(got.Message(), c.message) {
				t.Errorf("Message() = %q, want it to open with %q", got.Message(), c.message)
			}
		})
	}
}

func TestExecuteKeepsTheLibrarysErrorInTheOutcome(t *testing.T) {
	got := Execute([]string{"--seed", "1", "--today", "2026-01-15", "--format", "csv"}, strings.NewReader("{/sv_SE.time}"), io.Discard, shipped...)
	if !errors.Is(got.Err, fejkdata.ErrNoColumns) {
		t.Errorf("Err = %v, want it to match fejkdata.ErrNoColumns", got.Err)
	}
}

func TestExecuteReturnsTheZeroOutcomeForARunThatPasses(t *testing.T) {
	var out bytes.Buffer
	got := Execute([]string{"--seed", "1", "--today", "2026-01-15"}, strings.NewReader("x"), &out, shipped...)
	if got.ExitCode != 0 || got.Stage != "" || got.Err != nil || got.Advice != "" || got.Message() != "" || out.String() != "x" {
		t.Errorf("Execute = %+v printing %q, want the zero outcome and x", got, out.String())
	}
}

func TestRunPrintsTheOutcomesMessageThenItsAdvice(t *testing.T) {
	for _, args := range [][]string{{"--seed", "-1"}, {"--seed", "1", "--today", "2026-01-15", "--format", "csv"}, {"--data-path", "/nope"}} {
		t.Run(argsName(args), func(t *testing.T) {
			outcome := Execute(args, strings.NewReader("{/sv_SE.time}"), io.Discard, shipped...)
			want := outcome.Message() + "\n"
			if outcome.Advice != "" {
				want += outcome.Advice + "\n"
			}
			var errb bytes.Buffer
			if code := run("fejkdata", shipped, args, machine(1, testDay), strings.NewReader("{/sv_SE.time}"), io.Discard, &errb); code != outcome.ExitCode || errb.String() != want {
				t.Errorf("run = %d, %q; want %d, %q", code, errb.String(), outcome.ExitCode, want)
			}
		})
	}
}

// The Python package cuts these lines from an error, since they help only at a shell.
func TestShellAdviceFileListsEveryAdviceLine(t *testing.T) {
	raw, err := os.ReadFile("../testdata/shell_advice.json")
	if err != nil {
		t.Fatal(err)
	}
	var listed []string
	if err := json.Unmarshal(raw, &listed); err != nil {
		t.Fatal(err)
	}
	if got := adviceLines("fejkdata"); !slices.Equal(got, listed) {
		t.Errorf("the CLI's advice lines are %q, and testdata/shell_advice.json lists %q", got, listed)
	}
}

func TestParsersReadSeedTodayAndRepeatAsTheFlagsDo(t *testing.T) {
	if seed, err := ParseSeed("18446744073709551615"); err != nil || seed != 1<<64-1 {
		t.Errorf("ParseSeed of the largest seed = %d, %v", seed, err)
	}
	if day, err := ParseToday("1000-01-01"); err != nil || day.Year() != 1000 {
		t.Errorf("ParseToday(1000-01-01) = %v, %v, want the first day it takes", day, err)
	}
	if day, err := ParseToday("2026-01-15"); err != nil || !day.Equal(testDay) {
		t.Errorf("ParseToday(2026-01-15) = %v, %v", day, err)
	}
	if n, err := ParseRepeat("5000000"); err != nil || n != 5000000 {
		t.Errorf("ParseRepeat(5000000) = %d, %v, want five million renders", n, err)
	}
	if n, err := ParseRepeat(strconv.Itoa(math.MaxInt)); err != nil || n != math.MaxInt {
		t.Errorf("ParseRepeat of the largest int = %d, %v", n, err)
	}
	for want, err := range map[string]error{
		`needs an unsigned integer, got "-1"`:                                       second(ParseSeed("-1")),
		`needs a date as YYYY-MM-DD, from year 1000 on, got "0999-01-01"`:           second(ParseToday("0999-01-01")),
		`needs a date as YYYY-MM-DD, from year 1000 on, got "today"`:                second(ParseToday("today")),
		`needs an integer from 0 to 9223372036854775807, got "9223372036854775808"`: second(ParseRepeat("9223372036854775808")),
		`needs an integer from 0 to 9223372036854775807, got "-1"`:                  second(ParseRepeat("-1")),
	} {
		if err == nil || err.Error() != want {
			t.Errorf("error = %v, want %s", err, want)
		}
	}
}

func second[T any](_ T, err error) error { return err }
