# fejkdata

[![Go Reference](https://pkg.go.dev/badge/github.com/larvit/fejkdata.svg)](https://pkg.go.dev/github.com/larvit/fejkdata)
[![Tests](https://github.com/larvit/fejkdata/actions/workflows/test.yml/badge.svg)](https://github.com/larvit/fejkdata/actions/workflows/test.yml)
[![Coverage](https://coveralls.io/repos/github/larvit/fejkdata/badge.svg?branch=main)](https://coveralls.io/github/larvit/fejkdata?branch=main)
[![Release](https://img.shields.io/github/v/release/larvit/fejkdata)](CHANGELOG.md)

Fake data for tests. Related values match, like a postcode and its city. CSV, SQL or JSON.

Most fake data is a bag of unrelated values. You get a man named Anna, a postal code from
another town and an id that no checker accepts. fejkdata is a CLI, a Go library, a Python package and
an npm package. Its values fit together, so a row still passes when your code checks it. Docs and
examples: [fejkdata.dev](https://fejkdata.dev).

```sh
brew install larvit/tap/fejkdata
echo '{/sv_SE.person}' | fejkdata    # Sara Eriksson
```

`person.json`, the eleven-line template under [CSV and SQL seed data](#csv-and-sql-seed-data),
fills a file with rows like the one below:

```sh
fejkdata --format csv --repeat 1000000 < person.json > people.csv
fejkdata --format sql --table people --repeat 1000000 < person.json > people.sql
```

```text
sex,first,last,personnummer,email,street,postal-code,locality
kvinna,Vira,Larsson,501120-2388,vira.larsson@example.com,Kärrvägen 1,831 73,Östersund
```

What sets it apart:

1. **Correlated fields.** The template draws a sex, a last name and an address once each.
   Every column reads those draws. Vira is a woman's name and `kvinna` is Swedish for
   woman. The personnummer is Sweden's national id, and this one is a woman's. 831 73 is a
   postal code of Östersund.
2. **Valid national ids where possible, from a test series where the issuer keeps one.**
   The personnummer passes its check digit. It comes from the series the Swedish Tax Agency
   keeps for tests. Norwegian, Finnish, German, Icelandic and Dutch ids come from such a series
   too. A few strict checkers refuse some of those. Most other countries' ids are valid and may
   be a living person's.
   [Shipped data](#shipped-data) says which countries' ids come from a test series, and
   which checker refuses which.
3. **CSV and SQL test data from one template.** The same JSON template prints one value or
   any number of rows of seed data. The formats are CSV, SQL `INSERT`s, PostgreSQL `COPY`, JSON
   and NDJSON. One binary carries the data. It has no dependencies and doesn't fetch anything.
4. **Errors that explain the fix.** A mistake in a template stops the run before the first
   row, with exit 2. The error says what is wrong, and many say how to fix it.
   `{sv_SE.person}` fails with `write {/sv_SE.person} to reference the data`. A coding agent
   fixes that in one retry.

US English, Swedish, German, French and the other [locales](#shipped-data) each ship
persons, addresses, national ids, phone numbers, companies, emails and dates. Beyond the data:

- **Go structs:** `FakeStruct` fills a struct from its `fake:"…"` tags ([Go tests](#go-tests)).
- **Your own data:** each JSON file in a folder you pass adds a path, such as
  `{/acme.customer}`, and a mistake in it fails at load, never mid-render.
- **Reproducible:** the same seed, date, data and versions give the same output, when one goroutine
  draws it.

Where each task starts:

| I want to | Start at |
|---|---|
| Fill a database with a million rows | [CSV and SQL seed data](#csv-and-sql-seed-data), then [Load into a database](#load-into-a-database) |
| Fill a Go struct | [Go tests](#go-tests) |
| Use it from Python | [Python tests](#python-tests) |
| Use it from JavaScript or TypeScript | [JavaScript and TypeScript tests](#javascript-and-typescript-tests) |
| Get a few values at a shell | [CLI](#cli) |
| Write several linked templates in one run | [Linked templates](#linked-templates), and in Go [Linked templates in Go](#linked-templates-in-go) |
| Link one table's rows to another's by key | [Linked tables](#linked-tables) |
| Find a path | [Every shipped path](#every-shipped-path) |
| See which ids a strict checker refuses | [Shipped data](#shipped-data) |
| Add my own data | [Your own data](#your-own-data), then [Data format](#data-format) |
| Ship my own CLI | [Your own CLI](#your-own-cli) |
| Set up a coding agent, or fix a template from its error | [For coding agents](#for-coding-agents) |
| Add a locale | [Add a locale](#add-a-locale) |

[Why fejkdata](#why-fejkdata) · [Install](#install) · [Quick start](#quick-start) · [CLI](#cli) · [Library](#library) · [Data](#data) · [Data format (templates)](#data-format) ·
[Functions](#functions) · [Versioning](#versioning) · [Audience](#audience) ·
[Goals](#goals) · [Development](#development) · [License](#license)

## Why fejkdata

| | fejkdata | [Faker](https://fakerjs.dev) (JavaScript) | [gofakeit](https://github.com/brianvoe/gofakeit) | [Mockaroo](https://www.mockaroo.com) |
|---|---|---|---|---|
| Correlated fields | One named draw feeds every field that reads it | "all properties are just randomly generated" until your code passes one result to the next call, as in `firstName(sex)` | A template binds one `Person` and reads its fields; the docs don't say that a struct tag can read another tag's draw | First name, gender, last name, email and username agree, and a formula reads other fields |
| Valid national ids where possible, and postal codes that match the town | Ids for 33 countries, seven from a series the issuer keeps for tests or never issues; a postal code of the address's own town | No national id; `zipCode` takes a state, not a city | `SSN` and `EIN`, each "a random" number; the docs don't say that `Zip` matches `City` | Country, city, state and postal code agree; the pages read name no national id |
| CSV and SQL test data | One template and one command: CSV, SQL, `COPY`, JSON, NDJSON, any number of rows a run | No CLI and no file output: "you most likely need to write a factory function" | Go functions `CSV`, `JSON`, `XML` and `SQL`; its CLI runs one function, `-loop` times | CSV, JSON, SQL and Excel; 1,000 rows a file on the free plan, 10 million on the largest hosted one |
| Errors | Before the first row, naming what is wrong; a mistake in a template exits 2 | Thrown at run time where a locale lacks the data; "we don't have dedicated error messages for wrong parameter types" | `Template`, `CSV` and `SQL` return an `error`; the docs don't say when | The pages read don't say |
| Install | Homebrew, Scoop, apt, dnf, apk, Docker, `go install`, `pip install`, `npm install` | `npm install @faker-js/faker` | `go get`, and `go install` for the CLI | Nothing to install: hosted on mockaroo.com, with a Docker image on the Enterprise plan |
| Runtime | One binary, a Go library, a Python package or an npm package; no network | Node.js 20 or above, or a browser | A Go program, or its CLI | Its web service, or its API with a key |

Each cell states what the tool's own docs said on 2026-11-21. Where a cell says the docs don't
say, these are the pages read. Faker: [Getting started](https://fakerjs.dev/guide/), [Usage](https://fakerjs.dev/guide/usage),
[Localization](https://fakerjs.dev/guide/localization), [the API index](https://fakerjs.dev/api/) and its
[Person](https://fakerjs.dev/api/person) and [Location](https://fakerjs.dev/api/location) pages. gofakeit: its
[README](https://github.com/brianvoe/gofakeit#readme), [its CLI's README](https://github.com/brianvoe/gofakeit/tree/master/cmd/gofakeit)
and [the package documentation](https://pkg.go.dev/github.com/brianvoe/gofakeit/v7). Mockaroo: its
[front page](https://www.mockaroo.com), [help](https://www.mockaroo.com/help), [formulas](https://www.mockaroo.com/help/formulas),
[API docs](https://www.mockaroo.com/docs) and [pricing](https://www.mockaroo.com/pricing).

## Install

```sh
brew install larvit/tap/fejkdata                                  # macOS, Linux
scoop bucket add larvit https://github.com/larvit/scoop-bucket && scoop install fejkdata  # Windows
docker run --rm -i larvit/fejkdata < template.json                # any OS with Docker
go install github.com/larvit/fejkdata/cmd/fejkdata@latest         # any OS with Go
```

On shared CI runners, pull `ghcr.io/larvit/fejkdata` instead: Docker Hub limits anonymous
pulls per IP address.

Debian, Ubuntu, Fedora, RHEL and Alpine install from fejkdata's signed repositories, which
hold the latest release:

```sh
# Debian, Ubuntu
sudo curl -fsSLo /etc/apt/keyrings/fejkdata.asc https://larvit.github.io/fejkdata/fejkdata.asc
echo 'deb [signed-by=/etc/apt/keyrings/fejkdata.asc] https://larvit.github.io/fejkdata/deb stable main' | sudo tee /etc/apt/sources.list.d/fejkdata.list
sudo apt update && sudo apt install fejkdata

# Fedora, RHEL
sudo curl -fsSLo /etc/yum.repos.d/fejkdata.repo https://larvit.github.io/fejkdata/rpm/fejkdata.repo
sudo dnf install fejkdata

# Alpine, as root
wget -qO /etc/apk/keys/fejkdata.rsa.pub https://larvit.github.io/fejkdata/apk/fejkdata.rsa.pub
echo https://larvit.github.io/fejkdata/apk >> /etc/apk/repositories
apk add fejkdata
```

Each [release](https://github.com/larvit/fejkdata/releases) also carries the binaries for
Linux, macOS and Windows on amd64 and arm64, and the `.deb`, `.rpm` and `.apk` packages.
The binaries are unsigned. macOS refuses to run one a browser downloaded until you run
`xattr -d com.apple.quarantine fejkdata`.

From Python, `pip install fejkdata` installs the package that [Python tests](#python-tests)
shows. It carries the CLI but doesn't put a `fejkdata` command on your path.

From JavaScript or TypeScript, `npm install @larvit/fejkdata` installs the package that
[JavaScript and TypeScript tests](#javascript-and-typescript-tests) shows. It downloads 19 MB
and unpacks to 69 MB: fejkdata built to WebAssembly, with all the shipped data.

## Quick start

### CSV and SQL seed data

Save this record as `person.json`. Its `format` draws one sex, one last name and one address, and each column reads those same draws, so a row's name, sex, personnummer, email and address agree. [Records](#records) explains the record.

```json
{
  "format": "{/sv_SE.sex as s}{/sv_SE.last-name as l}{/sv_SE.address as a}",
  "sex": "{s.name}",
  "first": "{s.first-name}",
  "last": "{l}",
  "personnummer": "{s.personnummer}",
  "email": "{slugify(s.first-name)}.{slugify(l)}@example.com",
  "street": "{a.street} {a.street-number}",
  "postal-code": "{a.postal-code}",
  "locality": "{a.locality}"
}
```

```sh
fejkdata --seed 1 --today 2026-01-15 --format csv < person.json    # a header, then one person, the same every day
fejkdata --format csv --repeat 1000000 < person.json > people.csv  # a million rows
fejkdata --format sql --table people --repeat 1000000 < person.json > people.sql
```

The first command prints:

```text
sex,first,last,personnummer,email,street,postal-code,locality
kvinna,Vira,Larsson,501120-2388,vira.larsson@example.com,Kärrvägen 1,831 73,Östersund
```

A fixture this size repeats personnummer and email values. [Personnummer](docs/locales/sv_SE.md#personnummer-and-samordningsnummer) explains why a personnummer repeats. On MySQL or MariaDB, [Records](#records) says what to set before the SQL loads.

### Go tests

Declare the struct, and `FakeStruct` fills it from its tags. A tag binds a draw with `as`, such as `{/sv_SE.sex as s}`, and the other tags read that draw in any field order, so the fields agree. [Names](#names) explains `as`; [Library](#library) covers the rest of the API.

```go
package signup

import (
	"testing"
	"time"

	"github.com/larvit/fejkdata"
	svse "github.com/larvit/fejkdata/data/sv_SE"
)

type Person struct {
	Sex          string `fake:"{/sv_SE.sex as s}{s.name}"`
	First        string `fake:"{s.first-name}"`
	Last         string `fake:"{/sv_SE.last-name as l}{l}"`
	Personnummer string `fake:"{s.personnummer}"`
	Email        string `fake:"{slugify(s.first-name)}.{slugify(l)}@example.com"`
	Street       string `fake:"{/sv_SE.address as a}{a.street} {a.street-number}"`
	PostalCode   string `fake:"{a.postal-code}"`
	Locality     string `fake:"{a.locality}"`
}

func TestSignup(t *testing.T) {
	day := time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)
	f, err := fejkdata.New(fejkdata.WithDataFS(svse.Modules()...), fejkdata.WithSeed(1), fejkdata.WithToday(day))
	if err != nil {
		t.Fatal(err)
	}
	var p Person
	if err := f.FakeStruct(&p); err != nil {
		t.Fatal(err)
	}
	// Sex is kvinna or man.
	// With seed 1, p is {Sex:kvinna First:Vira Last:Larsson Personnummer:501120-2388 Email:vira.larsson@example.com Street:Kärrvägen 1 PostalCode:831 73 Locality:Östersund}
}
```

`WithSeed(1)` and `WithToday(day)` give the same person on every run of one version; another seed gives another.

### Python tests

`fejkdata.render` returns a result. Its `value` is what the [CLI](#cli) prints for the same template, seed and day:

```sh
pip install fejkdata    # Python 3.11 or later, on Linux, macOS and Windows, amd64 and arm64
```

```python
import fejkdata

person = '{"format": "{/sv_SE.person as p}", "first": "{p.first}", "last": "{p.last}"}'
result = fejkdata.render(person, seed=1, today="2026-01-15", repeat=3, format="csv")
print(result.value, end="")
```

```text
first,last
Maryam,Frimodig
Thomas,Nilimaa
Jan,Nordlund
```

No call raises: a refused call sets the result's `error`, and leaves its `value` as `None`.
The value of `fejkdata.paths()` is every path the data offers, as `--list` prints them. The package carries
the CLI and all the shipped data, and doesn't depend on any other package.
[Its own README](python-package/README.md) lists the arguments and what a result holds.

### JavaScript and TypeScript tests

`render` returns a result. Its `value` is what the [CLI](#cli) prints for the same template, seed and day:

```sh
npm install @larvit/fejkdata    # Node 22.3 or later, Bun, Deno or a browser
```

```js
import { load } from "@larvit/fejkdata";

const { value: fejkdata } = await load();
const person = '{"format": "{/sv_SE.person as p}", "first": "{p.first}", "last": "{p.last}"}';
const { value } = fejkdata.render(person, { seed: 1, today: "2026-01-15", repeat: 3, format: "csv" });
console.log(value.trimEnd());
```

```text
first,last
Maryam,Frimodig
Thomas,Nilimaa
Jan,Nordlund
```

The package is an ES module with TypeScript types, and doesn't depend on any other package.
No call throws: a refused call sets the result's `error`, and leaves its `value` undefined.
`fake` draws one value of a path, `records` draws rows as objects, and `load` takes your own
data files. [The package's README](npm-package/README.md) lists the arguments and what a
result holds. CI runs the package's tests on Node and Bun, and checks on Deno that it
loads and renders.

### Replacing real data with fakes

To replace the real values in existing text, such as a document holding real names, ids and URLs,
your program finds each real value and puts a fake of the same shape in its place.
fejkdata renders the fakes. Each part of the job:

- The same fake wherever one original recurs in a render: bind a pick to a name,
  `{/en_US.person as p}`, and read `{p}` each time ([Names](#names)).
- Free text, word by word: `{reword(text, /en_US.word)}` keeps its punctuation, digits,
  case and word lengths, where the text writes each `{` and `}` as `{{` and `}}`
  ([Transforms](#transforms)).
- A value of a given length: `{lower(n)}`, `{upper(n)}`, `{digits(n)}` or `{hex(n)}`
  ([Functions](#functions)).
- A v4 UUID: `{/misc.uuid}`, since `{uuid()}` draws a v7.
- An id of a fixed shape: literal text around a draw, such as `557058:{/misc.uuid}`
  ([Format string](#format-string)).
- A URL of a given form: `{/en_US.url}` draws a host and maybe a path, and the template
  adds the rest, such as `{/en_US.url}?{lower(4)}={digits(3)}`.
- A fake that doesn't hold its original: a `where` clause on its draw, such as
  `{hex(4) where not containing '7958'}`, which may read the original from a name. A clause
  filters the alphabet calls, such as `{hex(n)}` and `{uuid()}`, and a path whose values are fixed
  text ([Filters](#filters)).
- A longer word list than a locale's `word`: a category of your own ([Your own data](#your-own-data)).

```json
"{/en_US.person as p}{p} <{lower(6)}@example.com> signed as {p}, id 557058:{/misc.uuid}, {/en_US.url}?{lower(4)}={digits(3)}"
```

Renders e.g. `David Greer <tdsagk@example.com> signed as David Greer, id
557058:3bcf0fc3-f7b0-4d58-bf7f-88c29c39f316, https://blog.example.com?ojat=642`.

Your program keeps the rest of the job: giving one original the same fake across renders, and
keeping a fake from equalling or holding its original where no clause can filter it, as for
`{/en_US.person}`, `{reword()}` and `{/misc.uuid}`.

## CLI

```sh
echo '{/sv_SE.person}' | fejkdata                        # Sara Eriksson
echo '{/sv_SE.person.last}' | fejkdata                   # Eriksson
echo '{/sv_SE.person} hihi' | fejkdata                   # Sara Eriksson hihi
echo '{/sv_SE.address}' | fejkdata --seed 42             # the same address every run
echo '{/sv_SE.personnummer}' | fejkdata --seed 42 --today 2026-11-04   # the same number on any day
echo '{/sv_SE.word}' | fejkdata -n 3                     # nät, barn and sol, a line each
printf '%s' '{/sv_SE.word}' | fejkdata -n 3 --separator ', '   # nät, barn, sol
fejkdata --list                                          # every path the data offers
echo '{/misc.territory[SE].capital}' | fejkdata          # Stockholm — a table's row, selected by key or name
echo '{/geo.SE.locality[Lund].street}' | fejkdata        # Fjelievägen — a linked table, drawn inside the row
echo '{/sv_SE.word}' | fejkdata --data-path ./mydata     # layer a directory over the shipped data
fejkdata --no-shipped-data -d ./mydata --list            # only your data
echo '{"format":"name: {x}","x":["bosse","lina"]}' | fejkdata   # name: bosse or name: lina, with no trailing newline; see What stdin renders
fejkdata < template.txt                                  # a template kept in a file
fejkdata <<'EOF'                                         # born 2003-11-27 — a quoted heredoc passes ', $ and \ as written
born {date(1990-01-01,2010-12-31,'2006-01-02')}
EOF
```

fejkdata renders the template on its stdin: a format string, or a JSON object, array, string or `null`. Its `{…}` tokens reach the data by reference from the root,
`{/sv_SE.person.last}`, so shipped and `--data-path` categories are alike available,
and everything outside them prints as written. A reference names a category, or a field
inside one: each dot segment descends one level — folders, then the category (a JSON
file), then fields — and `[SE]` after a [table](#table) selects its row. `--list` prints
these paths; a template reads one as `{/path}`.

A flag's key is where it writes in the [template](#data-format), replacing stdin's value there.
[`--print-template`](#print-the-template) shows the result.

| Flag | Key it sets | |
|------|-------------|--|
| `-d`, `--data-path D` | | a directory to layer over the shipped data; repeatable, the last wins a name clash |
| `--no-shipped-data` | | load only the `--data-path` directories |
| `-s`, `--seed N` | | same seed, date, data and versions: identical output (default: a random seed) |
| `--today DAY` | | the date to treat as today, as `YYYY-MM-DD` from year 1000 on; ages in [`{born(…)}`](#functions), and so in `sv_SE.personnummer` and `sv_SE.person`, count from it, as does `today` in a [`{date(…)}`](#dates-around-today) bound (default: the system's date, so those draws change as days pass); give it beside `--seed` to repeat a run's output on a later day |
| `-n`, `--repeat N` | `repeat` | how many times to [render the template](#repeat) |
| `--separator S` | `separator` | the text between renders under `text`; a record format refuses the flag |
| `--format F` | `output` | the [formatter](#output): `text` (default), `json`, `ndjson`, `csv`, `tsv`, `pgcopy` or `sql` |
| `--emit T=N` | `dataset.T.repeat` | write `N` records of `T`, one of a run's [linked templates](#linked-templates) (repeatable) |
| `--emit T=N/P` | `dataset.T.per` | write `N` records of `T` for each record of `P`, setting `repeat` too ([children per parent](#children-per-parent)) |
| `--null-text T` | `output.csv.null-text` | the text `csv` writes for a [null](#null) column |
| `--table T` | `output.sql.table` or `output.pgcopy.table` | the [table](#output) `sql` or `pgcopy` writes to; beside a `dataset`, `--table <template>=<target>` sets it for one template (repeatable) |
| `--out-dir D` | | the folder a [`dataset`](#linked-templates) writes to, one file per template |
| `--list` | | print every path, then exit; `--out-dir`, `--print-template` and the flags with a key don't do anything here |
| `--print-template` | | print the template that stdin and the flags make, then exit without drawing |
| `--version`, `-h`, `--help` | | print, then exit |

`--name value` and `--name=value` both work, a short flag's value attaches or
follows (`-n3`, `-n 3`) and short flags bundle (`-hn 3`). `-n=3` is refused, since `=` belongs to `--repeat=3`. Flags go anywhere, `--` ends them. Exit codes: `0` success, `1` runtime error (data
that fails to load, a missing `-d` folder included, a lone reference that names no data under `--format`, a fault of fejkdata's own that the error says to report), `2` misuse — a bad flag, an argument
other than a flag, an unreadable stdin, no piped input, or a
template that does not compile. From a checkout:
`go run ./cmd/fejkdata …`.

### What stdin renders

Under `--format text`, the default, what you send is what renders, and fejkdata doesn't add anything. A format string keeps every
byte, so `echo`, a file or a heredoc ends each render with its newline, and `printf '%s'`
sends none; `-n` joins renders with `--separator`, empty by default. A JSON object, array
or string drops the whitespace around it, and `null` alone doesn't render anything; `42` or `true`
alone is a format string, so it prints as written, newline included. An empty or blank stdin is a format string like
any other, and renders as sent. A JSON template that should end
each render in a newline writes `\n` in its format, from a quoted heredoc or a file. A
lone reference, one `{/…}` and nothing else, is the record it names under `--format`, one
newline after it allowed. Some shells' `echo` reads a backslash as an escape, so pipe a
template holding one from a quoted heredoc or a file. The rest of stdin's rules are under
[Decisions](docs/decisions.md#the-cli-renders-exactly-the-template-on-its-stdin-and-doesnt-add-anything).

### Print the template

`--print-template` prints the template that stdin and the flags make, as one JSON object, and
doesn't draw anything:

```sh
printf '%s' '{/sv_SE.word}' | fejkdata -n 3 --separator ', ' --print-template
```

```text
{"format":"{/sv_SE.word}","repeat":3,"separator":", "}
```

Text on stdin that is not a JSON
object becomes the `format`. In a text run, a JSON array or `null` can't be a `format`, so it
becomes a field named `stdin` that the format reads. A number or boolean in that array is
printed as a string, as in `["1", "true"]`, since it is text there.

Beside a `dataset`, `--table T=target` sets `table` in the `output` of `T`:

```sh
fejkdata --format sql --emit customers=2 --emit orders=3/customers --table orders=shop.orders --print-template
```

```text
{"dataset":{"customers":{"format":"{/customers}","repeat":2},"orders":{"format":"{/orders}","repeat":3,"per":"customers","output":{"sql":{"table":"shop.orders"}}}},"output":{"sql":{}}}
```

Save the printed template and pipe it back in without those flags: it renders the same
bytes for one `--seed` and `--today`. `--seed`, `--today`, `-d`, `--no-shipped-data` and
`--out-dir` don't set a key, so give them again.

`--print-template` doesn't load any data, so it prints a template that names a path no module
ships, and the run that follows refuses it. It does refuse a template that writes a key twice, one
whose `dataset` isn't an object, and one with a key other than `output` beside `dataset`.

### For coding agents

A coding agent that writes templates and runs the CLI needs only a shell line each time:

```sh
fejkdata --list | grep personnummer                       # find a path: --list names every one
echo '{sv_SE.personnummer}' | fejkdata                    # exit 2, and stderr says: write {/sv_SE.personnummer}
echo '{/sv_SE.personnummer}' | fejkdata                   # the fix, one line out
echo '{/sv_SE.personnummer}' | fejkdata --seed 1 --today 2026-11-21   # the same line on every run
```

A template that doesn't compile exits 2 and says what is wrong. A reference missing its
leading slash, as above, gets the fix named. So does a `{` that is never closed. A
misspelled path says `no entry`, so check it against `--list`. `--seed` repeats a run, and `--today` repeats it on another day where
the template reads a date, as `{/sv_SE.personnummer}` does.

To tell an agent about fejkdata, paste this into the project's `AGENTS.md`:

```markdown
Fake data: use the `fejkdata` CLI, never made-up values. Find a path with `fejkdata --list | grep personnummer`, then render it with `echo '{/sv_SE.personnummer}' | fejkdata`. A template that fails prints what is wrong: read the error, and where it says `no entry`, check the path against `--list`. Add `--seed 1 --today 2026-11-21` to repeat a run.
```

### PowerShell and cmd.exe

In cmd.exe, `echo` sends the space before `|` and any single quotes, so write neither: around `{/sv_SE.person}` they are text, and `--format` stops naming the record.

```bat
echo {/sv_SE.person}| fejkdata
```

In PowerShell 7, single quotes keep the braces:

```powershell
'{/sv_SE.person}' | fejkdata
```

Windows PowerShell 5.1 pipes a byte-order mark ahead of the template. That makes a lone reference under `--format` text and breaks a JSON template. Its `>` also writes UTF-16, so a redirected file is not UTF-8. Read the template from a file and redirect in cmd.exe instead:

```powershell
cmd /c "fejkdata --format csv --repeat 1000000 < person.json > people.csv"
```

### Your own data

A category is a JSON file in a directory. Save this as `mydata/sql.json`:

```json
{
  "format": "INSERT INTO users VALUES({sql-username});",
  "sql-username": {
    "format": "'{username}'",
    "repeat": 3,
    "separator": "),(",
    "username": ["pixelfox", "snork", "turbohund", "blip", "zoom", "wahoo"]
  }
}
```

```sh
echo '{/sql}' | fejkdata --seed 1 --data-path ./mydata
# INSERT INTO users VALUES('zoom'),('wahoo'),('blip');
echo '{/sql}' | fejkdata --repeat 100 --data-path ./mydata > seed.sql
```

That `format` string is the free-form spelling — you hand-write the whole row.
For structured output a record writes the row for you.

### Records

A record is a template seen as columns: its fields are the columns, its `format`
the whole. `--format json|ndjson|csv|tsv|pgcopy|sql` writes the records; the library's
`FakeRecord` (below) hands back the columns. A column is a string unless it declares a
[datatype](#datatype), and a [`null`](#null) item draws it as null. Save
`mydata/users.json`:

```json
{
  "format": "{first} {last}",
  "first": ["Ada", "Bo"],
  "last": ["Lovelace", "Ek"]
}
```

```sh
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format json                   # [{"first":"Bo","last":"Lovelace"}]
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format ndjson                 # {"first":"Bo","last":"Lovelace"}
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format csv                    # first,last  →  Bo,Lovelace
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format sql                    # INSERT INTO "users" ("first", "last") VALUES ('Bo', 'Lovelace');
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format sql --table people     # INSERT into another table
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format sql --table auth.users # INSERT INTO "auth"."users" …
```

A [`repeat`](#repeat) streams that many records — `json` frames them as one array document,
`ndjson` writes one object per line; `csv` and `tsv` a header, then a row per record; `pgcopy` a
`COPY … FROM STDIN;` line, a tab-separated row per record and a closing `\.`; `sql` one multi-row
INSERT per line, each of up to 1000 rows. Only a category-level template is a record, or a one-item choice holding one; a
field, a choice of more items or a folder errors, and so does a `repeat` on
a category read by reference, which composes the format into one string rather than
projecting columns. A `repeat` on a column is fine.

Columns are written in the order the template lists its fields. A [table](#table) writes the
columns of its TSV in the order of that file's header. A category
whose fields are the parts of one value — `misc.uuid` — projects those parts rather than
the value, so for one column holding what `Fake` renders, write
`{"columns":{"uuid":"{/misc.uuid}"}}` as a fieldless category asks for. A category whose
every field is in [`hidden`](#hidden), such as `sv_SE.price`, has no column and fails with `ErrNoColumns`,
which names the same one-column record to write instead.

A field only other fields read goes under [`hidden`](#hidden) and writes no column.

A column carrying a newline keeps it inside the quoted CSV field or the SQL string
literal, so a row can span physical lines: read the stream with a CSV or SQL
parser rather than splitting it on newlines.

A NUL character in a value, as `misc.edge-string-control` draws, is written as `\u0000` by `json` and `ndjson`, as `\000` by
`pgcopy` and as it is by `csv`, `tsv` and `sql`. PostgreSQL's text can't hold a NUL. It refuses the `pgcopy`
file and names the line, but `psql` cuts a raw NUL off, so a `sql` file fails on the statement after it. Remove a NUL from your data before you load
into PostgreSQL ([Decisions](docs/decisions.md#pgcopy-escapes-a-nul-and-csv-sql-and-tsv-write-it-as-it-is)).

A statement fails whole: one row a constraint refuses loses its whole statement, up to 1000 rows.
A shipped category may repeat a value. A column marked [`"unique": true`](#unique) never
repeats one within a run, so its values load into a table column with a unique index, such as `email text unique`.
`{seq()}` counts 1, 2, 3 through a run. A column that draws only the count, as in `T-{seq(callsign)}`,
never repeats either. Save `ids.json`:

```json
{
  "columns": {
    "callsign": "T-{seq(callsign)}",
    "email": { "format": "{/sv_SE.email}", "unique": true },
    "username": { "format": "{/sv_SE.username}", "unique": true }
  }
}
```

`fejkdata --seed 1 --format csv --repeat 3 < ids.json` prints:

```text
callsign,email,username
T-1,snabbmusen420@dev.example.se,karineriksson
T-2,vildfalken13@demo.example.se,caroline.svensson48
T-3,jenny.samuelsson1992@dev.example.se,dana.persson05
```

The SQL is ANSI — identifiers in double quotes, a literal quote doubled (`''`),
backslashes passed through — so a hyphenated field like `postal-code` stays a
valid identifier. PostgreSQL and SQLite take it as written; MySQL and MariaDB need
`ANSI_QUOTES` and `NO_BACKSLASH_ESCAPES` set first, or they read `"users"` as a
string and a backslash as an escape.

`--format tsv` writes records as the TSV file of a [table](#table), so a later run can draw from them.
A `series` record is run once, and its output kept as `mydata/series.tsv`:

```json
{ "columns": { "id": "{seq()}", "customer": ["Ada", "Bo", "Cy"] } }
```

```sh
echo '{/series}' | fejkdata --seed 1 -d ./gen --format tsv -n 3 > mydata/series.tsv
```

```tsv
id	customer
1	Bo
2	Ada
3	Cy
```

Beside it, `mydata/series.json` makes the file a table. A second run then draws orders, each
naming a series that exists and the customer on that row:

```json
{ "format": "{id}", "rows": "series.tsv" }
```

```sh
echo '{"columns":{"series_id":"{/series as s}{s.id}","customer":"{s.customer}"}}' |
  fejkdata --seed 1 -d ./mydata --format csv -n 4
```

```text
series_id,customer
1,Bo
3,Cy
2,Ada
2,Ada
```

Each order draws a row afresh, so several orders may name one series, and the table's
[`weight` option](#table) skews that. To load the first run's records into a database, run it
again with the same seed and `--format csv` or `sql`, as the file is written for a table:
a brace is doubled, `{{x}}` for `{x}`, and a tab or line break in a value is a space. A null
column and an empty string are both an empty cell. A record of one column whose value is
empty writes a blank line, which a table refuses, so give such a record a second column.

A record that is only columns declares them under `columns` and takes no `format`: `Fake`
renders no text for it. A template takes `format` or `columns`, never both, and beside `columns`
it holds only options, so a field that writes no column goes under [`hidden`](#hidden). An
empty `format` with fields beside it fails to load, and the error prints the record rewritten
with `columns`.

A record is one render, so its columns read one pick of each [name](#names) its category
binds: `"code": "{/currency as c}{c.code}"` beside `"symbol": "{c.symbol}"` is one
currency, while `{/currency.code}` and `{/currency.symbol}` in two columns may name two. A
column the format binds to a name, as `{place as p}` binds `place`, holds that same pick, so it
agrees with the columns reading `p`; a column bound only in part, `{place.town as t}`, draws
afresh, so bind it whole and read `{p.town}`.

A reference into a category's own fields, `{/users.first}` inside `users`, is a draw of its
own, apart from the fields beside it; to share one draw, read the sibling as a field, or bind
it to a name and read the name
([Decisions](docs/decisions.md#a-category-may-reference-itself-and-a-records-fences-run-at-load)).

### Load into a database

fejkdata writes to its standard output and nothing else, so a pipe carries a run into a
database or an HTTP endpoint ([Decisions](docs/decisions.md#no-database-or-http-sink-is-built-in)). Save
`mydata/users.json`:

```json
{ "columns": { "id": { "format": "{seq()}", "datatype": "integer" }, "name": ["Ada", "Bo", "Cy"] } }
```

Each line sends a thousand records to `users`: a table for `psql`, `sqlite3` and `mysql`,
which must already have the columns `id` and `name`, a collection for `mongoimport` and an
endpoint for `curl`. The `\copy` lists the columns in the [order `csv` writes them](#records):

```sh
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format sql --repeat 1000 | psql mydb
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format pgcopy --repeat 1000 | psql -v ON_ERROR_STOP=1 mydb
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format sql --repeat 1000 | sqlite3 app.db
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format sql --repeat 1000 | mysql --init-command="SET SESSION sql_mode = CONCAT(@@sql_mode, ',ANSI_QUOTES,NO_BACKSLASH_ESCAPES')" mydb
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format csv --repeat 1000 | psql -c '\copy users (id, name) FROM pstdin WITH (FORMAT csv, HEADER)' mydb
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format ndjson --repeat 1000 | mongoimport --db mydb --collection users
echo '{/users}' | fejkdata --seed 1 -d ./mydata --format ndjson --repeat 1000 | curl --data-binary @- -H 'Content-Type: application/x-ndjson' https://example.test/users
```

The `mysql` line sets the two modes the [SQL note](#records) names.

Loading a million rows from a file into a table of `id bigint primary key, name text` on PostgreSQL
17 through `psql` took 1.4 s from `pgcopy` and 6.9 s from `sql`. Generating either file takes about 1.3 s.
`-v ON_ERROR_STOP=1` makes `psql` stop at a missing table or column, rather than read every row as SQL.

On PostgreSQL, a `serial` or identity `id` takes its next value from a sequence. Loading ids
doesn't move that sequence, so the app's next insert fails with
`duplicate key value violates unique constraint`. Move the sequence past them after the load:

```sh
psql -c "select setval(pg_get_serial_sequence('users', 'id'), (select max(id) from users))" mydb
```

An identity column `generated always` takes written ids from `pgcopy` alone. PostgreSQL refuses
them in an `insert` without `OVERRIDING SYSTEM VALUE`, which `sql` doesn't write.

A second run into a loaded table needs ids past the first run's. Start them at an offset with a
calc over the count. A `unique` column keeps values apart within one run, so a second run
may repeat a value of the first. Build a unique email or username with the offset too, from a
counter of its own. Here `id` counts from 2000001, and `email` puts the same number before the `@`.
`id` is a `number`, since an `integer` column refuses the sum as not proven within int64. Save it
in place of `mydata/users.json`, and give `users` an `email text unique` column:

```json
{
  "columns": {
    "id": { "format": "{calc(n + 2000000, 0)}", "n": "{seq(id)}", "datatype": "number" },
    "email": { "format": "{/sv_SE.email.local}.{calc(n + 2000000, 0)}@{/sv_SE.email.domain}", "n": "{seq(email)}" },
    "name": ["Ada", "Bo", "Cy"]
  }
}
```

To load into a table in a schema, as with [`--table app.users`](#output), name the schema in the
`setval` too: `pg_get_serial_sequence('app.users', 'id')` and `from app.users`.

#### CSV into MySQL

`LOAD DATA` reads a backslash as an escape, so `C:\temp` loads with a tab in it. Load with
`ESCAPED BY ''`, and run `csv` with `--null-text NULL`, the null MySQL then reads ([Null](#null)). Save `mydata/files.json`:

```json
{ "columns": { "id": { "format": "{seq()}", "datatype": "integer" }, "note": [null, "ok"], "path": ["C:\\temp", "D:\\data"] } }
```

The table `files (id bigint primary key, note text, path text)` must exist, and the load lists its
columns in the [order `csv` writes them](#records). MySQL 8.4 allows `LOCAL` loads only while the server's `local_infile` is on.
On a test server, run `SET GLOBAL local_infile = 1` before the load and `SET GLOBAL local_infile = 0` after it.
This command loads a thousand rows:

```sh
echo '{/files}' | fejkdata --seed 1 -d ./mydata --format csv --null-text NULL --repeat 1000 |
  mysql --local-infile=1 mydb -e "LOAD DATA LOCAL INFILE '/dev/stdin' INTO TABLE files FIELDS TERMINATED BY ',' OPTIONALLY ENCLOSED BY '\"' ESCAPED BY '' LINES TERMINATED BY '\n' IGNORE 1 LINES (id, note, path)"
```

The file's first three rows are below. Row 1 loads with `path` `C:\temp` whole, and row 2 with `note` null:

```csv
id,note,path
1,ok,C:\temp
2,NULL,C:\temp
3,NULL,C:\temp
```

To draw later rows from the ones you loaded, such as contacts that name a customer that exists, write the first
run as `--format tsv` and read it as a table ([Records](#records)). To write both in one
run, see [Linked templates](#linked-templates).

### Linked templates

One run writes several templates where the rows of one point at the rows of another, such
as orders that each name a customer. The template you run lists them under `dataset`, one
entry each. An entry is a [record](#records), with the number of rows to write as its `repeat`. Save `shop.json`:

```json
{
  "dataset": {
    "customers": {
      "columns": { "id": { "format": "{seq()}", "datatype": "integer" }, "name": "{/sv_SE.person}" },
      "repeat": 2
    },
    "orders": {
      "columns": {
        "id": { "format": "{seq()}", "datatype": "integer" },
        "customer_id": { "format": "{/dataset.customers as c}{c.id}", "datatype": "integer" },
        "customer": "{c.name}",
        "placed": "{date(2026-01-01,2026-06-30,'2006-01-02')}"
      },
      "repeat": 4
    }
  },
  "output": { "sql": {} }
}
```

In `orders`, `{/dataset.customers as c}` picks one customer this run wrote, and `{c.id}` and
`{c.name}` read that customer's columns. `customers`, which is read, is the parent, and
`orders`, which reads it, the child.

```sh
fejkdata --seed 1 --today 2026-11-27 < shop.json
```

```sql
INSERT INTO "customers" ("id", "name") VALUES (1, 'Madina Mahmoud'),(2, 'Pia Grönqvist');
INSERT INTO "orders" ("id", "customer_id", "customer", "placed") VALUES (1, 2, 'Pia Grönqvist', '2026-06-25'),(2, 1, 'Madina Mahmoud', '2026-01-16'),(3, 2, 'Pia Grönqvist', '2026-03-26'),(4, 2, 'Pia Grönqvist', '2026-02-28');
```

An entry may instead read a category of your data, as `{ "format": "{/customers}", "repeat": 2 }`
does, and `--emit customers=2` writes that entry for you. Save the `columns` of each entry above
as `shop/customers.json` and `shop/orders.json`, each as `{ "columns": … }`, and this command
prints the same rows without `shop.json`:

```sh
fejkdata --seed 1 --today 2026-11-27 -d ./shop --format sql --emit customers=2 --emit orders=4
```

- **Entries.** A key of `dataset` is the name a read under `/dataset` spells, and the
  template's file name. An entry with no `repeat`
  writes one row, and a `repeat` of `0` writes what [`--repeat 0`](#repeat) does. `dataset`
  means this only at the top of the template you run: in a category it is a field like any
  other.
- **`--emit`.** Beside a template on stdin with a `dataset`, `--emit orders=10` sets the
  `repeat` of the entry `orders`, adding the entry where the dataset has none. An entry with
  a [`per`](#children-per-parent) keeps it. `--emit` reads stdin to its end, so inside a
  `while read` loop give it `< /dev/null`.
- **What a template reads.** `{/dataset.<template>}` reads rows this run wrote: it is a
  [table](#table) of the columns that template wrote, and alone it prints the first. Each
  read picks one parent row, every row as likely as the next, so one parent may get many
  children and another none. See [Children per parent](#children-per-parent) and
  [Weighted parents](#weighted-parents) to change that.
- **Order.** A parent is written before its first child, and each template's rows stay
  together. The templates otherwise come in the order the `dataset` lists them, and one that
  `--emit` adds comes after those.
- **Hidden fields.** A child reads a [`hidden`](#hidden) field of its parent as it reads a
  column, so with `"hidden": { "tier": ["free", "paid"] }` in `customers`, `{c.tier}` prints
  that customer's tier. Where the parent's `format` binds the field to a name, as
  `{tier as t}` does, the child reads that name's pick. Any other hidden field is drawn once
  for each parent row, after the row's columns.
- **Values.** A child reads every column as text: a null as an empty text, and a tab or a
  line break as a space. A parent with one column and no hidden field can't hold an empty or
  null value, so give such a parent a second column.
- **Dates and numbers.** A child can add days to a date it reads: after
  `{/dataset.orders as o}`, `{adddays(o.placed,3)}` prints the day three days after
  `placed`. The load proves `placed` by the field of `orders` that wrote it, as for a
  [date offset](#date-offsets) within one template, so the child fails to load where that
  field holds a `null` item, or a tab or a line break in its layout. A
  [typed column](#datatype)'s `{calc()}` reads a number column by the same proof, and fails
  to load where that field can print a null or a text that is no number.
- **Output.** The `output` beside `dataset` names the run's one record format. It takes no
  `table`, since each template writes a table of its own, and an entry's `output` holds only
  settings of that format. Under `sql` or `pgcopy` everything goes to stdout, and the last
  segment of a template's name is its table, so `eu.users` and `us.users` both write to
  `users`. To keep them apart, put each in a schema of its own:
  `--table eu.users=eu.users --table us.users=us.users`. With more than one template, the
  other formats need `--out-dir <folder>`, which gets one file per template, such as
  `customers.csv`, and is created where missing. `--out-dir` works under `sql` and `pgcopy` too.
- **Seed.** A template draws from the seed and its own name, so adding a template to the run
  doesn't change the rows of the others. A `{seq()}` counts within its own template.
- **Outside a run.** A category that reads `/dataset` renders only as a template of a run.
  `--list` leaves it out, and any other read of it fails. Where the data itself holds a root
  category or folder named `dataset`, `/dataset` reads that data, and a run is refused.

A run that can't work is refused with exit code 2 before any row is written, and the error
says why. Besides what the bullets above rule out, a run is refused where the template has one
of these faults:

- a template reads the rows of one that the run doesn't name;
- a template reads its own rows, directly or through others;
- a template reads another of the run by a path outside `/dataset`, such as `{.customers}`,
  since that draws a new customer;
- a child written inline in the `dataset` reads a column its parent doesn't have;
- a template that writes rows reads one whose count is `0`. A child counted per row of such a
  parent writes no rows, so it isn't refused;
- a template is counted per row of itself, or of one that the run doesn't name;
- a count per row makes more records in all than `9223372036854775807`;
- an entry's name is another's followed by a dot, as `a.b` beside `a`, or holds a character
  that a path can't spell, such as `|`, `{` or `"`;
- a key other than `output` stands beside `dataset`.

Or where the command has one of these:

- no record format, or `--format text`;
- an `--emit` that ends in a slash with no template after it, as in `orders=2/`, that names no
  template, or that gives a count that isn't a whole number from `0` to `9007199254740991`,
  the most a `repeat` takes;
- two `--emit` flags that name one template;
- a `--table` beside a `dataset` that isn't `<template>=<target>` for a template the run names,
  that names one template's target twice, or that leaves a name beside a dot empty, as in
  `auth.`;
- `--repeat` beside a `dataset`, whose entries each hold their own `repeat`;
- `--emit` beside a template on stdin that declares no `dataset`, or `--out-dir` beside one
  that declares none.

A category of your data that fails to load, such as one reading a column its parent doesn't
have, stops the run with exit code 1, also before any row is written.

The run holds in memory every row that a child may read. Of each row it keeps only the first
column, the column its template's `weight` names and the columns a child reads. Where that
leaves any row of a template as one empty cell, it keeps every column of that template's rows.
### Children per parent

A `per` beside a template's `repeat` names a parent, and the `repeat` then counts rows for
each row of that parent. In the `shop.json` of [Linked templates](#linked-templates), give
the `orders` entry `"repeat": 2, "per": "customers"` to write two orders for each customer.
`--emit orders=2/customers` sets both keys: the count before the slash is per row of the
template after it:

```sh
fejkdata --seed 1 --today 2026-11-27 --emit orders=2/customers < shop.json
```

```sql
INSERT INTO "customers" ("id", "name") VALUES (1, 'Madina Mahmoud'),(2, 'Pia Grönqvist');
INSERT INTO "orders" ("id", "customer_id", "customer", "placed") VALUES (1, 1, 'Madina Mahmoud', '2026-06-07'),(2, 1, 'Madina Mahmoud', '2026-03-26'),(3, 2, 'Pia Grönqvist', '2026-06-11'),(4, 2, 'Pia Grönqvist', '2026-04-05');
```

- **Which parent.** The children come in their parents' order: the first two orders belong
  to the first customer, the next two to the second. Every read of `/dataset.customers` in an
  order reads that customer, with a name or without one. Only a read with a `where` or a
  `unique` still picks among all the customers.
- **One each.** `"repeat": 1, "per": "users"` on `profiles`, or `--emit profiles=1/users`, writes exactly one profile for every user.
- **Other parents.** The count fixes only the parent after the slash. For any other template
  that `orders` reads, each order still picks a row at random.
- **Chains.** A parent may itself be counted per row of a third template. Give the `dataset`
  a `lines` entry that reads `/dataset.orders`, with `"repeat": 3, "per": "orders"`: the run
  then writes twelve lines, three for each of the four orders.
- **The parent must be read.** The template counted per row reads its parent
  under `/dataset`, as `orders` reads `{/dataset.customers as c}`. One such read must have no
  `where` and no `unique`. Otherwise the run is refused.

### Weighted parents

A template written with `columns` may hold a `weight`. It names one of the template's columns
or [`hidden`](#hidden) fields, and the number a row holds there is the row's weight. Children
pick a row of weight `3` three times as often as a row of weight `1`, as they do with a
[table](#table)'s `weight` column. Here
one post in five is busy, and draws 500 times the comments of a quiet one. Save
`forum/posts.json`:

```json
{
  "columns": { "id": { "format": "{seq()}", "datatype": "integer" }, "title": ["Hello", "News", "Help"] },
  "hidden": { "activity": [{ "format": "1", "weight": 4 }, "500"] },
  "weight": "activity"
}
```

And `forum/comments.json`:

```json
{ "columns": { "id": { "format": "{seq()}", "datatype": "integer" }, "post_id": { "format": "{/dataset.posts.id}", "datatype": "integer" } } }
```

```sh
fejkdata --seed 1 --today 2026-11-27 -d ./forum --format sql --emit posts=6 --emit comments=8
```

```sql
INSERT INTO "posts" ("id", "title") VALUES (1, 'News'),(2, 'Hello'),(3, 'Hello'),(4, 'Hello'),(5, 'News'),(6, 'News');
INSERT INTO "comments" ("id", "post_id") VALUES (1, 6),(2, 6),(3, 6),(4, 6),(5, 6),(6, 6),(7, 6),(8, 6);
```

- **The weights.** Each row's weight is a number of `0` or more, and a row of weight `0` gets
  no child. Where another template reads the rows, a weight column that holds anything else,
  or only zeros, stops the run with exit code 1 before any row is written.
- **Outside a run.** The `weight` of a record doesn't do anything: it counts only where another
  template picks among the rows a run wrote.
- **Beside a count per parent.** A template counted [per parent](#children-per-parent) reads
  each parent row in turn, whatever its weight.

### A locale per row

One template can write rows from many countries, so a run needs no copy of it per locale. It
picks each row's locale from a [table](#table) of your own. The table holds one row per locale,
and its cells read that locale's data. Save `crm/locale.tsv` and `crm/locale.json`:

```tsv
code	person	city
DE	{/de_DE.person}	{/de_DE.address.locality}
SE	{/sv_SE.person}	{/sv_SE.address.locality}
US	{/en_US.person}	{/en_US.address.locality}
```

```json
{ "format": "{code}", "rows": "locale.tsv", "key": "code" }
```

Then save `crm/contacts.json`. Its `{/locale as l}` picks one row of the table for each
contact, and every column reads that row, since a [name](#names) is one pick for all of a
record's columns:

```json
{
  "columns": {
    "id": { "format": "{seq()}", "datatype": "integer" },
    "name": "{/locale as l}{l.person}",
    "country": "{l.code}",
    "city": "{l.city}"
  }
}
```

And `crm/messages.json`, where each message reads the country its contact drew:

```json
{
  "columns": {
    "id": { "format": "{seq()}", "datatype": "integer" },
    "contact_id": { "format": "{/dataset.contacts as c}{c.id}", "datatype": "integer" },
    "country": "{c.country}"
  }
}
```

```sh
fejkdata --seed 1 --today 2026-11-27 -d ./crm --format sql --emit contacts=3 --emit messages=4
```

```sql
INSERT INTO "contacts" ("id", "name", "country", "city") VALUES (1, 'Tor Eriksson', 'SE', 'Göteborg'),(2, 'Tom Westerholm', 'SE', 'Rimbo'),(3, 'Frank Parkin', 'US', 'Mattoon');
INSERT INTO "messages" ("id", "contact_id", "country") VALUES (1, 2, 'SE'),(2, 2, 'SE'),(3, 3, 'US'),(4, 3, 'US');
```

- **More of one country.** Add a column of weights to `locale.tsv` and name it in `locale.json`,
  as `"weight": "<column>"`. A locale of weight `3` is then drawn three times as often as one of
  weight `1`.
- **Values that match.** A cell is drawn once for each contact, so `{l.person}` prints one name
  however often that contact reads it. Two cells are two draws. A cell holds no fields, so
  `{l.person.first}` fails to load. For a postal code and its city, let a cell read a category of
  your own that prints both. Save `"{/de_DE.address as a}{a.postal-code} {a.locality}"` as
  `crm/place-de.json`, and the cell reads it as `{/place-de}`.
- **A child's own draw.** A child can't draw afresh from its parent's locale. A selector takes
  its key as written, so `{/locale[c.country]}` looks for a row whose key is the text
  `c.country`, and fails to load. Draw what the child needs in a [`hidden`](#hidden) field of
  the parent instead. Every child of that parent then reads the same value there.

## Library

```sh
go get github.com/larvit/fejkdata   # Go 1.22+, 64-bit targets
```

```go
import (
	"time"

	"github.com/larvit/fejkdata"
	svse "github.com/larvit/fejkdata/data/sv_SE"
)

f, err := fejkdata.New(fejkdata.WithDataFS(svse.Modules()...), fejkdata.WithSeed(42), fejkdata.WithToday(time.Now()))
if err != nil {
	log.Fatal(err)
}
v, err := f.Fake("sv_SE.address") // "Triogatan 43\n442 42 Kungälv"
paths, err := f.List()               // the paths Fake renders, sorted; direct descents only
v, warnings, err := f.FakeTemplate("name: {/sv_SE.person.last}") // compile + render in one call
t, warnings, err := f.NewTemplate(`{"format":"name: {x}","x":["bosse","lina"]}`) // compile once
v, err = t.Fake()                                        // render many times, no re-parse
r, err := f.FakeRecord("users")           // one record: each field a column
s := r.JSON()                             // {"first":"Ada","last":"Lovelace"}
r, warnings, err = f.FakeRecordTemplate(`{"format":"{x}","x":["a","b"]}`) // compile + render inline
rt, warnings, err := f.NewRecordTemplate(`{"columns":{"id":{"format":"{seq(users)}","datatype":"integer"}}}`) // compile once
r, err = rt.Fake()                        // render a row; loop this for bulk output
next, warnings, err := f.FakeRows(`{"columns":{"id":"{seq()}"}}`) // the rows Write writes, one per call
r, err = next()                           // row 1, then row 2: each draws from the seed and its number
err = f.FakeStruct(&user)                 // fill a struct's fake:"…" tagged fields
ok, err := fejkdata.IsTemplate(arg)       // an inline template by its shape, else a path
ok = fejkdata.IsLonePath("users")         // true: {/users} is one reference and nothing else
ok, err = fejkdata.DeclaresDataset(arg)   // true: not for Write, but for WriteEach; err: a bad shape
name := fejkdata.PathName("misc.currency[US Dollar]") // "currency": the final name, selectors left out
calls := fejkdata.Builtins()              // each way to call a function, such as hex(n), sorted
```

| Option | |
|--------|--|
| `WithSeed(n)` | required; the same seed, date, data and versions give the same sequence. For a new seed each run, set `n := rand.Uint64()` (`math/rand/v2`), and log `n` to replay the run |
| `WithToday(day)` | required; the date to treat as today. Ages in [`{born(…)}`](#functions), and so in `sv_SE.personnummer` and `sv_SE.person`, count from it, as does `today` in a [`{date(…)}`](#dates-around-today) bound. Give `time.Now()` for the current date, or a fixed day to repeat a run's output on a later day. It uses the calendar day that `day` shows in its own location and ignores the time of day. `New` refuses a year outside 1000 to 9999 |
| `WithDataPath(dir)` | layer a directory; repeat to layer several, the last wins a clash |
| `WithDataFS(modules...)` | layer modules in order, each an `fs.FS`: a shipped package's `Modules()...`, or your own `embed.FS`; `WithDataFS()` loads none |

A shipped package's `Modules()` returns its own `FS` and every module it reads, such as a
locale's country's places ([`geo`](docs/locales/geo.md)); `misc.*` comes from `misc.Modules()`, in
`github.com/larvit/fejkdata/data/misc`. Your program links only the packages it imports.
`data.Modules()`, from `github.com/larvit/fejkdata/data`, is every shipped module, and
links all of them. Two locales, with `enus` from `github.com/larvit/fejkdata/data/en_US`,
are `WithDataFS(append(svse.Modules(), enus.Modules()...)...)`. To stand in your
own places, pass the locale's `FS` alone beside a tree providing `geo.SE.address`, a record
with a `format` and the columns `sv_SE.address` reads, `street`, `street-number`,
`postal-code`, `locality`, `municipality` and `region`: `WithDataFS(svse.FS, myPlaces)`. `New` fails where no
`WithDataFS` or `WithDataPath` names the data to load, and where `WithSeed` or `WithToday` is missing.

`New` refuses data that breaks the grammar, could mean two things or cannot render a valid
value, and `NewTemplate` refuses such a template. A category of an [indexed](#indexed-sources) source is
checked on the first call reaching it instead. Data that fails to load, in `New` or on
that first call, gives an error matching `ErrLoad`. On a loaded generator, apart from
`ErrInternal`, which comes below:

- `Fake` fails only for a path that doesn't name anything, could name two things or reads one
  draw of a level carrying a `repeat`, or for data that fails to load (`ErrLoad`), with
  the same error every call.
- `FakeStruct` fails only for a non-struct argument, a type its tags do not describe, or
  data that fails to load (`ErrLoad`), with the same error every call.
- `Template.Fake` and `RecordTemplate.Fake` fail only with `ErrInternal`.

Any call fails with an error matching `ErrInternal` where fejkdata's own code reached a state
it should never reach. That is a fault of fejkdata, never of the template or the data, and no
call panics for it, nor does a function a call returns. A panic of a function you passed in,
such as `Write`'s writer or `WriteEach`'s `open`, passes through unchanged.

Each call that compiles or writes a template's text also returns warnings, a list of strings just
before the error, and so does `FakeRun`. A warning doesn't fail the call. The list is empty unless
the load can't tell each two values of a [unique](#unique) column apart, as
[Joined parts](#joined-parts) says.

A path, wherever a call takes one, may start with one `/`, as a reference does.

A `*Record` carries its columns via `Columns()`: each a `Column` of `Name`, `DataType`,
rendered `Value` and `Null`.

`NewRecordWriter(w, format)` writes records as the CLI's `--format` does. The format is
`CSV{}`, `JSON{}`, `NDJSON{}`, `PGCopy{Table: "users"}`, `SQL{Table: "users"}` or `TSV{}`,
and its fields are its options: `CSV{NullText: "NULL"}` writes a null as `--null-text NULL`
does ([Null](#null)).

```go
w := fejkdata.NewRecordWriter(os.Stdout, fejkdata.CSV{})
for i := 0; i < 3; i++ {
	r, err := f.FakeRecord("sv_SE.person")
	if err != nil {
		return err
	}
	if err := w.Write(r); err != nil {
		return err
	}
}
return w.Close()
```

`Close` ends the output, such as with the `]` of `JSON`. It doesn't close `os.Stdout`, and
nothing is sure to reach `os.Stdout` before it. A second `Close` doesn't write anything, and
a `Write` after `Close` fails. For a CSV or TSV file with no rows, call `WriteHeader(r)`
with one record instead of `Write`: it writes the header alone.

`Generator.Write(w, template)` is not a `RecordWriter`'s `Write`: it writes a whole template the way the CLI does, as many rows as its top
[`repeat`](#repeat) says, in the formatter its [`output`](#output) names. It fails before it
writes anything where the template doesn't load. A template that declares a `dataset`
goes to [`WriteEach`](#linked-templates-in-go).

```go
warnings, err := f.Write(os.Stdout, `{ "columns": { "id": "{seq()}", "name": "{/sv_SE.person.first}" }, "repeat": 3, "output": "csv" }`)
for _, warning := range warnings {
	log.Println(warning)
}
return err
```

`Generator.FakeRows(template)` hands out the records that `Write` writes for a template under a
record format, one per call and in row order, for a caller that sends each row somewhere itself.
Call the function it returns once per row. It doesn't read the template's `repeat` or `output`.

A record also serializes itself, without a trailing newline: `JSON()` (one object),
`CSVHeader()`/`CSVLine()`, `TSVHeader()`/`TSVLine()`, `SQLInsert(table)` (one statement),
`SQLInsertHeader(table)`/`SQLValues()` and `PGCopyHeader(table)`/`PGCopyLine()`.

`FakeRecord` and
`FakeRecordTemplate` take a record; a path or template that is not one — a bare string, a
choice of more than one item, or a folder — errors.

```go
type User struct {
	ID   int64   `fake:"{seq()}"`
	Last string  `fake:"sv_SE.person.last"`
	Age  uint8   `fake:"{int(18,99)}"`
	Nick *string `fake:"[null, \"{/sv_SE.username}\"]"`
	Home Address // filled from Address's own tags
}

type Address struct {
	Street     string `fake:"{/sv_SE.address as a}{a.street} {a.street-number}"`
	PostalCode string `fake:"{a.postal-code}"` // the same address's code
	Locality   string `fake:"{a.locality}"`
}
```

`FakeStruct` fills a struct through a pointer: each exported field tagged `fake:"…"` is
a column of one record, its tag a path or an inline template — told apart by
`IsTemplate` — and its Go type the column's
[datatype](#datatype): a string, bool, integer or float kind, or a pointer to one. A
column that can be null needs a pointer, which a [`null`](#null) item leaves nil. An
integer stays within int64 whatever its kind, and a value the kind cannot hold, such as
`{int(0,300)}` in a `uint8`, is refused naming a kind that holds it. The tags are a record's columns, so they share its
[names](#names): `First` tagged `{/sv_SE.person as p}{p.first}` and `Sex` tagged `{p.sex}`
describe one person, while two path tags into `sv_SE.person` are two draws. The fields an
embedded struct promotes are columns of the same record; a named struct field, or a
pointer to one, fills from its own tags as a record of its own, so its names and picks are
its own. `fake:"-"` leaves a field unfilled.
Untagged fields keep their values, and so does a pointer back to a struct already being filled; a type
whose fields reach more than 1024 structs is refused, naming `fake:"-"` to cut it. The
first call for a type compiles its tags and reports what they get wrong, with the same
error on every later call; a `datatype` in a tag other than the one its Go type sets is
refused, naming that type.

A `*Generator` is safe for concurrent use; a sequence is reproducible only
when drawn from one goroutine. Editing a template shifts what it draws, and
everything drawn after it.

### Linked templates in Go

`Generator.WriteEach(template, open)` writes a template that declares a `dataset`
([Linked templates](#linked-templates)). `Write` writes one that declares none. `WriteEach`
calls `open` with
each template's name, parents first, and writes that template's rows to the writer it gets:

```go
_, err := f.WriteEach(`{
	"dataset": {
		"customers": { "columns": { "id": "{seq()}", "name": "{/sv_SE.person.first}" }, "repeat": 2 },
		"orders": { "columns": { "id": "{seq()}", "customer": "{/dataset.customers.name}" }, "repeat": 4 }
	},
	"output": "sql"
}`, func(name string) (io.Writer, error) { return os.Stdout, nil })
return err
```

`WriteEach` fails before it calls `open` where the template doesn't load. A run it refuses
gives an error matching `ErrRun`, and so does a template with no `dataset`. `WriteEach`
doesn't close a writer: close a file that `open` made once `WriteEach` returns. Each call
loads the generator's data again, so make one call for a run, not one per row.

`Generator.FakeRowsEach(template, each)` hands out the records instead, for a caller that
sends each row somewhere itself. It calls `each` once per entry, parents first, with the
entry's name, its number of rows and a function that returns the next record. The template
needs no `output`. It fails as `WriteEach` does, and loads the data again on each call too:

```go
_, err := f.FakeRowsEach(`{ "dataset": {
	"customers": { "columns": { "id": "{seq()}", "name": "{/sv_SE.person.first}" }, "repeat": 2 },
	"orders": { "columns": { "id": "{seq()}", "customer": "{/dataset.customers.id}" }, "repeat": 2, "per": "customers" }
} }`, func(name string, rows int, fake func() (*fejkdata.Record, error)) error {
	for range rows {
		r, err := fake()
		if err != nil {
			return err
		}
		fmt.Println(name, r.JSON())
	}
	return nil
})
return err
```

`FakeRun` hands out the records of templates that are categories in your data.
It takes the templates with their counts, as `--emit` does, a function that writes one
template, and the options of `New`:

```go
emits := []fejkdata.Emit{{Template: "customers", Count: 2}, {Template: "orders", Count: 4}}
_, err := fejkdata.FakeRun(emits, func(e fejkdata.Emit, fake func() (*fejkdata.Record, error)) error {
	w := fejkdata.NewRecordWriter(os.Stdout, fejkdata.SQL{Table: e.Template})
	for i := 0; i < e.Count; i++ {
		r, err := fake() // the template's next record; its first e.Count are the rows its children read
		if err != nil {
			return err
		}
		if err := w.Write(r); err != nil {
			return err
		}
	}
	return w.Close()
}, fejkdata.WithDataFS(svse.Modules()...), fejkdata.WithDataPath("./shop"), fejkdata.WithSeed(1), fejkdata.WithToday(time.Now()))
return err
```

`FakeRun` calls the function once per template, parents first. Until the function returns, it
draws that template's records on every CPU, before `fake` asks for them. A run it refuses before
the first call gives an error matching `ErrRun`.

`Emit{Template: "orders", Count: 2, Per: "customers"}` is `--emit orders=2/customers`
([Children per parent](#children-per-parent)). The function gets such an emit with `Count`
as the records to write in all, here 4, so the loop above stays as it is.

### Your own CLI

Package `cli` is the `fejkdata` command, and its `Main` takes the modules the command
loads, so a CLI carrying your own data is a `main` package of your own:

```go
package main

import (
	"embed"
	"os"

	"github.com/larvit/fejkdata/cli"
	"github.com/larvit/fejkdata/data"
)

//go:embed *.json
var mydata embed.FS

func main() { os.Exit(cli.Main(append(data.Modules(), mydata)...)) }
```

The embed's folders are the paths: `//go:embed acme` serves `acme/customer.json` as
`{/acme.customer}`. Add `*.tsv` to the embed where your data holds a table. The CLI loads
its data only when it runs. To catch broken data at `go test`, call
`fejkdata.New(fejkdata.WithDataFS(...), fejkdata.WithSeed(1), fejkdata.WithToday(time.Now()))` over the same modules, and
render each path once: a module with an [index](#indexed-sources) checks a category only when a call first
reaches it. The CLI takes `fejkdata`'s flags and exit codes, and names itself by the file
it runs from in its help and errors. Its `--help` lists the [functions](#functions) a
template calls. `--no-shipped-data` leaves out the modules passed to
`Main`, and `--version` prints your module's version beside the fejkdata version it is built with.

## Data

### Shipped data

- **Locales:** `sv_SE` and `en_US` carry every common category. Every other locale carries its country's persons,
  and [Every shipped path](#every-shipped-path) lists what else each one holds, such as ids, phone numbers, companies
  and addresses. Names are weighted by how common they are. Every Swedish postal town ships, and so
  does every Danish and Norwegian one holding a street address, and every mainland Finnish one with a street and residents, beside a sample of US places, every German
  place with a postal code and a street, every French commune with people and a street, and every Estonian, Latvian and Lithuanian place with a street. Each address takes its postal code from one town, and its street too. A Swedish street may in fact lie in a [neighbouring postal town](docs/locales/geo.md#swedish-places), and its postal code may belong to another street of the town.
- **Valid ids:** personnummer and samordningsnummer from Skatteverket's test series, and
  fødselsnummer from Skatteetaten's synthetic series, and henkilötunnus with the individual numbers
  900 to 999, which DVV doesn't issue to anyone, none of which a real person holds, though a checker that
  requires a month of 1 to 12 refuses the fødselsnummer, and one that applies the extra checks of the
  synthetic henkilötunnus refuses those; Steuer-IDs from ELSTER's test series, which a checker that refuses a leading zero refuses; Danish and Greenlandic CPR numbers that pass the
  office's modulus 11 check, Faroese P-tals that pass the check digit, and French NIRs that pass INSEE's key check, and Austrian social insurance numbers, Estonian isikukoodid, Latvian personas kodi, Lithuanian asmens kodai, Bulgarian EGNs, Romanian CNPs, Spanish DNIs, Slovenian EMŠOs, Greek AMKAs, Croatian OIBs, Czech and Slovak rodná čísla, Hungarian personal identification numbers and Polish PESELs that pass the check digit, where the number has one, and Irish PPS numbers and Italian codici fiscali that pass the check letter, and Belgian national register numbers that pass the two check digits, and Luxembourg national identification numbers that pass the Luhn and the Verhoeff check digit, and Portuguese NIFs that pass the check digit, and Cypriot identity card numbers, any ten digits, and Maltese identity card numbers with no check digit. A drawn one of any of these, from the CPR numbers on, may be a living person's; Swedish
  organisationsnummer and VAT numbers that pass the format and the checksum, not a VIES lookup, so a drawn one may be a real organisation's; SSNs
  and ITINs in the ranges the SSA and the IRS assign, so a drawn one may be a real
  person's; EINs with a prefix the IRS assigns, so a drawn one may be a real business's; ABA routing numbers that pass the check digit, so a drawn one may be a bank's; Luhn-valid card numbers; and IBANs for seven European countries. Icelandic kennitölur come from Registers Iceland's synthetic series, so none is a real person's, and no checker we read refuses one. With a `--today` before 2000, python-stdnum refuses the 1800s ones. Dutch BSNs are test numbers that the Netherlands identity data agency publishes, so none is a real person's, and no checker we read refuses one. A checker that reads Italy's list of comuni refuses about one codice fiscale in four: its comune's code names no current comune. British national insurance numbers take a prefix HMRC's manual says is not to be used, so none is a real person's. The npm package `stdnum` refuses them, a checker of the shape alone accepts them, and python-stdnum has no check for them.
- **Registers:** ISO 3166-1 territories, ISO 4217 currencies, ISO 639 languages, IANA
  time zones, TLDs, ports, HTTP status codes, media types and more, as tables you
  select a row from.

### Shipped modules

The shipped data comes in modules, each a Go package in the folder under [`data/`](data)
its namespace spells, a dot a slash: one per locale (`data/bg_BG`, `data/cs_CZ`, `data/da_DK`, `data/de_AT`, `data/de_DE`, `data/el_CY`, `data/el_GR`, `data/en_GB`, `data/en_IE`, `data/en_US`, `data/es_ES`, `data/et_EE`, `data/fi_FI`, `data/fo_FO`, `data/fr_FR`, `data/fr_LU`, `data/hr_HR`, `data/hu_HU`, `data/is_IS`, `data/it_IT`, `data/kl_GL`, `data/lt_LT`, `data/lv_LV`, `data/mt_MT`, `data/nb_NO`,
`data/nl_BE`, `data/nl_NL`, `data/nn_NO`, `data/pl_PL`, `data/pt_PT`, `data/ro_RO`, `data/sk_SK`, `data/sl_SI`, `data/sv_AX`, `data/sv_SE`), one per country's tree of places (`data/geo/DE`, `data/geo/DK`, `data/geo/EE`, `data/geo/FI`, `data/geo/FR`, `data/geo/LT`, `data/geo/LV`, `data/geo/NO`, `data/geo/SE`, `data/geo/US`), and the locale-neutral
`data/misc`. A package's Go name is its namespace in lower case without separators:
`bgbg`, `cscz`, `dadk`, `deat`, `dede`, `elcy`, `elgr`, `engb`, `enie`, `enus`, `eses`, `etee`, `fifi`, `fofo`, `frfr`, `frlu`, `hrhr`, `huhu`, `isis`, `itit`, `klgl`, `ltlt`, `lvlv`, `mtmt`, `nbno`, `nlbe`, `nlnl`, `nnno`, `plpl`, `ptpt`, `roro`, `sksk`, `slsi`, `svax`, `svse`, `geode`, `geodk`, `geoee`, `geofi`, `geofr`, `geolt`, `geolv`, `geono`, `geose`, `geous`, `misc`. Each embeds its files, so nothing is
read from disk. The CLI carries every module, and a library loads those it passes to `WithDataFS`
([Library](#library)). A directory is a namespace: each JSON file is a category named
after the file, each subdirectory a dot-path segment, so `mydata/sv_SE/person.json` is
`sv_SE.person` and replaces the shipped one.
Sources merge in order; matching folders combine, any other clash is won by the
last loaded. Names may not use `.`, `|`, `(`, `{`, `}`, `[`, `]`, `"` or `/`, nor be `-`, which a
struct tag reserves. Nor may a name contain ` as `, which binds a [name](#names), ` where `, which
opens a [filter](#filters), or ` unique `, which opens a [unique draw](#unique-draws), or end in
` where` or ` unique`. Nor may a digit follow its first ` distinct`, as in `top distinct 10`:
a token refuses that as the old spelling of `unique`. A dot-prefixed
entry is never a category or a folder, so a data directory can also be a checkout, though
a category may name a hidden rows file beside it.

#### Indexed sources

A source whose root holds `.fejkdata.json` with an `index` loads each category on the
first call reaching it, so `New` does not check them: load each category once in a test,
as CI does for the shipped set. Any other source loads in `New`, with the indexed
categories it reads. An indexed category reading one that another source replaced loads
on its own first reach, and fails there if the replacement breaks it. The index names
every category of its source, so a category file it leaves out never loads.

The index maps each category's dot path to an entry: `parent`, the table it links to,
which needs its own entry in the same folder; and `paths`, every path `List` advertises
below the category, `""` for the category itself. Each shipped module's manifest, such as
[`data/sv_SE/.fejkdata.json`](data/sv_SE/.fejkdata.json), carries one, so in a copy you
edit, delete its `index` and keep its `namespace`, or keep the index current.
A table whose parent column differs from its entry's `parent` fails at first reach, and a
table linking under another source's table needs a source without an index. `//go:embed`
of a directory leaves the manifest out, and the source then loads whole in `New` and at
the root, with no `namespace`; name the manifest in the pattern too.

#### Manifest namespace

A manifest's `namespace` is the dot path its source's root sits under: a folder holding
`person.json` with `"namespace": "sv_SE"` provides `sv_SE.person`, its subfolders adding
segments below that. It needs no index. Each shipped module carries one, so
`data/sv_SE/person.json` is `sv_SE.person`.

#### Data sources

Where a script under [`data-import/`](data-import) reads a source, the facts come from
that source, and the script drops a row only by a rule it states; elsewhere a small hand-written
set ships, and [`todo.md`](todo.md) carries the step that replaces it (goal 4.1).
The `sentence` and `paragraph` patterns state no fact and stay hand-written. Where a category
has no path that draws only values that don't reach anything real (goal 4.2), write a fixed value such
as `example.com` into the template; `todo.md` plans the paths. [`url` and `email`](#locale-categories) have such a path, `reserved`.
[`DATA-LICENSES.md`](DATA-LICENSES.md) names each table's source and licence.

### Locale categories

`sv_SE` and `en_US` each carry `address`, `color`, `company`, `date`, `email`, `first-name`,
`last-name`, `month`, `paragraph`, `person`, `phone`, `phone-area`, `phone-fixed`, `phone-mobile`, `price`, `sentence`, `sex`, `time`, `title`, `url`, `username`,
`weekday` and `word`, formatted per locale; `sv_SE` adds `birth-number`, `personnummer`,
`samordningsnummer`, `personnummer-12`, `personnummer-date`, `personnummer-invalid`, `samordningsnummer-12`, `organisationsnummer`, `vat`,
`licenseplate`, `licenseplate-letters`, `bankgiro`, `plusgiro`, `bankaccount`, `bloodtype`, `car`, `company-coined`,
`company-word`, `holiday`, `phone-subscriber`, `phone-subscriber-length`, `sni`, `ssyk`, `territory`, `word-adj`, `word-adv`, `word-noun` and `word-verb`;
`en_US` adds `ssn`, `itin`, `ein`, `routing`,
`phone-exchange` (the three digits after the area code), `word-adj`, `word-adv`, `word-noun` and `word-verb`.

What `sv_SE` and `en_US` do not share: `sv_SE.title` has no `parent`, so it is selected as
`sv_SE.title[dr]` rather than inside a sex.

`da_DK`, `de_DE`, `et_EE`, `fi_FI`, `fr_FR`, `lt_LT`, `lv_LV`, `nb_NO` and `nn_NO` carry `color`, `month`, `paragraph`, `price`, `sentence`,
`time`, `url`, `username`, `weekday`, `word`, `word-adj`, `word-adv`, `word-noun` and `word-verb` too. `price` and `time` are written as the
country writes them:

| Locale | `price` | `time` |
|---|---|---|
| `da_DK` | `1.234,50 kr.` | `15.04` |
| `de_DE` | `1.234,50 €` | `15:04` |
| `et_EE`, `fr_FR`, `lt_LT`, `lv_LV` | `1 234,50 €` | `15:04` |
| `fi_FI` | `1 234,50 €` | `15.04` |
| `nb_NO`, `nn_NO` | `1 234,50 kr` | `15:04` |

A `username` is either a handle of hand-written words, or a first and a last name from the locale's name tables. `nn_NO`
reads `nb_NO`'s tables. It is in ASCII, and each run of spaces, hyphens, apostrophes and full stops inside a name is
written as one `-`, as in `ann-kristinjensen1993`.
A `url` is made of the locale's own words, in ASCII, and a `color` is a colour name in the locale's
language or, in two draws of three, a hex code such as `#1a2b3c`. `month` and `weekday` are Unicode CLDR's stand-alone
names, so `{/fi_FI.month[1]}` is `tammikuu`, not the declined `tammikuuta`. As for `sv_SE`, `month` is selected by 1 to 12
and `weekday` by 1 (Monday) to 7 (Sunday), as ISO 8601 numbers them: `en_US.weekday[1]` is `Monday`, not `Sunday`. `lv_LV.weekday` is capitalised, `Pirmdiena`, as CLDR gives it.

The `url` of every locale that has one carries a path `reserved`, and so does the `email` of `da_DK`, `de_DE`, `en_US`,
`et_EE`, `fi_FI`, `fr_FR`, `lt_LT`, `lv_LV`, `nb_NO`, `nn_NO` and `sv_SE`. Each `reserved` draws only domains nobody can register:
`example.com`, `example.org` and `example.net`, or a subdomain of one, which [RFC 2606](https://www.rfc-editor.org/rfc/rfc2606)
reserves, so `{/sv_SE.url.reserved}` never reaches a real site and `{/sv_SE.email.reserved}` never a real mailbox.
The default of each of those `url`s also draws domains anyone may register, such as `example.se` and `example.io`, and so
do `sv_SE.email` and `en_US.email`. The other locales' default `email` draws only reserved domains.

The dates of `da_DK.date`, `de_DE.date`, `en_US.date`, `et_EE.date`, `fi_FI.date`, `fr_FR.date`, `lt_LT.date`, `lv_LV.date`, `nb_NO.date`, `nn_NO.date` and `sv_SE.date` are uniform over 1970-01-01 to 2029-12-31, `misc.datetime` over 2000-01-01 to 2029-12-31.

#### Names and sex

`first-name` and `last-name` are tables weighted by bearers, and `sex` by the people of each sex, from
SCB, Statistics Norway, DVV, Statistics Finland, INSEE, the PESEL register (Poland's name counts of 20 January 2026), Statbel (Flanders' names on 1 January 2026), the Electoral Council (Kiesraad; the names of the candidates in the Netherlands' municipal elections of 2022 and 2026), the Central Statistics Office (the names of the babies in Ireland from 1964 to 2025 and their surnames from 2023 to 2025), the Office for National Statistics (the ONS; the names of the babies in England and Wales from 1996 to 2025), National Records of Scotland (the surnames in Scotland's 2025 registers, so Scottish surnames weigh more than their share of the United Kingdom), the SSA and the Census Bureau, for Slovenia from SURS' counts of 1 January 2026, for Åland from ÅSUB's counts of 31 December 2025, filled out with a language model's recall, for the Faroe Islands from Statistics Faroe Islands' counts of 2023, filled out with a language model's recall, for Spain from INE's counts of 1 January 2025 (first names by sex and first surnames, their accents from Wikidata), for Austria's first names from Statistik Austria's newborn names of 2010 to 2025 and its last names from a language model's recall, for Germany from the city of Munich's newborn names and a
language model's recall, for Denmark from Statistics Denmark's top 20 and a
language model's recall, for Latvia's first names from the Office of Citizenship and Migration Affairs' register statistics, for Iceland's first names from Statistics Iceland's commonest 101 of each sex and a language model's recall, for Lithuania's first names from the Centre of Registers' top 50 and a language model's recall, for Hungary's first names from the Hungarian Central Statistical Office's top 50 newborn names of 2025 and a language model's recall, for Luxembourg's first names from the national register's list of the names most given in 2020 and a language model's recall, for Portugal's first names from the 20 names of each sex registered most in each year from 2017 to 2023, by the Instituto dos Registos e do Notariado's count, and a language model's recall, for Slovakia's names from the town registers of Prešov, Trenčín and Zvolen (first names) and of Prešov and Trenčín (surnames), as read on 16 December 2026, and for Bulgaria's, Croatia's, Cyprus's, Czechia's, Estonia's, Greece's, Italy's, Malta's and Romania's names and the last names of Hungary, Iceland, Latvia, Lithuania, Luxembourg and Portugal from a language model's recall alone (the weights of the recalled names are estimates, and so are the weights of Luxembourg's first names, which follow the register's order). `sex` counts the people of each
sex in its `count` column: Sweden's population at the end of 2024, Finland's and Åland's at the end of 2025, the Faroe Islands' on 1 January 2025, Norway's and Denmark's on 1 January 2026, Germany's, Austria's, Belgium's, Bulgaria's, Croatia's, Cyprus's, Czechia's, Estonia's, Greece's, Hungary's, Iceland's, Ireland's, Italy's, Lithuania's, Luxembourg's, Latvia's, Malta's, Poland's, France's, the Netherlands', Portugal's, Romania's, Slovakia's, Slovenia's and Spain's on 1 January 2025 (Eurostat),
the United Kingdom's on 30 June 2025 (the ONS) and the United States' on 1 July 2024. `first-name` links to `sex`, so `sv_SE.sex[f].first-name`
draws a woman's name, and a name both sexes carry is a row under each, so
`en_US.sex[m].first-name[Taylor]` names the one a `first-name[Taylor]` alone cannot.
`person` binds one first name and reads its sex through it, `{.first-name as n}` and
`{n..sex.name}`, so its `first` and `sex` columns agree. `en_US.title` links to `sex`
too, so a person's prefix never contradicts it.

A middle name is a second draw under the first name's sex:

```json
"{/sv_SE.first-name as n}{n} {n..sex.first-name} {/sv_SE.last-name}"
```

Renders e.g. `Louice Kajsa Grönberg`. About one draw in 220 repeats the first name.

### Every shipped path

[`docs/shipped-paths.md`](docs/shipped-paths.md) lists every path `--list` prints for the shipped data, in a
table per module that opens and folds, with its kind, a seeded example and its source. A field of a category,
such as `sv_SE.person.personnummer`, has its own kind and source where they differ from the category's, and
otherwise takes the category's. A table linked below a category, such as `sv_SE.sex.personnummer`, takes the
linked table's, and a field of it the kind and source that field has in its own table. A `kind` is `real`,
`valid`, `invented` or `invalid`, or several of them in that order:

- `real`: a thing that exists, such as the territory `SE`. A first or last name a language model recalled
  is `real` too: it is a name in use, though no register checked it.
- `valid`: made up, and passing the check the real system applies, such as a personnummer. A valid value
  may still belong to someone.
- `invented`: made up, and passing no check, such as a town that doesn't exist.
- `invalid`: wrong on purpose, such as a name that is empty. A path holds it only where `invalid` is a whole
  word of its name, cut at dots and hyphens, as in `misc.edge-name-invalid`.

Where a value mixes kinds, its source says which part is which. An example is a render with `--seed 1` and
`--today 2026-01-15`, cut at 48 characters; `⏎` is a line break and `(empty)` is an empty string.

[`data-listing/paths.json`](data-listing/paths.json) is the same list for programs, with `path`, `kind` (an
array), `example` (not cut) and `source` for each path.

A locale's line lists its person, address, national id, company and phone paths; each locale but `es_ES`, `fo_FO`, `mt_MT`, `nl_NL`, `pt_PT`, `ro_RO`, `sk_SK` and `sl_SI` also has `phone-mobile` and `phone-fixed`, which draw a mobile and a fixed number. Bound to a name, such a number also reads `international`, `e164` and `national-number`. `e164` is the international form without its spaces, such as `+462397102`. `national-number` is the digits after the country code, with no trunk prefix, such as `2397102`. A `geo` line lists the
places of one country, from region down to street, and `misc` holds what every locale shares.

The main paths of each module:

- `bg_BG`: `bg_BG.person`, `bg_BG.egn`, `bg_BG.phone`.
- `cs_CZ`: `cs_CZ.person`, `cs_CZ.rodne-cislo`, `cs_CZ.phone`.
- `da_DK`: `da_DK.person`, `da_DK.address`, `da_DK.cpr`, `da_DK.company`, `da_DK.phone`.
- `de_AT`: `de_AT.person`, `de_AT.social-insurance-number`, `de_AT.phone`.
- `de_DE`: `de_DE.person`, `de_DE.address`, `de_DE.steuer-id`, `de_DE.company`, `de_DE.phone`.
- `el_CY`: `el_CY.person`, `el_CY.identity-card-number`, `el_CY.phone`.
- `el_GR`: `el_GR.person`, `el_GR.amka`, `el_GR.phone`.
- `en_GB`: `en_GB.person`, `en_GB.national-insurance-number`, `en_GB.phone`.
- `en_IE`: `en_IE.person`, `en_IE.pps-number`, `en_IE.phone`.
- `en_US`: `en_US.person`, `en_US.address`, `en_US.ssn`, `en_US.company`, `en_US.phone`.
- `es_ES`: `es_ES.person`, `es_ES.dni`.
- `et_EE`: `et_EE.person`, `et_EE.address`, `et_EE.isikukood`, `et_EE.company`, `et_EE.phone`.
- `fi_FI`: `fi_FI.person`, `fi_FI.address`, `fi_FI.henkilotunnus`, `fi_FI.company`, `fi_FI.phone`.
- `fo_FO`: `fo_FO.person`, `fo_FO.ptal`.
- `fr_FR`: `fr_FR.person`, `fr_FR.address`, `fr_FR.nir`, `fr_FR.company`, `fr_FR.phone`.
- `fr_LU`: `fr_LU.person`, `fr_LU.national-identification-number`, `fr_LU.phone`.
- `geo.DE`: `geo.DE.region`, `geo.DE.locality`, `geo.DE.postal-code`, `geo.DE.street`.
- `geo.DK`: `geo.DK.region`, `geo.DK.locality`, `geo.DK.postal-code`, `geo.DK.street`.
- `geo.EE`: `geo.EE.region`, `geo.EE.locality`, `geo.EE.postal-code`, `geo.EE.street`.
- `geo.FI`: `geo.FI.region`, `geo.FI.locality`, `geo.FI.postal-code`, `geo.FI.street`.
- `geo.FR`: `geo.FR.region`, `geo.FR.locality`, `geo.FR.postal-code`, `geo.FR.street`.
- `geo.LT`: `geo.LT.region`, `geo.LT.locality`, `geo.LT.postal-code`, `geo.LT.street`.
- `geo.LV`: `geo.LV.region`, `geo.LV.locality`, `geo.LV.postal-code`, `geo.LV.street`.
- `geo.NO`: `geo.NO.region`, `geo.NO.locality`, `geo.NO.postal-code`, `geo.NO.street`.
- `geo.SE`: `geo.SE.region`, `geo.SE.locality`, `geo.SE.postal-code`, `geo.SE.street`.
- `geo.US`: `geo.US.region`, `geo.US.locality`, `geo.US.postal-code`, `geo.US.street`.
- `hr_HR`: `hr_HR.person`, `hr_HR.oib`, `hr_HR.phone`.
- `hu_HU`: `hu_HU.person`, `hu_HU.personal-identification-number`, `hu_HU.phone`.
- `is_IS`: `is_IS.person`, `is_IS.kennitala`, `is_IS.phone`.
- `it_IT`: `it_IT.person`, `it_IT.codice-fiscale`, `it_IT.phone`.
- `kl_GL`: `kl_GL.person`, `kl_GL.cpr`, `kl_GL.phone`.
- `lt_LT`: `lt_LT.person`, `lt_LT.address`, `lt_LT.asmens-kodas`, `lt_LT.company`, `lt_LT.phone`.
- `lv_LV`: `lv_LV.person`, `lv_LV.address`, `lv_LV.personas-kods`, `lv_LV.company`, `lv_LV.phone`.
- `misc`: `misc.territory`, `misc.timezone`, `misc.uuid`, `misc.ip`, `misc.creditcard-test`, `misc.iban-test`, `misc.edge-name`, `misc.edge-name-invalid`, `misc.edge-string`, `misc.creditcard-invalid`, `misc.iban-invalid`.
- `mt_MT`: `mt_MT.person`, `mt_MT.identity-card-number`.
- `nb_NO`: `nb_NO.person`, `nb_NO.address`, `nb_NO.fodselsnummer`, `nb_NO.company`, `nb_NO.phone`.
- `nl_BE`: `nl_BE.person`, `nl_BE.national-register-number`, `nl_BE.phone`.
- `nl_NL`: `nl_NL.person`, `nl_NL.bsn`.
- `nn_NO`: `nn_NO.person`, `nn_NO.address`, `nn_NO.fodselsnummer`, `nn_NO.company`, `nn_NO.phone`.
- `pl_PL`: `pl_PL.person`, `pl_PL.pesel`.
- `pt_PT`: `pt_PT.person`, `pt_PT.nif`.
- `ro_RO`: `ro_RO.person`, `ro_RO.cnp`.
- `sk_SK`: `sk_SK.person`, `sk_SK.rodne-cislo`.
- `sl_SI`: `sl_SI.person`, `sl_SI.emso`.
- `sv_AX`: `sv_AX.person`, `sv_AX.henkilotunnus`, `sv_AX.phone`.
- `sv_SE`: `sv_SE.person`, `sv_SE.address`, `sv_SE.personnummer`, `sv_SE.company`, `sv_SE.phone`.

### Locale pages

Each folder of `data/` has a page under [`docs/locales`](docs/locales) with its notes: where its data comes from, which
checker accepts its ids, and how its companies, phone numbers and words are drawn. The `geo` page holds the places of
every country that ships them; its [Swedish places](docs/locales/geo.md#swedish-places) says why a street may sit under a
neighbouring postort, or beside another street's postal code.

| Folder | Page | Sections |
|---|---|---|
| `bg_BG` | [Bulgarian](docs/locales/bg_BG.md) | Bulgarian names; Bulgarian EGN; Bulgarian phone numbers |
| `cs_CZ` | [Czech](docs/locales/cs_CZ.md) | Czech names; Czech rodné číslo; Czech phone numbers |
| `da_DK` | [Danish](docs/locales/da_DK.md) | CPR number; CPR number matched to a sex; Danish companies; Danish dates and emails; Danish phone numbers; Danish words |
| `de_AT` | [Austrian German](docs/locales/de_AT.md) | Austrian names; Austrian social insurance numbers; Austrian phone numbers |
| `de_DE` | [German](docs/locales/de_DE.md) | Steuer-ID; German companies; German dates and emails; German phone numbers; German words |
| `el_CY` | [Cypriot Greek](docs/locales/el_CY.md) | Cypriot Greek names; Cypriot identity card number; Cypriot phone numbers |
| `el_GR` | [Greek](docs/locales/el_GR.md) | Greek names; Greek AMKA; Greek phone numbers |
| `en_GB` | [British English](docs/locales/en_GB.md) | British names; British national insurance number; British phone numbers |
| `en_IE` | [Irish English](docs/locales/en_IE.md) | Irish names; Irish PPS number; Irish phone numbers |
| `en_US` | [US English](docs/locales/en_US.md) | English words; Social Security numbers, ITINs and EINs; ABA routing numbers; US last names; US phone numbers |
| `es_ES` | [Spanish](docs/locales/es_ES.md) | Spanish names; Spanish DNI |
| `et_EE` | [Estonian](docs/locales/et_EE.md) | Estonian companies; Estonian dates and emails; Estonian phone numbers; Estonian words |
| `fi_FI` | [Finnish](docs/locales/fi_FI.md) | Finnish companies; Finnish dates and emails; Finnish phone numbers; Finnish words; Henkilötunnus; Henkilötunnus matched to a sex; Henkilötunnus of the issued range |
| `fo_FO` | [Faroese](docs/locales/fo_FO.md) | Faroese names; Faroese P-tals |
| `fr_FR` | [French](docs/locales/fr_FR.md) | NIR; French companies; French dates and emails; French phone numbers; French words |
| `fr_LU` | [Luxembourg French](docs/locales/fr_LU.md) | Luxembourg names; Luxembourg national identification numbers; Luxembourg phone numbers |
| `geo` | [Places](docs/locales/geo.md) | Across countries; Danish places; Estonian places; Finnish places; French places; German places; Latvian places; Lithuanian places; Norwegian places; Swedish places; US places |
| `hr_HR` | [Croatian](docs/locales/hr_HR.md) | Croatian names; Croatian OIB; Croatian phone numbers |
| `hu_HU` | [Hungarian](docs/locales/hu_HU.md) | Hungarian names; Hungarian personal identification number; Hungarian phone numbers |
| `is_IS` | [Icelandic](docs/locales/is_IS.md) | Icelandic last names; Icelandic kennitölur; Icelandic phone numbers |
| `it_IT` | [Italian](docs/locales/it_IT.md) | Italian names; Italian codice fiscale; Italian phone numbers |
| `kl_GL` | [Greenlandic](docs/locales/kl_GL.md) | CPR number; Greenlandic phone numbers |
| `lt_LT` | [Lithuanian](docs/locales/lt_LT.md) | Lithuanian companies; Lithuanian dates and emails; Lithuanian phone numbers; Lithuanian words |
| `lv_LV` | [Latvian](docs/locales/lv_LV.md) | Latvian companies; Latvian dates and emails; Latvian phone numbers; Latvian words |
| `misc` | [Shared by every locale](docs/locales/misc.md) | Credit cards, IBANs and BICs; Invalid IBANs and cards; Names in other scripts; Odd names; Odd strings; Registry tables; Reserved addresses; Securities identifiers; Territories; Time zones |
| `mt_MT` | [Maltese](docs/locales/mt_MT.md) | Maltese identity card numbers; Maltese names |
| `nb_NO` | [Norwegian Bokmål](docs/locales/nb_NO.md) | Fødselsnummer; Fødselsnummer matched to a sex; Norwegian companies; Norwegian dates and emails; Norwegian phone numbers; Norwegian words |
| `nl_BE` | [Flemish Dutch](docs/locales/nl_BE.md) | Belgian national register numbers; Flemish names; Belgian phone numbers |
| `nl_NL` | [Dutch](docs/locales/nl_NL.md) | Dutch citizen service numbers; Dutch names |
| `nn_NO` | [Norwegian Nynorsk](docs/locales/nn_NO.md) | Persons, ids, contact details and companies; Nynorsk months, weekdays and titles; Nynorsk words |
| `pl_PL` | [Polish](docs/locales/pl_PL.md) | Polish names; Polish PESEL |
| `pt_PT` | [Portuguese](docs/locales/pt_PT.md) | Portuguese tax numbers; Portuguese names |
| `ro_RO` | [Romanian](docs/locales/ro_RO.md) | Romanian names; Romanian CNP |
| `sk_SK` | [Slovak](docs/locales/sk_SK.md) | Slovak names; Slovak rodné číslo |
| `sl_SI` | [Slovene](docs/locales/sl_SI.md) | Slovenian names; Slovenian EMŠO |
| `sv_AX` | [Swedish (Åland)](docs/locales/sv_AX.md) | Åland henkilötunnus; Åland names; Åland phone numbers |
| `sv_SE` | [Swedish](docs/locales/sv_SE.md) | Bankgiro, plusgiro and bank accounts; Blood types; Cars; Industries and occupations; Licence plates; Months, weekdays, holidays and territories; Organisationsnummer and VAT numbers; Person; Personnummer and samordningsnummer; Personnummer and samordningsnummer, twelve digits; Personnummer of a sex or an age band; Swedish companies; Swedish phone numbers; Swedish words |

## Data format

A template declares its output: what a row holds, how many rows ([`repeat`](#repeat)), the
formatter ([`output`](#output)) and, for linked templates, the
[`dataset`](#linked-templates). A [CLI](#cli) flag with a key only sets that key of the template.

Every value is a **node**, nestable without limit:

| Node | JSON | Renders |
|------|------|---------|
| string | `"Malmö"` | its text, with any `{…}` tokens expanded |
| choice | `["a", "b", …]` | one item, picked at random |
| template | `{"format": "…", …}` | its format, with `{name}` tokens rendering the named fields |
| record | `{"columns": {…}, …}` | nothing as text, and its columns as a [record](#records) |
| table | `{"format": "…", "rows": "x.tsv", …}` | its format over one row of the TSV beside it ([Table](#table)) |
| number | `5`, `1.50` | its text as written |
| boolean | `true` | its text as written |

In a record column a bare number or boolean is refused, since it could be the text `"5"`
or the typed value `{"format": "5", "datatype": "integer"}`. In a struct tag, the
field's Go type decides.

An object that writes a key twice, at any depth, fails to load, since a reader could take
either value.

### Format string

Every character is literal except a `{…}` token:

| Token | Renders |
|-------|---------|
| `{name}` | the sibling field `name`, or the pick bound to the name ([Names](#names)) |
| `{x as name}` | nothing: binds one pick of `x`, a reference, a sibling field or a path into one, to `name` ([Names](#names)) |
| `{name.field}` | `field` of a fresh draw of the sibling `name`, or of the pick bound to it ([Correlated fields](#correlated-fields)) |
| `{a\|b}` | one of the named fields, even odds |
| `{fn(args)}` | a builtin ([Functions](#functions)) |
| `{/path}`, `{.path}`, `{..path}` | a node reached from the data root, this file's folder, or the folder above ([References](#references)) |
| `{{`, `}}` | a literal `{` or `}` |

Each `{…}` draws afresh, so `{w} {w}`, `{p.a} {p.b}` and `{/person.first} {/person.last}`
are two draws each. Only a [name](#names) keeps one pick for every read of it.

A token's sibling fields are the fields of the template whose format holds it, and a token reads
no other field. In `{"format":"{a}","a":"x{b}","b":"y"}`, `a` has no fields, so its `{b}` fails to
load. Give `a` a `b` of its own, `"a":{"format":"x{b}","b":"y"}`, or bind `b` in the outer format,
beside `a`, and read the name: `{"format":"{b as n}{a}","a":"x{n}","b":"y"}`. Inside a choice's
item, give the field its own.

```json
"100 Main St, Apt {int(1,9)}{upper(1)} — tel {digits(3)}-{digits(4)}"
```

Renders e.g. `100 Main St, Apt 4B — tel 555-0199`. Random characters come from
the sample functions, so a phone pattern is `070-{digits(3)} {digits(2)} {digits(2)}`.
A lone `}` is a load error naming `}}`. A repeated arm counts as written, so
`{a|a|b}` draws `a` two times in three.

### Weight

An item of a choice may carry a `weight` (default `1`) to skew its odds:

```json
[
  { "format": "070-{digits(3)} {digits(2)} {digits(2)}", "weight": 10 },
  "08-{digits(3)} {digits(2)} {digits(2)}",
  { "format": "010-{digits(3)} {digits(2)} {digits(2)}", "weight": 2 }
]
```

Renders `070-412 38 91` ten times as often as `08-…`. A string item is weighted by
writing it as `{ "format": "AB", "weight": 3 }`. A repeated item counts as written,
so `["a", "a", "b"]` draws `a` two times in three, and an item of weight `0` is never
drawn. A number weight outside a choice doesn't do anything, and neither does one above `0` on the item of
a one-item choice. A text `weight` beside `columns` is another key: it names the column that
[weighs a run's parents](#weighted-parents). Rejected at load: a weight that is negative, not a number, or too
close to `0` to tell from it, such as `1e-400`; and a choice whose every weight is `0`, a one-item choice of weight `0` among them.

### Repeat

A template may carry `repeat` (an integer of 0 or more, default `1`; `0` doesn't render anything) to render its format
that many times — each an independent draw — joined by `separator` (default `""`):

```json
{ "format": "{word}", "repeat": 3, "separator": " ", "word": ["foo", "bar", "baz"] }
```

Renders e.g. `bar foo baz`. A `separator` without a `repeat` above `1` doesn't do anything.
Rejected at load: a `repeat` that is not a whole number of 0 or more, and one that multiplies
to more than 1 048 576 renders along any path of nested repeats.

The template being run is the one the CLI reads on its stdin, or the one Go's
[`Generator.Write`](#library) is given. The `repeat` at its top is its row count: `0` doesn't print anything,
save `[]` under `json` and the header under `csv` or `tsv`. Those rows are
streamed, so the 1 048 576 limit doesn't hold for this `repeat`: it takes any number below
9007199254740992, which is 2^53, and refuses a larger one.
A [record](#records) may carry it too: `{ "columns": { "id": "{seq()}" }, "repeat": 2000000, "output": "csv" }`
writes that many rows of csv. `-n` replaces it. Any other template is a value: one read by
reference, one nested in another, or one given to Go's `NewTemplate`. Its `repeat` renders into
one string, under the limit. A record given to Go's `NewRecordTemplate` refuses a `repeat`.

The rows of the template being run are drawn on every CPU, and so are the rows of each
template of a [`dataset`](#linked-templates). Each row draws from the seed and its
row number, so a seed writes the same bytes on one CPU and on sixteen, and what one row draws
doesn't change the next row. A `{seq()}` or `tick` still counts in row order. Where a row
counts more or fewer times than the first row did, as when a choice reaches a `{seq()}` in one row of ten,
the rows from around that row on are drawn on one CPU. The environment variable `GOMAXPROCS` sets how many CPUs a run uses, as for any Go
program. The npm package draws on one.

### Output

The [template being run](#repeat) may name its formatter as `output`: `text`, the default, or a record
format, `csv`, `json`, `ndjson`, `pgcopy`, `sql` or `tsv`.

```json
{ "columns": { "id": "{seq()}", "name": ["Ada", "Bo"] }, "repeat": 3, "output": "csv" }
```

Writes a header and three rows, e.g. `id,name`, `1,Bo`, `2,Ada`, `3,Ada`. A formatter's settings go in an object
under its name: `{ "sql": { "table": "app.users" } }` and `{ "pgcopy": { "table": "app.users" } }`
name the table, and `{ "csv": { "null-text": "NULL" } }` spells a [null](#null). A setting
another formatter takes fails to load, and so does a `null-text` that csv would quote. A record format ignores a `separator`. Without a `table`, `sql` and `pgcopy` write to `records`, or
to the last name of the path, selectors left out, where the template is one reference, as
`{ "format": "{/users}", "output": "sql" }` is. A dot in a `table` puts it in a schema, so
`auth.users` writes `"auth"."users"`, and `auth.` is refused.

The CLI's `--table` and `--null-text` set their setting in the template's `output`, or in the
one `--format` names. `--table` is ignored unless the run's format is `sql` or `pgcopy`. Go's
[`Generator.Write`](#library) writes a template as its `output` says. An `output` anywhere but the top of the
template being run is checked and then ignored. `output` is an option, so a field can't have that name.

### Datatype

A record column may declare `datatype` — `integer`, `number` or `boolean` — so `json`
writes `42` rather than `"42"` and `sql` a bare literal; a column without one, or with
`string`, is a string:

```json
{ "columns": {
  "id": { "format": "{seq()}", "datatype": "integer" },
  "paid": { "format": "{p}", "p": ["true", "false"], "datatype": "boolean" },
  "total": { "format": "{calc(net * qty, 2)}", "net": ["19.99", "5.00"], "qty": ["3", "7"], "datatype": "number" } } }
```

Writes e.g. `{"id":1,"paid":true,"total":59.97}`. A column is a key of the top-level
template's `columns` or a field beside its `format`, or an item of a choice standing in for one. A field of a template that stands as a
column counts too, for a name that reads it, as below. `datatype` anywhere else doesn't
do anything. A typed column holds one value, alone in its format: a
literal, one `{int()}`, `{float()}`, `{seq()}` or `{calc()}` call, or a read that lands only on such
values. `integer` is an int64 written `-?(0|[1-9][0-9]*)` — `{float()}` prints one at
`0` decimals within int64 — `number` a JSON number, `boolean` `true` or `false`. A value its
datatype cannot hold is a load error naming it:

```text
order.id: datatype integer: {digits(3)} prints text, not an integer
order.id: datatype integer: "1{digits(2)}" is not one value; write one literal or one {float()}, {int()}, {seq()} or {calc()}, or read one
```

A record's `format` may bind a typed column's whole field to a name, as `{n … as q}` does. The
column then writes what `q` holds. So the load fails where `q` is a [`unique`](#unique-draws) draw,
or has a `where` clause that may print its `else` text or an empty value.

A column whose format is one read of a record's column and nothing else —
`"score": "{/src.score}"`, `"score": "{s.score}"` with `s` bound to `/src`, `"a": "{p}"`
beside `{place as p}` in its own record, or `"len": "{p.len}"` beside `{pattern as p}` where
each item of the field `pattern` has a `len` — is that column: it takes the column's datatype and
is null where the column is, and a struct field tagged `src.score` is nil there. The `len`
of every item `p` can bring must hold one datatype, or the load fails; one may be null.
`sched.json` shows it:

```json
{
  "format": "{pattern as p}",
  "pattern": [
    { "format": "daily", "len": null },
    { "format": "weekly", "len": { "format": "{int(1,9)}", "datatype": "integer" } }
  ],
  "len": "{p.len}"
}
```

`fejkdata --seed 1 --format ndjson --repeat 3 < sched.json` prints:

```text
{"pattern":"weekly","len":1}
{"pattern":"daily","len":null}
{"pattern":"daily","len":null}
```

`len` is an integer column, null for `daily`.

A `datatype` of its own types the column's values where they prove it, and `"string"`
reads them as text. Any other read renders the column's text, a null as `""`.

A typed column's `{calc()}` must be proven to print a number: each operand a number
literal, an `{int()}`, `{float()}`, `{seq()}` or `{digits()}` call, a calc, or a read of
such values, whose bounds keep every divisor from zero and the result within `1e300`.
What the bounds cannot show is refused — `{calc(a / b)}: divides by b, which is not
proven nonzero`. The calc fills an `integer` column at `0` decimals, or over whole
operands with no `/`, while its bounds stay within int64.

### Null

A `null` item draws a record column as null: `json` writes `null`, `sql` `NULL`, `pgcopy` `\N`, and
`csv` an empty field, with an empty string written `""` — the convention PostgreSQL's
`COPY … CSV` reads. A record of one null column is a blank line, which `COPY` reads as
null in CSV mode but most CSV readers skip, so write such a record as `json`, `sql` or `pgcopy`. `Fake`
renders a null as `""`. The other items' weights skew its odds:

```json
{ "columns": { "deleted_at": null, "middle": [null, { "format": "{n}", "n": ["Ann", "Eva"], "weight": 3 }] } }
```

`deleted_at` is null every draw, `middle` a name three draws in four. Anywhere but a
column, `null` renders `""`. Rejected at load: a column whose items hold different
datatypes. A read through a name keeps the null too ([Datatype](#datatype)).

To load `csv` into MySQL, add `--null-text NULL` and load with `ESCAPED BY ''` ([CSV into MySQL](#csv-into-mysql)). With `FIELDS OPTIONALLY ENCLOSED BY '"'`, `LOAD DATA` reads an
empty field as an empty string and an unquoted `NULL` as null, so `csv` writes a null as `NULL`, and a value equal to
it as `"NULL"`, which loads as text. Don't use `\N`: MySQL reads it as null only under its default escaping, which also
turns the value `b\c` into `bc`. A format other than `csv` refuses `--null-text`, and the text must be one `csv` leaves unquoted.

### Hidden

`hidden` is an option holding fields that write no column. `--list` and the `.fejkdata.json` index
leave them out, at any depth and with every path below them, but a `{/path}` to one still draws
it, so a field only other fields read goes there. Save `ride.json`:

```json
{
  "format": "{day as d}",
  "hidden": { "day": ["Mon", "Tue", "Wed", "Thu"] },
  "name": "run {d}",
  "rule": "every {d}"
}
```

`fejkdata --seed 2 --format csv --repeat 3 < ride.json` prints:

```text
name,rule
run Tue,every Tue
run Mon,every Mon
run Tue,every Tue
```

A field is in `hidden` or outside it, never both, and an option name can't be a field in
`hidden`. In a run of [linked templates](#linked-templates), a child reads its parent's hidden
fields too. A record holding every field in `hidden` has no column and fails with `ErrNoColumns`.

### Unique

`"unique": true` on a column of a [record](#records) makes every row of a run print a different
value in that column. Save `codes.json`:

```json
{
  "columns": {
    "id": "{seq()}",
    "code": { "format": "{letter}{digit}", "letter": ["A", "B"], "digit": ["1", "2", "3"], "unique": true }
  }
}
```

`fejkdata --seed 1 --format csv --repeat 6 < codes.json` prints each of the six codes once:

```text
id,code
1,B2
2,B3
3,A1
4,A3
5,A2
6,B1
```

A seventh row has no code left, so `--repeat 7` exits 2 before it writes anything, and in Go the error matches `ErrTooManyRows`:

```text
fejkdata: column "code" is unique and prints 6 values, and the run asks for 7 rows; ask for fewer, or add {seq()} to the column's format, which makes every value new
```

A template that declares `"repeat": 7` is refused the same way, by `Write` and by the packages' `render`.

`unique` goes on a column directly under `columns`, in the record a run writes. It is refused on
a [hidden](#hidden) field, on an item of a choice, on a field under a column and on the record
itself. A Go struct's tag refuses it too, since `FakeStruct` fills one struct a call. A path into
such a record, as `{/codes.code}`, draws the column as it is without `unique`, and so does a lone
`FakeRecord`. `NewRecordTemplate` refuses a record with a unique column, since its `Fake` returns
no error to say that a column has no value left: draw the rows with `FakeRows`.

The load counts the values the column can print. It adds up the items of a choice, without an
item of weight 0. It multiplies the tokens of a format. It counts the rows a reference reaches and
the values a [`where`](#filters) lets through. A column it can't count fails to load:

- one that calls a function other than `{seq()}`, `{ascii()}`, `{lowercase()}`, `{slugify()}` and
  `{uppercase()}`: `{int()}`, `{float()}` and `{date()}` draw from a range, and `{calc()}`
  computes;
- one that carries a `repeat` above 1, or draws [`unique N`](#unique-draws) values joined.

A `{seq()}` in the column's own `format` makes every value new. Such a column loads whatever
else it holds, and a run never asks it for too many. A `{seq()}` in only some items of a choice
doesn't do that. A column whose `repeat` is 0 prints only an empty text, even with a `{seq()}`,
so a run of 2 rows asks it for too many.

How a run keeps the rows apart depends on the column:

- **Dealt.** A column of up to 65 536 values has its values listed, each text once. The run
  deals them in a shuffled order that the seed sets. A value of a higher weight tends to come
  earlier. A run of as many rows as values prints every value once. A column isn't dealt where
  it holds a `where`, a [name](#names), a function or a `null` item, or reads a
  [selected row](#table), a linked table, a parent row or a table cell that is itself a
  template. Nor is it dealt where it reads a table whose `format` reads the table's own columns
  in two tokens and reads anything else too, as `{name} {code} {/city}` does. Nor is it dealt
  in an entry with a [`per`](#children-per-parent) where it reads the row its record
  belongs to, since that row sets what it prints.
- **Drawn again.** Any other column is drawn as it is without `unique`. A row whose value an
  earlier row printed is drawn again, the whole row, so its other columns still match it. The
  load works out how often a draw prints each of the column's values. For a run of N rows it
  takes the N-1 likeliest values, the most that the rows before the last can have printed. Where
  a draw prints one of those more than three times in four, the last row would too seldom find a
  new value, and the run is refused before it writes anything. So a column of evenly weighted
  values gives about three quarters of them, and a column where a few values hold most of the
  weight gives fewer. A record's columns that are drawn again are judged together, since a row
  needs a new value in each: their shares of a draw are added, and the sum may be three in four
  at most. The load can't work out the odds of every read. It may judge a column too kindly
  where the column [joins several drawn parts](#joined-parts). A run of such a column may stop at a row that
  finds no new value in 101 draws, with an error naming the row. Ask it for fewer rows, or add
  a `{seq()}`. A read of [another template's rows](#linked-templates) holds only the values
  those rows printed, and the run counts those: two children of a one-row parent are refused
  where their column prints that row's value alone. In an entry with a `per`, a column may
  hold one column of the row its record belongs to, as `{/dataset.customers.id}-{/letter}`
  does. Its row is then judged only against the records of parents that print the same value
  in that column, so with one record per parent, a parent whose value no other parent prints
  always gets its record. That holds where the parent's value can be told from the text. One
  side of the read must be fixed text or the text's edge. The value's other end must be
  certain too: it is the text's edge, every parent's value has one length, or fixed text
  sits next to it whose nearest character no parent's value holds. Any other column that reads that
  row is judged against every earlier record of the run.

  The load takes the worst case for some reads, so it may refuse a run that would have
  finished. A `where` that leaves a [name](#names) out with `not` is one. Ask for fewer rows,
  or add a `{seq()}`.

An empty text is a value like any other, so one row prints it at most. A [null](#null) item
that a unique column reads prints there as an empty text, so it too fills one row at most.

For each column drawn again, the run keeps a 64-bit hash of each value printed. That takes at
most 32 bytes a row for each such column, so at most 320 MB for ten million rows of one. A dealt
column keeps only its list.

The values differ within one template's rows in one run. That holds under `--repeat`, for each
of a run's [linked templates](#linked-templates) on its own, in the library's `Write` and
`FakeRows`, and in the `repeat` of the Python and npm packages. The bytes stay the same on any
number of CPUs. Two runs may print the same value, and `unique` doesn't keep them apart. Where a
second run loads into the same table, make the column from a counter that starts at an offset,
as [Load into a database](#load-into-a-database) shows. Such a column needs no `unique`.

#### Joined parts

A column that reads one drawn part, such as one table column or one choice, is counted by the
texts it prints. A street name that several places share counts once. A column that joins several
drawn parts, as `{first}{last}` does, is counted by the ways to draw them, and two ways may print
one text: `ann` and `abo` join to the text that `anna` and `bo` do. A column that
reads a category made of several drawn parts, such as `{/sv_SE.email}`, joins them too. The load doesn't look for such
texts, so a long run may stop at a row that finds no new value. The load warns about each such column
that is drawn again, however short the run:

```text
fejkdata: warning: column "login" is unique and joins several drawn parts, which may join to one text in two rows, so a run of many rows may stop before its last; if one does, ask for fewer rows, or add {seq()} to the column's format, which makes every value new
```

The CLI writes the warning to stderr, and it doesn't change the exit code. In Go, the call returns it in its
[list of warnings](#library). In the npm and Python packages it is in the result's `warnings`.
A column with a `{seq()}` in its own `format` gets no warning, and neither does a dealt one.
A run whose output is text doesn't warn either, since text may repeat a unique column's value.

A column of one part is counted by the ways to draw it too where it prints too much text to
compare: more than about 750,000 texts of ten letters, or fewer longer ones. A run of two rows or
more then warns that the column prints more text than the load compares. Go's `FakeRows` and the npm
package's `records` of a single template don't give that warning.

One case stops with no warning. Where a dataset entry has a `per`, a choice in a unique column may read the
parent's row, as `["a", "{/dataset.shops.code}"]` does. The load doesn't compare such an item with the others.

### Table

A table is a category whose rows come from a TSV beside its JSON file: the header
names the columns, each line below it is one row, and the format renders the row
drawn. Save `mydata/country.tsv` and `mydata/country.json`:

```tsv
alpha2	name	population
DK	Denmark	5900000
NO	Norway	5500000
SE	Sweden	10500000
```

```json
{ "format": "{name} ({alpha2})", "rows": "country.tsv", "key": "alpha2", "name": "name", "weight": "population" }
```

```sh
echo '{/country}' | fejkdata -d ./mydata                  # Sweden (SE), about half the time
echo '{/country.alpha2}' | fejkdata -d ./mydata           # NO
echo '{/country[SE]}' | fejkdata -d ./mydata              # Sweden (SE)
echo '{/country[Norway].alpha2}' | fejkdata -d ./mydata   # NO
echo '{/country}' | fejkdata -d ./mydata --format csv     # alpha2,name,population  →  SE,Sweden,10500000
```

`rows` names the TSV beside the category file; `key` names the column a path
selects a row by, `name` a column it also selects by, `weight` a column of numbers
of 0 or more that skews the draw, and `parent` the table a column links to
([Linked tables](#linked-tables)). The format's `{tokens}` read the columns, and the
columns are the [record](#records)'s columns, so `--format csv` writes the rows and
`--list` shows `country.alpha2`. A cell is a string node: `1{digits(2)} {digits(2)}`
in a cell draws digits and `{/misc.uuid}` reads a reference, while `{name}` in a cell
is refused, since a cell has no sibling. Each cell may select its own row of another
table, `{/misc.currency[SEK].symbol}` on one row and `{/misc.currency[EUR].symbol}`
on the next, since only one row renders. `New` proves the header, the options and every
cell token, and refuses:

- a JSON member other than `format`, `rows`, `key`, `name`, `weight` and `parent`, which
  could be meant as a field or as an option a table does not take;
- a key cell that is empty or repeats;
- a weight that is negative, not a number, or too close to `0` to tell from it;
- every weight `0`, across the table or inside one parent row;
- a key or name holding `[`, `]`, `{`, `}`, `"` or `|`, which a selector cannot spell.

`New` maps the keys, and a name or parent column is mapped on the first draw that selects
by name or descends through the table. A `name` needs a `key`, since a name naming several rows is reported by
their keys, or a `parent`, inside whose row a name names one row, so `first-name[Kim]`
is settled by the `sex` selected before it and a name repeating inside one parent row
is refused; a name spelling another row's key is refused, since the key would
select first and the name never. A table's options are its own, so a column may be named
`name`, as one usually is.

### Row selection

`[key]` or `[name]` after a table's name selects one row: `misc.territory[SE]` and
`misc.territory[Sweden]` name one row, and `misc.territory[SE].capital` reads its column.
A name naming several rows is an error listing their keys, unless a row selected
before it settles which ([Linked tables](#linked-tables)). A selector is part of the path, so it works
wherever a path does: `Fake`, `FakeRecord`, a `{/misc.territory[SE].capital}` reference
and a struct tag. A dot inside the brackets belongs to the key or name, so
`city[St. Louis]` selects it.

### Linked tables

A table's `parent` names a column and, by the same name, the table beside it that the
column links to by key. Save `mydata/city.tsv` and `mydata/city.json` beside the
`country` table above:

```tsv
name	country	population
Copenhagen	DK	660000
Göteborg	SE	600000
Oslo	NO	710000
Stockholm	SE	990000
```

```json
{ "format": "{name}", "rows": "city.tsv", "key": "name", "parent": "country", "weight": "population" }
```

```sh
echo '{/country[SE].city}' | fejkdata -d ./mydata    # Stockholm or Göteborg
echo '{/country.city.name}' | fejkdata -d ./mydata   # a country drawn, then a city inside it
echo '{/city[Oslo].country}' | fejkdata -d ./mydata  # NO — the link column's cell
echo '{/city as c}{c.name}, {c..country.name}' | fejkdata -d ./mydata   # Oslo, Norway — one city and its country
```

A path descends from a row to a linked table by name, at any depth, and `--list`
advertises each direct step. One path reads one chain of rows: `country.city.name` draws a
country by its weights, then a city inside it by theirs. Two paths are two draws, so
`{/city.name}, {/country.name}` may name a city and another country. The reads of one
[name](#names) agree instead, and the table it binds decides whose weights govern:
`{/city as c}` draws a city by city weight and `{c..country.name}` is its country, while
`{/country as k}` draws a country by country weight and `{k.city.name}` a city inside it.
A name keeps every row its reads draw, so `{k.city.name}` and `{k.city.population}` describe
one city, and `{k.name}` its country.

`New` refuses a link cell that is no key of the parent, a parent row no child links to, a
chain of parents that closes, and a table named like a column of any table above it.

### Step up

`..` after a row steps up to the row its link column names. Name the parent table right
after the `..`:

```sh
echo '{/city[Oslo]..country.name}' | fejkdata -d ./mydata       # Norway
echo '{/city..country}' | fejkdata -d ./mydata                  # a city drawn, then its country: Sweden (SE)
echo '{/city[Göteborg]..country.city}' | fejkdata -d ./mydata   # Stockholm or Göteborg, drawn afresh
echo '{/city as c}{c}, {c..country.name}' | fejkdata -d ./mydata  # Oslo, Norway
```

It steps up from a selected row, a drawn row or a [name](#names) bound to a row, one
level per `..`: `geo.SE.locality..municipality..region.name`. `.country` after a row
still reads the link column's cell, `NO`.

After a `..`, `.` steps down again and draws afresh inside the row stepped up to, so
`city[Göteborg]..country.city` may draw Göteborg again. Under a name, the paths stepping
down from one `..` read one draw: `{c..country.city.name}` and
`{c..country.city.population}` describe one city.

A `..` that names anything but the parent table is an error naming the parent. A selector
after a `..` is an error naming the table to select from, since it could name a row outside
the one stepped up to. `--list` advertises no path with a `..`. At the start of a
reference, `..` is the folder above ([References](#references)).

### Options and fields

`format`, `columns`, `weight`, `repeat`, `separator`, `output`, `datatype`, `hidden` and `unique` are the only options, and
`let`, the old name of `hidden`, is refused; **any other key is a field** (see [Decisions](docs/decisions.md#options-and-fields-share-one-namespace)), and `rows` makes a category
a [table](#table), so no template carries a field of that name. `hidden` holds fields that write
no [column](#hidden). A [name](#names) shares the namespace too.

The template being run holds one more: its `dataset` lists the
[linked templates](#linked-templates) of one run, so a field of that template can't be named
`dataset`. An entry of a dataset reads `per` beside its `repeat`, so no entry holds a field
named `per`. In a category both are fields.

### Functions

A `{name(args)}` token calls a builtin. `New` checks its arguments, so a bad count, range,
country or expression fails fast. An integer may carry a sign or leading zeros (`+5` and `05`
are `5`). A count of `0` doesn't render anything, except in `luhn(n)`, which refuses it. Bounds are
finite. A render is built whole in memory, so `New` refuses a length above 1048576 or more
than 1024 decimal places: one call may not ask for gigabytes. `luhn(n)` shares the 1048576
cap. Every builtin draws only from the seed, and a
time-based id takes its timestamp from the rng, not the clock. A builtin also receives the output its template has rendered so far, which `{fnr(x)}` uses to complete a number from the digits before it. `born` and a `date` bound relative to `today` also read the date, as their rows below say. The same seed and date repeat the output.

| Function | Kind | Renders |
|----------|------|---------|
| `{aba()}` | derivation | ABA routing number check digit over the last 8 digits emitted, weighted 3, 7, 1, 3, 7, 1, 3, 7 from the first; fewer than 8 digits read as if zeros came first |
| `{adddays(d,n)}`, `{adddays(d,n,'layout')}` | computation | the date `d` reads plus `n` days, an integer, field, path or name, negative for earlier; the time of day stays, and the layout is `d`'s unless given ([Date offsets](#date-offsets)) |
| `{amka(x,d)}` | derivation | a Greek AMKA, 11 digits: the date that `d` reads, written `YYYYMMDD`, as `DDMMYY`; three digits it picks; a tenth digit it picks, odd if `x` is `1`, a man, and even if `x` is `2`, a woman; and the Luhn check digit. A template loads only where `x` always prints `1` or `2`, and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number ([Greek AMKA](docs/locales/el_GR.md)) |
| `{ascii(x)}` | transform | the value of `x` folded to ASCII ([Transforms](#transforms)) |
| `{asmenskodas(x,d)}` | derivation | a Lithuanian asmens kodas, 11 digits: the digit for the sex that `x` reads, `1` for a man or `2` for a woman, raised by 2 for each century after the 1800s; the date that `d` reads, written `YYYYMMDD`, as `YYMMDD`; a serial number from 001 to 999 it picks; and the check digit. A template loads only where `x` always prints `1` or `2`, and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no code ([Lithuanian personal codes](docs/locales/lt_LT.md)) |
| `{base64(n)}` | sample | `n` random bytes, base64 |
| `{bgmod11(x)}` | derivation | a random digit, then the check digit, that complete the digits emitted so far in this expansion to a number Bankgirot's 11-modul accepts: its digits, weighted 1 to 10 from the right and then 1 again, sum to a multiple of 11; the literal digits `x` count as coming first and are not printed (`0` for none) |
| `{born(min,max,'layout')}` | sample | a second in the calendar years in which someone turns `min` to `max`, both included, counted from the year of `WithToday` or `--today`, and never after that date; the layout as in `date` |
| `{calc(expr)}`, `{calc(expr,dp)}` | computation | an arithmetic expression over sibling fields and names ([Computation](#computation)) |
| `{cnp(x,d)}` | derivation | a Romanian CNP, 13 digits: `1` for a man and `2` for a woman born in the 1900s, `3` and `4` in the 1800s, `5` and `6` in the 2000s; the date that `d` reads, written `YYYYMMDD`, as `YYMMDD`; a county code and a serial number it picks; and the check digit. A template loads only where `x` always prints `1`, a man, or `2`, a woman, and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number ([Romanian CNP](docs/locales/ro_RO.md)) |
| `{codicefiscale(x,d)}` | derivation | an Italian codice fiscale, 16 characters: six consonants it picks; the date that `d` reads, written `YYYYMMDD`, as the year's two digits, the month's letter, one of `ABCDEHLMPRST` for January to December, and the day, plus 40 where `x` reads `2`, a woman; a comune's code it picks, a letter from `A` to `I`, `L` or `M` and three digits up to `M438`; and the check letter. A template loads only where `x` always prints `1` or `2`, and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no code ([Italian codice fiscale](docs/locales/it_IT.md)) |
| `{cpr(x)}` | derivation | completes a Danish CPR number after the last six digits emitted, its date, with a seventh digit that the CPR office's table of century digits allows for the year, an eighth and a ninth digit it picks, and the check digit, whose parity is that of the digit `x` reads; the year is the latest one not after today that bears the year digits; a year outside 1858 to 2057 doesn't render anything, and a template loads only where what comes before the call is a date written `DDMMYY`, as fixed text such as `280568`, a `{born(min,max,'020106')}` or `{date(from,to,'020106')}` call or a field whose format is one of these, with at most fixed text without a digit between it and the call, and where `x` always prints one digit, as a fixed digit or `{int(0,9)}` does |
| `{cusip()}` | derivation | CUSIP check digit over the last 8 digits, capital letters, `*`, `@` and `#` emitted, valued `0` to `9`, `A` 10 to `Z` 35, `*` 36, `@` 37 and `#` 38: the last value and every second one before it is doubled, and the digits of the values are summed |
| `{date(from,to,'layout')}` | sample | a second between two days, both included, each `YYYY-MM-DD`, or both `today` with a day count added or taken away, as `today-30` or `today+14`, from `WithToday` or `--today` ([Dates around today](#dates-around-today)), in a quoted Go layout: `'2006-01-02'`, `'January 2, 2006'`, `'060102'`, `'2006-01-02T15:04:05Z'` |
| `{digits(n)}` | sample | `n` digits 0–9 |
| `{dni()}` | derivation | the check letter of a Spanish DNI over the last 8 digits emitted: the letter at their remainder modulo 23 in `TRWAGMYFPDXBNJZSQVHLCKE`; fewer than 8 digits read as if zeros came first (see [Spanish DNI](docs/locales/es_ES.md#spanish-dni)) |
| `{ean()}` | derivation | EAN-13 / UPC-A / ISBN-13 / GTIN check digit |
| `{egn(x,d)}` | derivation | a Bulgarian EGN, 10 digits: the date that `d` reads, written `YYYYMMDD`, as `YYMMDD`, its month raised by 20 for the 1800s and by 40 for the 2000s; two digits it picks; a ninth digit it picks, even if `x` is `1`, a man, and odd if `x` is `2`, a woman; and the check digit. A template loads only where `x` always prints `1` or `2`, and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number ([Bulgarian EGN](docs/locales/bg_BG.md)) |
| `{emso(x,d)}` | derivation | a Slovenian EMŠO, 13 digits: the date that `d` reads, written `YYYYMMDD`, as `DDMM` and the last three digits of the year; the register `50`; a serial it picks, `000` to `499` if `x` reads `1` and `500` to `999` if `2`; and the check digit. A template loads only where `x` always prints `1`, a man, or `2`, a woman, and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number ([Slovenian EMŠO](docs/locales/sl_SI.md#slovenian-emšo)) |
| `{float(min,max,dp)}` | sample | number in `[min, max]` with `dp` decimals |
| `{fnr(x)}` | derivation | completes a Norwegian fødselsnummer after the last seven digits emitted, its date and first individ digit, with a second individ digit it picks, the third that `x` reads, and the two check digits; a template loads only where the text before the call always holds seven digits, written as fixed text, `{digits(n)}` or `{int(min,max)}`, in the template or in the fields that text reads, and where `x` always prints one digit, as a fixed digit or `{int(0,9)}` does |
| `{hetu(x)}`, `{hetu(x,'issued')}` | derivation | completes a Finnish henkilötunnus after the last six digits emitted, its date, with the century sign DVV gives the year, an individual number from 900 to 999 of the parity of the digit `x` reads, and the control character; `{hetu(x,'issued')}` takes the individual number from 002 to 899, which DVV issues; the year is the latest one not after today that bears the year digits; a year outside 1800 to 2099 doesn't render anything, and a template loads only where what comes before the call is a date written `DDMMYY`, as fixed text such as `280568`, a `{born(min,max,'020106')}` or `{date(from,to,'020106')}` call or a field whose format is one of these, with at most fixed text without a digit between it and the call, and where `x` always prints one digit, as a fixed digit or `{int(0,9)}` does |
| `{hex(n)}` | sample | `n` lowercase hex digits |
| `{iban(CC)}` | sample | mod-97-valid IBAN for BE, DE, DK, ES, FI, NO or SE, which a real account may hold, with the account check digits of BE, ES, FI and NO and a listed bank's IBAN ID in SE (see [Credit cards and IBANs](docs/locales/misc.md#credit-cards-ibans-and-bics)); `misc.iban-test` draws published test IBANs |
| `{identitycardnumber(x,d)}` | derivation | a Maltese identity card number, 7 digits and a letter: five digits of a birth registration number it picks, from 00001 to 99999; the last two digits of the year of the date that `d` reads, written `YYYYMMDD`; and the letter for the island `x` reads, `Malta` or `Gozo`, and for that year's century. A template loads only where `x` always prints `Malta` or `Gozo`, and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number ([Maltese identity card numbers](docs/locales/mt_MT.md#maltese-identity-card-numbers)) |
| `{int(min,max)}` | sample | uniform integer in `[min, max]` |
| `{isikukood(x,d)}` | derivation | an Estonian isikukood, 11 digits: the digit for the sex that `x` reads, `1` for a man or `2` for a woman, raised by 2 for each century after the 1800s; the date that `d` reads, written `YYYYMMDD`, as `YYMMDD`; a serial number from 001 to 999 it picks; and the check digit. A template loads only where `x` always prints `1` or `2`, and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no code ([Estonian personal codes](docs/locales/et_EE.md)) |
| `{isin()}` | derivation | ISIN check digit: Luhn over the last 11 digits and capital letters emitted, each letter written as its two-digit value, `A` 10 to `Z` 35 |
| `{kennitala(d)}` | derivation | an Icelandic kennitala, 10 digits: the date that `d` reads, written `YYYYMMDD`, as `DDMMYY`; `14` or `15`, the digits Registers Iceland's synthetic series has there; the check digit; and `8` for the 1800s, `9` for the 1900s or `0` for the 2000s. A template loads only where `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no code, and python-stdnum refuses a final `8` ([Icelandic kennitölur](docs/locales/is_IS.md)) |
| `{lower(n)}` | sample | `n` letters a–z |
| `{lowercase(x)}` | transform | the value of `x` in lower case ([Transforms](#transforms)) |
| `{luhn()}`, `{luhn(n)}` | derivation | Luhn check digit over the digits emitted so far in this expansion, or over the last `n` digits of them |
| `{mod11()}` | derivation | weighted mod-11 check char (weights 2–7 from the right); `X` for 10 |
| `{nanoid(n)}` | sample | URL-safe Nano ID, `n` chars |
| `{nationalidentificationnumber(d)}` | derivation | a Luxembourg national identification number, 13 digits: the date that `d` reads, written `YYYYMMDD`; a serial number from 000 to 999 it picks; and the Luhn and the Verhoeff check digit, each over the first 11 digits. A template loads only where `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number ([Luxembourg national identification numbers](docs/locales/fr_LU.md)) |
| `{nationalregisternumber(x,d)}` | derivation | a Belgian national register number, 11 digits: the date that `d` reads, written `YYYYMMDD`, as `YYMMDD`; a serial number it picks, odd and from 001 to 997 where `x` reads `1`, even and from 002 to 998 where it reads `2`; and the two check digits, 97 minus the remainder of the first nine digits divided by 97, where 2,000,000,000 is added to those digits first for a `d` from 2000 on. The number holds no century, so a `d` in the 1800s prints the digits of the 1900s. A template loads only where `x` always prints 1 or 2 and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number ([Belgian national register numbers](docs/locales/nl_BE.md)) |
| `{nif()}` | derivation | the check digit of a Portuguese NIF over the last 8 digits emitted, weighted 9 down to 2 (see [Portuguese tax numbers](docs/locales/pt_PT.md#portuguese-tax-numbers)); fewer than 8 digits read as if zeros came first |
| `{nir()}` | derivation | the key of a French NIR: two digits, 97 less the remainder, divided by 97, of the last 13 letters and digits emitted, where the sixth and seventh may be `2A` or `2B`, counted as 19 or 18; a template loads only where the text before the call always ends in such 13, all digits but for that `2A` or `2B`, written as fixed text, `{digits(n)}`, `{int(min,max)}` from 0 up between numbers of one length, or a `{born(min,max,'layout')}` or `{date(from,to,'layout')}` whose layout holds only `2006`, `06`, `01`, `02` and punctuation, in the template or in the fields that text reads |
| `{oib()}` | sample | a Croatian OIB: ten digits and the control digit of ISO 7064 MOD 11,10 (see [Croatian OIB](docs/locales/hr_HR.md#croatian-oib)) |
| `{personalidentificationnumber(x,d)}` | derivation | a Hungarian personal identification number, 11 digits: `1` for a man or `2` for a woman born in the 1900s, `3` or `4` for the 1800s or the 2000s, by `x`, which is `1` or `2`; the date that `d` reads, written `YYYYMMDD`, as `YYMMDD`; three digits it picks; and the check digit. A template loads only where `x` always prints `1` or `2`, and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number ([Hungarian personal identification number](docs/locales/hu_HU.md)) |
| `{personaskods(d)}` | derivation | a Latvian personas kods, 11 digits: for a `d` before 1 July 2017, written `YYYYMMDD`, the date as `DDMMYY`, `0`, `1` or `2` for the 1800s, 1900s or 2000s, a serial number from 000 to 999 it picks, and the check digit; for a `d` of 1 July 2017 or later, `32`, eight digits it picks and the check digit. A template loads only where `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no code ([Latvian personal codes](docs/locales/lv_LV.md)) |
| `{pesel(x,d)}` | derivation | a Polish PESEL, 11 digits: the date that `d` reads, written `YYYYMMDD`, as `YYMMDD`, its month raised by 80 for the 1800s and by 20 for the 2000s; three digits it picks; a tenth digit it picks, odd if `x` is `1`, a man, and even if `x` is `2`, a woman; and the check digit. A template loads only where `x` always prints `1` or `2`, and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number ([Polish PESEL](docs/locales/pl_PL.md)) |
| `{ppsnumber()}` | sample | an Irish PPS number: seven digits, a check letter and the letter `A` ([Irish PPS number](docs/locales/en_IE.md)) |
| `{ptal(x,d)}` | derivation | a Faroese P-tal, written `DDMMYY-SSC`: the date that `d` reads, written `YYYYMMDD`, as `DDMMYY`; a serial `SS` it picks, from `00` to `49` for the 1900s and from `50` to `99` for the 1800s and 2000s; and a check digit, odd if `x` is `1`, a man, and even if `x` is `2`, a woman. A template loads only where `x` always prints `1` or `2`, and `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number ([Faroese P-tal](docs/locales/fo_FO.md)) |
| `{reword(text,words)}` | transform | each word of `text` replaced by one drawn from `words` ([Transforms](#transforms)) |
| `{rodnecislo(x,d)}` | derivation | a Czech or Slovak rodné číslo: the date that `d` reads, written `YYYYMMDD`, as `YYMMDD`, its month raised by 50 if `x` is `2`, a woman; a slash; three digits it picks; and, for a day from 1954, a check digit, the first nine digits modulo 11. A template loads only where `x` always prints `1` or `2`, and `d` is a fixed day of 1880 to 2053, a `date` call within those years or counted from today, or a `born` call, each written `YYYYMMDD`; a day counted from today that falls outside them prints no number (see [Czech](docs/locales/cs_CZ.md) and [Slovak rodné číslo](docs/locales/sk_SK.md)) |
| `{seq()}`, `{seq(name)}` | counter | next integer from 1 in this generator; `name` selects an independent counter |
| `{slugify(x)}` | transform | the value of `x` folded to ASCII, lower-cased and joined by `-` ([Transforms](#transforms)) |
| `{socialinsurancenumber(d)}` | derivation | an Austrian social insurance number, 10 digits: a serial number from 100 to 999 it picks, the check digit, and the date that `d` reads, written `YYYYMMDD`, as `DDMMYY`. A template loads only where `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`; where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number ([Austrian social insurance numbers](docs/locales/de_AT.md)) |
| `{steuerid()}` | sample | a German Steueridentifikationsnummer of ELSTER's test series, with a leading zero (see [Steuer-ID](docs/locales/de_DE.md#steuer-id)) |
| `{tick(start,step,jitter,'layout')}` | counter | a time that steps with each render: `start` plus `step` seconds per render and 0 to `jitter` seconds, below `step`, so renders ascend ([Time steps](#time-steps)) |
| `{time('layout')}` | sample | a second within a day: `'15:04'`, `'3:04 PM'` |
| `{ulid()}` | sample | ULID, 26 Crockford base32 chars |
| `{upper(n)}` | sample | `n` letters A–Z |
| `{uppercase(x)}` | transform | the value of `x` in upper case ([Transforms](#transforms)) |
| `{uuid()}` | sample | UUID v7 (`misc.uuid` ships v4 as data) |
| `{vin(WMI)}` | sample | a 17-character VIN that starts with the three characters `WMI`, then five random ones, the check character, a model year code, a plant character and six digits of serial. The check character is the weighted sum of the other 16 values, modulo 11, written `X` for 10. A VIN under a real `WMI` may be a real vehicle's |

A derivation reads what is to its left, so place it after its payload; the
buffer is per expansion, so a nested template keeps fixed parts out of the sum. A
Swedish personnummer is a Luhn checksum over the nine digits before it, six of
them a birthdate:

```json
{ "format": "{born(0,99,'060102')}-{birth}{luhn()}", "birth": ["238", "239"] }
```

Renders e.g. `811218-2384`. `{luhn(9)}` leaves out what comes before the last nine digits, as a twelve-digit
personnummer's century stays out of its check digit: `{born(0,99,'20060102')}{birth}{luhn(9)}`. It is refused at
`New` where `n` is below 1 or above 1048576.

A layout is Go's: the reference time `Mon Jan 2
15:04:05 MST 2006` spelled as the output should look, quoted, since a layout may
carry the comma that separates arguments, with English names. In `date`, every second
between the two days is reachable, so a layout with a clock draws the time too, and
`from` may equal `to`, which is that one day. The instant is UTC, so a zone in the
layout prints `UTC` or `Z`.
The quotes delimit a layout outside a selector only, so `[O'Fallon]` in an
argument stays a name. A layout naming no field prints itself, `date` with a clock-only
layout prints the drawn instant's clock, and `date` over one day with no clock field prints
that day.
Rejected at `New`: a `date` bound that is no calendar date or `today` form, or after the other; an unquoted
or double-quoted layout, naming the single-quoted one; and `time` with a layout naming a
date field, naming `date`, since `time` draws no date.

`born` counts an age by the year of the date given to `WithToday` or `--today`, whether or not the
birthday has passed: with today at 2026-11-04, `born(18,64,'2006-01-02')` draws from 1962-01-01 to 2008-12-31,
and `born(0,17,'2006-01-02')` from 2009-01-01 to 2026-11-04. It is refused at `New` where an age is
negative, `min` is above `max` or `max` is above 999.

`{seq()}` spans `Fake`
calls and `repeat`, resets with a new generator, and is the natural primary key for
the SQL example above; give each record its own counter, `{seq(orders)}`, where one
generator fills several.

### Date offsets

`{adddays(d,n)}` prints the date `d` plus `n` days, so a fixture's end falls a drawn number of
days after its start. Read `d` through a [name](#names): the name keeps one draw, so the start
printed and the end computed from it share one date:

```json
{ "format": "{start as s}{len as n}{s},{n},{adddays(s,n)}", "start": "{date(2026-01-01,2026-12-31,'2006-01-02')}", "len": "{int(1,30)}" }
```

Renders e.g. `2026-03-28,5,2026-04-02`. A third argument prints the result in another layout:
`{adddays(s,-1,'January 2, 2006')}` prints the day before `s` as `March 27, 2026`.

Refused at `New`: a `d` that may render anything but a `date` or `born` call, such as
`"on {date(…)}"` or another `adddays`; a `d` whose calls print in more than one layout; a layout that
does not read back as the day it printed, such as `'01-02'` with no year or `'060102'` with a
two-digit one; an `n` that is not always a whole number; and an offset beyond a million days
either way.

### Dates around today

A `date` bound is a `YYYY-MM-DD` day, or `today` with a day count added or taken away, as `today-30`
and `today+14`. `today` is the date the caller gives, `WithToday` or `--today`, and both bounds take
one form. A due date between a month ago and a fortnight ahead stays current as the days pass:

```json
{ "format": "{date(today-30,today+14,'2006-01-02')}" }
```

Renders e.g. `2026-11-03` on 2026-11-12. A day and a relative bound in one call, a `from` after `to`
and an offset beyond a million days either way are refused at `New`. A bound stops at year 0000
or 9999.

### Time steps

`{tick(start,step,jitter,'layout')}` prints a time that steps with each render of the call, so one
per record in a `--repeat` run. Render n is `start` plus n−1 times `step` seconds, plus 0 to `jitter`
seconds drawn from the seed. `start` is a `YYYY-MM-DD` day, read as its midnight in UTC, or a UTC timestamp such as
`2026-01-01T00:00:00Z`. Renders ascend in time, `step` minus `jitter` to `step` plus `jitter` seconds apart:

```json
{ "format": "{seq()} {tick(2026-01-01T00:00:00Z,30,5,'2006-01-02T15:04:05Z')}" }
```

Renders e.g. `1 2026-01-01T00:00:03Z`, `2 2026-01-01T00:00:31Z` and `3 2026-01-01T00:01:02Z`.

Calls with the same four arguments step one counter, so the second of two such calls in a record
prints the next render's time; calls with other arguments count apart. To print one instant twice,
bind it from a field:

```json
{ "format": "{t as when}{when} {when}", "t": "{tick(2026-01-01,60,0,'15:04')}" }
```

A `jitter` of `step` or more could swap two renders, so it is refused at `New`, as is a `step`
outside 1 to 86400 seconds.

### Computation

`{calc(expr)}` evaluates `+ - * /`, parentheses and unary minus over number
literals, sibling fields and [names](#names), each rendered then read as a number;
a second argument rounds to that many decimals. A hyphen is always subtraction, so a
hyphenated field or name can't be an operand.

A calc computes from the values its format shows where both read one [name](#names):

```json
{ "format": "{net as n}{qty as q}{n} x {q} = {calc(n * q, 2)}", "net": ["19.99", "5.00"], "qty": ["3", "7"] }
```

Renders e.g. `19.99 x 3 = 59.97`.

A result that rounds to zero prints unsigned — `0`, `0.00` — as `{float()}`'s does. An
operand that is never a number is rejected at load: `"abc"`, `"NaN"`, `"Inf"`, or a read
whose every value is such fixed text. So is a divisor that is always zero, as in `1/0` or
a read whose every value is the fixed text `0`; a divisor that varies, as in `a/(b*c)` with
`c` varying, loads. An operand that is sometimes not a number yields `NaN`, and a divisor
that is sometimes zero `Inf`: both print rather than fail, except in a
[typed column](#datatype), which must prove neither happens.

### Transforms

`{lowercase(x)}`, `{uppercase(x)}`, `{ascii(x)}` and `{slugify(x)}` rewrite the value of `x` — a
field, a path, a `..path` or a [name](#names) — and nest. `ascii` folds the Latin letters of the default table of
ruby-i18n, Rails' translation library: Latin-1's and most of Latin Extended-A's (`Åsa Öberg` → `Asa Oberg`, `Wałęsa` → `Walesa`). It
also folds letters that table lacks: the Vietnamese ones (`Nguyễn` → `Nguyen`, `Đặng` → `Dang`), `ǎ`, `ǧ`, `ș` and `ț`. It folds the Bulgarian alphabet letter by letter, by Bulgaria's 2009 Law on Transliteration (`Желязков` → `Zhelyazkov`). It folds the Greek alphabet letter by letter, by ELOT 743 but with `υ` always `u` (`Γεωργίου` → `Georgiou`). It drops any other non-ASCII rune, such as the `日` of `日本`. `slugify` folds as `ascii` does, except that it changes a non-ASCII rune `ascii` would drop
to `-`. It then lowercases, changes each run of characters outside `a` to `z` and `0` to `9`
to one `-`, and trims `-` from both ends: `Anna Lena` → `anna-lena`, `Åsa Öberg` →
`asa-oberg`, `O'Brien` → `o-brien`, `日本` → the empty string. Two non-empty slugs joined by
`.` make a valid email local part, the part before the `@`, even from a compound name such as
`von Walden`. An email matches the name beside it where both read one name:

```json
{ "format": "{person as p}{p.first} {p.last} <{slugify(p.first)}.{slugify(p.last)}@example.com>",
  "person": [
    { "format": "{first} {last}", "first": "Åsa", "last": "Öberg" },
    { "format": "{first} {last}", "first": "Bo", "last": "Ek" }
  ] }
```

Renders `Åsa Öberg <asa.oberg@example.com>` or `Bo Ek <bo.ek@example.com>`, never
a mix.

A word is a run of letters. `{reword(text,words)}` replaces each word of `text` with one drawn
from the path `words`, such as `/en_US.word`: a word of the same length, or else of the nearest
length `words` holds, the shorter on a tie. The fake takes the case of the replaced word's letter at
each position, or of its last letter beyond it. Digits, punctuation and every other character stay,
so `PROJ-123` keeps its digits:

```json
{ "format": "{reword(text, /en_US.word)}", "text": "Ping Anna: PROJ-123 is done, ANNA." }
```

Renders e.g. `Wolf Dirt: KNOT-123 at lazy, DIRT.` The fakes are random words, not a paraphrase.
Digits stay, so replace each phone number or personnummer in `text` yourself first, as
[Replacing real data with fakes](#replacing-real-data-with-fakes) shows. A word reads as one fake,
whatever its case, in every call of a render that reads the same list as `words`; a record renders
each row anew. A URL's scheme and host are words too, so to keep them, pass only the rest as
`text`. The field holding the original is a [format string](#format-string), so write each `{` and `}` in it as `{{` and `}}`.
`words` is a path, never a name, and must render only fixed text, as a [filter](#filters)'s path
must. It draws by weight among its values made of letters alone, and fails to load where it has
none. Neither argument may be a call, and no transform takes one, so `reword` doesn't nest.

### References

A reference renders a node from elsewhere in the data — the path `Fake` takes,
across every loaded source — so one category borrows another. The sigil says
where the path starts, as in a filesystem: `{/en_US.person}` from the data root,
`{.username}` from the folder this file sits in, `{..username}` from the folder
above. `sv_SE.email` can therefore read its own locale's `username`
without naming `sv_SE`:

```json
"Hej, {/en_US.person}!"
```

Renders e.g. `Hej, Pat Smith!`. Each reference draws afresh ([Format string](#format-string)),
so `{.person.first} {.person.last}` may name two people. Bind the person to a [name](#names) to read one: `{.person as p}{p.first}
{p.last}`. Rejected at `New`: a path that is
unknown, names a folder, has no folder above, reads a field not every variant
of a choice carries, and a reference that leads back to its own value, directly,
mutually or through a chain.

### Names

`{x as n}` binds one pick of `x`, a reference, a sibling field or a path into one, to the name
`n` and doesn't print anything. `{n}` then
prints that pick, and `{n.path}` reads a path through it, so every read of `n` describes one
row:

```json
"{/misc.territory as t}{t.flag} {t}: capital {t.capital}, calling code +{t.calling-code}"
```

Renders e.g. `🇳🇴 Norway: capital Oslo, calling code +47`. A name keeps what each `{n.path}`
lands on and every level it passes, so `{n}` and `{n.path}` agree, and so does a
[transform](#transforms) of `n.path`. Everything else under the name draws as it would
anywhere: if `n`'s category has the format `{w}-{w}`, it draws `w` twice, and `{n.w}` beside
`{n}` may then be refused: see the list under "Refused at `New`". A sibling field is bound the same way, so
`{place as p}{p.postal-code} {p.locality}` reads one place ([Correlated fields](#correlated-fields)).

A name is a pick of its own: `{t.name}` and `{/misc.territory.name}` beside it are two draws,
and so are two names bound to one category.

A name is drawn on its first read, and lives in the category binding it: any field of the
category may read it, and a record's columns read one pick. Each render of the category picks
anew, and so does each bare reference to it. A name a `repeat` binds picks again on every
iteration, and one bound outside the repeat keeps its pick on every line. A name a choice's
item binds lives in that item, and picks anew each time the item is drawn. A category a
reference enters does not see the name; bind it in the category that reads it.

Refused at `New`, each error naming what to write instead:

- a name bound twice outside any `repeat`, twice in one `repeat`, or both inside a `repeat`
  and outside it;
- a name that is a field or an option;
- a binding of anything but a reference, or a field of the template binding it or a path into
  one;
- a read of a name inside the field it binds: `{x as n}` with `"x": "{n}"` makes the pick read
  itself, so read `n` outside `x`. A binding and a read of it in one field or struct tag is fine:
  `{/sv_SE.sex as s}{s.name}`;
- reading a name outside the choice item that binds it, since the other items leave it
  unbound;
- a path through a name that selects a row: `{r.municipality[0180]}` could mean municipality
  0180 whatever region `r` picked, or 0180 only where `r` picked the region holding it;
- `{n}` beside `{n.w}` where `n`'s category reads `w` twice and the two reads could see different
  draws: `{w}-{w}` where `w` isn't a constant, or `{w.a} {w.b}` where `w` is a choice or `{n.w}`
  reads it whole. `{w.a} {w.b}` beside `{n.w.z}` loads where `w` is a template, an object with a
  `format`, and so does `{w}-{w}` beside `{n.w}` where `w` is a constant;
- `{n.w}` beside a read of `n` that reads `w` through a name of `n`'s category, where the two share
  a draw: `sv_SE.company`'s format is `{registered as r}{r}`, so
  `{/sv_SE.company as c}{c} {c.registered}` could print two companies. Drop `{c.registered}` to
  keep one pick, or write `{/sv_SE.company.registered}` for a second draw;
- `{n.path}` beside a read of `n` that renders a reference to `path`, or to a path above it, even
  through other references: a reference draws afresh, so `{c}` and `{c.ab.name}` can differ in
  `{/sv_SE.company as c}{c} {c.ab.name}`, where `sv_SE.company`'s items read `{.company.ab.name}`.
  Drop `{c.ab.name}`, or write `{/sv_SE.company.ab.name}` for a second draw. The same holds for a
  `path` that runs into a table linked to the one `n` binds: `{/region as r}{r} {r.municipality.name}`,
  where the table `region`'s format is `{/region.municipality.name}`. The same holds for a reference
  in a cell of the table `n` binds: `{/place as n}{n.tag} {n.zip}`, where a `tag` cell reads
  `{/place.zip}`. The same holds for a `path` that lands on a level above the reference's target, where that level's format reads the target:
  `{/region as r}{r} {r.municipality}`, where `municipality`'s format is `{name}`. A level whose
  format doesn't read the target is fine, and so is a reference to a constant, with no choice on
  the way;
- two reads of `n` where one reads a field from the pick and the other draws that field afresh:
  where `n`'s format is `{w.a}` and `w`'s is `{a}`, `{n}` reads `w.a` from the pick, but `{n.w}` draws
  its own `a`, so an `a` that isn't a constant could print two values. Read `{n.w.a}` in place of
  `{n.w}` to keep one draw, or write `{/cat.w}` for a second draw, where `n` binds `/cat`. A constant
  `a` is fine;
- a path through a name bound to a field holding a choice, where the path steps into an item and
  the field it lands on reads a name that item binds: `{r.legal}` where each item binds `w` and
  its `legal` reads `{w.legal}`. Bind `w` outside the choice, or read `{r}` whole;
- a binding in a table's format or cell.

### Filters

A `where` clause after a path, or after `{base64(n)}`, `{digits(n)}`, `{hex(n)}`, `{lower(n)}`,
`{nanoid(n)}`, `{ulid()}`, `{upper(n)}` or `{uuid()}`, draws only among the values that pass it:

```json
"{/en_US.word where length 5 and not containing 'x'}"
```

Renders e.g. `crane`. A clause holds one or more conditions, joined by `and`:

- `length 5`, or `length 4 to 6` with both ends included, counts a value's Unicode code points.
  A length may read a [name](#names), as in `{n as k}{/en_US.word where length k}`.
- `not 'cat', 'dog'` drops those values, each compared whole.
- `not containing 'cat'` drops every value holding `cat`, `concatenate` included.

Matching is case-sensitive. A quoted value can't hold an apostrophe. A path's values that pass keep
their [weights](#weight). A call's draw never retries: it draws each character evenly among those
that still lead to a value passing the clause, so the values that pass aren't equally likely. `as`
after a path's clause binds the filtered draw: `{/en_US.word where length 5 as w}{w} {uppercase(w)}`.

`not` and `not containing` may also read a name, unquoted, and take the string it holds in that
render:

```json
{ "format": "{code as c}{c} → {hex(4) where not containing c}", "code": ["7958", "beef"] }
```

Renders e.g. `7958 → 3fa0`: the hex never holds the code printed before it. To leave out each
member of a name bound by `unique`, list the members: `not containing m[1], m[2]`. `not
containing` skips an empty string, which every value holds.

Quoted strings are known at load, so only a string read from a name can leave no value to draw.
`else`, last in the clause, names the fallback that prints then: a quoted text, as in
`{w where not t else 'none'}`, or a name. Without `else`, a path prints an empty string, and a call
its default, a value of its own shape:

| Call | Prints |
| --- | --- |
| `{base64(n)}` | n zero bytes, encoded, as `AA==` for `{base64(1)}` |
| `{digits(n)}`, `{hex(n)}` and `{nanoid(n)}` | n zeros |
| `{lower(n)}` | n `a`s |
| `{ulid()}` | 26 zeros |
| `{upper(n)}` | n `A`s |
| `{uuid()}` | the Nil UUID, `00000000-0000-0000-0000-000000000000` |

The fallback and the default print unchecked, so a render never fails: the Nil UUID holds `0000`.
In a unique draw, the fallback prints in place of each member left without a value. A fallback,
or a path's empty string, is text, even where `else` names a number. So a [typed](#datatype)
column refuses a clause that may print one, whether the column reads the clause directly or
through `calc`, and so does a `length` reading a name that binds the clause, or a field holding it.

Refused at `New`:

- a clause no value passes, even at one length a name it reads may print;
- a path whose values are not fixed text, such as `/misc.uuid`, whose format calls `{hex(n)}`, a
  null, a repeat, or a format reading two fields, save a table's format reading only its own
  columns, as `misc.car`'s does;
- a path through a selector, a linked table or `..`;
- a clause on any other call, on `{a|b}`, or in a table's format or cell;
- `unique` on a call;
- `as` after a call's clause: put the call and its clause in a field, and bind the field;
- a clause on a name, which is drawn already: write it on the draw the name binds;
- a path after the name a clause binds, such as `{w.x}`: read `{w}` whole;
- a name bound by `unique`, read whole in `not` or `not containing`: list its members, as
  `not containing m[1], m[2]`;
- a field read unquoted in a clause: for one of its values, bind it first, as `{t as n}`, and
  read `n`; for every value, quote each, as `not containing '7958', 'beef'`;
- a clause reading the name its own token binds, directly or through the clauses of the names it
  reads, as `{w where not u as u}`: drawing the name would read itself.

### Unique draws

`unique N` after a path draws N different values in one pick. `joined ','` prints them as one
value, with `,` between each two:

```json
{ "format": "BYDAY={day unique 2 joined ','}", "day": ["MO", "TU", "WE", "TH", "FR"] }
```

Renders e.g. `BYDAY=TU,MO`, never `MO,MO`. `as` binds the pick to a name, and `{n[1]}` to `{n[N]}`
read its members, each as often as you like:

```json
"{/en_US.word where length 5 unique 3 as w}{w[1]}, {w[2]} and {w[3]}"
```

Renders e.g. `crane, shore and plume`. With `joined` before `as`, `{n}` reads the members joined.
`unique` comes after a [`where`](#filters) clause and before `as`, and draws among the values that
pass it.

Different means different values, whatever they print: two rows that both print `cat` may both be
drawn. Each value of a nested choice is a member of its own, so `/en_US.word`, a choice of four parts
of speech, draws different words. Each member is drawn by its [weight](#weight) among the values not
drawn yet, so a value of weight `0` never is.

Joined members are text: a column reading them is a string column, and `calc`, `adddays` and
`where length` refuse them. A single member, such as `{w[1]}`, is a value of the column it comes
from and keeps its type, so `calc(w[1]*2)` and `where length w[1]` read it.

Refused at `New`:

- more members than the path renders values of weight above `0`, or than pass its `where` clause,
  even at one length a name it reads may print;
- `unique N` with neither `joined` nor `as`;
- `{n}` on a name bound without `joined`, a member outside `[1]` to `[N]`, and a path after the
  name, such as `{n[1].x}`;
- `unique` on a name, which is drawn already: write it on the draw the name binds;
- everything a [filter](#filters) refuses.

### Correlated fields

`{name.field}` reads a path into a sibling. Several tokens read one draw of it through a
[name](#names): bind the sibling, and every read of
the name reads that one row — a locality and the postal code that really covers it:

```json
{ "format": "{place as p}{street} {int(1,99)}\n{p.postal-code} {p.locality}",
  "street": ["Kungsgatan", "Storgatan"],
  "place": [
    { "format": "{locality}", "locality": "Stockholm", "postal-code": "1{digits(2)} {digits(2)}", "weight": 975 },
    { "format": "{locality}", "locality": "Tranås",    "postal-code": "573 {digits(2)}", "weight": 18 }
  ] }
```

Renders e.g. `Kungsgatan 35` / `176 99 Stockholm`, never a Stockholm code beside
Tranås; each row's `weight` says how often it appears. `{p.geo.town.name}
{p.geo.town.zip}` share the town too, as a name keeps every level its reads pass. Every variant of a choice
on the path must carry the rest of it, so a row missing a field is named at load:

```text
token {p.postal-code}: not every variant of this 2-way choice carries "postal-code"; all carry [locality]
```

The sub-fields stay addressable — `Fake("address.place.locality")` renders, and
`List` advertises it. A path may not read into a level carrying a `repeat`, and `List`
advertises no such path; read that level whole.

### Ratios and rules

A ratio is a [weight](#weight). Eighty percent `active` and twenty percent `inactive`:

```json
[
  { "format": "active", "weight": 80 },
  { "format": "inactive", "weight": 20 }
]
```

Weights are relative, not percentages: `4` and `1` give the same odds as `80` and `20`.

There is no `if`: a rule such as "if the country is `SE`, the currency is `SEK`" is data. Write the country
and its currency in one row, and bind the row to a [name](#names), as in
[Correlated fields](#correlated-fields):

```json
{ "format": "{row as r}{r.country} pays in {r.currency}",
  "row": [
    { "format": "{country}", "country": "SE", "currency": "SEK", "weight": 3 },
    { "format": "{country}", "country": "NO", "currency": "NOK", "weight": 2 },
    { "format": "{country}", "country": "DK", "currency": "DKK" }
  ] }
```

Renders `SE pays in SEK` three times in six, and never `SE pays in NOK`.

### Performance

After a category's first load, the target is about a microsecond per value (goal 8.2).

A source with an [index](#indexed-sources), as the shipped set has, doesn't load anything in `New`: a
category loads on the first `Fake`, `FakeRecord`, `FakeStruct` or template that reads
it, with every category it reads and its whole table family. Each file is parsed,
validated and weight-indexed once, bar a table's name and parent columns, which are
mapped on the first `Fake` that selects by name or descends through it. A `Fake` call then
costs about what its output costs: an unweighted pick is O(1) whatever the list's length,
a weighted one O(log n), and long formats, deep nesting and many tokens add cost in
proportion to the output.

## Versioning

Semver tags, `v0.1.0` first, on `main` save a patch CI cuts for an update to Go, a module
or GoReleaser, which sits on a branch cut from the release before it; one version covers
the shipped data, the library, the CLI, the Python package and the npm package.
[`CHANGELOG.md`](CHANGELOG.md) names what each release changed. A consumer's data, code and scripts keep working across a
patch, and from 1.0.0 across a minor too: a minor then only adds, and a major is the only
release that changes what exists. Two exceptions: any release, a patch too, may change what a seed draws; and before 1.0.0 a
patch built with a new Go minor may drop a system the binaries, packages and image run on,
such as an older macOS, and its changelog section names each one under Breaking. Before 1.0.0 a
minor may also make a change the table below calls major, as semver allows for `0.y.z`, and
its changelog section lists each one under Breaking. Where you
compare seeded output, install one exact version
(`go install github.com/larvit/fejkdata/cmd/fejkdata@vX.Y.Z`, the image
`larvit/fejkdata:X.Y.Z` or a release's binary; `go.mod` already pins one),
give a fixed `--today` or `WithToday` day, and regenerate seeded fixtures and expected values when you raise that version.

| Surface | Major | Minor |
|---------|-------|-------|
| Shipped data | remove or rename a path; change a category's format; remove a value, or change a weight or a repeat; add a reference from one shipped category into another; change a table's key, name, weight or parent column, or remove a row | a path outside a record's columns, a locale, a value in a list, a row |
| Records (a table is one) | remove, rename, retype, move or add a column; let a column be null | a record, as a new category |
| Data format | a fence: a spelling a load rejects that it accepted, in a category or a manifest; a template option, since it reserves a field name; change what a builtin returns for an input | a builtin |
| CLI | remove or rename a flag, or change its default; change what an exit code means; change the framing a `--format` writes (header, quoting, statement shape), the `--list` layout, or what an error names | a flag, a format |
| Library | change or remove an exported name; raise the lowest supported Go | an exported name, a `With…` option |
| npm package | remove or rename an export; change a declared type; drop a runtime; raise the lowest supported Node | an export |
| Data listing | remove or rename a key of `data-listing/paths.json` or a kind word | a key, a kind word |
| Data packages | rename or remove a package; move a category to another package; make a package read another it did not | a package |
| Supported systems | from 1.0.0, drop a system the binaries, packages or image run on | a system |

A patch changes no row of this table: performance, docs, an update to Go, a module or
GoReleaser, or a fix inside a promised behaviour
that adds or removes no value and changes no path, format or spelling.

An error's wording may improve in a minor; a change to the path, rejected spelling or
replacement it names is a major change.

`v1.0.0` is
cut once the shipped data is in its record shape and one full minor has shipped
with no breaking change. From `v2` the module path carries `/vN`, so fences ship
batched into as few majors as possible.

[`testdata/shipped_shape.txt`](testdata/shipped_shape.txt) pins every path, each
template category's format, the categories each category reads, each column's
datatype and nullability, each record's columns in the order it writes them, and each
table's key, name, weight and parent columns.
[`testdata/listing_shape.txt`](testdata/listing_shape.txt) pins the keys and kind words of
`data-listing/paths.json`. A pull request that changes either pin or `data/` adds its
`CHANGELOG.md` entry, which CI checks. A removed, renamed or retyped line is a major, and so is a moved column.

## Audience

App developers and their coding agents, writing tests and fixtures, in Go, in JavaScript
or TypeScript, in Python, and at a shell:

- a **bulk fixture author**, millions of rows into CSV or SQL
- a **Go test author**, filling a struct with `FakeStruct`
- a **JavaScript or TypeScript test author**, rendering templates from the npm package
  in Node, Bun, Deno or a browser
- a **Python test author**, rendering templates from the package `pip` installs
- a **hand fixture author**, a few values at a shell
- a **validator-facing author**, who needs a value a real checker accepts
- a **data author**, who writes categories under `--data-path` and meets every load
  error the fences raise
- a **custom-CLI builder**, who ships a CLI like `fejkdata` with data and functions of
  their own
- a **coding agent**, which runs the CLI for a developer: it finds a path with `--list`,
  and fixes a template from the error that exit 2 prints

and a **contributor**, who reads [`todo.md`](todo.md), [`AGENTS.md`](AGENTS.md) and
the Development section below, and who ships a register the nine above then draw from.

## Goals

Where the project is heading; the sections before Audience document what ships today. A
change that breaks a maintain goal is redesigned or dropped; the achieve goals are weighed
against each other in the order listed. Maintain goals have no rank, so each level lists them last.

1. **Achieve:** **The best fake-data tool there is, and the one developers reach for.**
   - Signal: stars, image pulls and package installs rise.
   - Counter-signal: issues reporting a broken or wrong value rise.
   - Why: users won by breadth leave when the values let them down.
   1. **Achieve:** You can install it the way you install your other tools, and
      developers, and the coding agents working for them, hear about it where they look.
      - Signal: the channels carrying the current release rise.
      - Counter-signal: a channel serves an old release.
      - Why: a channel that lags the release is worse than none.
   2. **Achieve:** JavaScript and TypeScript code renders the same templates and data as
      Go, from an npm package that runs wherever JavaScript does.
      - Signal: the package's downloads rise.
      - Counter-signal: a library feature reaches JavaScript a release after Go.
      - Why: JavaScript users stay only while the package keeps pace with Go.
   3. **Achieve:** Python code renders the same templates and data as Go, from a package
      `pip` installs.
      - Signal: the package's downloads rise.
      - Counter-signal: a CLI feature reaches Python a release after Go.
      - Why: Python users stay only while the package keeps pace with Go.
2. **Achieve:** **One template language covers almost any test-data job, from one value to a
   whole linked dataset, and reads as plainly as a single field.**
   - Signal: the jobs that other fake-data libraries' docs solve with code, and that a template
     alone now writes, rise.
   - Counter-signal: someone from the audience guesses wrong more often about what a template prints.
   - Why: power that a reader can't follow is not power they can use.
   1. **Achieve:** A job that other tools need code for, such as unique columns, linked tables
      or rows that read earlier rows, takes a few words of a template.
      - Signal: the jobs in `docs/research/research-libraries.md` that a template writes rise.
      - Counter-signal: a job is covered by adding a flag or an API call, not template text.
      - Why: a job solved outside the template splits the one language in two.
   2. **Maintain:** Everything fejkdata renders is written as a template: values, columns, row
      counts, unique columns, linked records and the output format, on the command line, in a
      struct tag and in the library.
3. **Achieve:** **Enough data ships built in to fill a real test database: the CLI, the
   JavaScript package and the Python package carry all of it, a Go program imports what it needs, and nothing is
   fetched at run time.**
   - Signal: the locales covering every common category rise.
   - Counter-signal: categories ship as stubs.
   - Why: a thin category is a gap the user hits later.
   1. **Achieve:** Each locale covers the common categories: names, addresses, phone
      numbers, ids, companies and dates. Locales come in this order: the Nordic
      countries, then the rest of the EU, then the rest of Europe, then the rest of the
      world.
      - Signal: the filled cells of the locale-by-category grid rise.
      - Counter-signal: a cell ships with a handful of values.
      - Why: coverage counts only where it fills a database.
   2. **Maintain:** A Go program carries only the data it imports.
4. **Achieve:** **Every value is one of four kinds, and the docs say which: real, a thing
   that exists, such as the territory `SE`; valid, made up but passing the check the real
   system applies, such as a Swedish personal number; invented, such as a town that
   does not exist; or invalid.** Real and valid values come first, and the best category offers more
   than one kind, so you choose. The fourth kind, invalid, is wrong on purpose, such as an id
   with a bad checksum: it ships only under a path that says `invalid`, and no other path
   draws it.
   - Signal: the categories offering a real or a valid value rise.
   - Counter-signal: a value the docs call real or valid fails its real check.
   - Why: a kind promised but not delivered is worse than one plainly invented.
   1. **Achieve:** Shipped data comes from good published sources where one exists, and
      an open licence is enough, share-alike ones such as CC BY-SA 4.0 and ODbL included.
      - Signal: the tables naming the register they come from rise.
      - Counter-signal: categories users ask for stay unshipped for want of a source.
      - Why: a good source is preferred, not required.
   2. **Achieve:** Values look real by default. You can also ask for values that can
      never reach anything real, such as a domain nobody can register.
      - Signal: the categories offering a form that doesn't reach anything real rise.
      - Counter-signal: a default value reaches a real person or system.
      - Why: realism helps only while it stays harmless.
   3. **Maintain:** Values that belong together come from the same random pick. You
      choose which ones by giving that pick a name.
5. **Achieve:** **Templates are easy to write and read.** A template is the text you
   write to describe a value, such as `{first} {last}`.
   - Signal: readers seated as the audience predict what the README's examples print
     more often.
   - Counter-signal: the Data format section grows faster than the categories using it.
   - Why: ease bought with more syntax is harder to read.
   1. **Maintain:** Everything outside `{…}` prints exactly as written.
   2. **Maintain:** Each `{…}` makes a new random pick.
   3. **Maintain:** A name keeps one pick. `{/person as p}` picks a person and doesn't
      print anything. `{p}` then prints that person, and `{p.last}` their last name.
   4. **Maintain:** A path works like a folder path: `.` goes down a level, and `..` goes
      up one.
   5. **Maintain:** `[SE]` selects one row of a table, and means that row wherever you
      write it.
   6. **Maintain:** If two people could read a template differently, loading it fails,
      and the error shows how to write each meaning.
   7. **Maintain:** Whatever is well-formed and means one thing loads, even where part of
      it doesn't do anything. fejkdata does not guess at mistakes.
   8. **Maintain:** When a clearer name turns up, it replaces the old one, even if that
      needs a new major version.
6. **Achieve:** **Errors say plainly what is wrong and how to fix it.**
   - Signal: the errors that name the fix rise.
   - Counter-signal: an error grows past the one thing that is wrong.
   - Why: a long error hides its cause.
   1. **Maintain:** A template that could render a value its own rules forbid, such as
      `NaN` or `Inf`, fails to load instead.
   2. **Maintain:** Data that reads something nobody provided fails to load, and the
      error names the module that provides it by default, or says that none does.
   3. **Maintain:** A module from fejkdata is proven whole before it ships; a module from
      anyone else may load on first reach, and its author proves it.
   4. **Maintain:** Errors surface when the data loads, never mid-render, save running
      out of memory, or a `unique` column finding no new value.
7. **Achieve:** **The docs take a reader from their first value to the feature their job needs.**
   - Signal: readers seated as each persona in Audience find, from the README alone, the
     path and the feature a task of theirs needs.
   - Counter-signal: the README grows faster than what ships, or a rule is stated twice.
   - Why: docs bought by adding text make every answer harder to find.
   1. **Maintain:** Every feature has its own heading.
   2. **Maintain:** Every example runs as a test and shows its output.
   3. **Maintain:** Each rule is stated in one place.
8. **Achieve:** **It is fast enough that speed never rules it out: the first value
   appears at once, and bulk output stays within reach of the fastest general
   fake-data libraries, without giving up goal 4's values.**
   - Signal: the README's benchmark shows the rows a second beside other tools, and
     the gap narrows.
   - Counter-signal: a faster draw changes a value's kind or breaks the links
     between values.
   - Why: people rule a tool out by its slowest run, and speed that costs correct
     values loses them anyway.
   1. **Achieve:** The CLI prints the first value of any category in under 100 ms,
      however much data ships.
      - Signal: the first value of each category stays under 100 ms as data is added.
      - Counter-signal: adding one country's data slows another category's first
        value.
      - Why: 100 ms is the limit under which an answer feels instant.
   2. **Achieve:** A million rows of an eight-column person record take under 10
      seconds on one CPU, and take less with each CPU you add.
      - Signal: the rows a second on that record rise.
      - Counter-signal: a faster path changes what a seed draws without the
        changelog saying so.
      - Why: people fill a test database with millions of rows, and a slow tool is
        replaced by a faster one.
   3. **Maintain:** A render's cost grows only with the data it reaches.
9. **Maintain:** **One command line gets you a value.**
   1. **Maintain:** Flags work like in other command-line tools, and can go anywhere on
      the line.
   2. **Maintain:** Your first template of your own needs no escaping and no options.
   3. **Maintain:** The CLI fills in what you leave out with a sane default: all the
      shipped data, the system's randomness and today's date.
10. **Maintain:** **Source data is JSON or TSV, readable and editable by hand; only what
    data can't express, such as a check digit, is Go code.**
11. **Maintain:** **Flexible and extensible.**
    1. **Maintain:** Data and functions come in modules, a Go package or a data folder,
       from fejkdata or anyone else, and fejkdata's load as anyone else's do.
    2. **Maintain:** A module names the modules it reads by default, and anything
       providing the same paths can stand in for one.
    3. **Maintain:** Loading two things under one name fails, in the library and the CLI
       alike, unless you say the second replaces the first, and then every read of that
       name reads the second.
    4. **Maintain:** The builtins ship with fejkdata itself, so a template means the same
       in every program.
    5. **Maintain:** A function loaded from a module can ask for the input it needs, and
       gets the randomness and the date the generator uses.
    6. **Maintain:** A CLI carrying your own modules is a few lines of Go, and works just
       like `fejkdata`.
12. **Maintain:** **The same seed, date, data and versions always give the same output.**
    1. **Maintain:** In the library, in Go, JavaScript and Python alike, the caller supplies
       everything that can change the output: data, seed and date.
    2. **Maintain:** The JavaScript and Python packages render what the Go library renders,
       byte for byte.
13. **Maintain:** **Every runtime dependency is one the standard library can't replace,
    the JavaScript package doesn't depend on any other npm package, and the Python package
    doesn't depend on any other PyPI package.**

### Documentation

How the README serves goal 7:

- The first screen says what sets fejkdata apart, most important to the audience first:
  fields that agree, valid ids, bulk output from one template, and errors that explain the
  fix. It links [fejkdata.dev](https://fejkdata.dev).
- Headings and first lines use the words people search for, such as "valid national ids"
  and "CSV and SQL test data".
- "Why fejkdata" sets it beside other tools, each cell stating what that tool's own docs
  state.
- The quick starts show the CLI and the library side by side, each rendering the same
  person.
- [The shipped data's tables](docs/shipped-paths.md) list every path: its kind, an example value and its
  source.
- Recipes show common tasks end to end, such as filling a database or a Go struct.
- Edge cases and a category's caveats sit in the reference sections, below what a first
  reader needs.

## Layout

```
fejkdata.go     Generator, New, options, List
datatype.go     DataType, what a record column holds
render.go       Fake
record.go       records: Record, the JSON/CSV/TSV/SQL serializers, and their entry points
recordwriter.go records: RecordWriter writes them framed as --format does, in the format a value such as CSV or SQL names
write.go        Write writes a template as its own repeat and output say
rowreader.go    the rows of one Write or of one template of a run: each seeded by the run's seed and its row number, drawn on every CPU
uniquerows.go   a run's unique columns: the values a small one deals, the hashes a larger one has printed, and the refusal of a run that asks for too many
struct.go       structs: FakeStruct, and fake tags as one record's columns
run.go          runs: FakeRun writes several linked templates, each child reading its parents' rows at /dataset.<template>; Emit names one, ErrRun marks a refusal
dataset.go      runs: WriteEach writes a template's dataset, each entry to a writer of its own, FakeRowsEach draws the dataset's records, and DeclaresDataset says whether a template declares one
childrows.go    runs: the rows of a template that a child reads, rendered into the table at /dataset.<template>
rowslimit.go    runs: the most such rows take, which only the WebAssembly build's rowslimit_js.go sets, at 512 MB
inline.go       inline templates: Template, NewTemplate, FakeTemplate, IsTemplate, IsLonePath, PathName
cli/            the fejkdata command, as the library call Main, or Execute over given streams, with its flag parsers and record drawer
cmd/fejkdata/   the fejkdata binary: Main over every shipped module
internal/avoid/ the draw of a value of fixed runs of characters that holds none of a set of strings, planned over their Aho–Corasick automaton
internal/builtinfunc/ the {name()} functions: their checks and draws, checksums, date and time layouts, date offsets, transforms, reword's arguments and calc arithmetic, and, for each sample a where clause filters, the characters it draws and its default
internal/datafiles/ the walk of a data tree: its folders, its category files and the rows files beside them, and its manifest
internal/datatype/ the datatype a record column holds; the root's DataType is an alias of it
internal/drawstate/ the seeded randomness, the {seq()} counters and the date a generator draws through
internal/engine/ the load pipeline every entry point runs, a source's index and the lazy load of an indexed category on the first call reaching it, the draw of a caller's path and record, and the vocabulary the engine is written in
internal/engine/fence/ the proofs and fences a finished tree passes at load: no reference cycle, no repeat past the cap, where clauses that read no name they bind, filter no draw read through a path and have enough values to draw, {adddays()} day counts, record columns whose items agree on a datatype, what a typed column, calc operand, id call operand or struct field can hold, and the text an id call completes
internal/engine/fence/names/ the rules that refuse a read of a name that could not keep one pick, and the walk they share of the reads a pick renders
internal/engine/load/ compiling JSON into nodes, its formats into ops, binding names, resolving references, linking tables, and the paths List advertises
internal/engine/pool/ how many values a node can print and the odds of each, so a load refuses a unique column it can't count, and a run more rows than its columns can fill
internal/engine/render/ drawing a compiled tree: choices, format strings, expansions, paths and table steps, named picks and the frames they render in, where and reword draws, and a record's columns
internal/engine/tree/ the node types of the template tree, what a load found for them, and the methods every other package reads or sets a node through
internal/fejktest/ what the root's tests and the modules' tests share: the test day, Fake helpers, draw loops, the ids' checksums, a TSV's rows and a country's geo tables
internal/fewrows/ a template with fewer rows in each entry of its dataset, for the npm package to look up a missing module with
internal/grammar/ how the template language is written: format tokens, where and unique clauses, paths and selectors, reference sigils, identifiers, calc syntax, and whether a string is a template or a path
internal/invariant/ the one phrase every package panics with when an invariant breaks, and the error a public call returns for it
internal/jsonvalue/ a decoded JSON value, its numbers kept as written, the one input a template compiles from, and the kind an error names it by
internal/mistakes/ where a load's mistake is, as a value its error carries, and what a load does with an error that joins several
internal/moduletest/ the tests that every locale and every geo module shares, which each module's module_test.go runs, and the fields that say what they should find in it
internal/proven/ what a proof knows of a value, and the bounds a calc takes from its operands
internal/racepick/ the list of tests that run under the race detector on a pull request, and the hook that ends a run which starts a goroutine from an unlisted test
internal/racepick/run/ the command that runs those tests, and names each goroutine's start and lock they miss
internal/rows/  a table's rows: the TSV, the options proved over it, the links between tables, row selection and draws, and the pin set one path or one named pick fixes
internal/runplan/ the plan of a run of linked templates: the order its templates are written in, why a run is refused, which categories wait for a template's rows, the data files that hold those rows, and each template's seed
internal/shipped/ the files generated from the shipped data, each as bytes: a module's manifest, the listing of every shipped path with its kinds, example and source, and the pins of the shipped shape and of the listing's shape
internal/shipped/generate/ the command `go generate` runs, which writes those files, or with -repin the two pins
data/           the shipped modules, each a Go package embedding its categories (JSON, and a TSV per table) and its manifest; Modules, which lists them. Each module's tests sit in its own folder
data-import/    the scripts that rebuild each sourced table (see DATA-LICENSES.md), each run by a command under Development, and the shared modules they import
data-listing/   the generated list of every shipped path with its kind, example and source (`paths.json`), and the hand-written kind and source of each category, and of each field that differs from its category (`kinds-and-sources.tsv`)
dockerhub/      the Docker Hub page's short description and overview, which CI syncs from `main`
docs/           the decision log, the generated table of every shipped path (`shipped-paths.md`), the locale pages (`docs/locales`, one per folder of `data/`), the register research behind the shipped data, the survey of other libraries, panels' scores and rulings on how readable the code is, and what each chunk cost an agent to read
npm-package/    the npm package: `load`, `isTemplate` and the `render`, `fake`, `records` and `paths` that `load` gives, over fejkdata built to WebAssembly from `wasm/`, where `main.go` hands the functions over, `modules.go` builds the modules `load` names, `records.go` draws rows, values and paths, and `kind.go` tells an error's kind; the package's tests; `typecheck/`, TypeScript that compiles only while `index.d.ts` types the package as it is used; `shipped-paths.d.ts`, the generated type of every shipped path; and its README
python-package/ the Python package: `render` and `paths`, which run the CLI binary that a wheel carries; the package's tests; and its README
release-tooling/ what CI releases with: the release from the changelog heading; the patch of the last release for main's newer Go, modules or GoReleaser; a release's binaries, packages, image, package repositories and Python wheels; the list of notice files each of them carries; and the filer of known vulnerabilities as `todo.md` items
testdata/       the pinned shipped shape, the pinned keys and kind words of the data listing (see Versioning), the strings Go's `IsTemplate` and the npm package's `isTemplate` must read alike, and the CLI's lines of shell advice that the Python package cuts from an error
```

The root's tests stay beside its library files. The module root is the package a Go program imports, and a test that
reads an unexported name compiles only in that package's folder. Moving the other tests out would split one concern's
tests over two folders. This holds while the root holds one package. It holds more than seven files, since a Go program
imports every exported name by one path.

## Development

Everything runs in Docker — **no local tooling beyond Docker is needed**.
Source is bind-mounted; build caches persist in the `gocache` volume, which every git worktree
shares. Where another checkout created that volume, Docker Compose warns that it was created for
another project. The warning is harmless.

```sh
docker compose run --rm test    # go test -race
docker compose run --rm bench   # benchmarks
docker compose run --rm build   # compile the library
docker compose run --rm vet     # go vet
docker compose run --rm cyclo   # cyclomatic complexity over 7 (test files excluded)
docker compose run --rm dev     # interactive shell
docker compose run --rm dbload  # every odd value into PostgreSQL and MySQL, and back
```

`dbload` starts a PostgreSQL and a MySQL, which `docker compose down` stops.

`mutate` runs mutation tests with [Gremlins](https://gremlins.dev). It isn't one of the
checks a pull request must pass. Gremlins takes each Go line the branch changed since
`origin/main` and swaps its operators, one per swap, such as `<` for `<=`. It leaves out
test files and `internal/moduletest`, which holds only the modules' shared tests. A swap
that no test fails on prints as `LIVED`: the tests run the line and don't check what it
does. A swap on a line no test runs prints as `NOT COVERED`.

`mutate` passes `--coverpkg ./...`, so a line counts as run when any package's tests run
it. Each swap runs only the tests, in any package, that execute its line, and four swaps run
at a time. A swap that times out runs once more alone. The first run maps which tests
execute which lines, which takes about six minutes. The `gocache` volume keeps that map. A
later run maps a package again where its code or data, a package it depends on, or the Go
version differs from what the last run in any worktree mapped. Most packages depend on the
engine, so where it differs, mapping takes minutes again.

`mutate` runs each shared locale test in one locale only, which `internal/moduletest` names,
since a swap in the engine would otherwise wait for the test in every locale. A locale whose
folder under `data/` the branch changed runs all of its shared tests. So a swap that only a
left-out shared test would fail on prints as `LIVED` or `NOT COVERED`, and needs a test that
`mutate` runs. The `test` service and a pull request's checks run each shared test in every
locale.

```sh
docker compose run --rm mutate
```

In a git worktree, git keeps its data in the main checkout, outside the folder the
container mounts, and the command above stops with `an error occured while calling git
diff`. Pass the main checkout's git folder in `GIT_COMMON_DIR`:

```sh
GIT_COMMON_DIR="$(git rev-parse --path-format=absolute --git-common-dir)" docker compose run --rm mutate
```

`npm-mutate` runs mutation tests on `npm-package/index.js`, the npm package's code, with
[StrykerJS](https://stryker-mutator.io). It isn't one of the checks a pull request must
pass either. Unlike `mutate`, it changes the whole file, whatever the branch changed. Each
change edits one place. After each change it runs the package's Node tests and, where those
pass, its Deno tests. A change no test fails on prints as `Survived`.

```sh
docker compose run --rm --build npm-mutate
```

This service mounts no source. `--build` builds the `npm-package-mutate` stage of the
`Dockerfile` again, so the run holds the package and the tests as they are now. A full
run makes about 250 changes, four at a time, in about 20 minutes. To change only the lines a
branch changed, name them:

```sh
docker compose run --rm --build npm-mutate stryker run stryker.config.json --mutate index.js:35-59
```

Commands that rewrite source keep your file ownership when run with `--user`:

```sh
docker compose run --rm --user "$(id -u):$(id -g)" fmt       # gofmt -w .
docker compose run --rm --user "$(id -u):$(id -g)" generate  # go generate: each data/ module's .fejkdata.json, data-listing/paths.json, docs/shipped-paths.md and npm-package/shipped-paths.d.ts
docker compose run --rm --user "$(id -u):$(id -g)" tidy      # go mod tidy
```

A `--user` command answering `permission denied` on `/cache` has met root-owned
files in the `gocache` volume: Docker creates the volume root-owned, and every
command here that omits `--user` writes into it as root. Hand it back, and again
whenever it recurs:

```sh
docker compose run --rm --user root --entrypoint chown test -R "$(id -u):$(id -g)" /cache
```

Every pull request must pass `docker build .` before it can be merged. CI skips the build
for a pull request that changes none of the files the build and its tests read, nor the
workflow itself. Otherwise CI builds eight targets of the Dockerfile, each on a runner of its own.
Five run the Go tests on the latest supported Go. `latest-root-first` and `latest-root-rest`
share the root package's tests between them, `latest-data` runs those of the packages under
`data/`, and `latest-packages` runs every other package's, the format check, vet and the
complexity check. These four run without the race detector, except on the pull request that cuts
a release, where `RACE=-race` turns it on. `latest-race` always uses it, on the tests
`internal/racepick/tests.txt` lists. A build that fails for an unlisted test names the line to
add, but a test that runs code beside itself only by `t.Parallel()` must be added by hand.
`lowest-root` and `lowest-packages` run the Go tests without the race detector, on the lowest
Go, which the Dockerfile's `LOWEST_GO_VERSION` names. The first tests the root package. The
second tests every other package, and runs vet. `tooling` builds the Linux binary, and checks that it
starts and renders. That
target also runs the release tooling's tests, the geo imports' tests, the Python package's
tests against a binary built from the commit, the npm package's tests in Node, Bun and Deno
against a WebAssembly built from the commit, `tsc --strict` over the npm package's
`typecheck/`, the check of GoReleaser's config, and ruff and `mypy --strict` over the Python
in `data-import/`, `release-tooling/` and `python-package/`. The rest of the gate is the
`dbload` job, which loads every odd value through PostgreSQL and MySQL, the Packages dry run
below and the changelog check, which CI runs against the PR base and which refuses a `## `
heading in `CHANGELOG.md` other than `Unreleased` or a version with its date. The check
`gate` passes once the changelog check has passed, and each of the others has passed or been
skipped. It is the only check that branch protection on `main` requires. Run
`docker build .` locally before pushing. It keeps Go's build and module caches between runs,
so a rerun tests only the packages a change reaches:

```sh
docker build .                                   # the whole build, on both Go versions
docker build --build-arg RACE=-race .            # with every test on the latest Go under the race detector
GO_VERSION=1.22.12 docker compose run --rm test  # the tests on the lowest Go, without the image build
```

A push to `main` that runs the build also builds the target `coverage`. That target runs
the Go tests once more and counts what they cover across every package. CI uploads the
count to Coveralls, and the badge at the top shows it. A coverage run or an upload that
fails doesn't fail the build.

The decision "A known vulnerability in the Go version or a required module blocks a
release, even in code fejkdata never calls, and blocks no merge", in
[docs/decisions.md](docs/decisions.md), says when CI checks for a known vulnerability and
how it files what it finds in `todo.md`. The pull request it opens from `security-plan` merges
itself, which needs "Allow auto-merge" on in the repository's settings. When the step
"Fetch govulncheck's report from vuln.go.dev" fails, vuln.go.dev did not answer: rerun
it. When GitHub pauses the daily run after 60 days with no activity, re-enable it under
Actions. The same check:

```sh
docker compose run --rm vulncheck
```

Two kinds of pull request also run the Packages workflow as a dry run. One is the pull request
that cuts a release: `CHANGELOG.md`'s top heading is a version that has no tag yet. The other
changes a file that the `packaging` line of the `changes` step in
`.github/workflows/test.yml` lists, such as a workflow, `go.mod` or a packaging file. Any
other change to Go code doesn't start a dry run. So code that doesn't build, or can't render,
on one platform, such as Windows, first fails on the pull request that cuts the release. The dry run runs
every Action a release runs save `actions/deploy-pages` and `pypa/gh-action-pypi-publish`,
with a token that can only read. It builds the binaries for every platform, the packages and
the images, then the apt, dnf and apk repositories, signed with throwaway keys, and installs
fejkdata from each repository. It builds the Python wheels too, runs `twine check --strict`
over them and lists each one's size and files. It installs a wheel with pip and renders from
it on Linux (glibc and musl) and Windows, each on amd64 and arm64, and on macOS on amd64.
A release, and the pull request that cuts one, do so on macOS on arm64 too. GitHub often has no
such runner free, and cancels the job after 15 minutes. The workflow
`.github/workflows/rerun-unstarted.yml` then reruns that job and the jobs that wait for it, for
up to three hours. If no runner has come by then, it files an issue. It skips a pull request from a fork.
The dry run also packs the npm package, runs `npm publish --dry-run` over it and lists its
size and files. It doesn't publish anything or read a repository secret, so it runs on a
pull request from a fork too. The repository checks, locally:

```sh
docker build -f release-tooling/package-repos.Dockerfile --target throwaway-keys --output /tmp/fejkdata-keys .
PACKAGES_GPG_KEY="$(cat /tmp/fejkdata-keys/gpg.asc)" PACKAGES_RSA_KEY="$(cat /tmp/fejkdata-keys/rsa.pem)" \
  docker build -f release-tooling/package-repos.Dockerfile --target checks \
  --secret id=gpg,env=PACKAGES_GPG_KEY --secret id=rsa,env=PACKAGES_RSA_KEY .
```

A panel of simulated readers scores how easy the code is to understand, and
[`AGENTS.md`](AGENTS.md) states the 7.0 target, which blocks no merge. Goal 5 is checked
against simulated template writers from the Audience.

A change to the shipped data runs `generate` above first and commits each module's
`.fejkdata.json` with the change. Then `repin` re-pins
[`testdata/shipped_shape.txt`](testdata/shipped_shape.txt) and
[`testdata/listing_shape.txt`](testdata/listing_shape.txt), the keys and kind words of
`data-listing/paths.json`, in a commit of its own:

```sh
docker compose run --rm --user "$(id -u):$(id -g)" repin
```

A shipped table built from a source is rebuilt by its script under
[`data-import/`](data-import), one command per dataset, from the source named in
[`DATA-LICENSES.md`](DATA-LICENSES.md). Run the block below in order: some scripts
read a table another one writes. `cldr.py` and `timezone.py` read
`misc/territory.tsv`. `company-se.py` reads the sv_SE names and `geo/SE`,
`company-no.py` the nb_NO names and `geo/NO`, `company-fr.py` the fr_FR names,
`company-ee.py` the et_EE names, `company-lt.py` the lt_LT names and `company-lv.py` the lv_LV names.

A country's geo import is a script `data-import/geo-<code>.py`. It shares steps with the other imports through four
modules in that folder:

- `geo.py`: the options and the writing of the tables.
- `geo_people.py`: sharing a municipality's people out over its localities.
- `geo_address.py`: the `address.json` that weighs house numbers.
- `geo_counted.py`: the counts of addresses and the tables written from them.

`geo-lt.py` and `geo-lv.py` use all four, and `geo-ee.py` all but `geo_people.py`. Read one of them and the four
modules before you write a new country's.

Downloads are cached under `data-import/cache/`, which version control ignores and
which grows past a gigabyte. Delete that folder to fetch afresh, or pass
`--cache DIR` to a script to reuse a copy of it you already have. The container sees
only the checkout, so a folder or file you pass to a script, such as `DIR`,
`--key-file` or `--surnames`, must sit inside it.

- `geo-se.py` needs a Trafikverket API key, free at
  [data.trafikverket.se](https://data.trafikverket.se/), in `TRAFIKVERKET_API_KEY`
  or a `--key-file`.
- The Census host behind `geo-us.py` and `names-us.py` rejects a client for a while
  after a burst, so give `names-us.py` a copy of the Census `names.zip` with `--surnames`.
- `company-fr.py` fetches Sirene's StockUniteLegale, about a gigabyte.
- `company-lt.py` fetches the Register of Legal Entities' open data, 41 MB.
- `company-lv.py` fetches the Register of Enterprises' open data, 129 MB.
- `geo-ee.py` fetches the address data's postal codes and the settlement units, about 45 MB, and Statistics Estonia's table RL21003.
- `geo-fr.py` fetches the Base Adresse Nationale's address file, about 940 MB.
- `geo-lt.py` fetches the Address Register's addresses and premises, about 105 MB, and the State Data Agency's table M3010202.
- `geo-lv.py` fetches the State Address Register's buildings and apartments, about 290 MB, and the Central Statistical Bureau's table RIG010.
- `geo-se.py` fetches SCB's småort polygons, about 120 MB, and its tätort polygons.
- `geo-us.py` fetches two TIGER/Line files per county it ships, about a gigabyte in all.
- `word-de.py` fetches Wikidata's lexeme dump, about 670 MB.
- `word-et.py` reads the same lexeme dump, so it downloads the 670 MB only where `word-de.py` hasn't.
- `word-fr.py` fetches kaikki.org's French dictionary, about 590 MB.
- `word-lt.py` fetches kaikki.org's Lithuanian dictionary, 84 MB.
- `word-lv.py` fetches Tēzaurs.lv's wordforms, 178 MB zipped and 14 GB unzipped, and reads them as a stream.
- `word-se.py` fetches SALDO's morphology, 254 MB.

```sh
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/territory.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/names-dk.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/names-ee.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/names-fi.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/names-fr.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/names-no.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/names-se.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/names-us.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/geo-de.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/geo-dk.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/geo-ee.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/geo-fi.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/geo-fr.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/geo-lt.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/geo-lv.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/geo-no.py
docker compose run --rm --user "$(id -u):$(id -g)" -e TRAFIKVERKET_API_KEY data-import data-import/geo-se.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/geo-us.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/bankaccount-se.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/birth-country-fr.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/car-se.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/cldr.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/company-ee.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/company-fr.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/company-lt.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/company-lv.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/company-no.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/company-se.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/currency.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/httpmethod.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/httpstatus.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/language.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/licenseplate-se.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/loglevel.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/mimetype.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/phone-area-se.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/phone-de.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/phone-dk.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/phone-lt.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/phone-no.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/phone-us.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/port.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/protocol.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/sex-population.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/sni-se.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/ssyk-se.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/timezone.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/tld.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/useragent.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/word-de.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/word-dk.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/word-et.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/word-fi.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/word-fr.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/word-lt.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/word-lv.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/word-no.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/word-se.py
docker compose run --rm --user "$(id -u):$(id -g)" data-import data-import/word-us.py
```

To release, head `CHANGELOG.md` with the version's section in place of `Unreleased`
and merge: once `main` passes the gate, CI tags that commit `vX.Y.Z` and publishes
the GitHub release with the section as its body. A top heading of `Unreleased`
doesn't publish anything. CI then runs the Packages workflow on the new tag, which attaches the
binaries and packages, pushes the image to GHCR and copies it to Docker Hub, updates the
Homebrew tap and the Scoop bucket, and deploys the apt, dnf and apk repositories to GitHub
Pages. The `pypi` job of `test.yml` then uploads the Python wheels to
[PyPI](https://pypi.org/project/fejkdata/), and the Packages workflow's `npm` job publishes the npm package to
[npmjs.com](https://www.npmjs.com/package/@larvit/fejkdata). The Packages workflow reads these repository secrets:

- `DOCKERHUB_TOKEN`: a personal access token of the Docker Hub account `larvit`, with Read &
  Write and no Delete. The repository variable `DOCKERHUB_USERNAME` names the account.
- `PACKAGES_GPG_KEY`, `PACKAGES_RSA_KEY`: the private keys that sign the repositories.
- `SITE_DEPLOY_TOKEN`: an access token for `gitea.larvit.se`, made by a dedicated account.
  Gitea doesn't limit a token to one repository, so it reaches every repository its account
  can. Give the account write access to `larvit/fejkdata.dev` only. Once the latest release
  has published, the workflow starts that repository's `build.yml` with the input `version`
  set to the tag.
  Without the token, or when the call fails, it only warns, and the site's deploy is started
  by hand.
- `TAP_GITHUB_TOKEN`: a token that can push to `larvit/homebrew-tap` and
  `larvit/scoop-bucket`.

The image's Docker Hub repository and GHCR package must be public, and Pages must deploy
from GitHub Actions. To package a release again, run the workflow by hand with its tag; it
replaces what it uploaded before. For a tag older than the latest release it leaves the
tap, the bucket, the image's `latest` tags and the repositories alone, since each holds one
version.

The `pypi` job reads no secret. On pypi.org the project names this repository, `test.yml`
and the environment `pypi` as its publisher, and PyPI takes the short-lived token GitHub
gives the job. A Packages run started by hand doesn't run the job, so it uploads no wheel.
To upload a release's wheels again, rerun the failed jobs of its run.

PyPI never takes a file name twice, even after a delete. So yank a bad version on
pypi.org, and ship the fix as the next version. pip skips a yanked version unless a user
pins it.

The `npm` job of the Packages workflow reads no secret either. On npmjs.com the package
names this repository, `test.yml` and the environment `npm` as its trusted publisher, and
npm takes the short-lived token GitHub gives the job. The publisher's allowed actions include
`npm publish`: a new publisher allows only `npm stage publish` until that is chosen. The package's publishing access is
"Require two-factor authentication and disallow tokens". In the repository's settings the
environment `npm` is limited to the branch `main`, so no other branch can publish.
A Packages run started by hand doesn't publish. A failed `npm` job fails the Packages
workflow, and the `pypi` job then doesn't run. Rerun the failed jobs of the release's run:
the `npm` job skips a version npmjs.com already holds.

npm never takes a version twice. So mark a bad version with
`npm deprecate @larvit/fejkdata@X.Y.Z "<why>"`, and ship the fix as the next version.

Renovate merges an update itself once `gate` passes. These wait for a human:

- an update to `actions/deploy-pages`, `coverallsapp/github-action`,
  `peter-evans/dockerhub-description` or `pypa/gh-action-pypi-publish`, since each publishes,
  so no pull request runs them;
- one to `actions/upload-pages-artifact`, since only `actions/deploy-pages` reads its
  artifact;
- a runner update, since jobs no pull request runs, such as the release job, run on the
  runner;
- a GoReleaser major, since it may rename the release assets, which the gate doesn't
  check;
- one to StrykerJS, since no pull request builds the stage that runs it. Run `npm-mutate`
  before merging it.

An update to a tool, such as Python or `govulncheck`, isn't released. CI releases an update
to what a release carries as a patch of the last release. The decision "CI releases each
update to what a release carries at once, as a fejkdata patch cut from the last release's
tag", in [docs/decisions.md](docs/decisions.md), says what a release carries and when a patch
waits for you, and the docstring of `release-tooling/patch_release.py` says how a patch is built. Where the release job could not read a Go minor's
release notes, write what they require under Breaking yourself before you cut a release.

Renovate leaves the Dockerfile's `LOWEST_GO_VERSION` alone: raising it is a major. It leaves
the Node image of the `npm-package-lowest` stage alone too: that is the minimum in
`npm-package/package.json`'s `engines`, and the stage fails while its Node is another.

The Docker Hub page's short description and overview are the files in `dockerhub/`. A push
to `main` that changes one syncs both to Docker Hub. The sync reads the secret
`DOCKERHUB_DESCRIPTION_TOKEN`: a personal access token of `larvit` with Read, Write &
Delete, the scope Docker Hub's API requires to edit a description. It lives in the
environment `dockerhub-description`, which only `main` may use, so the Packages workflow
cannot read it and the release holds no Delete scope.

### Add a locale

A pull request that adds a locale ships, in this order:

1. Its tests, in its own folder and in a commit of their own. `module_test.go` calls
   `moduletest.ProveLocale`, which runs the tests every locale shares. Copy
   [`data/da_DK/module_test.go`](data/da_DK/module_test.go), and set each field to what those tests should
   find in the new locale. [`internal/moduletest/locale.go`](internal/moduletest/locale.go) says what each
   field holds. A test fails for each shared category that the locale ships without its field, and for
   each module without a `module_test.go`. No test asks for a field that only turns on a further check,
   such as `CountedBearers` or `PhoneTables`, so read through those yourself. `TestedElsewhere` is only
   for a category that the locale's own test files cover.
2. The locale's package, added to [`data/modules.go`](data/modules.go).
3. Its `.fejkdata.json`, from `generate`, committed with the data.
4. The re-pin of `testdata/shipped_shape.txt` in a commit of its own, both as
   [the paragraph on a change to the shipped data](#development) says.
5. A raised `base` in `TestNoNewAllocRegression` (`perf_test.go`), where the new manifest paths
   take `New` past its 10% slack.
6. Its page, `docs/locales/<name>.md`, with a `#` heading naming the folder and a `##` heading per feature; its row in the "Locale pages" table, listing those headings; and its line under "The main paths of each module" in [Every shipped path](#every-shipped-path).
7. A `CHANGELOG.md` entry under `Unreleased`.
8. A [`DATA-LICENSES.md`](DATA-LICENSES.md) entry for each dataset the locale adds.

## License

MIT — see [LICENSE](LICENSE). Forked from [github.com/Timewave-AB/fakes](https://github.com/Timewave-AB/fakes).
