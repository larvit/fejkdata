# Decisions

## GitHub is canonical, and the module path names it

2026-09-20, Lilleman auf Larv.

Goal 1 wants the usage the tool earns, and code health expects extenders who did not write it;
both need a stranger to file an issue and open a pull request. Gitea has no anonymous
issue, and no cross-host pull request at all, so a contributor would need an account and
a fork on a personal instance. Valid while the project wants contribution from outside.

## The Gitea copy stays, as a pull mirror of GitHub

2026-10-03, decided by the maintainer. Technical principle: one owner per value
(`~/.claude/principles/technical-principles.md`), for code health. GitHub owns the history, and
`gitea.larvit.se/larvit/fejkdata` stays as a read-only pull mirror of it, so it is never
a second owner. It syncs every hour, and its description and website link name GitHub. The
copy from before the move is kept private and archived as `larvit/fejkdata-pre-github`,
for its old pull requests. Valid while the maintainer keeps a Gitea copy.

## Options and fields share one namespace

2026-09-02, Lilleman auf Larv. Serves goal 5.

`format`, `columns`, `weight`, `repeat`, `separator`, `output`, `datatype` and `hidden` are reserved, and so is `let`, the old
name of `hidden`; every other key beside a `format` is a field. Prefixing options, or nesting every template's fields under a key,
would tax every template to guard against a misspelt option. Two options hold fields: `hidden`, the ones that write
no column ("A `hidden` field writes no column and is left out of the listing"), and `columns`, the ones of a
record that has no text ("Everything is a template", under "A record's `columns`").
Valid while a misspelt option costs less than a prefix or a nesting on every template would.

## `{a|b}` stays beside nested choices

2026-09-02, Lilleman auf Larv. Serves goal 5.4.

`[[…], […]]` picks the same way, but its arms are anonymous; `{female|male}` keeps
`person.female` addressable. Valid while a nested choice's arms have no names.

## A struct tag is a template by its shape

2026-09-03, Lilleman auf Larv. Serves goal 2.2.

A JSON object, array or string, or a string carrying a `{` token, is an inline template;
anything else is a path. A name may not contain a brace, a bracket or a quote, so a path
can never collide with any of those spellings, and the leading `[` or `"` is gated on
valid JSON so a stray copied bracket never swallows a tag — it names nothing, and says
so. Reserving the characters whole — though only a leading one
could collide — keeps one simple name rule instead of a leading-position special case.
A JSON string stays a template even where its bare text renders alike, `"x {/a}"` beside
`x {/a}`: inside the quotes, `\t` and `\n` let a one-line template write a tab or a newline. A
folder-relative `{.name}` or `{..name}` is refused naming
`{/name}`, since an inline template sits in no folder. `IsTemplate` exports the rule, so
struct tags and any other caller read one.
Valid while a name may hold no brace, bracket or quote, which keeps a path apart from a template.

## The CLI renders exactly the template on its stdin, and adds nothing

2026-10-07, Lilleman auf Larv. Serves goals 9, 9.1 and 9.2.

The template comes from stdin, from `echo`, a file or a heredoc, so one command line gets
a value and a quoted heredoc needs no escape. A format string is stdin's every byte, and
fejkdata adds no newline of its own under `--format text`: `echo` ends each render with its newline,
`printf '%s'` sends none, and `-n` joins renders with `--separator`, empty by default. A
bench of the README's personas picked this on 2026-10-07 over dropping a newline or
adding one: a rule a user states in one sentence, at the cost of `printf` or a
`--separator` now and then.

Stdin holding only whitespace is a format string, and renders as sent.

A lone reference, `{/users}` or `"{/users}"`, names the record `users` under `--format`,
one newline after it allowed, with `users` the default `--table`; one to nothing there
exits 1. `todo.md` item 01a2849b-6c75-7224-b7a0-1d68c9929b60 moves that reading into the library; until then it works
against code health.

The CLI takes no argument but its flags: one is misuse naming the spelling that reads what
it likely means, `fejkdata < FILE` for a file's name, dropping it for `-`, and the template
piped in otherwise; so is a terminal with nothing piped in, which would otherwise wait for
typed input. `--list` prints paths, each read as `{/path}`. Valid while the CLI reads one
template per run.

## The CLI reads only the library's public API

2026-10-07, Lilleman auf Larv; revised 2026-10-11 to name package `cli`. Serves goal 11.6: a
CLI carrying your own modules is a few lines of Go over `cli.Main` and works just like
`fejkdata`. `cli`'s non-test code imports nothing under `internal/`, so whatever the CLI
does, a program of your own can do through the public API. Until `todo.md` item 01a2849b-6c75-7224-b7a0-1d68c9929b60 moves
the lone-reference check into the library, the CLI cuts the reference's `{/` and `}` itself and asks
the library's `IsLonePath` whether what is left is one path.
Valid while goal 11.6 asks a CLI of your own to work just like `fejkdata`.

## A template that does not compile is misuse (exit 2), including a reference that resolves to nothing, save a lone reference under the CLI's `--format` until item 01a2849b-6c75-7224-b7a0-1d68c9929b60

2026-09-24, Lilleman auf Larv. Serves goal 6.

The whole template is the spelling under test, and `NewTemplate` compiles, links and
validates as one step. Under the CLI's `--format`, a lone reference to nothing exits 1
until item 01a2849b-6c75-7224-b7a0-1d68c9929b60: it reads a path, and only the data is absent.
Valid while `NewTemplate` compiles, links and validates a template in one step.

## Whitespace around a JSON object, array, string or null is dropped, and a bare number or boolean is a format string

2026-10-07, Lilleman auf Larv. Applies KISS.

Padding is where the two readings disagree: a format string renders it, JSON drops it. A
template that parses as a JSON object, array, string or `null` is its JSON, so its padding
is dropped, as `encoding/json` drops it. `null` stays JSON, since it is how a template
renders nothing. A bare number or boolean gains nothing from the JSON reading, so it is a
format string, and `echo 42` prints its newline as `echo x` does (goal 5.1).
Valid while one input may be either a JSON template or a format string.

## `FakeTemplate` and `NewTemplate` both stay

2026-09-03, Lilleman auf Larv. Serves goal 8.

They reach the same value but not at the same cost: `NewTemplate` pays the compile and
validation once and renders many times, `FakeTemplate` is the one-shot call, and
`--repeat` is exactly the case that needs the first. The pair is `regexp.MustCompile`
and `regexp.Match`, not two spellings of one result.
Valid while compiling a template costs enough that a caller rendering it many times should pay once.

## The shipped data is Go packages a library imports by choice, and the CLI carries every one, from 0.1.0

2026-10-04, Lilleman auf Larv; revised 2026-10-09 to put the packages in the core's Go module. Serves goals 3.2, 6.2, 9.3, 11 and 12.1. Carried out by `todo.md` items 01a2849b-6c75-7224-b7a0-1cf70df8872a, 01a2849b-6c75-7224-b7a0-1d6949e4226a and 01a2849b-6c75-7224-b7a0-1cfda27256f7. The CLI binary may grow to hundreds of MB.

- One Go package per locale, one per country's `geo` tree, and one for `misc`, all in the core's Go module. A package registers nothing when imported.
- A bare `New()` loads no data and fails, naming the option to add. `WithoutShippedData` goes.
- A data package's `FS` is an `fs.FS` passed to `WithDataFS`, as anyone's data is, and `New` takes several. It is an exported `var FS embed.FS`, the shape `//go:embed` gives; a function returning it would only stop a program reassigning the FS variable of a package it imports. A module carrying functions loads through an option of its own, so a data module that starts carrying functions breaks its users. Such a function reaches the randomness through an interface the root declares; `internal/drawstate`'s type stays internal.
- A module names, in a manifest, every module it reads by default, directly or through another, so the first error names the whole set to import; `todo.md` item 01a2849b-6c75-7224-b7a0-1cfda27256f7 carries this out. A manifest is optional: a `--data-path` folder without one is a module. Nothing loads a default on its own.
- A manifest names no fejkdata version, and `New` checks none: the shipped packages ship in the core's Go module, and a module from anyone else keeps loading across a minor or a patch, as the README's Versioning promises. The maintainer chose so on 2026-10-09.
- In the CLI, a flag of its own says a `--data-path` replaces what it clashes with, so flags still go anywhere on the line. Data authors and hand fixture authors bench it.
- The README asks for functions with no side effects of their own.
- The CLI is a library call. One exported list names every shipped package, and `fejkdata`'s own `main` passes it to that call. The list lives in a package of its own, so a library importing the core links no data it did not import. A custom CLI is the same few lines with other modules added. No API and no flag exists only for custom CLIs; `Main` tells one apart only by its build info and file name, so its help and errors carry its name and its `--version` its own module's version beside fejkdata's. The maintainer chose so on 2026-10-11.
- The help's examples and its hint for an empty stdin read no data, so each renders in any custom CLI, and both point to `--list` for the paths. Only the opening that `fejkdata`'s own `main` prints, since its data holds `sv_SE.person`, reads shipped data; a CLI another module builds on `Main` prints no opening, whatever its name. "Shipped data", in `--no-shipped-data` and in `-d`'s help, names the modules passed to `Main`, a custom CLI's own included. The audience bench's custom-CLI builder seat ruled so on 2026-10-11, before 0.1.0.

Valid while the shipped data stays under 100 MiB, which `TestShippedDataStaysUnder100MiB` checks: `go get` fetches the whole Go module, and the `go` command refuses a Go module zip over 500 MiB (`MaxZipFile` in `golang.org/x/mod/zip`). Past it, `todo.md` item 01a2849b-6c75-7224-b7a0-1d669dcb3944 moves the largest packages into nested Go modules that keep their import paths, each requiring the core release that drops the package, so no build sees it twice.

## A shipped package's folder spells its namespace, its Go name is that namespace in lower case without separators, and its manifest mounts it with `namespace`

2026-10-11, Lilleman auf Larv, from two benches of a Go test author, a data author and a
custom-CLI builder. Serves goal 1 and code health. `sv_SE` ships in `data/sv_SE` as package
`svse`, `en_US` in `data/en_US` as `enus`, `geo.SE` in `data/geo/SE` as `geose`, `geo.US` in
`data/geo/US` as `geous`, and `misc` in `data/misc`: Go linters flag a capital or an
underscore in a package name, and `SE.FS` read as a type, while a folder spelling its
namespace takes a reader from a dot path in an error or a template to its file. The second
bench chose that over flat folders such as `data/svse`, 2 to 1, at the cost of a package
name that differs from its folder. A locale is one folder, never a language folder holding
regions: `en_US` and `en_GB` are different languages that share a name. Each package
holds its files at its root, and its manifest's `namespace` puts them under the namespace,
so no path repeats it. Valid until a locale's lowered name clashes with another's.

## A source whose manifest carries an index loads each category on first reach; any other loads in `New`, with what it reads

2026-10-03, a restructure the maintainer approved; widened to any source on 2026-10-09.

Goal 8: `New` pays nothing for a category a run never reaches. A manifest,
`.fejkdata.json` at a source's root, may carry an index: each category's parent table and
the paths `List` advertises below it. A category of an indexed source loads with every
category it references and its whole table family, and binds as a whole load does, so
it renders the same as after a whole load. `go generate` writes each shipped
module's manifest; `TestShippedManifestsAreCurrent` fails while one is stale. CI loads
the whole shipped set, and each shipped category alone into a fresh `New`, so none fails
at first reach.

Goal 6: a source without an index loads whole in `New`, with every indexed category it
reads, so each mistake in it is `New`'s error. Goal 6.3: an indexed source from anyone
else may fail at first reach; the call then returns the load's error, matching
`ErrLoad`, the same every call. An indexed category reading one that another source
replaced fails the same way, at its first reach, when the replacement breaks it. The
maintainer chose that on 2026-10-10 over loading in `New` every indexed category
depending on a replaced one: three rounds of the comprehension panel ruled that rule
harder to follow (code health), and it needed every entry to list what its templates read.

A first reach checks only a table's `parent` against its entry, so a table loads with its
parent. Proving the rest of an index is its author's,
with the tool `todo.md` item 01a2849b-6c75-7224-b7a0-1d426f447be8 plans.

Valid while CI proves the shipped set whole and each category alone.

## Every `{…}` draws afresh, and only a name keeps a pick

2026-10-05, larv-review on the change the maintainer planned on 2026-10-03.
Serves goals 5.2 and 4.3: each `{…}` makes a new pick, and values that belong together come
from the one pick a name keeps.

- `{p.a} {p.b}`, `{w} {uppercase(w)}`, `{/p.first} {/p.last}` and `{/p} {/p}` are two draws
  each, and `{p as q}{q.a} {q.b}` is one. Nothing is kept per format or per render, so the
  only load checks on draws are names, paths through names, cycles and the repeat cap.
- `{x as n}` binds a reference, or a field of the template binding it or a path into one,
  `{place as p}`: an inline template, and a choice of rows inside one category, have no reference to
  bind, and goal 4.3 holds there too.

Valid while goal 5.2 has each `{…}` make a new pick.

## An error is a contract by what it names, not its bytes

2026-09-16, Lilleman auf Larv.

Goal 6. A script branches on the exit code and reads the named path or spelling, so
those hold; wording improves in a minor.
Valid while a script reads the exit code and the named path or spelling, not the rest of the message.

## A load reports every mistake at once

2026-09-30, Lilleman auf Larv. Goal 6. An author learns everything wrong with the data
in one load, not one mistake per run: `New` and `NewTemplate` report every mistake in one
error, ordered by the path each names. A mistake following only from another, such as a
reference into a category that did not compile, is left out, so each one names something
to fix. Valid while a load checks the whole set before its first render.

## Formats are checked after all data is loaded, so their errors name the category

