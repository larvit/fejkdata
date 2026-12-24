package cli

import (
	"encoding/csv"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

type flagDef struct {
	long  string
	short string
	value bool
	set   func(*invocation, string) error
}

var flagDefs = []flagDef{
	{"data-path", "d", true, func(in *invocation, v string) error { in.dirs = append(in.dirs, v); return nil }},
	{"emit", "", true, func(in *invocation, v string) error {
		e, err := parseEmit(v)
		in.emits = append(in.emits, e)
		return err
	}},
	{"format", "", true, func(in *invocation, v string) error { in.format, in.formatSet = v, true; return nil }},
	{"help", "h", false, func(in *invocation, _ string) error { in.help = true; return nil }},
	{"list", "", false, func(in *invocation, _ string) error { in.list = true; return nil }},
	{"no-shipped-data", "", false, func(in *invocation, _ string) error { in.noShipped = true; return nil }},
	{"null-text", "", true, func(in *invocation, v string) error { in.nullText, in.nullSet = v, true; return nil }},
	{"out-dir", "", true, func(in *invocation, v string) error { in.outDir, in.outDirSet = v, true; return nil }},
	{"print-template", "", false, func(in *invocation, _ string) error { in.printTemplate = true; return nil }},
	{"repeat", "n", true, func(in *invocation, v string) error {
		n, err := parseRowCount(v)
		in.repeat, in.repeatSet = n, err == nil
		return named("--repeat", err)
	}},
	{"seed", "s", true, func(in *invocation, v string) error {
		n, err := ParseSeed(v)
		in.seed, in.seeded = n, err == nil
		return named("--seed", err)
	}},
	{"separator", "", true, func(in *invocation, v string) error { in.separator, in.separatorSet = v, true; return nil }},
	{"table", "", true, func(in *invocation, v string) error {
		in.table, in.tableSet, in.tables = v, true, append(in.tables, v)
		return nil
	}},
	{"today", "", true, func(in *invocation, v string) (err error) {
		in.today, err = ParseToday(v)
		return named("--today", err)
	}},
	{"version", "", false, func(in *invocation, _ string) error { in.version = true; return nil }},
}

// named puts the name of what was parsed before a parser's error.
func named(name string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s %w", name, err)
}

// ParseSeed reads a seed as --seed does. Its error opens with what a seed needs, for the caller
// to put the name of its flag or option before, and so do ParseToday's and ParseRepeat's.
func ParseSeed(text string) (uint64, error) {
	seed, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("needs an unsigned integer, got %q", text)
	}
	return seed, nil
}

// ParseToday reads a day as --today does.
func ParseToday(text string) (time.Time, error) {
	day, err := time.Parse(time.DateOnly, text)
	if err != nil || day.Year() < 1000 {
		return time.Time{}, fmt.Errorf("needs a date as YYYY-MM-DD, from year 1000 on, got %q", text)
	}
	return day, nil
}

// ParseRepeat reads a count of renders given outside a template: any int from 0 up.
func ParseRepeat(text string) (int, error) {
	n, err := strconv.Atoi(text)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("needs an integer from 0 to %d, got %q", math.MaxInt, text)
	}
	return n, nil
}

// maxRowCount is the largest "repeat" that Write takes at the top of a template: a JSON number
// is read as a float64, which holds each whole number up to it exactly.
const maxRowCount = 1<<53 - 1

// parseRowCount reads the count of --repeat or --emit, which sets a "repeat", so it takes the
// counts that key does. The run streams each render, so the count costs time, not memory.
func parseRowCount(text string) (int, error) {
	n, err := strconv.Atoi(text)
	if err != nil || n < 0 || n > maxRowCount {
		return 0, fmt.Errorf("needs an integer from 0 to %d, got %q", maxRowCount, text)
	}
	return n, nil
}

func flagByLong(name string) *flagDef {
	for i := range flagDefs {
		if flagDefs[i].long == name {
			return &flagDefs[i]
		}
	}
	return nil
}

func flagByShort(name string) *flagDef {
	for i := range flagDefs {
		if flagDefs[i].short == name {
			return &flagDefs[i]
		}
	}
	return nil
}

type flagArg struct {
	def    *flagDef
	value  string
	inline bool
}

// splitFlags reads one argv element as flags: --name or --name=value, or -abc
// where each letter is a short flag and the first that takes a value takes the
// rest of the element.
func splitFlags(arg string) ([]flagArg, error) {
	if strings.HasPrefix(arg, "--") {
		name, value, inline := strings.Cut(arg[2:], "=")
		def := flagByLong(name)
		if def == nil {
			return nil, fmt.Errorf("unknown flag --%s", name)
		}
		return []flagArg{{def, value, inline}}, nil
	}
	if name, _, _ := strings.Cut(arg[1:], "="); len(name) > 1 && flagByLong(name) != nil {
		return nil, fmt.Errorf("unknown flag %s; use --%s", arg, name)
	}
	return splitShort(arg[1:])
}

// splitShort reads letters, a short flag argument without its dash, as the short flags it bundles.
func splitShort(letters string) ([]flagArg, error) {
	var flags []flagArg
	for i, r := range letters {
		letter := string(r)
		def := flagByShort(letter)
		if def == nil {
			return nil, fmt.Errorf("unknown flag -%s", letter)
		}
		if !def.value {
			flags = append(flags, flagArg{def: def})
			continue
		}
		rest := letters[i+len(letter):]
		// Reading "=./x" as -d's value would name a folder "=./x".
		if strings.HasPrefix(rest, "=") {
			return nil, fmt.Errorf("-%s takes its value attached (-%s%s) or next (-%s %s); = belongs to --%s=%s",
				letter, letter, rest[1:], letter, rest[1:], def.long, rest[1:])
		}
		return append(flags, flagArg{def, rest, rest != ""}), nil
	}
	return flags, nil
}

