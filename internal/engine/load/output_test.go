package load

import (
	"fmt"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/jsonvalue"
)

func splitRun(t *testing.T, template string) (Run, error) {
	t.Helper()
	v, err := jsonvalue.Decode([]byte(template))
	if err != nil {
		t.Fatal(err)
	}
	return SplitRun(v)
}

func TestSplitRunTakesTheRunsKeysOffTheTop(t *testing.T) {
	run, err := splitRun(t, `{"b":"x","repeat":2000000,"format":"{b}{a}","output":{"sql":{"table":"app.users"}},"a":{"format":"y","repeat":2}}`)
	if err != nil {
		t.Fatal(err)
	}
	if run.Repeat != 2000000 || run.Output.Formatter != "sql" || run.Output.Settings["table"] != "app.users" {
		t.Errorf("run = %+v, want repeat 2000000 and sql into app.users", run)
	}
	if got, want := jsonvalue.Compact(run.Template.Any()), `{"b":"x","format":"{b}{a}","a":{"format":"y","repeat":2}}`; got != want {
		t.Errorf("template = %s, want %s", got, want)
	}
}

func TestSplitRunDefaultsToOneTextRow(t *testing.T) {
	for _, template := range []string{`{"format":"a"}`, `"a"`, `["a","b"]`} {
		run, err := splitRun(t, template)
		if err != nil {
			t.Fatal(err)
		}
		if run.Repeat != 1 || run.Separator != "" || run.Output.Formatter != "text" || len(run.Output.Settings) != 0 {
			t.Errorf("%s: run = %+v, want one text row", template, run)
		}
		if got := jsonvalue.Compact(run.Template.Any()); got != template {
			t.Errorf("template = %s, want %s", got, template)
		}
	}
}

func TestSplitRunNamesALoneReference(t *testing.T) {
	for template, want := range map[string]string{
		`{"format":"{/users}","repeat":3}`:     "users",
		`"{/a.b}"`:                             "a.b",
		`{"format":"{/users} "}`:               "",
		`{"format":"{/users}","users":"x"}`:    "",
		`{"format":"{/users as u}"}`:           "",
		`{"columns":{"id":"{/users}"}}`:        "",
		`{"format":"{/users}","hidden":{}}`:    "",
		`{"format":"{/users}","output":"csv"}`: "users",
	} {
		run, err := splitRun(t, template)
		if err != nil {
			t.Fatal(err)
		}
		if run.Reference != want {
			t.Errorf("%s: reference = %q, want %q", template, run.Reference, want)
		}
	}
}

func TestOutputErrorsNameTheFix(t *testing.T) {
	for template, want := range map[string]string{
		`{"format":"a","output":7}`:                                 `output is an option and takes a formatter's name, such as "csv", or an object holding one with its settings, such as {"sql":{"table":"app.users"}}, not a number; a field cannot be named "output"`,
		`{"format":"a","output":"xml"}`:                             `output takes csv, json, ndjson, pgcopy, sql, text or tsv, got "xml"; output is an option, so a field cannot be named "output"`,
		`{"format":"a","output":{"xml":{}}}`:                        `output takes csv, json, ndjson, pgcopy, sql, text or tsv, got "xml"; output is an option, so a field cannot be named "output"`,
		`{"format":"a","output":{"format":"{b}"}}`:                  `output takes csv, json, ndjson, pgcopy, sql, text or tsv, got "format"; output is an option, so a field cannot be named "output"`,
		`{"format":"a","output":{}}`:                                `output names one formatter, as in {"sql":{"table":"app.users"}}, and this object holds 0; output is an option, so a field cannot be named "output"`,
		`{"format":"a","output":{"csv":{},"sql":{}}}`:               `output names one formatter, as in {"sql":{"table":"app.users"}}, and this object holds 2; output is an option, so a field cannot be named "output"`,
		`{"format":"a","output":{"sql":"app.users"}}`:               `output's "sql" takes an object of its settings, as in {"sql":{"table":"app.users"}}, not a string`,
		`{"format":"a","output":{"csv":{"table":"t"}}}`:             `output's "csv" takes the setting "null-text", not "table"`,
		`{"format":"a","output":{"json":{"table":"t"}}}`:            `output's "json" takes no settings, so not "table"`,
		`{"format":"a","output":{"sql":{"table":7}}}`:               `output's "table" takes a string, not a number`,
		`{"format":"a","output":{"sql":{"table":""}}}`:              `output's "table" names the table the rows go into, so it cannot be empty`,
		`{"format":"a","output":{"pgcopy":{"table":"app..users"}}}`: `output's "table" is "app..users", which leaves a name beside a dot empty`,
		`{"format":"a","repeat":-1}`:                                `repeat must be an integer of 0 or more, got -1`,
		`{"format":"a","repeat":1e30}`:                              `repeat 1e30 is more rows than a run can count`,
		`{"format":"a","separator":7}`:                              `separator must be a string, not a number`,
	} {
		_, err := splitRun(t, template)
		if err == nil || err.Error() != want {
			t.Errorf("%s:\n got %v\nwant %s", template, err, want)
		}
		if strings.Contains(template, "repeat") {
			continue
		}
		v, _ := jsonvalue.Decode([]byte(`{"format":"{a}","a":` + template + `}`))
		if _, err := compileFrom(v, atTop, tree.NewLoadFinds()); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("below the top, %s:\n got %v\nwant %s", template, err, want)
		}
	}
}

func TestSplitRunKeepsASeparatorBesideARecordOutput(t *testing.T) {
	run, err := splitRun(t, `{"columns":{"id":"1"},"separator":",","output":"csv"}`)
	if err != nil || run.Separator != "," || run.Output.Formatter != "csv" {
		t.Errorf("run = %+v, %v; want the separator loaded beside csv, which a record format ignores", run, err)
	}
}

func TestRepeatLimitsHoldAtTheirBoundary(t *testing.T) {
	nested := func(repeat int) error {
		v, _ := jsonvalue.Decode([]byte(fmt.Sprintf(`{"format":"{a}","a":{"format":"y","repeat":%d}}`, repeat)))
		_, err := compileFrom(v, atTop, tree.NewLoadFinds())
		return err
	}
	if err := nested(MaxRepeat); err != nil {
		t.Errorf("a nested repeat of MaxRepeat: %v", err)
	}
	if err := nested(MaxRepeat + 1); err == nil || !strings.Contains(err.Error(), "exceeds the maximum 1048576") {
		t.Errorf("a nested repeat of MaxRepeat+1 = %v, want it refused", err)
	}
	if run, err := splitRun(t, `{"format":"a","repeat":9007199254740991}`); err != nil || run.Repeat != 9007199254740991 {
		t.Errorf("the largest row count below 2^53 = %d, %v; want it kept", run.Repeat, err)
	}
	if _, err := splitRun(t, `{"format":"a","repeat":9007199254740992}`); err == nil || err.Error() != "repeat 9007199254740992 is more rows than a run can count" {
		t.Errorf("a row count of 2^53 = %v, want it refused", err)
	}
	if _, err := splitRun(t, `{"format":"a","repeat":9007199254740993}`); err == nil || !strings.Contains(err.Error(), "is more rows than a run can count") {
		t.Errorf("a row count of 2^53+1, which no float64 holds = %v, want it refused", err)
	}
}