2026-09-28, larv-review; approved 2026-09-28 by lilleman. Serves code health. Loading reads every
file first, then connects references across them. A format holding a reference can only
be checked once it is connected, so every format is checked then, and all checks run at
one moment. An error from those checks names the category path you would type (`sub.x`),
or a table cell's category and line, not the file. Valid while checking a format needs
its references connected.

## The lowest supported Go is raised when needed, by a minor before 1.0.0 and by a major from then on

2026-09-16, Lilleman auf Larv. Serves code health: an old Go doesn't hold the code back.

A consumer building with the old lowest Go breaks, so raising it counts as a major,
though Go's own convention is a minor. Before 1.0.0 a minor upgrade may break anything, so
a minor raises it whenever needed: Lilleman auf Larv, 2026-12-16, who makes no
version promise for now. The release that raises it edits each place that
spells it: `go.mod`'s `go` line, the Dockerfile's `LOWEST_GO_VERSION`, the
`matchCurrentValue` of `renovate.json`'s rule that keeps Renovate off that ARG, and the
README's `go get` and Development lines. The `lowest` stage fails while its Go's minor is
not `go.mod`'s `go` line, so a Renovate update that a stale `matchCurrentValue` lets
through fails the gate. Serves the technical principles' semver, which counts a dropped
runtime version as a change to what exists. Valid while fejkdata follows semver for the Go
versions a consumer builds it with.

## The format check runs on the latest Go only

2026-09-21, Lilleman auf Larv. Serves code health.

`gofmt`'s output is the toolchain's, not the code's: 1.27 stopped padding a map
literal's values out to a lone long key, so no source satisfies both it and 1.22's. A
consumer on the lowest supported Go depends on the code compiling and its tests passing
there, which is the `lowest` stage, and never runs `gofmt` over this source, so the
latest toolchain alone defines the one canonical form a reader meets.
Valid while the lowest supported Go is not the latest.

## The changelog heading is the one spelling of a release; CI cuts the tag

2026-09-16, Lilleman auf Larv. Applies the technical principle "one owner per value", for code
health.

A tag pushed by hand is served by `go get` at once, so a tag whose commit lacks its
heading is burnt, not fixed. The heading on a gate-passed `main` commit is the trigger
instead: the tag can land only there, save a patch CI cuts, whose tag lands on a commit
that passed its own tree's `docker build .` (decision "CI releases each update to what a
release carries at once, as a fejkdata patch cut from the last release's tag"). The GitHub
release the same job publishes keeps one text as its body and is where prebuilt
binaries attach. Valid while `go get` serves a pushed tag at once.

A heading is spelled `## Unreleased` or `## 0.5.0 - 2026-11-20`. Keep a Changelog puts
brackets around the name to link it to a comparison URL, and this changelog has no such
URLs. The tooling still reads the bracketed headings of the releases up to 0.4.0, since
packaging an old release reads its tag's changelog. The changelog check refuses a heading it
can't read, so a pull request catches one that `publish_release.py` would reject on `main`.

## A `--data-path` override rebinds every reference to the category it replaces

2026-09-24, Lilleman auf Larv. Serves goal 11.3: once a category replaces another, every read of its name reads the replacement.

References bind against the merged tree, so once shipped data uses `{.person}`, a
consumer's `sv_SE/person.json` is what every shipped reference into `person` reads, and
`New` fails on shipped data the consumer never wrote when that file lacks a field those
references read. Accepted: overriding is the point of layering, the error names the
reference and the field, and the fix is the consumer's file carrying the fields the
shipped tree reads. Valid while replacing a shipped category is a supported use of `--data-path`.

A `--data-path` category replaces a shipped one without saying so, against goal 11.3, until `todo.md` item 01a2849b-6c75-7224-b7a0-1cf70df8872a ends it.

## The repeat cap bounds renders, not bytes

2026-09-02, Lilleman auf Larv; revised 2026-12-08 and 2026-12-09.

A repeat in a template, alone or nested, may ask for at most 1 048 576 renders along any
one path. The `repeat` at the top of the template being run is outside that cap: it is the run's
row count, streamed, and takes any whole number below 2^53, since a JSON number is read as a float64, which holds each of those exactly and rounds some above them to another count
("Everything is a template"). `--repeat` sets that key whatever stdin holds, so it takes
the same range, and so do an `--emit` count, which sets an entry's `repeat`, and the `repeat`
option of the npm and Python packages' `render`, which sets `--repeat`. A count given outside a
template takes any whole number from 0 to 9223372036854775807, Go's largest `int`: the npm
package's `records`, and Go's `Emit.Count`. How large each render is
stays what the data asked for, so `{hex(1048576)}` repeated to the cap is a terabyte,
loaded without complaint. A byte estimate would need every builtin to declare a width to
fence a shape no data comes near, and the harm lands on the author who wrote it. Serves
goal 6.4: a template that asks for too many renders fails at load, not mid-render.
Valid while no shipped data comes near a render that large.

## 64-bit targets only

2026-09-02, Lilleman auf Larv. Applies KISS, for code health.

The gate builds amd64, and the buffer sizing a render pre-computes (renders × bytes)
assumes a 64-bit int; on a 32-bit target it could overflow and panic.
Valid while a render's buffer sizing assumes a 64-bit `int`.

## A constant zero divisor is a load error; in a string column a divisor that is not constant prints `Inf`

2026-09-24, Lilleman auf Larv. Serves goal 6.1: a value that is always `NaN` or `Inf` is
no valid value.

