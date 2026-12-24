// Package cli is the fejkdata command: it renders the template on its stdin with fake
// values from the modules it is given and any directories layered over them. A program
// passing its own modules to Main is a fejkdata CLI carrying them, for example
// os.Exit(cli.Main(append(data.Modules(), mydata)...)).
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/larvit/fejkdata"
)

const lead = `Fake data for tests. Related values match, like a postcode and its city. CSV, SQL or JSON.

  echo '{/sv_SE.person}' | COMMAND    # Sara Eriksson
  COMMAND --list    # every path to write after {/

`

const usage = `Usage: <template> | COMMAND [flags]
       COMMAND --list | --help | --version

COMMAND reads one template from stdin and renders it:

  echo 'id: {int(1,999)}' | COMMAND
  echo '{"format":"{x}","x":["bosse","lina"]}' | COMMAND
  COMMAND < template.txt

COMMAND <<'EOF'
born {date(1990-01-01,2010-12-31,'2006-01-02')}
EOF

A template is a format string, or a JSON object, array, string or null. Its {…} tokens
reach the data by reference from the root: {/path}, for any path --list prints, shipped
or layered with --data-path. A reference names a category or a dotted path into one, a
table's row by key or name ({/table[KEY]}), and .. steps up from a row to the row it
links to.

Each {…} draws afresh, unless it reads a name. {/path as p} draws once, binds the pick
to p and doesn't print anything, and every {p} and {p.field} reads that one pick, so values that
belong together agree:
  DOCS#names

{name(args)} calls a builtin, such as {lower(8)} for eight letters a-z. The builtins:
BUILTINS
What each takes and renders:
  DOCS#functions
The whole template language:
  DOCS#data-format
Writing a --data-path directory:
  DOCS#your-own-data

Under --format text, the default, what you send is what renders, and COMMAND doesn't
add anything: a format string keeps every byte, so echo's newline ends each render, and
printf '%s' sends none. -n joins renders with --separator, empty by default. A JSON
object, array or string drops the whitespace around it, and null alone doesn't render anything;
42 or true alone is a format string, printed as written. An empty or blank stdin is a
format string like any other, and renders as sent. A quoted heredoc, <<'EOF', passes $,
a backslash or a quote as written.

With --format json, ndjson, csv, tsv, pgcopy or sql the template must be a record — a JSON
template whose fields are its columns, or a lone reference such as {/path}:
one reference and nothing else, with one newline after it allowed — and the rows are
written as one JSON array, one JSON object per line, one CSV or tab-separated row (after a
header), a COPY block, or INSERTs of up to 1000 rows, one per line. A tsv file is what a table reads,
so a later run can draw from this run's records: it writes a brace doubled, and a tab
or line break in a value as a space.

A template whose top holds a "dataset" writes several linked records in one run:
{"output":"sql","dataset":{"customers":{"repeat":100,"columns":{"id":"{seq()}"}},
"orders":{"repeat":5,"per":"customers","columns":{"customer_id":"{/dataset.customers}"}}}}
Each entry is a record's template with a repeat of its own, written inline or as a format
holding one reference to a category. An entry reads the rows another one wrote
through {/dataset.<entry>}, so {/dataset.customers as c}{c.id} is the id of a customer
this run wrote. An entry that another one reads is written first, and each entry's rows
stay together. A "per" naming another entry makes the repeat a count for each of that
entry's rows, in their order, and each {/dataset.customers} then reads the customer the
order belongs to. Under sql or pgcopy the last segment of an entry's key is its INSERT or
COPY target, unless its own output names a table. Under json, ndjson, csv or tsv, more
than one entry needs --out-dir.

--emit sets an entry's repeat from the command line, and with no template on stdin it
makes the dataset: --emit customers=100 --emit orders=5/customers --format sql writes
the categories customers and orders of your own data. A category that reads /dataset
renders only as an entry of a dataset.

  -d, --data-path D      a data directory to layer over the shipped data (repeatable; last wins on a clash)
      --emit E=N         set the repeat of the dataset's entry E to N (repeatable); where the dataset
                         holds no E, E is the category of that name. Refused beside --repeat and
                         beside a template on stdin that holds no dataset
      --emit E=N/P       set the repeat of E to N for each record of the entry P, which E reads
      --format F         output form: text (default), json, ndjson, csv, tsv, pgcopy or sql
  -h, --help             print this help, then exit
      --list             list the paths the data offers, each written after {/ in a template, then exit;
                         --emit, --format, --null-text, --out-dir, --print-template, --repeat,
                         --separator and --table have no effect here
      --no-shipped-data  load only the --data-path directories
      --null-text T      the text --format csv writes for a null column, with a value equal to it quoted
                         (default: an empty field); refused under any other format. Where stdin is a
                         JSON object and no --format is given, it sets null-text in the object's output
      --out-dir D        the folder a dataset's entries are written to, one file per entry, named E.F
                         for its format (created where missing); without it every entry goes to stdout
      --print-template   print the template that stdin and the flags make, as one JSON object, then
                         exit: -n sets its repeat, --separator its separator, --format, --table
                         and --null-text its output, and --emit its dataset. Piped back in with no
                         such flag, it renders the same for one seed and day
  -n, --repeat N         render the template N times, 0 to MAXROWS (default 1). With 0, a run prints
                         [] under --format json, the header under csv or tsv, else no text;
                         where stdin is a JSON object, -n, --separator and --format replace the
                         repeat, separator and output it holds
  -s, --seed N           same seed, date, data and versions: identical output (default: a random seed)
      --separator S      string between repeated renders (default empty); refused with a record
                         format, which has its own separators, whether --format names it or the
                         output of a JSON object on stdin
      --table T          the INSERT or COPY target for --format sql or pgcopy, ignored under any other
                         (default: a lone reference's last segment, else records); auth.users is the
                         table users in the schema auth. Where stdin is a JSON object and no --format
                         is given, it sets table in the object's output. Beside a dataset,
                         --table <entry>=<target> names one entry's target (repeatable; default: the
                         last segment of the entry's key)
      --today DAY        the date to treat as today, as YYYY-MM-DD (default: the system's date);
                         give it beside --seed to repeat a run's output on a later day
      --version          print the version, then exit

A short flag's value attaches or follows (-n3, -n 3); short flags bundle (-hn 3);
-- ends the flags.

Exit codes: 0 success, 1 runtime error, 2 misuse.
`

