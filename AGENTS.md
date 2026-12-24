# Rules

- Go runs only through `docker compose run --rm <service>`; the merge gate is what the README's Development section lists. The Go services are `test` (`go test -race -p 4 ./...`), `bench`, `build`, `cyclo`, `dbload`, `dev`, `fmt`, `generate`, `mutate`, `repin`, `tidy`, `vet` and `vulncheck`. Arguments after a service replace its command, so one package's tests run as `docker compose run --rm test go test -race ./data/sv_SE`. Read the README's Development section before running `fmt`, `generate`, `tidy` or `mutate`.
- One `data-import` test file runs as `docker compose run --rm --user "$(id -u):$(id -g)" data-import -m unittest discover -s data-import -p 'geo_test.py'`. The release-tooling tests need `git`, the Python package's tests need a built binary, and the npm package's tests need that binary and a built WebAssembly, so no compose service but `npm-mutate`, which mutates the npm package's code, runs them: `docker build .` does, and `docker build --target npm-package .` runs the npm package's alone, in Node.
- Tests first, in their own commit; the implementation follows in the next. A re-pin of seeded output or of `testdata/shipped_shape.txt` is its own commit.
- A change to the shipped data under `data/`, its tests aside, to the shape pin, or to the pin of the listing's keys and kind words (`testdata/listing_shape.txt`), adds its `CHANGELOG.md` entry under `Unreleased` in the same PR, and so does a change to a flag, an exit code, an exported name, a fence, a builtin or the lowest Go; what is major is the README's Versioning table. A fence's entry names the rejected spelling and its replacement, and so does its load error; a fence whose fix isn't one local edit per occurrence of the rejected spelling ships a converter with its release.
- `CHANGELOG.md`'s `Unreleased` holds `###` subsections, so a chunk writes its bullet in the branch, under the right one, before its first review round, and finishes its item with `--no-changelog`.
- One-line commit messages: no ticket prefix, no repo name, no authorship trailers.
- Use `gh` for pull requests. Merges are fast-forward only: rebase the branch onto main, push it with `git push --force-with-lease origin <branch>`, then `gh pr merge --rebase`.
- After each rebase onto main, run `generate` and commit the files it changes (`data-listing/paths.json`, `docs/shipped-paths.md`, `npm-package/shipped-paths.d.ts`), re-pin `testdata/shipped_shape.txt` if the shape changed, and recount every count and list in the README that the chunk touched. Chunks run in parallel, and their plan items name the generated files and the README's counts as no overlap, so a merge can be clean and still leave them wrong.
- Until the repository has 10 GitHub stars, CodeRabbit reviews a pull request only when
  asked: once a PR is marked ready, comment `@coderabbitai review`. Its verdict lands in the
  `CodeRabbit` check and its walkthrough comment, and any finding as a review comment.
  Besides the `gate` check, `main` requires every review thread resolved. Before you merge, reply to each thread with the commit that fixes it or the reason you decline it, then resolve the thread.
- A locale with names or a `sex` table adds its source to the README's "Names and sex" passage, which names every source and date.
- Hard tabs. No comment by default; delete a restatement, history, a file preamble, or a rationale other than a choice the next rule puts there.
- A choice about one import, one locale, one `geo` or `misc` package, one builtin or one internal package is recorded at that place, never in `docs/decisions.md`, which holds only a choice made in more than one place. The text states the choice, its reason and its "valid while" premise, and names any `todo.md` item that ends it. Text moved to a place is checked as new text is: against the code beside it, and against the source it names. Where it goes:
  - How an import builds a table, and why from that source: the docstring at the top of its script in `data-import/`, or of the shared module where one governs several scripts.
  - A category written by hand, such as an id's template, a title table or a company with no import: the package doc in the package's `fs.go`.
  - A builtin's own rules, such as a check digit's source: its doc comment in `internal/builtinfunc/`.
  - A source's licence and attribution: the file's entry in `DATA-LICENSES.md`.
  - What an internal package holds and why it is cut so: that package's doc.
  - A choice about one function or type, in Go or in an import: its doc comment or docstring.