`1/0` and a read whose every value is the fixed text `0` are decidable, so they join the
operand that is never a number, fixed text such as `abc`, `NaN` or `Inf`, as a load error;
the fold stops where an operand
varies, so `a/(b*c)` with `b` fixed at `0` and `c` varying loads and prints `Inf` every
draw — catching it needs zero-absorbing algebra for a shape nobody writes. A [typed column](../README.md#datatype) bounds its operands
instead and refuses a divisor it cannot keep from zero. In a string column, an operand that
is sometimes not a number loads, and prints `NaN` on each draw where it is not one. `Inf`
and `NaN` in a string column work against goals 6.1 and 4 until `todo.md` item 01a2849b-6c75-7224-b7a0-1cf8d14b1cb5
refuses them there too. Valid while nobody writes a divisor such as `b*c` with `b` fixed at `0`.

## Samples say what they emit, transforms what they do

2026-09-02, Lilleman auf Larv. Serves goal 5.6.

`{upper(2)}` is two letters, `{uppercase(x)}` is `x` upper-cased; one name for both
would turn on whether the argument looks like a number.
Valid while only the look of an argument would tell a count from a value.

## A record is a template seen as columns; a Go struct is the one second schema

2026-09-15, Lilleman auf Larv. Serves goal 2.2.

A template's `format` composes its fields into one string; `FakeRecord` and `--format`
project the same fields as columns. Two views of one dataset, so a record author writes
the same JSON they already know, and a column is the same field `Fake` renders by dotted
path. The `format` is inert to a record — a record-only template declares `columns` in its
place — but it is compiled and fenced, so a template that loads renders as whichever shape is
asked for. `FakeStruct` takes its columns from a struct instead, because a Go caller has
already written that schema: the fields name the columns and their types are the
datatypes, so a tag says only what to draw: a `datatype` in it loads where it names the
one the Go type sets, and is refused where it names another. The Go type is a struct column's one datatype, so its items need
not agree on one among themselves; each must only hold that type.
Valid while a Go caller's struct already states the columns and their types.

## A struct's records follow Go's field access, and compile on first use

2026-09-15, Lilleman auf Larv.

The fields an embedded struct promotes are the struct's own — `e.First`, as
`encoding/json` and SQL mappers read them — so they are columns of its record and share
its names: one tag may bind `{/person as p}{p.first}` and another read `{p.sex}` (goal 4.3),
while a path tag draws afresh as `{/path}` does (goal 5.2).

A tagged field that
another field hides is refused, not dropped. A named
struct field is another entity and a record of its own. `fake:"-"` leaves any struct
field unfilled, so no name may be `-`; a pointer back to a struct
already being filled is left alone, since filling it would never end. `New` cannot see a
caller's types, so the first `FakeStruct` for a type compiles its tags and the answer,
error included, is kept per type: a test's first call is its load, and no `NewStruct`
handle is needed, as the cache already compiles once.
Valid while `New` is given no caller type, and callers expect the columns a SQL mapper would read.

## A category may reference itself, and a record's fences run at load

2026-09-16, Lilleman auf Larv; revised 2026-10-07. Serves goals 5.2 and 5.7.

A reference back into a category, `{/users.first}` inside `users`, is a fresh draw, as
every `{…}` is; only a cycle is refused. A record's column fences run at `New` too, so a category that loads renders as a value and as a record alike.
Valid while every `{…}` draws afresh (goal 5.2).

## A record's column set is fixed before the first draw

2026-09-04, Lilleman auf Larv. Serves goal 6.4.

Only a category-level template is a record: a path descending into a field, or naming a
folder or a choice of more than one item, errors. A tail may pass through a choice whose variants carry
different fields, so the columns — and with them the CSV header written once ahead of
every row — would vary per draw. A fixed column set is what the CSV and `INSERT`
contracts rest on, so the restriction holds even where a particular choice would happen
to agree. Valid while a CSV run writes one header ahead of every row.

## Null is a `null` item, not a rate

2026-09-15, Lilleman auf Larv. Applies KISS, for goal 5.

A null is one more outcome of a column's draw, so a choice's weights skew it like any
other; a null-rate option would be a second way to state odds. Outside a record column a
null renders `""`. Valid while a choice's weights are how a draw states its odds.

## A typed column holds one value, not composed text

2026-09-15, Lilleman auf Larv. Serves goal 6.1: a typed column's values are proven valid at
load, and composed text is not proven.

Its bounds come from a literal or a call's arguments, so a load error names a real
value and a range check is one comparison: `1{digits(2)}` is refused in a typed column,
where `{int(100,199)}` states its range. Valid while composed text is not proven at load.

## A column that only reads one reference or name is the column it reads

2026-09-15, Lilleman auf Larv. Serves goal 5.

`{/src.score}` renders exactly what `src.score` draws, and so do `{s.score}` where `s` is
bound to `/src` and `{p}` where `p` is bound to the column `place` of its own record, so it
takes that column's datatype and null. A `datatype` of its own, `string` included, wins
over the one it reads: the one way to type a column someone else wrote.
Valid while such a column renders exactly what the column it reads draws.

It reads through a field as well: `{p.id}` where `p` binds a record whose `id` is an integer is
an integer column, and where `p` binds a choice of templates each with an `id`, every item's `id`
must agree on datatype, or the load fails as it does for a column's own items; one may be null.

## `Column` carries text, not a Go value

2026-09-15, Lilleman auf Larv. Applies KISS, for code health.

`Value` is the rendered string beside `DataType` and `Null`, which each serializer
writes as the load check proved it; a `Value any` would hand every caller a type switch.
Valid while a serializer can write the rendered string as the load check proved it.

## A unit takes the stem of what it is, and a file the stem of the units it holds

2026-09-29, Lilleman auf Larv.

Code health wants a name to reach one unit: `levelDraw` is what a pick drew at one level, `readValue` what
a read drew. Valid while code health counts reading cost.

## One name, one meaning

Two declarations of any kind — function, method, field, type — share a name only where one
definition covers both: the same kind of value, counted or addressed the same way, so a
reader landing on the wrong one concludes nothing false, as `Fake` renders one value on
`Generator`, `Template` and `RecordTemplate`. Within a package, a function never shares a
method's name, since a search returns both and a call site shows no receiver. Review judges the
whole rule, and no test scans the source for it. Serves code health: names that tell the truth,
and reaching the unit behind a symptom without asking a person. Decided 2026-09-25 by Lilleman
and revised 2026-11-04; valid while code health counts reading cost.

## The performance gate asserts allocations, not wall-clock time

2026-09-03, Lilleman auf Larv. Goal 8.

`AllocsPerRun` is deterministic across machines, so a 10% ceiling does not flake under
CI load, while time varies with the machine and its neighbours. A rendering slowdown
almost always costs an allocation too (a lost pre-size, a per-item map, an extra copy).
The benchmark suite (the README's Development) reports time for a human, not as a pass/fail gate.
Valid while a rendering slowdown almost always costs an allocation.

A case guarding against one allocation per render, such as a render's scope reaching the
heap, holds at its baseline with no margin: from a baseline of
10, a 10% margin lets that allocation through. Lilleman auf Larv decided it on 2026-10-06.

## Rows live in a TSV, the shape in JSON

2026-09-17, Lilleman auf Larv. Goals 10 and 8.

`New` allocates once per node, so a register of thirty thousand rows written as JSON
objects would cost it a second; a TSV is one allocation whose cells are substrings, and
the JSON says only how a row is composed. The TSV sits beside its category file, named
by `rows`, so a data directory stays a directory of categories, and one nothing names is
ignored. Valid while `New` allocates once per node.

## `parent` names the link column and the table alike

2026-09-17, Lilleman auf Larv. Serves goal 5.

One word says both, so a child table sits in its parent's folder and links on a column
of the parent's name; the geo plan wants exactly that, and a table needing another
folder or another column name would be asking for a second spelling.
Valid while no table needs a parent in another folder or a link column of another name.

## After a row, a path names a column or a linked table

2026-09-17, Lilleman auf Larv. Serves goal 5.4.

`locality[Lund].address`, a template beside the family under a selected row, is refused
today; admitting it later is additive, since a refused spelling gains a meaning and no
accepted one changes, so the door stays open for the address records the plan describes.
Valid while admitting it later stays additive.

## A selected row is fixed, not drawn

Decided 2026-09-27 by the maintainer, for goals 4 and 5; valid while a selector names
exactly one row.

Each selector reads the row it names: `{/misc.territory[SE].capital} / {/misc.territory[FI].capital}`
renders `Stockholm / Helsinki`, and two items of one choice may select different rows.

## `..` steps up to the parent row, and a step down after it draws afresh, or once per name's pick

2026-10-05, larv-review in PR #158. Serves goal 5.4, which has `..` go up one level, and goal
5.2, which has each `{…}` make a new pick.

- `..` names the parent table next, `city..country`, as a folder path names the folder it
  enters. `.country` after a row stays the link column's cell.
- A step down after a `..` draws afresh inside the row stepped up to (`drawAcrossTables`). Under a
  name, the paths stepping down from one `..` share that draw, which the pick keeps at the level of the step down
  (`levelDraw.stepDownPins`), as every level a name's reads pass is shared, so two reads of
  one step down describe one row.
- A route through another row is another path to the same data, not a second spelling:
  `city[Oslo]..country.name` and `country[NO].name` both load.

Valid while goal 5.4 has `..` go up one level.

## A table selects by one key column, a code, never a free-form name

Decided 2026-09-27 by the maintainer, for goal 5.5: a name may repeat across rows or change
with its register, while a code selects one row for good. Valid while
the key is the code a user writes, as a database keys a table. `country[NO]` loads, and
`country[Norway]` is refused naming `[NO]`, found by the row whose cell spells the
selector. The key is the friendliest code the register holds, `misc.territory[SE]` and
`misc.currency[EUR]`. There is no `name` option, and a table nothing selects into, a name
table, `street`, `car` or `useragent`, carries no key and is only drawn.

- `geo.US.locality` keys on the Census GEOID, `[1714000]` for Chicago.
- `geo.SE.locality` keys on an integer the import assigns, since a postort has no code of
  its own. The first import numbers the postorter in name order; later imports keep each
  id by the postort's name, unique across Sweden as the key it replaces, give a new
  postort the next unused integer, and retire a removed or renamed one's id for good.

The code still takes a `name` option and selects by it; `todo.md` item 01a2849b-6c75-7224-b7a0-1d676a5558ed brings it to this decision.

## A parent row with no child row is a load error

2026-09-17, Lilleman auf Larv. Serves goal 4.3: a value drawn below another belongs to it.

A descendant is drawn inside the nearest pinned ancestor, so every ancestor row must
lead to a row at every level below it, or a render could find nothing to draw. A geo
import keeps that true by dropping a locality with no street or no postal code, and
logging each one. Drawing outside the ancestor instead would break the consistency the
link exists for without saying so. Valid while a descendant is drawn inside its nearest pinned ancestor.

What a municipality or region left with no locality means differs by country.
`geo-dk.py`, `geo-fi.py`, `geo-no.py` and `geo-se.py` ship the whole country, so such a
row would be missing from the shipped data: they exit and name it. `geo-us.py` ships a
sample of the country's places, so a county with none of them has no place to keep: it
drops the county and counts it, and drops a state with no county and names it.

## A table is a record of string columns

2026-09-17, Lilleman auf Larv. Applies KISS, for code health.

Its columns are the CSV header and the `INSERT` column list, fixed by the TSV header, so
a table is a record by construction; every column is a string until a typed column
option earns its place. Valid while no table needs a column that is not a string.

## Two categories may name one TSV

2026-09-17, Lilleman auf Larv. Applies the technical principle "one owner per value", for code
health.

Each is a view of the file with its own format and options, at the cost of holding the
rows twice, which is what a category over a register with two natural formats asks for.
Valid while a second view of one register is worth holding its rows twice.

## A cell may read a reference, and each row its own

2026-09-29, Lilleman auf Larv.

Goal 4: facts that belong together come from one draw, so a shop row's `phone` cell reads
`{/sv_SE.phone}` on a Swedish shop and `{/en_US.phone}` on a US one, and the table's
format, the same for every row, cannot say that. Valid while a table's rows need
generators of their own.

## A path is walked once without drawing before it is walked for real

2026-09-17, Lilleman auf Larv.

Goals 12 and 8: a path that fails moves no seeded stream, at the cost of one draw-free
walk per call, compiling its steps into a stack buffer of 16. Valid while that walk
costs little against the draw it guards.

## A locale package imports the data packages it reads, and its `Modules()` returns them all

2026-09-24, Lilleman auf Larv; revised 2026-10-11, when the shipped data became Go packages,
from a bench of a Go test author, a data author and a custom-CLI builder, 3 to 0. Serves
goals 6.2 and 11.2. A locale's `address` reads its country's `geo` tree, so `svse` imports
`geose` and `svse.Modules()` returns both: the Go import graph states the dependency, and a
program passing `Modules()` cannot leave the places out. `svse.FS` alone loads for a stand-in
providing `geo.SE`'s paths, and without one `sv_SE.address` fails at first reach with
`no entry "geo"`; until `todo.md` item 01a2849b-6c75-7224-b7a0-1cfda27256f7 names the missing module in that error, the bare
`FS` works against goal 6.2. Every package exports `Modules()`, so one spelling loads any of
them; a data package imports only the packages it reads. A locale that reads another locale of its
own country, as `nn_NO` reads `nb_NO` (revised 2026-11-14, Lilleman auf Larv), imports that
one instead, and reaches the country's `geo` package through the other's `Modules()`:
`nnno` imports `nbno` and not `geono`. Valid while the shipped data is Go packages a program imports (goal 3.2).

## A locale's `address` binds its country's record once and prints it whole

2026-09-18, Lilleman auf Larv; revised 2026-10-05. Goal 4.3.

A record cannot read another whole and keep its columns, so `sv_SE.address` names the
same four columns as `geo.SE.address`. Its format binds one name,
`{/geo.SE.address as a}`, and prints it whole as `{a}`. Each column reads one part of it,
`{a.street}`, so the country's format is written once and every column describes the
address printed. Valid while a record cannot read another whole and keep its columns.

## `--list` stays a plain list of paths

2026-09-18, Lilleman auf Larv. Serves goal 9.

It is what a script reads, so every line has to be a path that `Fake` takes; a marker
for the tables a `[selector]` follows, or a legend above them, would make the output
something to parse before use. `--help` names the selector spelling instead, and the
Table section teaches it. Valid while a script reads `--list`'s output as paths.

## A layout is always quoted

2026-09-18, Lilleman auf Larv. Serves goal 5.6.

A layout may carry the comma that separates arguments,
`'January 2, 2006'`. A bare `2006-01-02` reads like a third date, and a double-quoted
layout could be quotes printed in the output, so both are refused, naming the
single-quoted spelling. The layout is Go's reference time because the
library renders with it and a Go caller already knows it; its names are English, and a
locale's own month and weekday names are data. Valid while a layout is Go's reference time, which reads like a date.

## A title is a table under `sex`

2026-09-18, Lilleman auf Larv. Serves goal 4.3.

A prefix drawn apart would put `Mr` on a record whose `sex` column says `female`, which
is the disagreement the record exists to prevent; the tables this set already has are
what a title needs, so `en_US.title` links to `sex` as `first-name` does. Swedish and Norwegian have no
everyday sexed honorific, so `sv_SE.title` and `nb_NO.title` are tables as well but carry no `parent`.
A title table's weight column is `share`, not the `count` a name table carries, because the values
are a curated proportion rather than bearers anyone counted. Valid while a title can depend on the person's sex.

## A table owns the spelling of a selector on it

2026-09-18, Lilleman auf Larv. Serves goal 6.

A reference reaches a table by a path that carries no selector — `sv_SE.address` reads
`geo.SE.locality` through its template — so the walk that reached it cannot say where
a reader would type a selector. The table's own location can, which is why it keeps its
path, and why an error names `geo.SE.municipality[1281]` rather than `municipality[1281]`.
Valid while a reference reaches a table by a path that carries no selector.

## `New` requires `WithToday`, and `--today` defaults to the system's date

2026-11-04, Lilleman auf Larv.

Goal 12.1 has a library caller supply the date as it supplies the seed, and goal 9.3 has the CLI fill
it in. A panel of five readers seated as the README's audience chose the spelling: `--today` beside
`WithToday(time.Time)` won four to one over `--as-of` and `WithAsOf`, and all five wanted `--date` least,
since it collides with `{date()}` and `sv_SE.date`. `born` won three to two over `birthdate`, and `age`
and `turns` were wanted least. A date is required even where no template reads it, since a load cannot
promise that the data never will. Valid while goal 12.1 stands.

## A table whose register publishes no frequency draws evenly

2026-09-20, Lilleman auf Larv. Serves goal 4.1.

`misc.httpmethod`, `misc.port`, `misc.httpstatus`, `misc.mimetype` and `misc.tld` weigh
every row alike, so GET is a ninth of the methods drawn. Where a register publishes a
frequency it is read, as `misc.timezone` reads GeoNames populations and
`sv_SE.first-name` SCB bearers. Valid while the registers behind those five `misc` tables publish no frequency.

## `List` advertises direct descents only

2026-09-17, Lilleman auf Larv. Serves goal 5.

`region.municipality.locality` is listed, and `region.locality` resolves too but is not:
the set of every descent through a chain of five tables is every subsequence of it, and
the direct chain is the one a reader can predict from the tables' parents.
Valid while listing every descent through a chain of tables would bury the direct one.

## A path draws through its compiled steps

2026-09-30, larv-review on the comprehension round the maintainer approved on 2026-09-29;
replaces "The path walks are separate loops".
Code health and goal 8: `drawAcrossTables` draws every path that may cross a table, from its
steps, compiled when templates resolve, by
`compiledPath` or, for a caller's path, by `callerPathSteps` into a stack buffer. Both take each
step through `compileStep`, and differ only at a choice: `compiledPath` walks every variant,
`callerPathSteps` the first. On 2026-09-29 one loop over all three walks, switching on a mode field,
leaked `compiledPath`'s leaves and errors with the draw's pins, arm and memo, since Go tracks a
struct's fields as one, and a repeat of a reference path rose from 66 to 106 allocations.
`drawAcrossTables` and `compileStep` take their state as parameters and a step holds no node, so no
benchmark gained an allocation. Valid while Go's escape analysis tracks a struct's fields
as one.

## A name lives in the category binding it, or in the repeat or choice item binding it, and is drawn on its first read

2026-10-03, larv-review in PR #145; approved by Lilleman auf Larv. Goals 5.3 and 5.6.
`bindNames` scopes a name at compile, and a render keeps one `pickFrame` per scope. One
field binds a name where another reads it, `"first": "{/person as p}{p.first}"` beside
`"last": "{p.last}"`, so the scope cannot be the template holding the binding; the category
is the smallest unit holding every field and record column. A choice's item binds a name
for its own reads, picked anew each time the item is drawn; a read outside the item is
refused, since it would see a binding another item leaves out. A pick is drawn on
its first read, so a record's columns, drawn in name order, read one pick whichever binds
it.

The scope is lexical. A read entering a category, by a reference, through a name or from
`Fake`, sees no frame (one render of a scope's picks) opened above it, so a category renders
the same whoever references it. Such a read opens the frames around where it lands: a read through a
name from its pick, so `{n}` and `{n.path}` read one pick of each name inside, and a
reference or `Fake` fresh ones.

A name is a closure. It reaches every field, choice item and repeat nested inside the
scope binding it, bar the field bound to it, and keeps one pick through the draw. A name bound inside a repeat picks
anew on each iteration. A name an enclosing scope binds may not be bound again, so no name
shadows another.
The maintainer ruled so on 2026-10-09.

A pick keeps only the levels a read of the name addresses, so a template draws the same way
under a name as anywhere else (goal 5.2). A read of a name bound to a field stays in the
category's frames, since the field sits inside it.

Valid while names are read only inside the category binding them.

## comprehension floor: every dimension and the overall at 7.0 or above is the target, and blocks no merge

2026-10-04, Lilleman auf Larv; revised 2026-10-18. Serves code health and applies KISS.

Every dimension and the overall at 7.0 or above is the target. The floor blocks no merge, matching `~/.claude`'s decision of 2026-10-13: in `todo.md`, code health weighs the work towards the floor against the other goals, most while the panel's overall score is under 7.0. A paired ruling that rules worse still blocks a merge.

The scoring runs are in [the comprehension history](comprehension-history.md). Locality has been the lowest dimension at every panel since 2026-09-22, and nearly every seat found the rule that a name keeps one pick hardest to follow. Valid while the comprehension floor's target is 7.0.

## Goal 5.1's `{…}` covers `{{`, `}}` and a lone `}`, so the goal names no escape

2026-10-05, Lilleman auf Larv. Serves goal 5.1: everything outside `{…}` prints exactly as
written. Yet `{{` prints `{`, `}}` prints `}`, and a lone `}` is a load error naming `}}`, as
the README's Format string section states. The maintainer ruled the escape implicit in the
goal: doubled braces and a lone `}` belong to the `{…}` syntax, so the goal names no escape and
a lone `}` stays an error. Valid while a template escapes a brace by doubling it.

## Goal 9.2 holds while a first template can be written with no escape; a literal brace still takes `{{` or `}}`

2026-10-05, Lilleman auf Larv. Serves goal 9.2. Goals are aims: it is enough that a first
template can be written with no escape and no options, as `echo 'name: {/sv_SE.person.last}' | fejkdata`
is. A template that prints a literal brace writes `{{` or `}}`, and the goal allows that. Valid
while `{{` and `}}` are the template syntax's only escape.

## Locales start by region: the Nordic countries, then the rest of the EU, then the rest of Europe, then the rest of the world

2026-10-11, Lilleman auf Larv; revised 2026-10-31 to order locales by region, in place of
Ethnologue's ten most-spoken languages; revised 2026-12-03 so the region orders only the
locales no work has started on, and a locale under way stays in its release. Serves goal 3.1.

The Nordic countries are `sv_SE`, `nb_NO` with `nn_NO`, `da_DK`, `fi_FI` and `is_IS`; `kl_GL` joins them as Greenland, a Nordic territory of
Denmark's realm. The
rest of the EU filed so far is `de_DE` and `fr_FR`. The rest of the world filed so far comes
from the old ranking, [the Ethnologue
200](https://www.ethnologue.com/insights/ethnologue200/) for 2026, each language in the
country with the most speakers of it: `en_US`, `zh_CN`, `hi_IN`, `es_MX`, `ar_EG`, `bn_BD`,
`pt_BR`, `id_ID` and `ur_PK`. Egypt and Pakistan are not yet confirmed: `todo.md` item 01a2849b-6c75-7224-b7a0-1d8e2412bb9a
and `todo.md` item 01a2849b-6c75-7224-b7a0-1d948196f30c check each against Ethnologue's country pages before it ships, and
record the result here. A locale no work has started on is never planned into an earlier
release than one of an earlier region that no work has started on either. Within a release,
the plan's scores order the locales, whatever their region. Each locale carries goal 3.1's categories, and its `address`
reads its country's `geo/` tree by reference. Valid while goal 3.1 orders locales by region.

## A country with no open address register covering it whole takes OpenStreetMap's streets

2026-12-01, by the chunk that gave Germany real streets, a plan the maintainer approved. Goals 4 and 4.1: a real
street comes before an invented one, and the decision "The project takes open licences, share-alike ones included"
accepts the ODbL. It replaces the decision of 2026-11-14 under which such a country drew invented streets. `geo.DE` is
the first such country, and the docstring of `data-import/geo-de.py` says how it reads OpenPLZ's extract of
OpenStreetMap and which streets it ships. Valid while the project takes the ODbL.

## The apt, dnf and apk repositories are static files on GitHub Pages, holding the latest release only

2026-10-13, decided by the maintainer. Serves goal 1.1; technical principle: prefer the
vendor-neutral option (`~/.claude/principles/technical-principles.md`). The repositories
are built here, as static files any host can serve: `release-tooling/package-repos.Dockerfile`
signs them with a GPG key (apt, dnf) and an RSA key (apk). A hosted package service would
only save that tooling. GitHub already hosts the code (see "GitHub is canonical, and the
module path names it"), so Pages adds no new vendor. A Pages site holds at
most 1 GB and a release's packages take about 35 MB, so the repositories hold the latest
release only; each GitHub release still carries its own packages, and the image keeps a tag
per version. Leaving Pages costs
each Linux user an edit: their apt list, `.repo` file or apk line names `larvit.github.io`.
Valid while GitHub hosts the code.

## The image is pushed to GHCR and copied to Docker Hub, whose name the README shows

2026-10-14, decided by the maintainer. Serves goal 1.1; technical principle: prefer the
vendor-neutral option (`~/.claude/principles/technical-principles.md`). Docker Hub is
Docker's default registry, so `docker run larvit/fejkdata` works with no host in the name;
that is a capability only Docker Hub has. GHCR stays the image's source, and adds no
vendor while GitHub hosts the code; being OCI, the image moves to another registry by a
change of path. GoReleaser pushes there, and a job of its own copies the image to Docker
Hub, so a Docker Hub failure holds up no other channel. GHCR also serves CI on shared
runners, which Docker Hub's per-IP limit on anonymous pulls blocks. Leaving Docker Hub
costs each user an edit of every `docker run` line and pinned script that names the bare
`larvit/fejkdata`. Valid while Docker Hub is Docker's default registry.

## A known vulnerability in the Go version or a required module blocks a release, even in code fejkdata never calls, and blocks no merge

2026-10-14, decided by the maintainer after Docker Hub flagged v0.1.0's image; revised 2026-10-28 and 2026-11-19. Serves goal 1.1.

`govulncheck -scan module` fails on any known vulnerability in the Go version the gate builds with or in a module fejkdata requires, even one fejkdata never calls: the release binaries carry that Go version, and image scanners flag it whatever the code reaches. It runs on every push to `main` and daily, as the first steps of the release job, which branch protection does not require, and no pull request runs it. So a vulnerability published in Go, or an outage of vuln.go.dev, holds the release and leaves unrelated pull requests mergeable.

On `main`, `release-tooling/file_vulnerabilities.py` files each module's new vulnerabilities as one `security` item in `todo.md`, under the patch after the last release, and a pull request from `security-plan` carries the plan and the changelog to `main` and merges itself. An item whose vulnerabilities are gone moves to `CHANGELOG.md`, so the changelog says what was fixed. The filer splices its item into `todo.md` as text with a Score of 0.0, since CI cannot run the maintainer's plan tools; `rank_todo.py` scores it on the next commit to the plan.

Where no Go version fixes a vulnerability yet, govulncheck has no ignore list: the maintainer drops the release job's step "Stop the release while the report names a known vulnerability" until one does, and records why here. Valid while the binaries are built from the gate's Go version.

## CI releases each update to what a release carries at once, as a fejkdata patch cut from the last release's tag

2026-10-14, decided by the maintainer; widened 2026-10-18 from Go patches to Go minors, modules and GoReleaser, since no patch should wait on a human. Serves goal 1.1.

What a release carries is its Go, the modules `go.mod` requires and the GoReleaser `packages.yml` names. A bump that passes the gate unchanged changes no row of the README's Versioning table, so it is a patch. Renovate merges one to `main` once `gate` passes, save a GoReleaser major, which waits for the maintainer, who chose so on 2026-10-28: it may rename the release assets a consumer's script downloads, which the gate doesn't check. When `main` then carries a newer Go, newer modules or another GoReleaser than the last release, the release job cuts a patch from the last release's tag through `release-tooling/patch_release.py cut`, whose docstring says how the patch is built. A patch ships only the bump, never the work merged since, save the packaging that `main`'s `goreleaser.yaml` gives every release it packages.

A patch waits for a human, cutting nothing, and the job exits 2 until the maintainer cuts a release or fixes the cause, while:

- the patched tree still carries a known vulnerability or fails `docker build .`, such as after `main`'s code was fixed for a Go minor;
- `main`'s `goreleaser.yaml`, which packages the patch, builds for other targets than the release's tree names, a change of supported systems;
- a Go minor's release notes hold a sentence about a built-for system in a shape the script can't read, so the changelog would miss it;
- `main`'s `go.mod` changes more than module versions, which holds back its modules: a module required directly that the release doesn't, which is work merged since, or another line, such as a `go` line raising the lowest supported Go, which is a major.

The job compares with the last release, not with the push, and runs one at a time, so a rerun cuts nothing twice and a missed run is caught up daily.

A patch built with a new Go minor may drop a system the binaries ran on, such as an older macOS. That departs from the technical principles' semver, read strictly, which counts a dropped runtime version as a change to what exists. The maintainer, 2026-10-26, accepted it until 1.0.0, for goal 1.1, and the README's Versioning says so. The release job writes under Unreleased's Breaking each requirement such a minor sets on a built-for system. From 1.0.0 dropping a system is a major; `todo.md` item 01a2849b-6c75-7224-b7a0-1d96275e0ab7 decides how a Go minor that drops one ships then.

Valid while a release carries only its Go, the modules `go.mod` requires and the GoReleaser that packages it.

## Goal 1.1's "where they look" means LLMs first: the ones developers ask, and the coding agents that pick a tool

2026-11-21, Lilleman auf Larv. Serves goal 1.1.

Developers find a tool by asking an LLM, by searching the web and by asking other people.
LLMs come first, in two ways. A developer asks one which tool to use, and a coding agent
picks one by itself while it builds something. A search for "fejkdata" by its own name
found nothing on 2026-11-21, and an LLM asked about fake-data tools named Faker, Mimesis
and Mockaroo instead. So an item that helps an LLM find fejkdata, recommend it for the
right task or use it correctly names goal 1.1. Such an item weighs more than one aimed only
at search engines or word of mouth. Valid while developers choose most of their tools
through LLMs.

## A `todo.md` item names goal 1 in its Moves when it makes fejkdata better for the people using it, not only when it wins more of them

2026-10-18, Lilleman auf Larv. Serves goal 1.

Goal 1 asks for the best fake-data tool there is, and the one developers reach for. Before
this, only items about adoption named it, such as the quick starts and the install
channels. Goal 1 weighs the most, so the data, the errors, the template features and the
docs ranked as if they did nothing for it. Now an item names goal 1 by 1 to 3, beside its
more specific goals, when its user sees the change: a category or a locale, a clearer
error, a template feature or a doc. A refactor, a test or a process change moves code health or
another goal, and names goal 1 only if its user sees a change. The maintainer noted that
goal 1 may then be too broad. Valid while goal 1 asks for the best fake-data tool there is.

## A `slugify` transform makes emails from compound names valid, and the shipped data keeps the compounds

2026-10-21, Lilleman auf Larv; revised 2026-12-03. Serves goal 4.

A compound name such as `Anna Lena` or `von Walden` keeps its space in the email that the quick starts build, which makes the address invalid. `{slugify(x)}` fixes the address where it is built, and the names keep their compounds. It folds each letter by the table `ascii` uses, lowercases what is left, changes every character outside `a` to `z` and `0` to `9` to `-`, collapses each run of `-` and trims both ends, as python-slugify and Rails' `parameterize` do. It takes the base letter, `ä` to `a`, as `ascii` does and cocur/slugify doesn't. Every character of a slug is atext under [RFC 5322 §3.2.3](https://www.rfc-editor.org/rfc/rfc5322#section-3.2.3) and unreserved under [RFC 3986 §2.3](https://www.rfc-editor.org/rfc/rfc3986#section-2.3), so two non-empty slugs joined by `.` form a valid local part.

A letter outside the table splits the name at that letter, and a name whose letters are all outside it slugs to the empty string. `slugify` has no table of its own, so a locale whose names need such letters romanizes them in its data. On 2026-11-25 the maintainer confirmed this for scripts such as Han, Devanagari, Arabic and Bengali: the locale ships a romanized column beside each name, such as pinyin or ISO 15919, and its emails read that column. The Bulgarian and Greek alphabets are in `ascii`'s table instead, so `bg_BG`, `el_CY` and `el_GR` ship no such column.

Valid while every non-ASCII letter of a shipped first or last name has an entry in `ascii`'s table, which `TestAsciiFoldsEveryShippedNameLetter` checks, and RFC 5322 keeps letters, digits and `-` in atext.

## A pull request that changes a workflow or what a release packages runs the Packages workflow as a dry run, and `gate` is `main`'s one required check

2026-10-28, decided by the maintainer. Serves goal 1.1 and code health.

Renovate merges a GitHub Action update itself once the gate passes, so each Action a release runs must run on the pull request that updates it, or wait for the maintainer. Otherwise a broken Action major first fails in a release run, after the tag is published, and a channel the run didn't reach serves the old release. The Packages workflow therefore runs without a tag as a dry run. That run builds everything a release builds and doesn't publish anything. It doesn't read a repository secret, so a pull request from a fork runs it too, and its job's token can only read, so an Action that a pull request updates can't write to the repository or to GHCR.

An update the dry run can't check waits for the maintainer: an Action that publishes, one whose output only such an Action reads, and a runner. `renovate.json` names each, and says why. A pull request that changes Go code runs the slower multi-platform dry run too, and the maintainer accepts that cost.

Renovate merges through GitHub's auto-merge, which waits only for required checks. A reusable workflow's checks take its jobs' names when it runs, and the calling job's name when it is skipped. So no one dry-run check appears on every pull request, and none can be required. The `gate` job in `test.yml` passes once the changelog check has passed, and the tests and the dry run have each passed or been skipped. Branch protection on `main` requires it as the one status check, besides resolved review threads, and a push to `main` releases only once it passes.

Valid while Renovate merges through GitHub's auto-merge, GitHub names a reusable workflow's checks by its jobs, and every job in `packages.yml` that requests a write permission runs only with a tag.

## CI keeps Go's build and module caches between `main`'s runs, and a pull request's build starts from them

2026-10-28, the maintainer, for code health: a gate that finishes sooner is one a contributor waits on less before changing the code again.

A push to `main` saves Go's build and module caches, and a pull request restores `main`'s latest and saves nothing, so a pull request doesn't pay for the upload. Go's caches key every entry on its inputs, so a restored cache replays only work whose inputs are unchanged. With the caches warm, a pull request's Tests workflow took 1m47s to 1m53s on 2026-10-28, and 2m31s with no cache to restore.

A pull request never runs the save, so Renovate leaves an update to `actions/cache`, `buildkit-cache-dance` or its `busybox` image to the maintainer: one that broke them would fail `gate` on `main`, and hold every release. A failed save in `actions/setup-go`, which keeps the Packages workflow's caches, only warns, so Renovate may merge its updates.

Valid while GitHub's cache serves a pull request the caches of its base branch.

## `{n.w}` is refused beside a read of `n` that reads `w` through a name of `n`'s category

2026-11-04, the maintainer. Goals 5.3 and 5.6.

`sv_SE.company` prints its wording through `{registered as r}{r}`, so its `legal` field reads the
word from that pick. The pick is `r`'s, so `{c}` prints `r`'s draw and `{c.registered}` draws its own.
A reader of `{c} {c.registered}` expects the one pick goal 5.3 promises, and each name keeping its
own pick says two, so by goal 5.6 the template fails to load, like `{n.w}` beside the format `{w}-{w}`.

Landing the read on `r`'s pick would make two names share draws. Moving the data's choice a level
down only moves the disagreement to the new level, and leaves users' categories with it.
Valid while each name keeps its own pick.

## The project takes open licences, share-alike ones included

2026-11-19, the maintainer: "we want to use open licenses in general". Serves goal 4.1. A source under an open
licence is taken, CC BY-SA 4.0 and ODbL included. `DATA-LICENSES.md` names its licence and attribution, and the
README says what share-alike asks of a user. This ends the earlier refusal of share-alike data
for streets and for `et_EE`'s names. Valid while the maintainer wants open licences.

## A `hidden` field writes no column and is left out of the listing

2026-11-08, Lilleman auf Larv, as `let`; widened 2026-11-19, and renamed `hidden` the same day; a run's children read it from 2026-12-08. Serves goals 5, 5.3, 5.7 and 5.8.

A record wrote one column per field, so a field there only to be named by another, as `{"ride":…}` is by `{ride.fare}`, showed up as a column nobody asked for. `hidden` holds such fields: they bind and resolve as any field does and write no column. A key in `hidden` and beside it fails to load, so a field has one place. A `hidden` field, at any depth, is also left out of `--list` and the index with every path below it, so a reader tells a path meant to be read from a scaffold such as `misc.ipv6.g`; a read of its path still draws it. A prefix such as `_` would have made a key's spelling carry meaning and changed what a user's own `_x` field means.

A shipped field is moved into `hidden` when only its own category's fields read it, no README text, test or other category reads its path, and it is a piece only the template needs: a syllable half, a digit class, a number's head or tail. A part the README names or a domain gives a name, such as `phone.block` or an email's `local`, stays a field and a column, and so do the pieces that a choice's variants share.

`let` is the option's old name, shipped from 0.4.0 through 0.6.0. A panel of three readers ranked `hidden` first and `let` second. A reader takes `hidden` for a field that is drawn and read by its path yet left out of columns and listings, as a dotfile is, and takes `let` for a binding scoped to its template. `let` stays reserved: a template written with it fails to load and the error names `hidden`, because a bare `let` taken for a field would write a column and change what loads. A later major may free the word.

In a run of linked templates, `/dataset.<parent>` holds the parent's `hidden` fields beside its written columns, so a child reads a value its parent drew and didn't write, such as the key of a third table. A real-world study had recomputed such a key in each child, by arithmetic over the parent's id that tied every template to one layout. A child reads what the field would write as a column, which keeps "drawn and read, never listed": the parent's own output still has no column for it. Every template of a run draws its `hidden` fields for each record, after its columns, whether or not a child reads them. A template's rows then stay the same whatever else the run names, as `FakeRun` promises: drawing only the fields a child reads would have changed a parent's rows when a child was added. They are drawn last so that this extra draw changes no written column of the same record. A hidden field that the `format` binds to a name keeps that name's pick, as before, and a column that reads the name may draw it earlier. The price is that a hidden field which no column reads through a name of the `format` is drawn once more for each record of a run than before, which moves the template's later rows; the changelog's Breaking entry for 0.10.0 says so.

Valid while a data author reads `hidden` as "a field drawn and read, never listed".

## No database or HTTP sink is built in

2026-11-08, Lilleman auf Larv. Serves goal 9, one command line gets you a value, and goal 13,
every runtime dependency is one the standard library can't replace.

`fejkdata` writes JSON, CSV, TSV and SQL `INSERT`s to stdout, and the README shows four common
databases, PostgreSQL, SQLite, MySQL and MongoDB, and an HTTP endpoint reading that output on stdin. A built-in sink would add a driver per database, or an HTTP client with its
authentication and retry rules, each a dependency the standard library can't replace, for a step
`psql`, `sqlite3`, `mysql`, `mongoimport` and `curl` already do. Valid while those tools read
what `fejkdata` writes.

## A date offset is `adddays(d,n)`, and its `d` reads `date` or `born` calls in one layout that reads back

2026-11-08, Lilleman auf Larv.

Goal 5 asks that a template be easy to write and read, and goals 6.1 and 6.4 that a value its rules
forbid fail at load. A panel of four readers, seated as the bulk fixture author, the Go test author, the
JavaScript test author and the hand fixture author, chose a day-offset function four to none over a
`date()` whose bounds read a name and over `calc` on a date: its unit is in its name, and neither `date`
nor `calc` changes meaning. A second panel of three chose the name `adddays` three to none over `days`, `dateadd` and
`plusdays`; `days` read as a count. The same panel chose, two to one, an optional third argument for
the layout, which defaults to `d`'s.

`adddays` parses the text `d` printed, so it reads only what proves one layout at load, and only a
layout that parses back as the day it printed, checked on every day of a leap year and on days in
years 1, 1969 and 9999. It does not read
another `adddays`, whose result could pass year 9999. Valid while goal 5 stands and no builtin but
`date` and `born` draws a date.

## A where clause follows its path: `length 5`, `length 4 to 6`, `not 'cat'` and `not containing 'cat'`, joined by `and`

2026-11-08, Lilleman auf Larv.

Goal 5 asks that a template be easy to write and read. A panel of four readers, seated as the bulk
fixture author, the data author, the JavaScript test author and the hand fixture author, all ranked
first a clause after the path, where `as` goes: `{/en_US.word where length 5}`. Each read
a function form such as `{length(/en_US.word, 5)}` as measuring a length. Each read an excluded `'cat'`
as that word alone, never `concatenate`, and asked for a word of its own, such as `containing`,
before any substring match. The maintainer chose the spelling from that: `length 4 to 6` includes both ends, and
takes `to` since `..` already steps up a level (goal 5.4). A length counts Unicode code points, which Go
and JavaScript count alike. Counting what a reader sees means segmenting graphemes: Go's standard
library doesn't, and JavaScript's `Intl.Segmenter` follows its runtime's Unicode tables, so the two
could count one value differently, which goal 12.2 rules out. Valid while goal 5 stands.

## A unique draw is `unique N` after any `where` and before `as`; its members read `[1]` to `[N]`, and `joined 'sep'` prints them as one

2026-11-08, Lilleman auf Larv; the word renamed on 2026-12-08.

Goal 5.2 keeps `{d},{d}` as two draws, so several different values of one path in one pick take a spelling of
their own, and goal 5 asks that it be easy to write and read. A panel of four readers, seated as the bulk
fixture author, the data author, the JavaScript test author and the hand fixture author, all chose
`distinct N`: they read `pick` as allowing repeats and `take` as the first rows. All four counted
members from 1; two chose `{t[1]}`, one `{t#1}` and one `{t.1}`. For one value, two chose
`joined ','`, one `sep ','` and one `{join(d, ',')}` over a bound name. Release 0.10.0
renamed the word to `unique`, since `unique` is the one word for "never the same value twice", and a
token that writes `distinct N` fails to load with an error naming the rewrite.

The two readers who chose otherwise read `[1]` as a selector's key. On a name bound by `unique`, `[k]` is always a member,
since such a name refuses every other tail. Valid while goal 5 stands.

Members are different values, not different items: each value of a nested choice counts on its own.
`/en_US.word` is a choice of four parts of speech, so counting items would draw different parts of
speech, never three different words.

## `{reword(text,words)}` replaces each word of `text` with one drawn from the path `words`

2026-11-08, Lilleman auf Larv; renamed 2026-11-09.

Goal 5 asks that a template be easy to write and read, and a name that promises more than the call
does misleads its reader. The builtin's output is not anonymised (GDPR recital 26: the person is no
longer identifiable) and not pseudonymised (Article 4(5): the data can no longer be attributed to a
person without additional information, kept separately). Its digits stay, so a personnummer in the
text passes through whole. The name says what the call does to the text.

A panel of four readers, seated as the hand fixture author, the bulk fixture author, the JavaScript
test author and the Go test author, first ranked `anonymize` ahead of `reword`, `fakewords`,
`rewrite`, `scramble` and `mask`; all four read the text first and the word list second, hence
`(text,words)`. Asked again for a name that claims neither term, three put `reword` first and one
`fakewords`. All four put `rewrite`, `scramble` and `mask` last: those names read as rewriting the
digits too, shuffling letters or redacting. `reword` can read as a paraphrase, so the README's
Transforms section says the fakes are random words.

`words` is a path, so the template picks the language of the fakes. Valid while goal 5 stands.

## A where clause also filters a call drawing from an alphabet, reads a name unquoted, and may end in `else` and a fallback

2026-11-09, Lilleman auf Larv.

A program replacing real values needs a fake that holds no part of its original, such as a uuid
holding none of a document's own tokens. The maintainer chose that a template may read those strings
at render, from a name, and may name a fallback. Strings read at render can leave no value to draw,
and goal 6.4 rules out a render error, so a draw then prints the fallback.

A panel of four readers, seated as the Go test author, the JavaScript test author, the bulk fixture
author and the data author, picked the spelling. All four chose `else` over `otherwise`, `fallback`,
`default`, `or` and `??`, last in the clause and before `as`. All four read an unquoted word in
`not` as a name, and a name as its one pick. On a field holding a list, all four leaned to reading
every string, but only 55 to 65 percent sure, so, as goal 5.6 asks, `New` refuses a field there,
and its error shows both meanings: bind the field to a name for one of its values, or quote each
string for every one. A name bound by a joined `unique`, read whole, is refused for the same reason, and its
error lists the members to read. All four wanted the fallback to take a name or a path; `else` takes
a name, so a path is bound to one first. Valid while goal 5 stands.

Without `else`, a path prints an empty string, so no category needs a default. A call prints a
value of its own shape, such as the Nil UUID, which RFC 9562 defines, so a column holding a uuid
still holds one. The fallback or the default may hold one of the strings, as the Nil UUID holds
`0000`; only a render error could rule that out.

Skipping each character that would complete a string can get stuck: `{digits(2)}` avoiding `'00'`
to `'09'` has no second digit after a first `0`. So a call's draw first plans which characters each
position may take, over an Aho–Corasick automaton of the strings, and never retries. The plan costs
about the value's length times the strings' total length times the alphabet's size, which goal 8.3
allows. Each position draws evenly among the characters the plan leaves it, so the values that pass
aren't equally likely. An even draw over them would weigh each character by the count of passing
values it leads to, and a uuid's counts already exceed 2^64.

## One run writes several linked templates through a repeated `--emit <template>=<count>`, and a template reads another's rows with `{/dataset.<template>}`

2026-11-11, Lilleman auf Larv, from a bench of five bulk fixture authors; revised 2026-12-08, when a parent's table began to keep the field behind each column, and 2026-12-14, when the rows moved from `/run` to `/dataset` and `--emit` began to set keys of a template's `dataset`, by the decision that everything is a template. Serves goal 1, and goal 9.1: a repeated flag works like other command-line tools'. The README says what a run accepts and refuses.

- The readers chose the flag 4 to 1 over a manifest file and over a folder of templates, which mixes how many rows with what a row looks like. Since 2026-12-14 the counts also live in a template's `dataset`, which each `--emit` sets a key of, so the flag and the file can't drift: `--print-template` prints the one the flags make.
- All five chose a read of the run's rows by a path, then `{/run.customers as c}` and now `{/dataset.customers as c}`, over a flag that binds one template's column to another's, which makes a template mean a real customer in one run and an invented one when run alone, and over a new keyword, since `as` already binds a name.
- `--emit` is the one spelling no reader read as another thing: all five read `--run` as something that executes, and `--table` names the INSERT target.
- A run refuses data that holds a root entry named `dataset`, and nothing else does: reserving the word everywhere would break data that loads today, which is a major.
- Adding a template to a run doesn't change the rows another template draws under the same `--seed`: each template draws from the seed and its own path.
- Each template's rows come out together, parents first, so a SQL load never sees a dangling key.

The library's `FakeRun`, `Generator.WriteEach` and `Generator.FakeRowsEach` are the run, since the CLI reads only the library's public API. A run loads the data once, after the load `New` makes for the CLI, holding back each category that reads a template's rows until a template first reaches it, and adds each parent's rows to the data as a table at `/dataset.<template>`, parents first. So the engine draws a parent's row as it draws any table's, and a run adds one way to draw: for a template counted per row of its parent, it fixes the parent's row before each record. Before the first row it renders each parent's rows and one record of every other template, which loads every template, and is how a load error comes ahead of any output.

Five limits follow, and each is accepted:

- A parent's rows reach its children as a TSV, so a child reads a null as an empty text and a tab or line break as a space. `todo.md` item 01a2849b-6c75-7224-b7a0-1d569c0ae4a5 will carry those values whole. The table keeps the parent's field that rendered each column, and `adddays` proves a date column's layout by that field, since the text of a cell can't prove one. A typed column's `calc` proves a number column by that field too, so a run whose parent is a template with fields loads or fails the same under every seed. A column that may be null stays unproven. A parent that is a table keeps no field, and its columns are proven by the rows the run wrote.
- The run keeps in memory every row of a parent, with its first column, the column its template's `weight` names and the columns a child reads. Where those leave a row as one empty cell, it keeps every column. On 2026-11-27, keeping every column under `--format pgcopy`, a million orders over a million customers took 10.1 s and 181 MB, inside goal 8.
- Each parent a child reads is rendered twice, and three times where its kept columns leave a row as one empty cell. Keeping its records from the first render was rejected: that holds every record of a parent in memory, beside its rows.
- A category of an indexed source is not read for `/dataset` paths, so a run fails to load where a template of such a source reads another's rows. A table's cell may read them.
- A category that reads `/dataset` renders only in a run. `New` loads the data around it, holding it back as a run does, so `List` leaves it out and a draw that reaches it fails. Loading it outside a run with its `/dataset` reads left empty was rejected: a render would print a customer id of nothing without saying why.

Valid while the README's Audience names bulk fixture authors.

## A table's parent column is read in one pass over its runs of equal cells, and a table larger than one block loads by block from a block index `go generate` writes

2026-11-14, in the chunk that measured the cold start; revised the same day, after a study of bulk speed and data growth. Serves goals 8.3, that a render's cost grows only with the data it reaches, and 8.1, that the first value of any category appears in under 100 ms. Carried out by `todo.md` items 01a2849b-6c75-7224-b7a0-1d8440b5b8dc, 01a2849b-6c75-7224-b7a0-1d85a429e75d and 01a2849b-6c75-7224-b7a0-1d81669db326.

The first reach of a country's streets is the cost; `New` and every later draw are not. At 12c96997 the CLI's first `en_US.address` took 150 ms, and a CPU profile put 72% of a first draw in loading the tables a category reads.

- **One pass over the runs of equal parent cells** proves, links and indexes `geo.US`'s 475,271 street rows in 3.7 ms, where the three phases took about 57 ms. A run is a stretch of adjacent rows with the same parent cell. Chosen first: it is the smallest change and moves no format or output. A table whose rows are scattered must cost no more than before.
- **Load a table by block, from a block index `go generate` writes beside the manifest.** A block is one parent's rows, or a fixed number of rows in a table with no parent column. Chosen second, for every table larger than one block: a spike reached one locality in 13 to 30 µs at 1, 5 and 10 times today's US street table, where the whole-table loader took 1.3 to 1.5 s at 10 times, so each country added later would make its first reach slower. The index states what the whole-table proofs prove. `go generate` and a test run them, and any module may carry an index, so a shipped module still loads as anyone else's does (goal 11.1). A stale index is a load error naming the table.
- **Rejected:** parsing the cells and weights in two goroutines, which saves at most 12 ms; skipping the proofs for shipped data, which goal 11.1 forbids; shipping fewer streets, against goal 3; and a deflated block per parent, which triples a parent's first reach and needs a second loader.
- **The limits the data grows towards:** GitHub blocks a file over 100 MiB, the Go module zip is limited to 500 MiB, and the GitHub Pages site holding the apt, dnf and apk repositories to 1 GB. Item 01a2849b-6c75-7224-b7a0-1d81669db326 asks the maintainer how to split files and modules before the first of them.

Valid while a shipped table is a TSV, and the shipped data may grow by several times.

## Bulk speed comes from fewer allocations, a higher GC target and rows rendered on every CPU, and a weighted draw stays a binary search over cumulative weights

2026-11-14, the agent shipping item 466, from the study of bulk speed and data growth behind the decision above. Serves goal 1, the best fake-data tool, and goal 8.2, a million rows in under 10 seconds on one CPU, scaling with the CPUs. Carried out by `todo.md` items 01a2849b-6c75-7224-b7a0-1d836becef31 and 01a2849b-6c75-7224-b7a0-1d826bc2c712; the rows rendered on every CPU have shipped.

In a CPU profile of the README's eight-column record, garbage collection took about 19%, `mallocgc` 16%, string-keyed maps about 20% and the weighted draw 3.2%. On one ten-column US record fejkdata wrote 79 to 85 thousand rows a second and gofakeit 426 to 465 thousand, whose rows don't hold together. The path, in order:

- **Fewer allocations.** A pick's slots numbered at load and child rows indexed by parent row have shipped. So have a render written into one buffer the draw state keeps, with a record row copied out of it once, and a CSV line written into one builder.
- **A GC target of 400 in the CLI**, unless `GOGC` is set, ran the README's record in 10.6 to 11.2 s where the default took 12.6 to 13.5 s, for 134 to 149 MB where 64 MB was (item 01a2849b-6c75-7224-b7a0-1d836becef31).
- **Rows rendered on every CPU.** Every row is seeded from the run's seed and its row number, so the bytes don't depend on the number of CPUs (goal 12). A worker presets each `{seq()}` counter from the row number and what the first row added to it, and a batch with a row that added something else is drawn again in order, with every row after it. So a `{seq()}` prints what it printed on one CPU, and no load-time walk has to agree with render on how often a row counts. A template of an `--emit` run draws its rows the same way, one template at a time. Seeding each row changed seeded output once, which the README's Versioning section allows in any release. It has shipped: two million CSV rows of four `sv_SE` columns took 15.4 s on one CPU and 2.2 s on sixteen.
- **Publishing the comparison**, with the command that reproduces each row (item 01a2849b-6c75-7224-b7a0-1d826bc2c712).
- **The alias method** for weighted draws gains at most 3% and changes seeded output. Rejected; a weighted draw stays a binary search over cumulative weights.

Valid while a row's cost is its allocations, not its weighted draw.

## The table of every shipped path is a page in `docs/` that the README links

2026-11-21, the maintainer, in the chunk that shipped the table of every shipped path. Serves goal 7, whose counter-signal is that the README grows faster than what ships.

The README stays short, so the table sits in `docs/shipped-paths.md`. All 2,019 paths in the README would take it from 179 KiB to about 390 KiB, and GitHub stops rendering a README at 500 KiB. The page is about 240 KiB, and each country added to the data would add about 20 KiB. `TestDataListingIsCurrent` fails if the page passes 500 KiB.

The maintainer asked that the README link the page clearly and sum up the locales and their most important paths, so a reader finds a path from the README, as goal 7's signal asks. The README's Every shipped path sums them up.

Valid while the full table would crowd the README. The test's message says what to do at the limit: split the page per module.

## A first or last name a language model recalled is listed `real`, as a name in use; only its weight is an estimate

2026-11-21, the agent running the release review of 0.8.0. The principles pass left the choice to the maintainer, and the agent took it without asking, since the project principle on name tables already points this way. The maintainer may reverse it. Serves goal 4, and applies the project principle on name tables with no open bulk file of counts.

Goal 4 calls a value real when it is a thing that exists. A recalled name is one the model gave as a first or last name in use in the country. The principle on such tables already treats the names as names and calls only their weights estimates, so `data-listing/kinds-and-sources.tsv` lists these tables as `real` and its source cell says no register checked them. Listing them `invented` would call names such as `Müller` made up, which misleads more than it warns.

Valid while the recalled tables hold names in use. A name a user reports as not in use is removed. A table with many such reports is listed `invented` until a register replaces it.

## `--null-text` spells a null in `csv` alone, and `csv` quotes a value equal to it

2026-11-25, the agent shipping item 556. Goal 1: a bulk fixture author loads the CSV into MySQL with no extra step.

MySQL's `LOAD DATA`, with its fields enclosed in quotes, reads an unquoted `NULL` as null and a quoted `"NULL"` as text. So `csv` writes a null as the flag's text and quotes any other value equal to that text, a number's too. A text `encoding/csv` would quote is refused, since a quoted field loads as text.

`tsv` is the file a table reads, and a table cell has no null, so the flag is refused there, as under every format but `csv`. A panel of three readers (a bulk fixture author, a coding agent and a hand fixture author) ranked six names. `--null-text` and `--null-as` tied on points; `--null-text` was never ranked below fourth and never read as a switch.

Valid while `csv` is the one record format with a free choice of null spelling.

## `pgcopy` escapes a NUL, and `csv`, `sql` and `tsv` write it as it is

2026-11-26, the agent shipping item 566; kept 2026-12-17 by the agent. Goal 6.4: errors surface when the data loads, never mid-render.

PostgreSQL's text can't hold a NUL. `pgcopy` writes one as `\000`, which COPY decodes and refuses with an error naming the line; a raw NUL made `psql` cut the row short and load the next line glued to it. `sql` has no escape for a NUL, and a refusal there needs an error from a serializer that returns a string. The CLI could check each record, but that copies its columns and fails a run partway, which goal 6.4 rules out. A load can't refuse a NUL either: `json` carries one as `\u0000`, and one draw is written in every format. No format drops or replaces a NUL either: `misc.edge-string-control` draws one to test what a program reading the output does with it. So `csv`, `sql` and `tsv` write a NUL as it is, and the README says what `psql` does with one.

Valid while a serializer returns a string.

## A locale's full numbers are `phone-mobile` and `phone-fixed`, and its prefix tables `phone-mobile-prefix` and `phone-fixed-prefix`

2026-11-26, the agent shipping item 598. Goal 1: a user fills a customer table with numbers of one kind by path, in any locale.

`phone-mobile` and `phone-fixed` named prefix tables in `da_DK`, `de_DE`, `fi_FI`, `fr_FR`, `lt_LT` and `nb_NO`, so item 558 named the full numbers `mobile` and `landline`. Its panel of five readers (a hand fixture author, a coding agent, a validator-facing author, a Python test author and a bulk fixture author) put `mobile` first (three), `mobile-number` (one) or `phone-mobile-number` (one), and each proposed renaming the tables.

A second panel of the same five readers chose between three outcomes: keep `mobile` and `landline`, so that `phone-mobile` still names a prefix table; draw the full numbers from both spellings; or draw them from `phone-mobile` and `phone-fixed` alone. The panel was told that a missing path's error names nearby paths. It doesn't: it reads `no entry "phone-mobile"`. Redone with the real text, four readers chose `phone-mobile` and `phone-fixed` alone, since the name a reader guesses should draw what it says and `mobile` and `landline` had not shipped. One reader chose both spellings. The tables are `phone-mobile-prefix` and `phone-fixed-prefix`, the one break this decision costs, and `CHANGELOG.md` says how to upgrade.

`en_US` can't tell the kinds apart, since mobile and fixed numbers share area codes, so `en_US.phone-fixed` reads `en_US.phone-mobile`. Each locale's `phone` keeps its columns and its shares, and gains no column for the new paths.

Valid while an error for a missing path suggests no nearby path. Item 01a2849b-6c74-7780-9cc0-e6233ad0c0ac ends it: with a suggestion, a guessed `phone-mobile` could fail usefully instead of drawing a number.

## The Swedish, Finnish, French, Polish and US name tables keep every name above a floor of bearers, set so a table holds at most 60,000 rows

2026-11-26, the agent shipping item 561; Poland's tables joined on 2026-12-16, with `pl_PL`. Goal 3 asks that enough data ships, goal 8.1 that the CLI prints the first value of any category in under 100 ms however much ships, and goal 4.2 that no value points at a person.

Each of the five imports keeps every name borne by at least a floor of people (`--first-min` and `--last-min`). Until item 561, the Swedish, Finnish, French and US ones kept the commonest 2,000 first names of each sex and 5,000 last names. A name table has no block index, so its whole file loads on first reach, and with a floor of 5 on every table the first value of `sv_SE.person` took 88 to 143 ms. So each table takes the lowest floor of 5, 10, 20, 50, 100, 200 or 500 that leaves it at most 60,000 rows, which `NameTablesOfCountedBearersHoldUnder60000RowsEach` in `internal/moduletest` holds. `sv_SE.last-name` takes 50 instead of 20, since `sv_SE.company` is the slowest first value of any locale. The price is bearers: of those a floor of 5 would keep, `sv_SE.last-name` keeps 77.2%, `fr_FR.last-name` 81.5%, `pl_PL.last-name`, at 100, 81.5% and `en_US.last-name` 90.4%.

No floor is below 5, since a name with fewer bearers can point at a household. A name borne under both sexes has a row for each, and a row under the minority sex weighs its real count, so a man named Anna is as rare as the register says.

Valid while a name table loads whole. `todo.md` item 01a2849b-6c75-7224-b7a0-1d8440b5b8dc gives a flat table fixed-size blocks, and then the floors are chosen again.

## A record writes its columns in the order its template lists its fields, a table writes them in the order of its header, and both draw them in name order

2026-11-26, the maintainer for the order, and the agent shipping it for a table, a key written twice and a struct. Goal 5: a reader predicts the columns from the template, and a `LOAD DATA` column list follows it.

Columns came in name order, because a JSON object decodes into a Go map, which keeps no order. `internal/jsonvalue` now decodes an object with its keys in the order written, and a record's columns follow them, in every format and in `Columns()`. No flag switches back to name order: the written order is the one a reader expects, and a second order is one more thing to learn.

- A record still draws its columns in name order. A seed then draws the same values wherever the template lists a field, and moving a field moves only its column.
- A table has no fields in its JSON, so its columns follow the header of its TSV, which is the order its author wrote.
- A key written twice in an object keeps its first place and its last value. The last value is what `encoding/json` kept before, and the first place is where JavaScript's `JSON.parse` puts it.
- A struct that `FakeStruct` fills keeps name order inside the engine. Nobody sees that order: each value lands in its Go field by name.
- `testdata/shipped_shape.txt` lists the columns of each shipped record, a table's included, in the order it writes them, so a change that moves one shows in the pin, and the README's Versioning table calls it a major.

Valid while a template is a JSON object and a record's columns are its fields.

## The Python package is a wheel per platform carrying the CLI binary, built by `release-tooling/python_wheels.py`, and `render` requires `seed` and `today`

2026-11-26, the agent shipping item 551; the maintainer chose, in the item, a wheel that carries the binary; revised 2026-12-22, by the maintainer's decision of 2026-12-18 that a call returns every outcome and never raises. Goal 1.3, with goals 12.1, 12.2 and 13.

The package is one wheel per platform GoReleaser builds, and pip installs the one for its platform. Each carries that platform's CLI binary, and `fejkdata.render` runs it with the template on its stdin. Every template feature and all the shipped data then reach Python in the release that ships them, and the bytes are the CLI's own.

- `release-tooling/python_wheels.py` writes the wheels with the standard library. A wheel is a zip with three metadata files, and a build backend would be a tool to pin and update for no gain. The repository has no `pyproject.toml`, and there is no source distribution, since one could not carry a binary.
- `seed` and `today` are required keywords. Goal 12.1 has the caller supply everything that changes the output, as `New` requires `WithToday`.
- `template` is a string, as on the CLI's stdin. A dict would need a rule for which strings are JSON and which are format strings, and goal 5.7 has fejkdata not guess.
- A keyword of `render` passes the CLI flag of its name, and `render` doesn't re-implement any refusal of the CLI, so each rule has one home. Panels of three readers picked these spellings.
- `render` and `paths` return a `Result` with the fields `value`, `warnings` and `error`, and never raise, as the project principle on a call's one typed return asks. `error` is a `FejkdataError`, which stays an `Exception` so that a caller who wants one writes `raise result.error`. It carries `message`, and the CLI's exit code as `returncode`, as `subprocess` calls it. Arguments the signature refuses, such as a missing `seed`, have 2, the CLI's code for misuse, and so does a template or a `today` of the wrong type. Python raises a `TypeError` for the first kind before the call runs, so `_returning_result`, the one decorator on every public call, checks the arguments against the signature first, and the typed signature stays for mypy. `returncode` is `None` where the CLI gave no exit code, as when the binary doesn't run or `data_path` has the wrong type: no number is true there, and `-1` and 127 read as a signal and as the binary's own code. `Result` is one class and no union of two. Run on 2026-12-23, `mypy --strict` narrowed `value` in such a union after `if result.error is not None`, but not after the `if result.error:` that the README shows, so a union would add two classes for part of the gain. The npm entry below names the panel that picked the three fields.
- The binary is not put on `PATH`: a `fejkdata` command from pip beside one from Homebrew would be two versions under one name.
- The macOS platform tag names the oldest macOS the release's Go runs on, so a Go minor that raises that floor raises the tag with it.

Valid while GoReleaser builds the CLI for the six platforms and the CLI reads its template on stdin.

## The npm package is the CLI built to WebAssembly and run through `cli.Execute`, loaded once by `await load()`, with a synchronous `render` that requires `seed` and `today`

2026-11-27, the agent shipping item 549; revised 2026-11-28, by 0.9.0's release review, to run `cli.Execute`. The maintainer ruled on 2026-11-25, in the item, that one package, `@larvit/fejkdata`, carries all the data. Goal 1.2, with goals 3, 12.1, 12.2 and 13.

`npm-package/wasm` builds to one WebAssembly file whose single function runs the CLI once: `cli.Execute` over the arguments, the template as stdin, and the shipped modules. The header of a CSV and the framing of SQL are the CLI's, so calling the CLI is what makes the bytes the same, and every template feature reaches JavaScript in the release that ships it.

- `cli.Execute`, `cli.RecordDrawer` and the parsers `cli.ParseSeed`, `cli.ParseToday` and `cli.ParseRepeat` are exported for the bridge: a WebAssembly program has no process arguments or standard streams that `cli.Main` could read. The bridge reads `Execute`'s `Outcome`, so no rule of the CLI is written a second time in it.
- A panel of three readers chose `const fejkdata = await load()` and a synchronous `render` over a `render` that returns a promise, and over an import that waits for the WebAssembly, which breaks `require` and stalls a browser page on the download.
- `today` is a string or a `Date` read by its UTC day, since a local day makes a laptop and CI disagree. `seed` is `number | bigint`, a number refused unless it is a safe integer. The error carries `exitCode`, since Node's `error.code` is a string.
- A render keeps no state: each call builds a generator anew, so a seed and a day mean the same in every call, as goal 12.1 asks.
- One render returns at most 2^29 - 24 bytes, V8's string limit, the shortest among the engines. Without the cap, V8 threw while taking the result, the Go buffer stayed allocated, and a second such render ended the program.
- An error's message leaves out the advice that helps only at a shell, which `testdata/shell_advice.json` lists.
- `wasm_exec.js` is copied from the Go that compiled the file, since the two must match.
- Node's `fetch` refuses a `file:` URL, so Node and Bun read the file through `process.getBuiltinModule`, which no bundler follows. Node has it from 22.3.0, which `engines` names.

The decision "The npm package's API is `load({ data, files })` and the stateless `render`, `fake`, `records` and `paths`, with `isTemplate`, a `kind` on `FejkdataError`, ES modules only, and types that complete a shipped path" revises this entry's API: `load` takes options, and `render` gains `fake`, `records`, `paths` and a package export `isTemplate`. Since that decision's revision of 2026-12-22 each call returns a result, so the line reads `const { value: fejkdata } = await load()`. Its other spellings stand.

Valid while Go's WebAssembly needs `wasm_exec.js` and the built file loads in well under a second.

## The Python wheels go to PyPI from the `pypi` job of `test.yml` through trusted publishing, wheels only, under `MIT AND LicenseRef-fejkdata-data-licenses`

2026-11-26, the agent shipping item 552; the maintainer registered the project on PyPI and approves its public texts. Goals 1.1 and 1.3, with goal 13.

- The job holds no token. PyPI trusts the repository, the workflow file `test.yml` and the environment `pypi`, and takes GitHub's short-lived token. PyPI "cannot currently" take a reusable workflow as the publisher (https://docs.pypi.org/trusted-publishers/troubleshooting/), and `packages.yml` is one, so the upload is a job of `test.yml`. A Packages run started by hand uploads no wheel.
- The job skips a file PyPI already holds, so a rerun after a half-finished upload passes. PyPI never takes a file name twice, so a bad version is yanked, not replaced.
- `License-Expression` is `MIT AND LicenseRef-fejkdata-data-licenses`. The code is MIT, and the binary holds data under some twenty licences, several with no SPDX id, such as a statistics office's terms of use. A list of SPDX ids would be false the day a table with a new licence ships. So the `LicenseRef-` id stands for `DATA-LICENSES.md`, a `License-File` of every wheel.
- No source distribution ships, since one could not carry the binary.
- A new Python adds its classifier by hand. `Requires-Python` has no upper bound, so pip installs the package on a newer Python before then.
- PyPI allows 100 MB a file and 10 GB a project (https://docs.pypi.org/project-management/storage-limits/). Each release, a patch release too, adds six wheels of about 111 MB together, so the project fills after some 90 releases. Then ask PyPI for more room or delete the oldest versions.

Valid while PyPI's trusted publishing doesn't take a reusable workflow and the project stays under 10 GB.

## The npm package goes to npmjs.com from the `npm` job of `packages.yml` through trusted publishing, with `test.yml` as its publisher

2026-11-27, the agent shipping item 550; the maintainer owns the npm organization `larvit` and approves the package's public texts. Goals 1.1 and 1.2, with goal 13.

- The job holds no token. npm's trusted publishing takes GitHub's short-lived token, and for a reusable workflow it "checks the calling workflow's name" (https://docs.npmjs.com/trusted-publishers). So the package's publisher on npmjs.com names this repository, `test.yml` and the environment `npm`, and a Packages run started by hand, whose caller is `packages.yml`, doesn't publish.
- Trusted publishing needs npm 11.5.1 and Node 22.14.0 or later on a GitHub-hosted runner, so the job runs in the `node` image the Dockerfile tests the package in.
- The package's publishing access is "Require two-factor authentication and disallow tokens", which npm recommends, so no token can publish.
- The job skips a version npmjs.com already holds, so a rerun passes. A bad version is deprecated with `npm deprecate`, which npm recommends over an unpublish, and the fix ships as the next version.
- CI releases only `X.Y.Z` versions, so each publish takes the `latest` dist-tag. npm 11 refuses a prerelease without `--tag`, so a prerelease, should CI ever cut one, fails the job until it names a tag.
- The tarball carries the licence files every Python wheel carries, under the wheel's licence expression. `publishConfig.access` is `public`, so the scoped package is public whatever the access the publishing account defaults to.
- npm refuses a dry run too where it holds the version, so a pull request's dry run packs version `0.0.0-dry-run` under the tag `dry-run`.

Valid while npm's trusted publishing checks the calling workflow and CI cuts no prerelease.

## The npm package's API is `load({ data, files })` and the stateless `render`, `fake`, `records` and `paths`, with `isTemplate`, a `kind` on `FejkdataError`, ES modules only, and types that complete a shipped path

2026-11-27, the agent running the panel; the maintainer asked for the panel and put it in 0.9.0, the first version on npmjs.com; revised 2026-11-28, by 0.9.0's release review, to set `kind` from the stage; revised 2026-12-22, by the maintainer's decision of 2026-12-18 that a call returns every outcome and never throws. Goals 1.2, 6, 12.1 and 12.2, and 13, which holds because no call takes a dependency. It revises the decision "The npm package is the CLI built to WebAssembly and run through `cli.Execute`, loaded once by `await load()`, with a synchronous `render` that requires `seed` and `today`" where it differs, and keeps the rest of that entry.

A panel of five fresh readers picked each spelling over two rounds, seated as a Node and Vitest author, a Jest and CommonJS author, a browser author, a Bun and Deno author, and a coding agent that reads only the README and the `.d.ts`.

```ts
const { value: fejkdata } = await load({ data: ["sv_SE", "misc"], files: { "mydata/users.json": "…" } }); // both optional
fejkdata.render(template, { seed, today, repeat, format });  // text, as render is today; each call returns a result, { value, warnings, error }
fejkdata.fake("sv_SE.address.postal-code", { seed, today }); // one value, as Go's Fake draws it
fejkdata.records(template, { seed, today, repeat });         // template: JSON text or an object; rows as plain objects, by entry for a dataset
fejkdata.paths();                                            // a string[] as its value, what `fejkdata --list` prints for the same data
isTemplate(text);                                            // a package export: needs no load
```

- **The calls follow Go's.** `render` is `FakeTemplate` with `repeat` and `format`, `fake` is `Fake`, `records` is `FakeRows`, or `FakeRowsEach` where the template declares a `dataset`, `paths` is `List` and `isTemplate` is `IsTemplate`, so the same call means the same in both. A `fake` that takes a path and an `isTemplate` are a second spelling beside the template, against goal 2.2, as Go's are today, and item 01a2849b-6c75-7224-b7a0-1d68c9929b60 ends the path spelling in both at once.
- **Stateless calls, not a generator** (3 of 5). A generator that draws the next value makes a value depend on the tests that ran before it and on parallel workers. A generator is additive, so it waits for a user who asks.
- **Data at load.** `data` names shipped modules, and naming one loads the modules it reads, goal 11.2. `files` layers over the shipped data as `WithDataFS` does, so it replaces a shipped path of the same name without saying so, against goal 11.3, until `todo.md` item 01a2849b-6c75-7224-b7a0-1cf70df8872a ends it. A folder option was refused by 5 of 5, since it throws in a browser.
- **Records.** Every `integer` column is a `bigint` (4 of 5): a column's type never depends on its value, and a value above 2^53 stays exact. So `records` reads the library's columns or parses the CLI's text exactly, never through `JSON.parse`.
- **Results.** Every call returns `{ value, warnings, error }` and none throws, as the project principle on a call's one typed return asks: `load`, `isTemplate`, `render`, `fake`, `records` and `paths`. On 2026-12-22 a panel of four fresh readers, seated as a TypeScript test author, a plain JavaScript author, a coding agent and a Python test author, each picked these three fields over the three with an `ok` flag beside them, over `data` for `value`, over a field named after each call such as `text` and `rows`, and in Python over a tuple that unpacks. `ok` says what `error` says, `data` is already `load`'s option, and a field per call has to be looked up. `value` is `undefined` exactly where `error` is set, typed as a union so that a check of `error` narrows it. An argument of the wrong type, once a `TypeError`, is a `FejkdataError` of the kind `"misuse"`, and whatever else the runtime throws, such as a WebAssembly program that doesn't start, is one of the kind `"other"` with the thrown value as its `cause`; an `"other"` the CLI's own exit gives has no `cause`. `isTemplate` returns a result as well, so `if (isTemplate(text))` is always true, which all four readers named as the mistake they would make: one channel for every call outranks that risk, and the README says to read `value`. `FejkdataError` stays an `Error`, so a caller who wants an exception writes `if (error) throw error`.
- **Errors.** `FejkdataError` carries `kind`: `"misuse"`, `"load"`, `"limit"`, `"internal"` or `"other"`, set from the stage of the CLI's `Outcome`, since the exit code doesn't separate them. A test reads `kind`, not `instanceof`, since a test runner or bundler may load two copies of the package.
- **ES modules only** (4 of 5). The Jest and CommonJS seat dissented: it holds that Jest's own loader can't import an ES module without a build change. That claim wasn't tested, and the maintainer chose ES modules only regardless, which also keeps a second copy of the package out of a bundle.
- **Types.** `ShippedPath` is the union of the shipped paths, which `go generate` writes. Where a path stands alone the type is open, `ShippedPath | (string & {})` (5 of 5): an editor completes a path, and a path of one's own `files` still compiles. A closed type got 0 of 5.
- **Left out**, each additive: a seed as a decimal string, a `seed` and `today` bound at `load`, and a URL for the WebAssembly. Goal 12.1 refuses a `today` that may be left out, and goal 5.1 a bare path as a record template's value.

Valid while each call draws from its seed alone, with no state between calls, no user asks for a stateful generator, and item 01a2849b-6c75-7224-b7a0-1d68c9929b60 has not shipped.

## One `RecordWriter` frames every record format, and a format's options are fields of its value

2026-11-28, the agent shipping item 613. Code health, and the decision "The CLI reads only the library's public API".

`NewRecordWriter(w, format)` holds what a format writes around its records: the `[` and `]` of JSON, an `INSERT` per 1000 rows, the `\.` that ends a COPY block, and the output of a run with no record. The format is a value, `CSV`, `JSON`, `NDJSON`, `PGCopy`, `SQL` or `TSV`, and an option is a field of it, such as `CSV{NullText: "NULL"}` or `SQL{Table: "users"}`. So a new option adds a field, never a method. That keeps it a minor, which only adds. `Record` keeps its line methods until a major, and no new one is added to it. `Record.CSVLineNull` was never in a release and is removed.

`WriteHeader(r)` writes a CSV or TSV header without a row, for a file with no record. It takes a record because the column names come from one. Under any other format it doesn't write anything: an `INSERT` or a `COPY` statement with no row is not valid output. `Close` ends the output once, and a `Write` after it fails.

A panel of three readers seated as a Go test author picked every spelling, all three alike:

- the format as a bare struct, over a `Format` suffix and over a constructor per format;
- `NullText` over `Null`, which read as a switch;
- `Close` over `Flush`, `End` and `Finish`, as `gzip.Writer` ends its stream;
- `WriteHeader` over `Header` and `Columns`.

Rejected: a `Record` method that takes every CSV option. Each new option changes or adds a method.

Valid while every format's framing can be told from the count of records written so far.

## A path holds the `invalid` kind only where `invalid` is a whole word of its name, and `misc.edge-name` holds the odd names, `misc.edge-name-invalid` the ones a validator should refuse

2026-12-03, by the chunk of item 567. Serves goal 4, whose fourth kind is invalid: wrong on purpose, shipped only under a path that says `invalid`.

`internal/shipped`'s listing refuses a path whose kinds hold `invalid` while no word of its name is `invalid`, and one that says `invalid` while its kinds don't hold it. A word is what a dot or a hyphen cuts a path into, so `misc.edge-name-invalid` and `misc.edge-name-invalid.breaks` say it. The rule checks the label, not what a category's format reads: no shipped category reads `misc.edge-name-invalid`, so a user who writes `invalid` has asked for an invalid value. A field of an invalid table holds the kind too, as `breaks` does, though its sentences are true rules, since its path says `invalid`. The kind word `invalid` joins `real`, `valid` and `invented` in `testdata/listing_shape.txt`, as a minor: it adds a word and doesn't remove one.

A panel of four readers, seated as the validator-facing author, the coding agent, the hand fixture author and the data author, chose the spellings. Three of four chose `misc.edge-name` over `misc.edge.name`, `misc.odd-name` and `misc.falsehood-name`: it is flat like `misc.iban-test`, and `edge` is the word they already use for a boundary case. The data author chose `odd-name`, since `edge` could cover the invalid rows too. All four chose `misc.edge-name-invalid` over `misc.invalid-edge-name` and `misc.invalid.edge-name`, because it sorts and greps beside its sibling and ends in the kind's word. All four chose `breaks` over `assumption`, `falsehood` and `tests`: a row breaks the belief the column holds. Two readers saw `edge` read as a graph edge or the Edge browser, and the odd-names section of `docs/locales/misc.md` says the tables hold edge cases.

`misc.edge-name` is `invented` and holds made-up names, each breaking a belief about names. `misc.edge-name-invalid` is `invalid` and holds five: an empty name, digits, question marks and two with markup. Each has a `breaks` column: the odd names' holds the belief the row breaks, written as the belief, and the refused names' holds the rule the row breaks. The beliefs are of the kind `awesome-falsehood`'s articles on names list. No row is taken from a person, and none holds a character a TSV cell can't carry: the strings with a tab, a line break or a NUL are in `misc.edge-string-control`. Default draws keep their real weights, because no category reads either table; a user mixes odd names in with the weights of a choice.

Rejected: a `sv_SE.edge` beside `misc`, since an odd name isn't tied to a country, and the names in other scripts, `misc.edge-name-script`, belong in `misc` too.

Valid while the panel's words read as the audience writes them.

## An invalid path sits beside the valid path it breaks, with `invalid` last

2026-12-08, by the chunk of item 593. Applies the project principle that a spelling follows the convention its writer already knows, for goal 4's invalid kind.

`misc.creditcard-invalid` sits beside `misc.creditcard-test`, `misc.iban-invalid` beside `misc.iban-test`, and a national id's invalid path in its locale, such as `sv_SE.personnummer-invalid`. Every seat of a reader panel picked this over `misc.invalid-iban`, `misc.iban-test-invalid` and one `misc` path holding every locale's ids. Asked for the path before seeing the candidates, each seat wrote this one, having learnt `-invalid` from `misc.edge-name-invalid`. A shared path of ids would hand a Swedish validator's test a French NIR.

Valid while the panel's words read as the audience writes them.

## A phone number's digit groups are drawn once, and each form joins them; a spaced code holds a digits-only twin column, and a table whose rows take subscribers of different lengths links to `phone-subscriber-length`

2026-12-08, by the chunk of item 820. Serves goals 1 and 3.1, and code health.

`phone-mobile` and `phone-fixed` of every locale hold four forms of one number: `national`, `international`, `e164` and `national-number`. `e164` is the international form without its spaces, and `national-number` is `e164` without the `+` and the country code. The language has no transform that strips spaces, and a table cell holds no fields. So the number's category draws each digit group once, into a hidden field or a name, and each form joins the groups: with spaces in `national` and `international`, without in the other two.

Three shapes follow, by what the locale's tables hold:

- A code with no space in it is read as it is. Where the subscriber's groups come from depends on the locale. In `de_DE` and `en_GB`, the row's `subscriber` cell draws digits with no space, read once through the row's name. `fi_FI`'s two categories and `sv_SE.phone-fixed` bind an item of `phone-subscriber`, which prints the groups with spaces and its `digits` field without them. Every other category draws the groups into hidden fields of its own, or forwards another locale's or kind's number, as `nn_NO`'s and `en_US.phone-fixed` do.
- A code written with a space, such as `34 2` in `da_DK.phone-mobile-prefix` or `6 39 98` in `fr_FR`'s `ndc`, has a second column that holds it without: `prefix-digits` beside `prefix`, `ndc-digits` beside `ndc`. The imports of `da_DK` and `nb_NO` write both from one value. The tables of `en_GB` and `fr_FR` are written by hand, and `PhoneDigitsColumnIsItsColumnWithoutSpaces` in `internal/moduletest` holds each pair equal.
- Where the rows of one table take subscribers of different lengths, as in both prefix tables of `fi_FI`, `lt_LT.phone-fixed-prefix` and `sv_SE.phone-area`, the table has a `phone-subscriber-length` column that links it to a table of that name. The number's category is a choice with one item per length. An item draws a code whose subscriber numbers take that length, `{.phone-subscriber-length[5-7].phone-area as a}`, and then the groups of such a subscriber number. Its `weight` is the count of the table's rows with that length, so every row is drawn as often as before. `internal/moduletest/locale_phone.go` holds the weights to those counts.

The `subscriber` cells of those tables, of both prefix tables of `fr_FR` and of `lt_LT.phone-mobile-prefix` stay for a template that reads a row alone. The number's category no longer reads them.

Rejected: a `subscriber-digits` cell beside `subscriber`. A row's two cells draw apart, so the two forms would show different digits.

A bench of three readers picked `phone-subscriber-length`, its keys such as `5-7`, `prefix-digits`, `ndc-digits` and `subscriber-start`, each by a majority: a data author, a fixture author and a coding agent.

Valid while no transform strips spaces from a value, a cell holds no fields, and a row's cells draw apart.

## `unique` is the one word for "never the same value twice": in a token within one value, on a record column across a run's rows; the `.unique` paths go, and a minor before 1.0.0 may change what exists

2026-12-08, Lilleman auf Larv.

`distinct N` kept one render's members apart, and `email.unique` and `username.unique` kept a run's rows apart for two categories by a counter. Two words for one idea read as two features (goal 5), and a counter in every address reads as fake. So:

- **One word, scoped by where it is written.** In a token, `{day unique 2 joined ','}` draws different members of one value, as `distinct` did in 0.9.0. On a record column, `"unique": true` keeps every row of the run different. No scope parameter: the place says it.
- **A column's pool is counted at load.** A pool small enough to list is dealt in a seeded shuffle, so `--repeat` equal to its size prints every value once; a larger one is redrawn on a collision, seeded from the row number and the attempt, so the bytes don't depend on the CPUs (goal 12). A run asking for more than the pool allows is refused at load, and the error names `{seq()}` as the fix (goal 6.4).
- **This ends "No column is declared unique; `{seq()}` makes a column unique"** (2026-11-08). That entry refused the column for two reasons. The first was that running out would be an error mid-render. A run now knows its row count before its first row, so the CLI refuses it before it writes a row, and `Write` returns the refusal before it draws one. Two draws know no count. `FakeRows` returns an error from the call that finds no value left, and `NewRecordTemplate`, whose `Fake` returns no error, refuses a unique column. A redrawn column's values are weighed by how often a draw prints each, or by an upper bound on that where a read depends on a value the load can't know. A run of N rows is refused at load where the column's N-1 likeliest values weigh more than three in four together, with the shares of a record's redrawn columns added. In a run that is admitted, a row then fails all 101 draws with odds of 0.75^101 at most, about 2.4e-13. A single figure such as 1/Σp² would refuse runs that finish, since a locale's `email` mixes a few heavily weighted forms with one large one. Where the count is known, a run can still stop at a row drawn 101 times without a new value, in three kinds of column. One joins several drawn parts, whose picks may join to one text. The load lists no such texts, since that would take joining each part with each. Refusing the column would refuse a locale's `email`, so the load warns about each such column instead, in a run too short to stop too. The second is of one part and prints more text than the load compares. It is counted by its picks too, and warned about in a run of two rows or more. The third is a choice with an item that reads the parent row a `per` fixes: that item is counted by its picks, and the column gets no warning until item 01a2a54a-f94a-7353-bade-91ea55180f2d ships. The second was that remembering every value makes a run's cost grow with the run, which that entry read as against goal 8.3. That reading was too strict. Goal 8.3 keeps a render from paying for data it doesn't reach. A row of a unique column reaches the value every earlier row printed in that column: that is what `unique` asks. So a redrawn column's set, a 64-bit hash per row, is within the goal, as the parent rows a run keeps for its children are (the decision "One run writes several linked templates…"). Only a run with a redrawn column pays for it. A dealt column keeps only its list, and `{seq()}` still makes a column unique by construction, without that memory. A row's time doesn't grow with the run's length, and the README states the memory's bound.
- **`email.unique` and `username.unique` are gone.** They never shipped in a release. The locales' pools grow instead, so a million-row run can mark them `unique`: the load admits a million unique rows of every locale's `email`, and of every locale's `username`. Each of these counts at least 2 million values.
- **Before 1.0.0, a minor may change what exists**, listing each such change under Breaking, as semver allows for 0.y.z. Rejected: keeping `distinct` as a second spelling until 1.0.0, which leaves two words for one idea in every template a reader meets.
- **`--repeat` stays.** A template's `repeat` composes one string, and a record's row count belongs to the command line, so one template serves ten rows and a million. Rejected: removing `--repeat` for a count in the template.

Valid while fejkdata is below 1.0.0 and a run's rows are rendered by one process.

## Everything is a template: a record declares its `columns`, and the template being run its row count by `repeat` and its formatter by `output`; each output flag of the CLI sets one key of it, and a template declares the records one run writes together by `dataset`

2026-12-08, Lilleman auf Larv.

The founding principle: one declarative language describes every output, and the CLI's flags are shortcuts that generate parts of it. Goal 2.2 already says everything fejkdata renders is written as a template; this extends it from the value to the output.

- **What a template holds.** What is written: a record's `columns` in place of `"format": ""`, its row count as `repeat`, its formatter as `output`, as `"csv"` or `{ "sql": { "table": "app.users" } }`, and the records one run writes together as a `dataset`, read at `/dataset.<name>`.
- **A record's `columns`.** A template takes `format`, as text, or `columns`, as a record, never both. Beside `columns` it holds only options, so a field that writes no column stays under `hidden`. A `format` with fields beside it is still a template seen as columns, as the shipped categories are. An empty `format` with fields beside it, how a record was declared before, fails to load at any depth, and the error prints that record rewritten, with every record inside it. That error is the converter this fence ships: the fix moves fields, which is more than one local edit.
- **Where `repeat` and `output` count.** At the top of the template being run, where the load splits them off with `separator` before it compiles the rest: `Generator.Write` writes that many rows through that formatter, and the CLI hands `Write` a JSON object on its stdin. A record formatter ignores a template's own `separator`, as it did under `--format`. A template read by a reference or nested in another is a value, so its `repeat` joins renders into one value, capped by `MaxRepeat`, and its `output` is checked and then ignored. `NewTemplate` returns one render, so it treats the template it is given as a value too, and `NewRecordTemplate` returns one record, so it refuses a `repeat`. `--table` and `--null-text` without `--format` each set one setting of the object's own `output`.
- **What stays outside.** Seed, date and data, which the caller supplies (goal 12.1), and where the bytes go: stdout or `--out-dir`. A template that names files can't run in a browser.
- **Flags generate keys.** Each output flag sets one key, replacing what the file wrote there, silently: `-n` sets `repeat`, `--separator` sets `separator`, and `--format`, `--table` and `--null-text` set `output`. `--print-template` prints the template that stdin and the flags make, and the CLI hands that template to `Write`. Text on stdin that is not a JSON object is `{ "format": <it> }`, so a first value needs nothing new (goals 9, 9.2). A JSON array or `null` can't be a `format`, so a text run makes it a field named `stdin` that the format reads. A bare number or boolean among the array's items is text when the array stands alone, and a field would refuse it as text or a typed value, so the CLI writes it into the field as the string that spells it. Every text run wraps it so, with a flag or without: the field draws other values for a seed than the array alone would, and a flag must not change what a seed draws. A flag that would change the template's shape is refused, naming both sides: `-n` beside `dataset`, and `--emit` beside a template that declares none, such as one with `columns`.
- **Formatter, not format.** csv, sql and the rest frame and escape columns; `format` already holds a template's text, so the key is `output`.
- **Names.** `dataset`, by a board of four readers seated as the audience, 3 to 1 over `records`, with `related`, `linked`, `entities` and `collections` behind: `related` read as ORM relation settings, `emit` and `run` say nothing of what the run does, and `tables` speaks only to databases. "Data" already means the category files a template reads (`--data-path`), so the docs and the error for an undeclared `/dataset.<name>` say it reads the rows this run wrote.
- **A dataset.** Only the template being run declares one, beside nothing but `output`: an entry holds its own `repeat`, and the top's `output` names the one formatter of the run. An entry is a record written in place or one reference to a category, so a run needs no data directory and a folder of templates still works. Its key is the name its rows are read by, and its table and file name. `--emit T=N` sets `dataset.T.repeat`, `--emit T=N/P` the `per` beside it, and `--table T=target` the `table` of that entry's `output`; an entry the dataset lacks is added as `{ "format": "{/T}" }`. `Generator.WriteEach` writes a dataset to a writer per entry that the caller opens, since a template names no file. `FakeRun` and `Emit` stay beside it until `todo.md` item 01a2849b-6c75-7224-b7a0-1d68c9929b60.

Breaking changes are allowed before 1.0.0 by the decision above. Valid while fejkdata is below 1.0.0.