type invocation struct {
	args          []string
	dirs          []string
	emits         []fejkdata.Emit
	format        string
	formatSet     bool
	help          bool
	list          bool
	noShipped     bool
	nullSet       bool
	nullText      string
	outDir        string
	outDirSet     bool
	printTemplate bool
	ownOutput     bool // format is a record format that the template's own "output" names
	repeat        int
	repeatSet     bool
	seed          uint64
	seeded        bool
	separator     string
	separatorSet  bool
	settings      map[string]json.RawMessage // what the template's own "output" holds for format
	table         string
	tableSet      bool
	tables        []string
	dataset       bool // the run writes a dataset, where --table names an entry's target
	templateRead  bool // stdin is read, so format is the run's
	today         time.Time
	version       bool
}

// system holds what the machine gives where no flag does.
type system struct {
	seed   uint64
	today  time.Time
	create func(folder, name string) (io.WriteCloser, error)
	isFile func(name string) bool
}

// machine is a system with the given seed and day, and the disk of the machine fejkdata runs on.
func machine(seed uint64, today time.Time) system {
	return system{seed: seed, today: today, create: createFile, isFile: isRegularFile}
}

func createFile(folder, name string) (io.WriteCloser, error) {
	if err := os.MkdirAll(folder, 0o777); err != nil {
		return nil, err
	}
	return os.Create(filepath.Join(folder, name))
}

func isRegularFile(name string) bool {
	fi, err := os.Stat(name)
	return err == nil && fi.Mode().IsRegular()
}

func (in invocation) options(modules []fs.FS, sys system) []fejkdata.Option {
	if in.noShipped {
		modules = nil
	}
	opts := []fejkdata.Option{fejkdata.WithDataFS(modules...)}
	for _, dir := range in.dirs {
		opts = append(opts, fejkdata.WithDataPath(dir))
	}
	seed := in.seed
	if !in.seeded {
		seed = sys.seed
	}
	today := in.today
	if today.IsZero() {
		today = sys.today
	}
	return append(opts, fejkdata.WithSeed(seed), fejkdata.WithToday(today))
}

// Main runs the command on the process's arguments and standard streams over modules, each
// passed to [fejkdata.WithDataFS], and returns the exit code: 0 ok, 1 runtime error,
// 2 misuse. --no-shipped-data leaves modules out.
func Main(modules ...fs.FS) int {
	var stdin io.Reader = os.Stdin
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		stdin = nil
	}
	return run(commandName(os.Args[0]), modules, os.Args[1:], machine(rand.Uint64(), time.Now()), stdin, os.Stdout, os.Stderr)
}

// Execute is Main over the arguments and streams it is given, returning what the run came to in
// place of printing a failure, for a program that is not a process of its own, such as a
// WebAssembly build. It runs as fejkdata, args are the arguments after the command's name, and a
// nil stdin is a terminal, which holds no template.
func Execute(args []string, stdin io.Reader, stdout io.Writer, modules ...fs.FS) Outcome {
	return execute("fejkdata", modules, args, machine(rand.Uint64(), time.Now()), stdin, stdout)
}

// commandName is the name the command runs under: the file arg0 names, less a Windows
// .exe, or fejkdata where arg0 names none.
func commandName(arg0 string) string {
	name := filepath.Base(arg0)
	if ext := filepath.Ext(name); strings.EqualFold(ext, ".exe") {
		name = strings.TrimSuffix(name, ext)
	}
	if name == "." || name == "" {
		return "fejkdata"
	}
	return name
}

// run is Main over the given streams, run as the command name, with sys's seed and date where no
// flag gives them. A nil stdin is a terminal, which holds no template.
func run(name string, modules []fs.FS, args []string, sys system, stdin io.Reader, stdout, stderr io.Writer) int {
	outcome := execute(name, modules, args, sys, stdin, stdout)
	outcome.print(stderr)
	return outcome.ExitCode
}