- Prose naming a source states what that source states: read the register's own field
  before paraphrasing it, and name the register you read before claiming none
  publishes a spelling.
- A credit to Eurostat names the table's link and the day its counts were read, as the form for a customised dataset in its copyright notice asks: `Source: Eurostat, <link>, <date>`.
- A locale page's credit sentence carries each element that `DATA-LICENSES.md`'s attribution for the source lists, and a
  claim about generated text, a changelog's claim about what an older release printed included, is checked
  against a draw that could break it.
- A claim about what a run prints holds for each template of an `--emit` run too, where every counter
  starts again from 1. A shipped path's `{seq(name)}` shares its counter with a template's `seq(name)`,
  so a claim that a template keeps its own count names the shipped counters.
- A claim about a dataset's entries holds for an entry with `"repeat": 0`, one with a `per`, and one
  with a dotted name such as `auth.users`. Check it against each before review.
- Code that loads a changed copy of a template, only to classify an error, keeps every mistake the
  template holds. Its test gives the copy a value the load refuses.
- A test of a path some locales ship selects them by their manifest, as `ships` in
  `internal/moduletest/locale.go` does, not by a field of `moduletest.Locale` that only some of them set.
- Public texts (README, Docker Hub, GitHub description, package descriptions) use plain words and short sentences with few commas, and read like a person wrote them. Where they say how many rows a run can make, they say any number, never a figure such as "a million" or "millions". They say that related values match, such as a postcode and its city, not only a person's. A text too short to name which checkers refuse an id says that ids pass validation "where possible", since a strict checker refuses some test series.
- A README example is a `json` block that loads and renders as a category; `readme_test.go` runs every one. An example that replaces a file an earlier command reads names that file, and names any table column it needs beyond the earlier ones. A `python` block, there or in `python-package/README.md`, is followed by a `text` block of what it prints; `python-package/render_test.py` runs every one. A `js` block, there or in `npm-package/README.md`, is followed by a `text` block too, and `npm-package/render.test.js` runs every one. A `go` block is a whole file, type declarations, or statements after an optional `import`; `readme_go_test.go` builds each against the working tree and runs each but the API listing under Library, and a new block needs an entry in the test's `readmeGoBlocks` table.
- A check over several entries, keys or files reports each one's mistake, as the decision "A load reports every mistake at once" asks, and its test gives two mistakes and wants both.
- A category that a load holds back is held with each category whose load reads it: one that references it, and a table that names it as `parent`. An error keeps the class of where its mistake is, so data that fails to load through a template is still an `ErrLoad`.
- A recover that turns a panic into an error matches the panic by a private type, never by text, since a callback of the caller's may panic with any text. Its test panics with the same text as a string and wants it passed through.
- A function that sorts an error that may be several joined into a stage or a class checks the fault of fejkdata's own, `ErrInternal`, before any other class. Its test joins `ErrInternal` with each other class the function names and wants the fault of fejkdata's own.
- A call that fails after it collected warnings returns them beside its error, in Go, npm and Python. Its test
  stops the call at each step after the collecting, and wants the warnings.
- An error that prints a category's path carries it as a `mistakes.Place`: `Errorf` where the mistake is there, `Name` or `Quoted`
  where the text only names it. A field's or a name's spelling is never a `Place`, since a template may call a field
  `dataset entry`. A test of such a text gives a field that name.
- Cyclomatic complexity is gated at 7: split a function that would go over it.
- A proof over a `tree.Read` handles a read of a unique draw joined and a where clause's fallback,
  as `fence`'s `proveRead`, `textProof.read` and `digitProof.read` do. A proof that walks nodes proves each node once,
  as `valueProof.memo` does: two categories may read one, and a walk that proves it per reader doubles at each level.
  A count that calls itself once for each alternative counts once what the alternatives share, as `fence`'s `restAfter` does,
  and its test doubles the reads and holds the allocations to a fixed factor.
  Work done once for each item a name can pick doesn't go through every item again, and a comparison of each two
  reads keeps no list of the pairs. The test doubles the items, or compares with the same column without `unique`,
  and holds the bytes allocated to a fixed factor, as `weighedBytes` in `unique_pool_count_test.go` measures them.
  Work that a budget bounds is charged before it is done, and by the bytes it reads: looking up a string in a map reads all of it.
  Text joined over a format's ops goes through a `strings.Builder`, since `+=` copies what it holds at each op.
  A test that bounds the bytes allocated runs on the lowest Go too before you push, by `docker build --target lowest-and-tooling .`,
  since an older Go allocates functions that the latest doesn't.
