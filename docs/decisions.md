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
valid JSON so a stray copied bracket never swallows a tag — it doesn't name anything, and says
so. Reserving the characters whole — though only a leading one
could collide — keeps one simple name rule instead of a leading-position special case.
A JSON string stays a template even where its bare text renders alike, `"x {/a}"` beside
`x {/a}`: inside the quotes, `\t` and `\n` let a one-line template write a tab or a newline. A
folder-relative `{.name}` or `{..name}` is refused naming
`{/name}`, since an inline template sits in no folder. `IsTemplate` exports the rule, so
struct tags and any other caller read one.
Valid while a name may hold no brace, bracket or quote, which keeps a path apart from a template.

## The CLI renders exactly the template on its stdin, and doesn't add anything

2026-10-07, Lilleman auf Larv. Serves goals 9, 9.1 and 9.2.

The template comes from stdin, so one command line gets a value and a quoted heredoc needs no
escape. A format string is stdin's every byte, whitespace alone included, and fejkdata adds no
newline of its own under `--format text`: `echo` ends each render with its newline, and `printf '%s'`
sends none. A bench of the README's personas picked this over dropping a newline or adding one,
since a user can state the rule in one sentence.

A lone reference, `{/users}` or `"{/users}"`, names the record `users` under `--format`, one newline
after it allowed, with `users` the default `--table`; it exits 1 there when the path names no data. `todo.md` item 01a2849b-6c75-7224-b7a0-1d68c9929b60 moves that reading into the library; until then it works against
code health.

The CLI takes no argument but its flags. Any other argument is misuse, and the error names the spelling it
likely means. So is a terminal that pipes no input, which would otherwise wait for typed input.
Valid while the CLI reads one template per run.

## The CLI reads only the library's public API

2026-10-07, Lilleman auf Larv; revised 2026-10-11 to name package `cli`. Serves goal 11.6: a
CLI carrying your own modules is a few lines of Go over `cli.Main` and works just like
`fejkdata`. `cli`'s non-test code doesn't import anything under `internal/`, so whatever the CLI
does, a program of your own can do through the public API. Until `todo.md` item 01a2849b-6c75-7224-b7a0-1d68c9929b60 moves
the lone-reference check into the library, the CLI cuts the reference's `{/` and `}` itself and asks
the library's `IsLonePath` whether what is left is one path.
Valid while goal 11.6 asks a CLI of your own to work just like `fejkdata`.

## A template that does not compile is misuse (exit 2), including a reference that doesn't resolve to anything, save a lone reference under the CLI's `--format` until item 01a2849b-6c75-7224-b7a0-1d68c9929b60

2026-09-24, Lilleman auf Larv. Serves goal 6.

The whole template is the spelling under test, and `NewTemplate` compiles, links and
validates as one step. Under the CLI's `--format`, a lone reference that doesn't resolve to anything exits 1
until item 01a2849b-6c75-7224-b7a0-1d68c9929b60: it reads a path, and only the data is absent.
Valid while `NewTemplate` compiles, links and validates a template in one step.

## Whitespace around a JSON object, array, string or null is dropped, and a bare number or boolean is a format string

2026-10-07, Lilleman auf Larv. Applies KISS.

Padding is where the two readings disagree: a format string renders it, JSON drops it. A
template that parses as a JSON object, array, string or `null` is its JSON, so its padding
is dropped, as `encoding/json` drops it. `null` stays JSON, since it is how a template
renders no text. A bare number or boolean doesn't gain anything from the JSON reading, so it is a
format string, and `echo 42` prints its newline as `echo x` does (goal 5.1).
Valid while one input may be either a JSON template or a format string.

## The shipped data is Go packages a library imports by choice, and the CLI carries every one, from 0.1.0

2026-10-04, Lilleman auf Larv; revised 2026-10-09, 2026-10-11 and 2027-01-02, when the limit rose from 100 to 200 MiB. Serves goals 3.2, 6.2, 9.3, 11 and
12.1. Carried out by `todo.md` items 01a2849b-6c75-7224-b7a0-1cf70df8872a, 01a2849b-6c75-7224-b7a0-1d6949e4226a and 01a2849b-6c75-7224-b7a0-1cfda27256f7. The CLI binary may grow
to hundreds of MB.

- One Go package per locale, one per country's `geo` tree and one for `misc`, all in the core's Go module. A package doesn't register anything when imported.
- A bare `New()` loads no data and fails, naming the option to add.
- A data package's `FS` is an `fs.FS` passed to `WithDataFS`, as anyone's data is. A module carrying functions would load through an option of its own, and reach the randomness through an interface the root declares.
- A manifest names every module its own reads by default, directly or through another, so the first error names the whole set to import; item 01a2849b-6c75-7224-b7a0-1cfda27256f7 carries this out. A manifest is optional, and nothing loads a default on its own.
- A manifest names no fejkdata version, and `New` checks none, since a module from anyone else keeps loading across a minor or a patch, as the README's Versioning promises.
- In the CLI, a flag of its own will say that a `--data-path` replaces what it clashes with. Data authors and hand fixture authors bench it.
- The CLI is a library call that takes the modules, so a custom CLI is the same few lines with other modules. The list of every shipped package lives in a package of its own, so a library importing the core links no data it did not import. No API and no flag exists only for custom CLIs. The help's examples and its hint for an empty stdin read no data, so each renders in any custom CLI.

Valid while the shipped data stays under 200 MiB, which `TestShippedDataStaysUnder200MiB` checks: `go get` fetches the whole Go module, and the `go` command refuses a module zip over 500 MiB. Past it, `todo.md` item 01a2849b-6c75-7224-b7a0-1d669dcb3944 moves the largest packages into nested Go modules that keep their import paths.

## A shipped package's folder spells its namespace, its Go name is that namespace in lower case without separators, and its manifest mounts it with `namespace`

2026-10-11, Lilleman auf Larv, from two benches of a Go test author, a data author and a
custom-CLI builder. Serves goal 1 and code health. `sv_SE` ships in `data/sv_SE` as package
`svse`, and `geo.SE` in `data/geo/SE` as `geose`. Go linters flag a capital or an underscore in a
package name, while a folder spelling its namespace takes a reader from a dot path to its file. The
bench chose that over flat folders such as `data/svse`, 2 to 1. A locale is one folder, never a
language folder holding regions: `en_US` and `en_GB` are different languages that share a name. The
manifest's `namespace` mounts the package's files, so no path repeats it. Valid until a locale's
lowered name clashes with another's.

## A source whose manifest carries an index loads each category on first reach; any other loads in `New`, with what it reads

2026-10-03, a restructure the maintainer approved; widened to any source on 2026-10-09.

Goal 8: `New` doesn't pay anything for a category a run never reaches. A manifest, `.fejkdata.json` at a
source's root, may carry an index: each category's parent table and the paths `List` advertises
below it. A category of an indexed source loads with every category it references and its whole
table family, so it renders the same as after a whole load. CI loads the whole shipped set, and each
shipped category alone into a fresh `New`, so none fails at first reach.