func execute(name string, modules []fs.FS, args []string, sys system, stdin io.Reader, stdout io.Writer) Outcome {
	in, err := parseArgs(args)
	if err != nil {
		return misuse(name, StageArguments, err)
	}
	if in.help || in.version {
		if _, err := io.WriteString(stdout, about(name, in.help)); err != nil {
			return failure(name, err)
		}
		return Outcome{}
	}
	if err := in.check(name, sys.isFile); err != nil {
		return misuse(name, StageArguments, err)
	}
	out := Outcome{name: name}
	warnings, err := in.render(name, modules, sys, stdin, stdout)
	if err != nil {
		out = failure(name, err)
	}
	out.Warnings = warnings
	return out
}

// render reads stdin's template, sets on it the key of each given flag, loads the data, writes
// the template and returns the library's warnings. Under --print-template it prints the template and loads no
// data. Under --list it reads no stdin and writes the data's paths instead.
func (in invocation) render(name string, modules []fs.FS, sys system, stdin io.Reader, stdout io.Writer) ([]string, error) {
	switch {
	case in.list:
		return nil, in.writeList(modules, sys, stdout)
	case len(in.emits) > 0 || in.outDirSet:
		return in.renderDataset(modules, sys, stdin, stdout)
	}
	src, err := readStdin(stdin, name)
	if err != nil {
		return nil, err
	}
	declared, err := declaresDataset(src.template)
	switch {
	case err != nil:
		return nil, err
	case declared:
		return in.writeDataset(modules, sys, src.template, stdout)
	}
	return in.renderTemplate(modules, sys, src, stdout)
}

func (in invocation) renderTemplate(modules []fs.FS, sys system, src input, stdout io.Writer) ([]string, error) {
	template, err := in.template(src)
	if err != nil {
		return nil, err
	}
	if in.printTemplate {
		_, err := fmt.Fprintln(stdout, template)
		return nil, err
	}
	f, err := fejkdata.New(in.options(modules, sys)...)
	if err != nil {
		return nil, err
	}
	return in.write(f, src, template, stdout)
}

// renderDataset writes a dataset under a flag only a dataset takes, --emit or --out-dir. Under
// --emit stdin may hold no template: the flags then name every entry.
func (in invocation) renderDataset(modules []fs.FS, sys system, stdin io.Reader, stdout io.Writer) ([]string, error) {
	template, err := trimmedStdin(stdin)
	if err != nil {
		return nil, err
	}
	declared, err := declaresDataset(template)
	if err != nil {
		return nil, err
	}
	if template == "" && len(in.emits) > 0 || declared {
		return in.writeDataset(modules, sys, template, stdout)
	}
	if len(in.emits) > 0 {
		return nil, inputError{errors.New(`--emit sets the "repeat" of an entry of a "dataset", and the template on stdin declares none; send no template on stdin, or one whose top holds a "dataset"`)}
	}
	return nil, flagError{errors.New(`--out-dir names the folder the entries of a "dataset" are written to, and the template on stdin declares none and no --emit names an entry`)}
}

// trimmedStdin is stdin without the whitespace around it, and empty where there is none.
func trimmedStdin(stdin io.Reader) (string, error) {
	if stdin == nil {
		return "", nil
	}
	raw, err := io.ReadAll(stdin)
	if err != nil {
		return "", inputError{fmt.Errorf("stdin cannot be read: %w", err)}
	}
	return strings.Trim(string(raw), jsonSpace), nil
}

func (in invocation) writeList(modules []fs.FS, sys system, stdout io.Writer) error {
	f, err := fejkdata.New(in.options(modules, sys)...)
	if err != nil {
		return err
	}
	paths, err := f.List()
	if err != nil {
		return err
	}
	return writeLines(stdout, paths)
}

func writeLines(w io.Writer, lines []string) error {
	for _, l := range lines {
		if _, err := fmt.Fprintln(w, l); err != nil {
			return err
		}
	}
	return nil
}

// about is what --help prints where wantsHelp is set, else what --version prints.
func about(name string, wantsHelp bool) string {
	info, _ := debug.ReadBuildInfo()
	if wantsHelp {
		return help(name, info)
	}
	return versionLine(name, info) + "\n"
}

func help(name string, info *debug.BuildInfo) string {
	var lines []string
	line := " "
	for _, b := range fejkdata.Builtins() {
		if len(line)+1+len(b) > 88 {
			lines = append(lines, line)
			line = " "
		}
		line += " " + b
	}
	lines = append(lines, line)
	text := usage
	// A custom CLI's data may not hold the people the lead shows.
	if isFejkdataItself(info) {
		text = lead + usage
	}
	return strings.NewReplacer("COMMAND", name, "DOCS", docsURL(info), "BUILTINS", strings.Join(lines, "\n"), "MAXROWS", strconv.Itoa(fejkdata.MaxRunRepeat)).Replace(text)
}