func parseArgs(argv []string) (invocation, error) {
	in := invocation{repeat: 1, format: "text"}
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		if arg == "--" {
			in.args = append(in.args, argv[i+1:]...)
			return in, nil
		}
		if len(arg) < 2 || arg[0] != '-' {
			in.args = append(in.args, arg)
			continue
		}
		var err error
		if i, err = setFlags(&in, argv, i); err != nil {
			return in, err
		}
	}
	return in, nil
}

// setFlags sets on in each flag that the flag argument argv[i] spells, and returns the index of the
// last argument it read, which is a later one where a flag takes the next argument as its value.
func setFlags(in *invocation, argv []string, i int) (int, error) {
	flags, err := splitFlags(argv[i])
	if err != nil {
		return i, err
	}
	for _, fl := range flags {
		if i, err = setFlag(in, fl, argv, i); err != nil {
			return i, err
		}
	}
	return i, nil
}

// setFlag sets fl on in, reading the argument after argv[i] where fl takes a value and has none
// inline, and returns the index of the last argument it read.
func setFlag(in *invocation, fl flagArg, argv []string, i int) (int, error) {
	if !fl.def.value {
		if fl.inline {
			return i, fmt.Errorf("--%s takes no value", fl.def.long)
		}
		_ = fl.def.set(in, "")
		return i, nil
	}
	value := fl.value
	if !fl.inline {
		if i++; i >= len(argv) {
			return i, fmt.Errorf("--%s needs a value", fl.def.long)
		}
		value = argv[i]
	}
	return i, fl.def.set(in, value)
}

// checkFlags rejects a flag value or combination that cannot run.
func (in invocation) checkFlags() error {
	if _, ok := recordFormats[in.format]; !ok && in.format != "text" {
		return fmt.Errorf("--format takes %s, got %q", formatNames(), in.format)
	}
	if in.outDirSet && in.outDir == "" && !in.list {
		return errors.New("--out-dir names a folder, so it cannot be empty")
	}
	return in.checkRecordFlags()
}

// checkRecordFlags rejects a --table that checkTable refuses, --separator under a record format
// and --null-text under a format other than csv. The format is --format's, or else the one
// formatOf reads from the template's own "output".
func (in invocation) checkRecordFlags() error {
	f, records := recordFormats[in.format]
	if err := in.checkTable(f); err != nil {
		return err
	}
	if records && in.separatorSet && !in.list {
		return fmt.Errorf("--separator joins text renders; %s %s", in.formatName(), f.writes)
	}
	if in.awaitsTemplate() {
		return nil
	}
	return in.checkNullText(f, records)
}

// formatName names the format a refusal is about by where the run reads it.
func (in invocation) formatName() string {
	if in.ownOutput {
		return fmt.Sprintf("output %q", in.format)
	}
	return "--format " + in.format
}

// awaitsTemplate reports whether the run's format is still unknown: no --format names it, and
// stdin, which may be an object with an "output" of its own, is not read yet.
func (in invocation) awaitsTemplate() bool {
	return !in.formatSet && !in.templateRead
}

// checkTable rejects a --table that is empty or leaves a name beside a dot empty, under a format
// that writes to a table. entryTable checks a --table beside a dataset or --emit.
func (in invocation) checkTable(f recordFormat) error {
	switch {
	case in.list || !in.tableSet || f.target == "" || in.dataset || len(in.emits) > 0:
		return nil
	case in.table == "":
		return fmt.Errorf("--table names the %s target, so it cannot be empty", f.target)
	}
	return emptyNameError(in.table, in.table)
}

// checkNullText rejects --null-text under a format other than csv, and a text csv would quote, which a
// reader loads as a value, not a null. It asks encoding/csv what is quoted, as the CLI reads only the
// library's public API; the library's TestCSVFieldQuotesWhatEncodingCSVQuotes holds its own rule to
// encoding/csv too.
//
// The flag lets a CSV load into MySQL with no extra step (goal 1). tsv is refused since it is the
// file a table reads, and a table cell has no null. Valid while csv is the one record format with a
// free choice of null spelling.
func (in invocation) checkNullText(f recordFormat, records bool) error {
	if !in.nullSet || in.list {
		return nil
	}
	if in.format != "csv" {
		writes := "writes no record"
		if records {
			writes = f.nulls
		}
		return fmt.Errorf("--null-text spells a null in --format csv; %s %s", in.formatName(), writes)
	}
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{in.nullText})
	w.Flush()
	if in.nullText != "" && b.String() != in.nullText+"\n" {
		return fmt.Errorf("--null-text %q would be quoted in csv, and a quoted field loads as text; use one with no comma, quote, line break or leading space, and not \\.", in.nullText)
	}
	return nil
}

func pipeHint(name string) string { return "echo 'id: {int(1,999)}' | " + name }

// check rejects a flag combination or an operand that cannot run, before any data is
// read.
func (in invocation) check(name string, isFile func(string) bool) error {
	if err := in.checkFlags(); err != nil {
		return err
	}
	if len(in.args) > 0 {
		return operandError(in.args[0], name, isFile)
	}
	return nil
}