Goal 6: a source without an index loads whole in `New`, so each mistake in it is `New`'s error.
Goal 6.3: an indexed source from anyone else may fail at first reach, with an error matching
`ErrLoad`, the same every call. So does an indexed category reading one that another source replaced,
when the replacement breaks it. The maintainer chose that on 2026-10-10 over loading every such
category in `New`, a rule three rounds of the comprehension panel found harder to follow.

A first reach checks only a table's `parent` against its entry. Proving the rest of an index is its
author's, with the tool `todo.md` item 01a2849b-6c75-7224-b7a0-1d426f447be8 plans.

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

## A load reports every mistake at once

2026-09-30, Lilleman auf Larv. Goal 6. An author learns everything wrong with the data
in one load, not one mistake per run: `New` and `NewTemplate` report every mistake in one
error, ordered by the path each names. A mistake following only from another, such as a
reference into a category that did not compile, is left out, so each one names something
to fix. Valid while a load checks the whole set before its first render.

## The lowest supported Go is raised when needed, by a minor before 1.0.0 and by a major from then on

2026-09-16, Lilleman auf Larv; revised 2026-12-16. Serves code health: an old Go doesn't hold the
code back.

A consumer building with the old lowest Go breaks, so raising it is a major, though Go's own
convention is a minor. Before 1.0.0 a minor may break anything, so a minor raises it whenever
needed. Strict semver decides the size of that release; this decides that fejkdata raises it
whenever needed, on no schedule. The release that raises it edits each place that spells it: `go.mod`'s `go` line, the
Dockerfile's `LOWEST_GO_VERSION`, the `matchCurrentValue` of the rule in `renovate.json` that keeps
Renovate off that ARG, and the README's `go get` and Development lines. Valid while fejkdata follows
semver for the Go versions a consumer builds it with.

## The changelog heading is the one spelling of a release; CI cuts the tag

2026-09-16, Lilleman auf Larv. Applies the technical principle "one owner per value", for code
health.