- A count or a listing of what a draw prints follows the renderer branch by branch: a `repeat` of 0, an item or row of weight 0,
  a column a table's format doesn't read, a cell read twice, a name's bind, and a table's format that reads its row beside another read.
  It follows a step taken twice in a row too, such as `..area..zone`, and its test reads such a path.
  Its test compares the count with the values a seeded run prints.

## Project principles

- A company category whose country has no open bulk file of company names weighs its legal forms by the counts the country's statistics office publishes, and draws its names from a language model's recall. Each name shape and word weighs the same. Goal 4.1.
- A name table for which no open bulk file of name counts exists under a licence the project takes, not even one covering part of the country, keeps any counts a source publishes, and draws every other name from a language model's recall. The commoner recalled names are ranked from the most to the least common. Each weighs a function of its rank, which the table's import script states, and never more than the smallest published count. The rarer ones follow in no order and share one weight, no higher than the last ranked name's. The README and `DATA-LICENSES.md` call these weights estimates. Goal 4.1.
- A national id draws a series its issuer keeps for tests or never issues, where one is published. The README says which checker, if any, refuses it. Goal 4.2.
- A national id whose issuer publishes no test series and no unassigned range draws valid ids. Where the id holds a date, they are for people born over the last hundred years, weighted by age band. Such an id may be a living person's, and the locale's page says so. Goal 4. It breaks goal 4.2 until item 01a2849b-6c75-7224-b7a0-1d4190c512e2 ships.
- A locale's `word` holds an open dictionary's words, one table per part of speech, under `noun`, `verb`, `adj` and `adv`, and draws each word evenly. It drops no word for being rude. Goal 4.1. Until item 01a2849b-6c74-7780-9cc0-e61f64f248b8 ships, the imports that still drop rude words say so.
- A geo module weighs each locality by a language model's guess of its population where no open source publishes one under a licence the project takes, not even a larger area's to share out among its localities. `docs/locales/geo.md` and `DATA-LICENSES.md` call the guess an estimate. Goal 4.1.
- A geo module that takes its localities from an address register leaves out a locality with no street. Goal 4.1.
- A template fails to load where a typed column's calc, `adddays` or an id call reads an operand that the load can't prove always prints what the call needs, even where every render would in fact print it. Goal 6.1, which outranks goal 5.7 here. The load doesn't see the date `--today` or `WithToday` gives, so a day that `born` or `date` draws counted from that date loads unproven, and the call prints no number for such a day outside the years it needs. The year that `cpr` and `hetu` count back to loads unproven too. The load also proves the digits that the template of a `cpr`, `fnr` or `hetu` call writes before it. It also proves that the text before a `nir()` call in its template ends in the thirteen characters the call completes.
- A spelling follows the convention its writer already knows, such as a shell's, a filesystem's, an array index's or a domain's own writing, over one invented here. Goals 4, 5 and 9.1.
- A call of the Go library, the npm package or the Python package returns every outcome through its one typed return: its value, its warnings and any error, as return values in Go and as one result object in npm and Python. It never throws or panics, not even for a state the code can't recover from, since whether to go on is the caller's choice. That holds even where the language's convention is to throw: the technical principle "Handle errors explicitly, as values" outranks the principle that a spelling follows the convention its writer already knows. Code health.
- A load does only what proves the data; what serves only a draw is built on the first draw that reaches it. Goals 6.4 and 8.3.

# Decisions

In [docs/decisions.md](docs/decisions.md):