A tag pushed by hand is served by `go get` at once, so a tag whose commit lacks its heading is
burnt, not fixed. The heading on a gate-passed `main` commit is the trigger instead, save for a patch
CI cuts ("CI releases each update to what a release carries at once, as a fejkdata patch cut from
the last release's tag"). The principle leaves open which spelling owns a release, and who cuts
its tag. Valid while `go get` serves a pushed tag at once.

A heading is spelled `## Unreleased` or `## 0.5.0 - 2026-11-20`, without Keep a Changelog's
brackets, which link to comparison URLs this changelog doesn't have. The tooling still reads the
bracketed headings of the releases up to 0.4.0, since packaging an old release reads its tag's
changelog.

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

2026-09-02, Lilleman auf Larv; revised 2026-12-08, 2026-12-09 and 2026-12-24. Serves goal 6.4: a template that
asks for too many renders fails at load, not mid-render.

A repeat in a template, alone or nested, may ask for at most 1 048 576 renders along any one path.
The `repeat` at the top of the template being run is outside that cap: it is the run's row count,
streamed, and takes any whole number below 2^53, since a JSON number is read as a float64, which
rounds some counts above that. `--repeat`, an `--emit` count and the `repeat` of the npm and Python
packages' `render` set that key, so they take the same range. A count given outside a template, as
the npm package's `records` and Go's `Emit.Count` take, may be any whole number up to Go's largest
`int`.

How large each render is stays what the data asked for: `{hex(1048576)}` repeated to the cap is a
terabyte, loaded without complaint. Go can't recover from a render that runs out of memory. Free
memory depends on the machine and changes during a run, so a load can't tell whether a render will
fit. A template that loads may therefore run out of memory. Goal 6.4 and the principle on a call's
outcomes allow that (Lilleman auf Larv, 2026-12-24). A fixed byte limit would refuse the same
templates everywhere, but a render under it still might not fit. Checked at load, it needs every
builtin to declare a width; checked during a render, it fails mid-render. Valid while no shipped
data renders near the 4 GB the npm package can address.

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

## A unit takes the stem of what it is, and a file the stem of the units it holds

2026-09-29, Lilleman auf Larv.

Code health wants a name to reach one unit: `levelDraw` is what a pick drew at one level, `readValue` what
a read drew. Valid while code health counts reading cost.

## One name, one meaning

Two declarations of any kind — function, method, field, type — share a name only where one
definition covers both: the same kind of value, counted or addressed the same way, so a
reader landing on the wrong one doesn't conclude anything false, as `Fake` renders one value on
`Generator`, `Template` and `RecordTemplate`. Within a package, a function never shares a
method's name, since a search returns both and a call site shows no receiver. Review judges the
whole rule, and no test scans the source for it. Serves code health: names that tell the truth,
and reaching the unit behind a symptom without asking a person. Decided 2026-09-25 by Lilleman
and revised 2026-11-04; valid while code health counts reading cost.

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
lead to a row at every level below it, or a render might not find anything to draw. A geo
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

## A title is a table under `sex`

2026-09-18, Lilleman auf Larv. Serves goal 4.3.

A prefix drawn apart would put `Mr` on a record whose `sex` column says `female`, so a title table
such as `en_US.title` links to `sex` as `first-name` does. Where a language has no everyday sexed
honorific, as in `sv_SE` and `nb_NO`, `title` is a table with no `parent`. Its weight column is
`share`, not the `count` a name table carries, because the values are a curated proportion rather
than bearers anyone counted. Valid while a title can depend on the person's sex.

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

## A name lives in the category binding it, or in the repeat or choice item binding it, and is drawn on its first read

2026-10-03, larv-review in PR #145; approved by Lilleman auf Larv; revised 2026-10-09. Goals 5.3 and 5.6.

One field binds a name where another reads it, `"first": "{/person as p}{p.first}"` beside
`"last": "{p.last}"`, so the scope is the category, the smallest unit holding every field and record
column. A choice's item binds a name for its own reads, and a read outside the item is refused,
since another item may leave the binding out. A pick is drawn on its first read, so a record's
columns read one pick whichever binds it.

The scope is lexical. A read entering a category, by a reference, through a name or from `Fake`,
sees no name bound above it, so a category renders the same whoever references it. A read through a
name keeps that pick's own names, so `{n}` and `{n.path}` read one pick of each name inside, and a
reference or `Fake` draws fresh ones.

A name reaches every field, choice item and repeat nested inside its scope, bar the field bound to
it. A name bound inside a repeat picks anew on each iteration. A name an enclosing scope binds may
not be bound again, so no name shadows another. A pick keeps only the levels a read of the name
addresses, so a template draws the same way under a name as anywhere else (goal 5.2).

Valid while names are read only inside the category binding them.

## comprehension floor: every dimension and the overall at 7.0 or above is the target, and blocks no merge

2026-10-04, Lilleman auf Larv; revised 2026-10-18. Serves code health and applies KISS.

In `todo.md`, code health weighs the work towards the floor against the other goals, most while the
panel's overall score is under 7.0. A paired ruling that rules worse still blocks a merge. The
scoring runs are in [the comprehension history](comprehension-history.md). Valid while the
comprehension floor's target is 7.0.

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
Ethnologue's ten most-spoken languages, and 2026-12-03 so the region orders only the locales no work
has started on. Serves goal 3.1.

`kl_GL` is among the Nordic locales, since Greenland is a Nordic territory of Denmark's realm. A
locale no work has started on is never planned into an earlier release than one of an earlier region
that no work has started on either. Within a release, the plan's scores order the locales. Each
locale carries goal 3.1's categories, and its `address` reads its country's `geo/` tree by reference.

The first locales of the rest of the world come from the old ranking, [the Ethnologue
200](https://www.ethnologue.com/insights/ethnologue200/) for 2026, each language in the country with
the most speakers of it. That Egypt has the most speakers of Arabic, and Pakistan of Urdu, is not yet confirmed: `todo.md` items 01a2849b-6c75-7224-b7a0-1d8e2412bb9a and 01a2849b-6c75-7224-b7a0-1d948196f30c check each against
Ethnologue's country pages before it ships, and record the result here. Valid while goal 3.1 orders
locales by region.

## A country with no open address register covering it whole takes OpenStreetMap's streets

2026-12-01, by the chunk that gave Germany real streets, a plan the maintainer approved. Goals 4 and
4.1: a real street comes before an invented one, and the project takes the ODbL ("The project takes
open licences, share-alike ones included"). It ended the decision of 2026-11-14 under which such a
country drew invented streets. Valid while the project takes the ODbL.

## The apt, dnf and apk repositories are static files on GitHub Pages, holding the latest release only

2026-10-13, decided by the maintainer. Serves goal 1.1; technical principle: prefer the
vendor-neutral option. The repositories are static files any host can serve, and a hosted package
service would only save the tooling that builds them. GitHub already hosts the code, so Pages adds
no new vendor. A Pages site holds at most 1 GB, so the repositories hold the latest release only;
each GitHub release still carries its own packages. Leaving Pages costs each Linux user an edit,
since their package list names `larvit.github.io`. Valid while GitHub hosts the code.

## The image is pushed to GHCR and copied to Docker Hub, whose name the README shows

2026-10-14, decided by the maintainer. Serves goal 1.1; technical principle: prefer the
vendor-neutral option. Docker Hub is Docker's default registry, so `docker run larvit/fejkdata` works
with no host in the name. GHCR stays the image's source, adds no vendor while GitHub hosts the code,
and serves CI on shared runners, which Docker Hub's per-IP limit on anonymous pulls blocks. A job of
its own copies the image, so a Docker Hub failure holds up no other channel. Leaving Docker Hub costs
each user an edit of every line that names the bare `larvit/fejkdata`. Valid while Docker Hub is
Docker's default registry.

## A known vulnerability in the Go version or a required module blocks a release, even in code fejkdata never calls, and blocks no merge

2026-10-14, decided by the maintainer after Docker Hub flagged v0.1.0's image; revised 2026-10-28 and 2026-11-19. Serves goal 1.1.

The release binaries carry the gate's Go version, and image scanners flag a vulnerability in it whatever the code reaches. So `govulncheck -scan module` runs on every push to `main` and daily, as the first steps of the release job, and on no pull request. A vulnerability published in Go, or an outage of vuln.go.dev, then holds the release and leaves unrelated pull requests mergeable.

On `main`, `release-tooling/file_vulnerabilities.py` files each module's new vulnerabilities as one `security` item in `todo.md`, and a pull request that merges itself carries the plan and the changelog to `main`. An item whose vulnerabilities are gone moves to `CHANGELOG.md`.

Where no Go version fixes a vulnerability yet, the maintainer drops the release job's step "Stop the release while the report names a known vulnerability" until one does, and records why here, since govulncheck has no ignore list. Valid while the binaries are built from the gate's Go version.

## CI releases each update to what a release carries at once, as a fejkdata patch cut from the last release's tag

2026-10-14, decided by the maintainer; widened 2026-10-18 from Go patches to Go minors, modules and GoReleaser, since no patch should wait on a human. Serves goal 1.1.

What a release carries is its Go, the modules `go.mod` requires and the GoReleaser `packages.yml` names. A bump that passes the gate unchanged changes no row of the README's Versioning table, so it is a patch. Renovate merges one to `main` once `gate` passes, save a GoReleaser major, which waits for the maintainer: it may rename the release assets a consumer's script downloads, which the gate doesn't check. The release job then cuts a patch from the last release's tag through `release-tooling/patch_release.py cut`. A patch ships only the bump, never the work merged since, save the packaging that `main`'s `goreleaser.yaml` gives every release it packages.

While any of these holds, the job exits 2 and doesn't cut a patch, until the maintainer cuts a release or fixes the cause:

- the patched tree still carries a known vulnerability or fails `docker build .`;
- `main`'s `goreleaser.yaml` builds for other targets than the release's tree names;
- a Go minor's release notes hold a sentence about a built-for system in a shape the script can't read.

Where `main`'s `go.mod` changes more than module versions, its modules wait for a release the maintainer cuts, and a patch ships without them. Where nothing else is due, the job exits 2 only if the last release carries a known vulnerability.

The job compares with the last release, not with the push, so a rerun doesn't cut anything twice and a missed run is caught up daily.

A patch built with a new Go minor may drop a system the binaries ran on, such as an older macOS, which strict semver counts as a change to what exists. The maintainer accepted that on 2026-10-26 until 1.0.0, for goal 1.1. From 1.0.0 dropping a system is a major; `todo.md` item 01a2849b-6c75-7224-b7a0-1d96275e0ab7 decides how a Go minor that drops one ships then.

Valid while a release carries only its Go, the modules `go.mod` requires and the GoReleaser that packages it.

## Goal 1.1's "where they look" means LLMs first: the ones developers ask, and the coding agents that pick a tool

2026-11-21, Lilleman auf Larv. Serves goal 1.1.

A developer asks an LLM which tool to use, and a coding agent picks one by itself while it builds
something. On 2026-11-21 an LLM asked about fake-data tools named Faker, Mimesis and Mockaroo, not
fejkdata. So an item that helps an LLM find fejkdata, recommend it for the right task or use it
correctly names goal 1.1, and weighs more than one aimed only at search engines or word of mouth.
Valid while developers choose most of their tools through LLMs.

## A `todo.md` item names goal 1 in its Moves when it makes fejkdata better for the people using it, not only when it wins more of them

2026-10-18, Lilleman auf Larv. Serves goal 1.

Goal 1 weighs the most, and while only items about adoption named it, the data, the errors, the
template features and the docs ranked as if they didn't do anything for it. Now an item names goal 1 by 1
to 3, beside its more specific goals, when its user sees the change. A refactor, a test or a process
change names it only if its user sees a change. The maintainer noted that goal 1 may then be too
broad. Valid while goal 1 asks for the best fake-data tool there is.

## A pull request that cuts a release or changes the packaging runs the Packages workflow as a dry run, and `gate` is `main`'s one required check

2026-10-28, decided by the maintainer, who on 2026-12-24 limited which pull requests run it. Serves goal 1.1 and process health.

Renovate merges a GitHub Action update itself once the gate passes, so each Action a release runs must run on the pull request that updates it, or wait for the maintainer. Otherwise a broken Action first fails in a release run, after the tag is published. The dry run builds everything a release builds and doesn't publish anything. It reads no repository secret, so a pull request from a fork runs it too, and its job's token can only read. An update it can't check waits for the maintainer; `renovate.json` names each, and says why.

Two kinds of pull request run it:

- The one that cuts a release, which is one whose `CHANGELOG.md` opens with a version that has no tag yet. It checks each platform a release does, macOS on arm64 included, so a broken build shows before the release is published, and nobody has to remember to look.
- One that changes the packaging: a workflow, `go.mod`, `go.sum`, the Dockerfile, `.dockerignore`, `release-tooling`, `npm-package` or `python-package`. Renovate merges most updates to these files itself, and some ship as a patch with no release pull request. This dry run doesn't check the wheel on macOS on arm64.

Any other pull request that changes code runs the tests and one quick Linux build, which must start and render. That gives up one thing: a Go change that stops the build or a render on a single platform is found when the release is cut, not before the change is merged. In return, most pull requests don't wait for builds on every platform.

GitHub often has no macOS arm64 runner free, and cancels the job after 15 minutes. `rerun-unstarted.yml` reruns such a job, and the jobs that wait for it, for up to three hours. It files an issue for the maintainer only when no runner came. A job that fails on a runner doesn't start a rerun, and still stops the upload to PyPI.

Auto-merge waits only for required checks, and a reusable workflow's checks have other names when it is skipped than when it runs, so no dry-run check can be required. The `gate` job in `test.yml` passes once the changelog check has passed, and the tests, the database load and the dry run have each passed or been skipped.

Valid while Renovate merges through GitHub's auto-merge, macOS arm64 runners are scarce, GitHub names a reusable workflow's checks by its jobs, and every job in `packages.yml` that requests a write permission runs only with a tag.

## The Tests workflow keeps no Go cache between runs, and the Packages workflow keeps setup-go's

2026-12-24, for the maintainer, who asked for a much faster gate; it replaces the decision of 2026-10-28 to keep Go's build and module caches between `main`'s runs. Serves process health.

On 2026-10-28 warm caches took a pull request's Tests workflow from 2m31s to at most 1m53s. By 2026-12-24 the caches had grown: moving them took about 200 s of a pull request's slowest job and 746 s of `main`'s. Without them, that job took 321 to 547 s on a pull request in three runs, against 463 to 599 s in three runs with them.

The Packages workflow keeps the cache `setup-go` makes. It is under 250 MB, and restoring it took 3 to 6 s in seven dry runs on 2026-12-25.

Valid while moving the Tests workflow's caches takes longer than the compiling and testing they save, and while the cache `setup-go` makes restores in seconds.

## The project takes open licences, share-alike ones included

2026-11-19, the maintainer: "we want to use open licenses in general". Serves goal 4.1. A source under an open
licence is taken, CC BY-SA 4.0 and ODbL included. `DATA-LICENSES.md` names its licence and attribution, and the
README says what share-alike asks of a user. This ends the earlier refusal of share-alike data
for streets and for `et_EE`'s names. Valid while the maintainer wants open licences.

## A `hidden` field writes no column and is left out of the listing

2026-11-08, Lilleman auf Larv, as `let`; renamed `hidden` 2026-11-19; a run's children read it from 2026-12-08. Serves goals 5, 5.3, 5.7 and 5.8.

A field there only to be named by another, as `{"ride":…}` is by `{ride.fare}`, showed up as a column nobody asked for. Fields in `hidden`, at any depth, bind and resolve as any field does, but write no column and are left out of `--list` and the index; a read of a hidden field's path still draws it. A key both in `hidden` and beside it fails to load. A prefix such as `_` was rejected: it would change what a user's own `_x` field means.

A shipped field is moved into `hidden` when only its own category's fields read it, no README text, test or other category reads its path, and it is a piece only the template needs, such as a syllable half. A part the README names or a domain gives a name, such as `phone.block` or an email's `local`, stays a column, and so do the pieces that a choice's variants share.

A panel of three readers ranked `hidden` first and `let` second. `let` stays reserved, and its error names `hidden`, because a bare `let` taken for a field would write a column. A later major may free the word.

In a run of linked templates, `/dataset.<parent>` holds the parent's `hidden` fields beside its columns, so a child reads a value its parent drew and didn't write, such as the key of a third table. Every template of a run draws its `hidden` fields for each record, after its columns, whether or not a child reads them, so a template's rows stay the same whatever else the run names.

Valid while a data author reads `hidden` as "a field drawn and read, never listed".

## No database or HTTP sink is built in

2026-11-08, Lilleman auf Larv. Serves goal 9, one command line gets you a value, and goal 13,
every runtime dependency is one the standard library can't replace.

`fejkdata` writes JSON, CSV, TSV and SQL `INSERT`s to stdout, and the README shows four common
databases, PostgreSQL, SQLite, MySQL and MongoDB, and an HTTP endpoint reading that output on stdin. A built-in sink would add a driver per database, or an HTTP client with its
authentication and retry rules, each a dependency the standard library can't replace, for a step
`psql`, `sqlite3`, `mysql`, `mongoimport` and `curl` already do. Valid while those tools read
what `fejkdata` writes.

## A where clause follows its path: `length 5`, `length 4 to 6`, `not 'cat'` and `not containing 'cat'`, joined by `and`

2026-11-08, Lilleman auf Larv.

Goal 5 asks that a template be easy to write and read. A panel of four readers all ranked first a clause
after the path, where `as` goes: `{/en_US.word where length 5}`. Each read a function form such as
`{length(/en_US.word, 5)}` as measuring a length, and an excluded `'cat'` as that word alone, so a
substring match has a word of its own, `containing`. `length 4 to 6` includes both ends, and takes `to`
since `..` already steps up a level (goal 5.4). A length counts Unicode code points, which Go and
JavaScript count alike; graphemes would follow each runtime's Unicode tables, which goal 12.2 rules
out. Valid while goal 5 stands.

## A unique draw is `unique N` after any `where` and before `as`; its members read `[1]` to `[N]`, and `joined 'sep'` prints them as one

2026-11-08, Lilleman auf Larv; the word renamed from `distinct` on 2026-12-08.

Goal 5.2 keeps `{d},{d}` as two draws, so several different values of one path take a spelling of their
own, and goal 5 asks that it be easy to write and read. A panel of four readers all counted members
from 1, and read `pick` as allowing repeats and `take` as the first rows. For a member, two chose
`{t[1]}`, the most of any spelling. For the joined form, two chose `joined ','`, also the most. On a name bound by `unique`, `[k]` is always a member and
never a selector's key, since such a name refuses every other tail.

Members are different values, not different items: `/en_US.word` is a choice of four parts of speech, so
counting items would never draw three words of one. Valid while goal 5 stands.

## A where clause also filters a call drawing from an alphabet, reads a name unquoted, and may end in `else` and a fallback

2026-11-09, Lilleman auf Larv.

A program replacing real values needs a fake that holds no part of its original, such as a uuid holding
none of a document's own tokens. So a template may read, from a name at render, the strings to keep out. Those strings can
leave no value to draw, and goal 6.4 rules out a render error, so a draw then prints the fallback.

A panel of four readers all chose `else` over `otherwise`, `fallback`, `default`, `or` and `??`, and read
an unquoted word in `not` as a name. A field read in `not`, or a name bound by a joined `unique` read whole,
could mean one string or every one, so `New` refuses it, as goal 5.6 asks. `else` takes a name, so a
path is bound to one first.

Without `else`, a path prints an empty string, and a call a value of its own shape, such as the Nil UUID
of RFC 9562, so a column holding a uuid still holds one. The fallback, or the value a call prints without one, may hold one of the strings; only a
render error could rule that out.

A call's draw plans which characters each position may take, over an Aho–Corasick automaton of the
strings, and never retries. Each position draws evenly among those, so the values that pass aren't
equally likely: weighing each character by the values it leads to would take counts beyond 2^64 for a
uuid. Valid while goal 5 stands.

## One run writes several linked templates through a repeated `--emit <template>=<count>`, and a template reads another's rows with `{/dataset.<template>}`

2026-11-11, Lilleman auf Larv, from a bench of five bulk fixture authors; revised 2026-12-08 and 2026-12-14. Serves goal 1, and goal 9.1: a repeated flag works like other command-line tools'. The README says what a run accepts and refuses.

- The readers chose the flag 4 to 1 over a manifest file and over a folder of templates. The counts also live in a template's `dataset`, which each `--emit` sets a key of.
- All five chose a read of the run's rows by a path, `{/dataset.customers as c}`, over a flag that binds one template's column to another's, and over a new keyword, since `as` already binds a name.
- No reader read `--emit` as another thing: `--run` reads as something that executes, and `--table` names the INSERT target.
- A run refuses data that holds a root entry named `dataset`, and nothing else does: reserving the word everywhere would break data that loads today.
- Adding a template to a run doesn't change the rows another draws under the same `--seed`, and each template's rows come out together, parents first, so a SQL load never sees a dangling key.
- A run adds each parent's rows to the data as a table at `/dataset.<template>`, so the engine draws a parent's row as it draws any table's. It loads every template before the first row, so a load error comes ahead of any output.

Five limits follow, and each is accepted:

- A parent's rows reach its children as a TSV, so a child reads a null as an empty text and a tab or line break as a space. `todo.md` item 01a2849b-6c75-7224-b7a0-1d569c0ae4a5 will carry those values whole. The table keeps the field that rendered each column, which proves a date or number column at load. A parent that is a table keeps no field, and its columns are proven by the rows the run wrote. A column that may be null stays unproven.
- The run keeps in memory every row of a parent, with its first column, the column its template's `weight` names and the columns a child reads. Where those leave a record as one empty cell, it keeps every column.
- Each parent a child reads is rendered at least twice. Keeping its records from the first render would hold them all in memory beside its rows.
- A run fails to load where a template of an indexed source reads another's rows. A table's cell may read them.
- A category that reads `/dataset` renders only in a run: `List` leaves it out, and a draw that reaches it fails. Leaving its reads empty would print an empty customer id without saying why.

Valid while the README's Audience names bulk fixture authors.

## A table's parent column is read in one pass over its runs of equal cells, and a table larger than one block loads by block from a block index `go generate` writes

2026-11-14, in the chunk that measured the cold start; revised the same day. Serves goals 8.3, that a render's cost grows only with the data it reaches, and 8.1, that the first value of any category appears in under 100 ms. Carried out by `todo.md` items 01a2849b-6c75-7224-b7a0-1d8440b5b8dc, 01a2849b-6c75-7224-b7a0-1d85a429e75d and 01a2849b-6c75-7224-b7a0-1d81669db326.

The CLI's first `en_US.address` took 150 ms, most of it loading the tables a category reads.

- **One pass over the runs of equal parent cells** took `geo.US`'s 475,271 street rows from about 57 ms to 3.7 ms. A run is a stretch of adjacent rows with the same parent cell. A table whose rows are scattered must cost no more than before.
- **Load a table by block, from a block index `go generate` writes beside the manifest.** A block is one parent's rows, or a fixed number of rows in a table with no parent column. A spike reached one locality in 13 to 30 µs at up to 10 times today's US street table, where the whole-table loader took over a second. The index states what the whole-table proofs prove, any module may carry one (goal 11.1), and a stale one is a load error naming the table.
- **Rejected:** parsing in two goroutines, which saves at most 12 ms; skipping the proofs for shipped data, which goal 11.1 forbids; shipping fewer streets, against goal 3; and a deflated block per parent, which triples a parent's first reach and needs a second loader.
- **The limits the data grows towards:** GitHub blocks a file over 100 MiB, and the Go module zip is limited to 500 MiB. Item 01a2849b-6c75-7224-b7a0-1d81669db326 asks the maintainer how to split files and modules before the first of them.

Valid while a shipped table is a TSV, and the shipped data may grow by several times.

## Bulk speed comes from fewer allocations, a higher GC target and rows rendered on every CPU, and a weighted draw stays a binary search over cumulative weights

2026-11-14, the agent shipping item 466. Serves goal 1, the best fake-data tool, and goal 8.2, a million rows in under 10 seconds on one CPU, scaling with the CPUs. Carried out by `todo.md` items 01a2849b-6c75-7224-b7a0-1d836becef31 and 01a2849b-6c75-7224-b7a0-1d826bc2c712.

In a CPU profile of the README's eight-column record, garbage collection took about 19%, `mallocgc` 16%, string-keyed maps about 20% and the weighted draw 3.2%. The path, in order:

- **Fewer allocations**, which have shipped: a pick's slots numbered at load, child rows indexed by parent row, and one buffer per render and per CSV line.
- **A GC target of 400 in the CLI**, unless `GOGC` is set: it took about 16% less time, for 134 to 149 MB where 64 MB was (item 01a2849b-6c75-7224-b7a0-1d836becef31).
- **Rows rendered on every CPU**, which has shipped. Every row is seeded from the run's seed and its row number, so the bytes don't depend on the number of CPUs (goal 12). A worker presets each `{seq()}` counter from the row number and what the first row added to it. A batch where a row added something else is drawn again in order, with every row after it. So a `{seq()}` prints what it printed on one CPU.
- **Publishing the comparison** with other tools, and the command that reproduces each row (item 01a2849b-6c75-7224-b7a0-1d826bc2c712).
- **Rejected: the alias method** for weighted draws, which gains at most 3% and changes seeded output.

Valid while a row's cost is its allocations, not its weighted draw.

## A first or last name a language model recalled is listed `real`, as a name in use; only its weight is an estimate

2026-11-21, the agent running the release review of 0.8.0; the maintainer may reverse it. Serves goal 4, and applies the project principle on name tables with no open bulk file of counts.

Goal 4 calls a value real when it is a thing that exists. The principle treats a recalled name as a name in use and calls only its weight an estimate, so `data-listing/kinds-and-sources.tsv` lists these tables as `real`, and its source cell says no register checked them. Listing them `invented` would call names such as `Müller` made up.

Valid while the recalled tables hold names in use. A name a user reports as not in use is removed. A table with many such reports is listed `invented` until a register replaces it.

## `pgcopy` escapes a NUL, and `csv`, `sql` and `tsv` write it as it is

2026-11-26, the agent shipping item 566; kept 2026-12-17 by the agent. Goal 6.4: errors surface when the data loads, never mid-render, save running out of memory.

PostgreSQL's text can't hold a NUL. `pgcopy` writes one as `\000`, which COPY refuses with an error naming the line; a raw NUL made `psql` cut the row short and load the next line glued to it. `sql` has no escape for a NUL, and checking each record would fail a run partway. A load can't refuse a NUL either, since `json` carries one and one draw is written in every format. No format drops or replaces one: `misc.edge-string-control` draws a NUL to test the program reading the output. The README says what `psql` does with one.

Valid while a serializer returns a string.

## A locale's full numbers are `phone-mobile` and `phone-fixed`, and its prefix tables `phone-mobile-prefix` and `phone-fixed-prefix`

2026-11-26, the agent shipping item 598. Goal 1: a user fills a customer table with numbers of one kind by path, in any locale.

`phone-mobile` and `phone-fixed` named prefix tables in six locales, so the full numbers were first named `mobile` and `landline`. Of a panel of five readers, four chose `phone-mobile` and `phone-fixed` alone, since the name a reader guesses should draw what it says, and one chose both spellings. `CHANGELOG.md` says how to upgrade from the old table names.

`en_US` can't tell the kinds apart, since mobile and fixed numbers share area codes, so `en_US.phone-fixed` reads `en_US.phone-mobile`.

Valid while an error for a missing path suggests no nearby path. Item 01a2849b-6c74-7780-9cc0-e6233ad0c0ac ends it: with a suggestion, a guessed `phone-mobile` could fail usefully instead of drawing a number.

## The Swedish, Finnish, French, Polish and US name tables keep every name above a floor of bearers, set so a table holds at most 60,000 rows

2026-11-26, the agent shipping item 561; Poland's tables joined on 2026-12-16. Goal 3 asks that enough data ships, goal 8.1 that the CLI prints the first value of any category in under 100 ms however much ships, and goal 4.2 that no value points at a person.

A name table has no block index, so its whole file loads on first reach, and with a floor of 5 on every table the first value of `sv_SE.person` took up to 143 ms. So each table takes the lowest floor of 5, 10, 20, 50, 100, 200 or 500 that leaves it at most 60,000 rows, which `internal/moduletest` holds. `sv_SE.last-name` takes 50 instead of 20, since `sv_SE.company` was the slowest first value of any locale. The price is bearers: of those a floor of 5 would keep, `sv_SE.last-name` keeps 77.2% and `en_US.last-name` 90.4%.

No floor is below 5, since a name with fewer bearers can point at a household. A name borne under both sexes has a row for each, weighed by its real count.

Valid while a name table loads whole. `todo.md` item 01a2849b-6c75-7224-b7a0-1d8440b5b8dc gives a flat table fixed-size blocks, and then the floors are chosen again.

## A record writes its columns in the order its template lists its fields, a table writes them in the order of its header, and both draw them in name order

2026-11-26, the maintainer for the order, and the agent shipping it for a table and a struct. Goal 5: a reader predicts the columns from the template, and a `LOAD DATA` column list follows it.

- No flag gives name order: a second order is one more thing to learn.
- A record draws its columns in name order, so moving a field moves only its column and a seed draws the same values.
- A table has no fields in its JSON, so its columns follow the header of its TSV.
- A struct that `FakeStruct` fills keeps name order inside the engine, which nobody sees.
- `testdata/shipped_shape.txt` lists each shipped record's columns in the order it writes them, and the README's Versioning table calls a moved one a major.

Valid while a template is a JSON object and a record's columns are its fields.

## The Python package is a wheel per platform carrying the CLI binary, built by `release-tooling/python_wheels.py`, and `render` requires `seed` and `today`

2026-11-26, the agent shipping item 551; the maintainer chose a wheel that carries the binary; revised 2026-12-22, when a call began to return every outcome. Goal 1.3, with goals 12.1, 12.2 and 13.

`fejkdata.render` runs the wheel's CLI binary with the template on its stdin. Every template feature and all the shipped data then reach Python in the release that ships them, and the bytes are the CLI's own.

- The wheels are written with the standard library: a build backend would be a tool to pin and update for no gain. There is no source distribution, since one could not carry a binary.
- `seed` and `today` are required keywords, since goal 12.1 has the caller supply everything that changes the output.
- `template` is a string, as on the CLI's stdin. A dict would need a rule for which strings are JSON and which are format strings, and goal 5.7 has fejkdata not guess.
- A keyword of `render` passes the CLI flag of its name, and `render` doesn't re-implement any refusal of the CLI, so each rule has one home.
- `render` and `paths` return a `Result` with `value`, `warnings` and `error`. `error` is a `FejkdataError`, which stays an `Exception` so that a caller who wants one writes `raise result.error`. It carries the CLI's exit code as `returncode`, 2 for arguments the signature refuses, and `None` where the CLI gave no exit code. `Result` is one class, since `mypy --strict` doesn't narrow a union after the `if result.error:` that the README shows.
- The binary is not put on `PATH`: a `fejkdata` command from pip beside one from Homebrew would be two versions under one name.
- The macOS platform tag names the oldest macOS the release's Go runs on, so a Go minor that raises that floor raises the tag with it.

Valid while GoReleaser builds the CLI for the six platforms and the CLI reads its template on stdin.

## The npm package is the CLI built to WebAssembly and run through `cli.Execute`, loaded once by `await load()`, with a synchronous `render` that requires `seed` and `today`

2026-11-27, the agent shipping item 549; revised 2026-11-28 to run `cli.Execute`. The maintainer ruled on 2026-11-25 that one package, `@larvit/fejkdata`, carries all the data. Goal 1.2, with goals 3, 12.1, 12.2 and 13.

`npm-package/wasm` builds to one WebAssembly file whose single function runs the CLI once. The header of a CSV and the framing of SQL are the CLI's, so calling the CLI is what makes the bytes the same, and every template feature reaches JavaScript in the release that ships it.

- `cli.Execute`, `cli.RecordDrawer` and the parsers `cli.ParseSeed`, `cli.ParseToday` and `cli.ParseRepeat` are exported for the bridge, since a WebAssembly program has no process arguments or standard streams that `cli.Main` could read.
- A panel of three readers chose `await load()` and a synchronous `render` over a `render` that returns a promise, and over an import that waits for the WebAssembly, which breaks `require` and stalls a browser page on the download.
- `today` is a string or a `Date` read by its UTC day, since a local day makes a laptop and CI disagree. `seed` is `number | bigint`, a number refused unless it is a safe integer. The `FejkdataError` carries `exitCode`, since Node's `error.code` is a string.
- One render returns at most 2^29 - 24 bytes, V8's string limit, the shortest among the engines. Without the cap, V8 threw while taking the result, Go's buffer stayed allocated, and a second render over the limit ended the program.
- An error's message leaves out the advice that helps only at a shell, which `testdata/shell_advice.json` lists.
- Node and Bun read the WebAssembly file through `process.getBuiltinModule`, since Node's `fetch` refuses a `file:` URL and no bundler follows that call. Node has it from 22.3.0, which `engines` names.

The decision "The npm package's API is `load({ data, files })` and the stateless `render`, `fake`, `records` and `paths`, with `isTemplate`, a `kind` on `FejkdataError`, ES modules only, and types that complete a shipped path" adds to this API.

Valid while Go's WebAssembly needs `wasm_exec.js` and the built file loads in well under a second.

## The npm package's API is `load({ data, files })` and the stateless `render`, `fake`, `records` and `paths`, with `isTemplate`, a `kind` on `FejkdataError`, ES modules only, and types that complete a shipped path

2026-11-27, the agent running the panel; the maintainer asked for the panel; revised 2026-11-28 to set `kind` from the stage, and 2026-12-22, when a call began to return every outcome. Goals 1.2, 6, 12.1, 12.2 and 13. It adds to the decision "The npm package is the CLI built to WebAssembly and run through `cli.Execute`, loaded once by `await load()`, with a synchronous `render` that requires `seed` and `today`".

A panel of five fresh readers picked each spelling, seated as a Node and Vitest author, a Jest and CommonJS author, a browser author, a Bun and Deno author, and a coding agent.

- **The calls follow Go's.** `render` is `FakeTemplate` with `repeat` and `format`, `fake` is `Fake`, `records` is `FakeRows`, or `FakeRowsEach` for a `dataset`, `paths` is `List` and `isTemplate` is `IsTemplate`. A `fake` that takes a path and an `isTemplate` are a second spelling beside the template, against goal 2.2, as Go's are today, and item 01a2849b-6c75-7224-b7a0-1d68c9929b60 ends the path spelling in both at once.
- **Stateless calls, not a generator** (3 of 5), which would make a value depend on the tests that ran before it. A generator is additive, so it waits for a user who asks.
- **Data at load.** `data` names shipped modules, and naming one loads the modules it reads (goal 11.2). `files` layers over them as `WithDataFS` does, so it replaces a shipped path without saying so, against goal 11.3, until `todo.md` item 01a2849b-6c75-7224-b7a0-1cf70df8872a ends it. A folder option was refused by 5 of 5, since it fails in a browser.
- **Records.** Every `integer` column is a `bigint` (4 of 5): a column's type never depends on its value, and a value above 2^53 stays exact.
- **Results.** A panel of four readers each picked `value`, `warnings` and `error` over an `ok` flag beside them, over `data` for `value`, over a field named after each call, and in Python over a tuple. An argument of the wrong type is a `FejkdataError` of the kind `"misuse"`, and whatever else the runtime throws is one of the kind `"other"` with the thrown value as its `cause`. `isTemplate` returns a result, as every call does, so `if (isTemplate(text))` is always true: one channel for every call outranks that risk, and the README says to read `value`.
- **Errors.** `kind` is `"misuse"`, `"load"`, `"limit"`, `"internal"` or `"other"`, since the exit code doesn't separate them. A test reads `kind`, not `instanceof`, since a bundler may load two copies of the package.
- **ES modules only** (4 of 5), which keeps a second copy of the package out of a bundle. The Jest and CommonJS seat dissented, holding that Jest's own loader can't import one without a build change.
- **Types.** `ShippedPath` is the union of the shipped paths. Where a path stands alone the type is open, `ShippedPath | (string & {})` (5 of 5), so a path of one's own `files` still compiles.
- **Left out**, each additive: a seed as a decimal string, a `seed` and `today` bound at `load`, and a URL for the WebAssembly.

Valid while each call draws from its seed alone, with no state between calls, no user asks for a stateful generator, and item 01a2849b-6c75-7224-b7a0-1d68c9929b60 has not shipped.

## An invalid path sits beside the valid path it breaks, with `invalid` last

2026-12-08, by the chunk of item 593. Applies the project principle that a spelling follows the convention its writer already knows, for goal 4's invalid kind.

`misc.creditcard-invalid` sits beside `misc.creditcard-test`, `misc.iban-invalid` beside `misc.iban-test`, and a national id's invalid path in its locale, such as `sv_SE.personnummer-invalid`. Every seat of a reader panel picked this over `misc.invalid-iban`, `misc.iban-test-invalid` and one `misc` path holding every locale's ids. Asked for the path before seeing the candidates, each seat wrote this one, having learnt `-invalid` from `misc.edge-name-invalid`. A shared path of ids would hand a Swedish validator's test a French NIR.

Valid while the panel's words read as the audience writes them.

## A phone number's digit groups are drawn once, and each form joins them; a spaced code holds a digits-only twin column, and a table whose rows take subscribers of different lengths links to `phone-subscriber-length`

2026-12-08, by the chunk of item 820. Serves goals 1 and 3.1, and code health.

`phone-mobile` and `phone-fixed` of every locale hold four forms of one number: `national`, `international`, `e164` and `national-number`. The language has no transform that strips spaces, and a table cell holds no fields. So the category draws each digit group once, into a hidden field or a name, and each form joins the groups, with spaces or without.

- A code written with a space, such as `34 2` in `da_DK.phone-mobile-prefix`, has a second column that holds it without: `prefix-digits` beside `prefix`, `ndc-digits` beside `ndc`. `PhoneDigitsColumnIsItsColumnWithoutSpaces` in `internal/moduletest` holds each pair equal.
- Where the rows of one table take subscribers of different lengths, as in `sv_SE.phone-area`, a `phone-subscriber-length` column links it to a table of that name. The number's category is a choice with one item per length, whose `weight` is the count of the table's rows with that length, so every row is drawn as often as before. `internal/moduletest/locale_phone.go` holds the weights to those counts.

Rejected: a `subscriber-digits` cell beside `subscriber`. A row's two cells draw apart, so the two forms would show different digits. A bench of three readers picked `phone-subscriber-length`, `prefix-digits`, `ndc-digits`, `subscriber-start` and keys such as `5-7`, each by a majority.

Valid while no transform strips spaces from a value, a cell holds no fields, and a row's cells draw apart.

## `unique` is the one word for "never the same value twice": in a token within one value, on a record column across a run's rows; the `.unique` paths go, and a minor before 1.0.0 may change what exists

2026-12-08, Lilleman auf Larv.

Two words for one idea, `distinct N` in a token and a `.unique` path across rows, read as two features (goal 5). The `.unique` paths of `email` and `username` also kept rows apart by a counter, which reads as fake. So:

- **One word, scoped by where it is written.** In a token, `{day unique 2 joined ','}` draws different members of one value. On a record column, `"unique": true` keeps every row of the run different.
- **A column's pool is counted at load.** A pool small enough to list is dealt in a seeded shuffle, so `--repeat` equal to its size prints every value once; a larger one is redrawn on a collision, seeded from the row number and the attempt, so the bytes don't depend on the CPUs (goal 12). A run asking for more than the pool allows is refused at load, and the error names `{seq()}` as the fix (goal 6.4).
- **This ended "No column is declared unique; `{seq()}` makes a column unique"** (2026-11-08), which feared an error mid-render and memory that grows with the run. A run knows its row count before its first row, so a run that asks for more than the pool allows is refused before it writes a row; `FakeRows` knows no count and returns an error, and `NewRecordTemplate` refuses a unique column. A redrawn column keeps a 64-bit hash per row, which is within goal 8.3: a unique row reaches every value printed before it.
- **The bound.** A run of N rows is refused where the column's N-1 likeliest values weigh more than three in four together, with the shares of a record's redrawn columns added, so a row of a run the load admits fails all 101 draws with odds of 0.75^101 at most. A single figure such as 1/Σp² would refuse runs that finish.
- **What can still stop a run.** A column that joins several drawn parts, or prints more text than the load compares, is judged by the ways to draw it. Two ways may print one text, so a run may stop at a row that finds no new value in 101 draws. The load only warns, since refusing such a column would refuse a locale's `email`. A choice with an item that reads the parent row a `per` fixes gets no warning until item 01a2a54a-f94a-7353-bade-91ea55180f2d ships.
- **`email.unique` and `username.unique` are gone.** The load admits a million unique rows of every locale's `email`, and of every locale's `username`.
- **Before 1.0.0, a minor may change what exists**, listing each such change under Breaking, as semver allows for 0.y.z. Rejected: keeping `distinct` as a second spelling until 1.0.0.
- **`--repeat` stays**, so one template serves ten rows and a million.

Valid while fejkdata is below 1.0.0 and a run's rows are rendered by one process.

## Everything is a template: a record declares its `columns`, and the template being run its row count by `repeat` and its formatter by `output`; each output flag of the CLI sets one key of it, and a template declares the records one run writes together by `dataset`

2026-12-08, Lilleman auf Larv.

The founding principle: one declarative language describes every output, and the CLI's flags are shortcuts that generate parts of it. Goal 2.2 says everything fejkdata renders is written as a template; this extends it from the value to the output.

- **A record's `columns`.** A template takes `format`, as text, or `columns`, as a record, never both. Beside `columns` it holds only options, so a field that writes no column stays under `hidden`. A `format` with fields beside it is still a template seen as columns. An empty `format` with fields beside it, how a record was declared before, fails to load, and the error prints that record rewritten.
- **Where `repeat` and `output` count.** At the top of the template being run: `Generator.Write` writes that many rows through that formatter. A template read by a reference or nested in another is a value, so its `repeat` joins renders into one value, capped by `MaxRepeat`, and its `output` is checked and then ignored. `NewTemplate` treats the template it is given as a value too, and `NewRecordTemplate` refuses a `repeat`.
- **What stays outside.** Seed, date and data, which the caller supplies (goal 12.1), and where the bytes go: a template that names files can't run in a browser.
- **Flags generate keys.** Each output flag sets one key, replacing what the file wrote there, silently, and `--print-template` prints the result. Text on stdin that is not a JSON object is `{ "format": <it> }`, so a first value doesn't need anything new (goals 9, 9.2). A JSON array or `null` can't be a `format`, so a text run makes it a field named `stdin` that the format reads, with a flag or without, since a flag must not change what a seed draws. A flag that would change the template's shape is refused, naming both sides, such as `-n` beside `dataset`.
- **Names.** The key is `output`, since `format` already holds a template's text. `dataset` won a board of four readers 3 to 1 over `records`; `related` read as ORM settings, and `tables` speaks only to databases.
- **A dataset.** Only the template being run declares one, beside only `output`: an entry holds its own `repeat`, and the top's `output` names the one formatter of the run. An entry is a record written in place or one reference to a category, so a run needs no data directory. Its key is the name its rows are read by, and its table and file name. `Generator.WriteEach` writes to a writer per entry that the caller opens. `FakeRun` and `Emit` stay beside it until `todo.md` item 01a2849b-6c75-7224-b7a0-1d68c9929b60.

Breaking changes are allowed before 1.0.0 by the decision above. Valid while fejkdata is below 1.0.0.

## The race detector runs the tests `internal/racepick` lists on a pull request, and every test on the one that cuts a release

2026-12-25, a chunk. Serves process health.

The detector can't find anything in code that runs in one goroutine, and shipped code starts goroutines in one file. CI's `latest` job, which then ran gofmt, vet, the complexity check and every test under the detector, took 436 s on 2026-12-24. The whole suite took 101 s without the detector on four CPUs on 2026-12-25. So a pull request runs every test without it, and the listed tests with it. Two checks keep a test from being left out, as `internal/racepick`'s package doc says; neither sees `t.Parallel`. The pull request that cuts a release passes `RACE=-race` to the Dockerfile. A patch release, which CI cuts without a pull request, holds that release's code on a newer Go, modules or GoReleaser, so only the listed tests run on it with the detector.

Rejected: picking tests by their names, which a new test misses without notice; and one run for both the detector and coverage, which took 213 s from an empty build cache on four CPUs on 2026-12-25, against 70 s and 30 s for the two runs.

Valid while goroutines and locks are few, and a race in code no listed test reaches can wait for the next release.