- GitHub is canonical, and the module path names it
- The Gitea copy stays, as a pull mirror of GitHub
- Options and fields share one namespace
- `{a|b}` stays beside nested choices
- A struct tag is a template by its shape
- The CLI renders exactly the template on its stdin, and adds nothing
- The CLI reads only the library's public API
- A template that does not compile is misuse (exit 2), including a reference that resolves to nothing, save a lone reference under the CLI's `--format` until item 01a2849b-6c75-7224-b7a0-1d68c9929b60
- Whitespace around a JSON object, array, string or null is dropped, and a bare number or boolean is a format string
- `FakeTemplate` and `NewTemplate` both stay
- The shipped data is Go packages a library imports by choice, and the CLI carries every one, from 0.1.0
- A shipped package's folder spells its namespace, its Go name is that namespace in lower case without separators, and its manifest mounts it with `namespace`
- A source whose manifest carries an index loads each category on first reach; any other loads in `New`, with what it reads
- Every `{…}` draws afresh, and only a name keeps a pick
- An error is a contract by what it names, not its bytes
- A load reports every mistake at once
- Formats are checked after all data is loaded, so their errors name the category
- The lowest supported Go is raised when needed, by a minor before 1.0.0 and by a major from then on
- The format check runs on the latest Go only
- The changelog heading is the one spelling of a release; CI cuts the tag
- A `--data-path` override rebinds every reference to the category it replaces
- The repeat cap bounds renders, not bytes
- 64-bit targets only
- A constant zero divisor is a load error; in a string column a divisor that is not constant prints `Inf`
- Samples say what they emit, transforms what they do
- A record is a template seen as columns; a Go struct is the one second schema
- A struct's records follow Go's field access, and compile on first use
- A category may reference itself, and a record's fences run at load
- A record's column set is fixed before the first draw
- Null is a `null` item, not a rate
- A typed column holds one value, not composed text
- A column that only reads one reference or name is the column it reads
- `Column` carries text, not a Go value
- A unit takes the stem of what it is, and a file the stem of the units it holds
- One name, one meaning
- The performance gate asserts allocations, not wall-clock time
- Rows live in a TSV, the shape in JSON
- `parent` names the link column and the table alike
- After a row, a path names a column or a linked table
- A selected row is fixed, not drawn
- `..` steps up to the parent row, and a step down after it draws afresh, or once per name's pick
- A table selects by one key column, a code, never a free-form name
- A parent row with no child row is a load error
- A table is a record of string columns
- Two categories may name one TSV
- A cell may read a reference, and each row its own
- A path is walked once without drawing before it is walked for real
- A locale package imports the data packages it reads, and its `Modules()` returns them all
- A locale's `address` binds its country's record once and prints it whole
- `--list` stays a plain list of paths
- A layout is always quoted
- A title is a table under `sex`
- A table owns the spelling of a selector on it
- `New` requires `WithToday`, and `--today` defaults to the system's date
- A table whose register publishes no frequency draws evenly
- A path holds the `invalid` kind only where `invalid` is a whole word of its name, and `misc.edge-name` holds the odd names, `misc.edge-name-invalid` the ones a validator should refuse
- An invalid path sits beside the valid path it breaks, with `invalid` last
- `List` advertises direct descents only
- A path draws through its compiled steps
- A name lives in the category binding it, or in the repeat or choice item binding it, and is drawn on its first read
- comprehension floor: every dimension and the overall at 7.0 or above is the target, and blocks no merge
- Goal 5.1's `{…}` covers `{{`, `}}` and a lone `}`, so the goal names no escape
- Goal 9.2 holds while a first template can be written with no escape; a literal brace still takes `{{` or `}}`
- Locales start by region: the Nordic countries, then the rest of the EU, then the rest of Europe, then the rest of the world
- A country with no open address register covering it whole takes OpenStreetMap's streets
- The project takes open licences, share-alike ones included
- The apt, dnf and apk repositories are static files on GitHub Pages, holding the latest release only
- The image is pushed to GHCR and copied to Docker Hub, whose name the README shows
- A known vulnerability in the Go version or a required module blocks a release, even in code fejkdata never calls, and blocks no merge
- CI releases each update to what a release carries at once, as a fejkdata patch cut from the last release's tag
- A `todo.md` item names goal 1 in its Moves when it makes fejkdata better for the people using it, not only when it wins more of them
- Goal 1.1's "where they look" means LLMs first: the ones developers ask, and the coding agents that pick a tool
- A `slugify` transform makes emails from compound names valid, and the shipped data keeps the compounds
- A pull request that changes a workflow or what a release packages runs the Packages workflow as a dry run, and `gate` is `main`'s one required check
- CI keeps Go's build and module caches between `main`'s runs, and a pull request's build starts from them
- `{n.w}` is refused beside a read of `n` that reads `w` through a name of `n`'s category
- A `hidden` field writes no column and is left out of the listing
- No database or HTTP sink is built in
- A date offset is `adddays(d,n)`, and its `d` reads `date` or `born` calls in one layout that reads back
- A where clause follows its path: `length 5`, `length 4 to 6`, `not 'cat'` and `not containing 'cat'`, joined by `and`
- A unique draw is `unique N` after any `where` and before `as`; its members read `[1]` to `[N]`, and `joined 'sep'` prints them as one
- `{reword(text,words)}` replaces each word of `text` with one drawn from the path `words`
- A where clause also filters a call drawing from an alphabet, reads a name unquoted, and may end in `else` and a fallback
- One run writes several linked templates through a repeated `--emit <template>=<count>`, and a template reads another's rows with `{/dataset.<template>}`
- A table's parent column is read in one pass over its runs of equal cells, and a table larger than one block loads by block from a block index `go generate` writes
- Bulk speed comes from fewer allocations, a higher GC target and rows rendered on every CPU, and a weighted draw stays a binary search over cumulative weights
- The table of every shipped path is a page in `docs/` that the README links
- A first or last name a language model recalled is listed `real`, as a name in use; only its weight is an estimate
- `--null-text` spells a null in `csv` alone, and `csv` quotes a value equal to it
- `pgcopy` escapes a NUL, and `csv`, `sql` and `tsv` write it as it is
- A locale's full numbers are `phone-mobile` and `phone-fixed`, and its prefix tables `phone-mobile-prefix` and `phone-fixed-prefix`
- The Swedish, Finnish, French, Polish and US name tables keep every name above a floor of bearers, set so a table holds at most 60,000 rows
- A record writes its columns in the order its template lists its fields, a table writes them in the order of its header, and both draw them in name order
- The Python package is a wheel per platform carrying the CLI binary, built by `release-tooling/python_wheels.py`, and `render` requires `seed` and `today`
- The npm package is the CLI built to WebAssembly and run through `cli.Execute`, loaded once by `await load()`, with a synchronous `render` that requires `seed` and `today`
- The Python wheels go to PyPI from the `pypi` job of `test.yml` through trusted publishing, wheels only, under `MIT AND LicenseRef-fejkdata-data-licenses`
- The npm package goes to npmjs.com from the `npm` job of `packages.yml` through trusted publishing, with `test.yml` as its publisher
- The npm package's API is `load({ data, files })` and the stateless `render`, `fake`, `records` and `paths`, with `isTemplate`, a `kind` on `FejkdataError`, ES modules only, and types that complete a shipped path
- One `RecordWriter` frames every record format, and a format's options are fields of its value
- A phone number's digit groups are drawn once, and each form joins them; a spaced code holds a digits-only twin column, and a table whose rows take subscribers of different lengths links to `phone-subscriber-length`
- `unique` is the one word for "never the same value twice": in a token within one value, on a record column across a run's rows; the `.unique` paths go, and a minor before 1.0.0 may change what exists
- Everything is a template: a record declares its `columns`, and the template being run its row count by `repeat` and its formatter by `output`; each output flag of the CLI sets one key of it, and a template declares the records one run writes together by `dataset`

# Scoring run

The project values for `~/.claude/skills/comprehension-panel/scoring-run.md`:

- `{language}`: Go
- `{kind}`: a Go library and CLI that renders fake data from JSON templates
- `{domain}`: fake test-data generation and template languages
- `{domain docs}`: the documentation of any fake-data library, such as Faker
- `{3am question}`: a seeded render of `sv_SE.address` prints the postal code of one postort beside a street of another
