# Comprehension history

## 2026-10-09T08:59:19Z, PR #190 at 17f732a, against ee4b40b

Ruling: better

| Seat | Vote |
|---|---|
| Mid A | better |
| Inherited architect | better |

Mid A, decided by:

- `pick.go:9` `pickKey`: the definition sits on the type, beside `levelKeys`, `addressedKeys`, `keptInPick` and `readUnder`, where four files held them
- `render.go:155` `readField`: one named predicate, `keptInPick`, states the whole keep rule
- `datatype.go:217` `columnRead`: beside the code that reads it

Inherited architect, decided by:

- `pick.go:9` `pickKey`: the 3am path for a named pick now ends in one file, with its worked example
- `render.go:155` `readField`: `keptInPick` holds its own nil and reference checks
- `path.go:72` `compiledPath`: the field no longer reuses the vocabulary word level

## 2026-10-09T09:24:31Z, PR #190 at 65a32db, against ee4b40b

Ruling: better

| Seat | Vote |
|---|---|
| Mid A | better |
| Inherited architect | better |

Mid A, decided by:

- `pick.go:9` `pickKey`: the definitions sit on the type, beside the functions that build and read the keys
- `datatype.go:217` `columnRead`: beside `itemDatatype` and `checkColumns`, which consume it
- `node.go:70` `template.readsColumn`: names the four readers that change together

Inherited architect, decided by:

- `pick.go:9` `pickKey`: a pick-key bug needs one file, where it needed four and the vocabulary
- `render.go:155` `readField`: one named predicate, `keptInPick`, states the keep rule
- `path.go:72` `compiledPath`: `headSpans` is the costliest new read in the diff

## 2026-10-09T09:30:15Z, PR #190 at d9f0fc9, against ee4b40b

Ruling: better

| Seat | Vote |
|---|---|
| Mid A | better |
| Inherited architect | better |

Mid A, decided by:

- `pick.go:9` `pickKey`: the definitions and the code building and reading the keys share one file
- `render.go:155` `readField`: `keptInPick` holds the whole keep rule and its own nil check
- `path.go:74` `compiledPath`: `headSpans` and the bare 0 its callers pass cost a second read

Inherited architect, decided by:

- `pick.go:9` `pickKey`: the 3am mechanism reads in one file, in reading order
- `datatype.go:217` `columnRead`: beside its consumers, and `node.go:70` names its four readers
- `path.go:119` `compileStep`: six parameters, the one place that reads harder

## 2026-10-09T10:16:38Z, PR #193 at c27e8b7, against d74c0ed

Ruling: better

| Seat | Vote |
|---|---|
| Mid A | better |
| Inherited architect | better |

Mid A, decided by:

- `data-import/geo.py:75` `fence`: one named step states the locality row and drops childless parents level by level, where `with_streets` pruned localities alone
- `data-import/geo-us.py:174` `main`: the county and region pruning no longer hides inside the `tsv.write` comprehensions
- `data-import/geo-se.py:186` `main`: builds its rows before the fence, so it has the US script's shape

Inherited architect, decided by:

- `data-import/geo.py:75` `fence`: the loader's parent-has-a-child rule is named in the import code and applied in one place at all three levels
- `data-import/geo-us.py:174` `main`: one `fence` call before any write replaces filters buried in the writes
- `data-import/geo-se.py:186` `main`: both scripts read alike, build rows, fence, write

## 2026-10-09T10:29:19Z, PR #193 at 8433689, against d74c0ed

Ruling: better

| Seat | Vote |
|---|---|
| Mid A | better |
| Inherited architect | better |

Mid A, decided by:

- `data-import/geo.py:75` `fence`: the parent-has-a-child rule lives in one function whose docstring states the rule, each argument's shape and what it returns
- `data-import/geo-us.py:174` `main`: `zctas` is built once and fenced, and every write reads from `kept` with no filter of its own
- `data-import/geo-us.py:128` `zcta_localities`: the name says it returns a ZCTA-to-place map, where `postal_codes` pointed at the wrong output

Inherited architect, decided by:

- `data-import/geo.py:75` `fence`: one unit owns the chain from locality to municipality to region, where the base spread it over `with_streets` and both `main`s
- `data-import/geo-us.py:128` `zcta_localities`: the name and docstring say what it maps to
- `data-import/geo-se.py:181` `main`: `region_names` and `municipality_names` say they map codes to names, and the rows are built once before the fence

## 2026-10-07, scoring run at ad59967

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mean | 7.00 | 5.88 | 6.50 | 6.13 | 6.38 |

## 2026-10-09T11:04:29Z, PR #195 at b9d1af6

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6.5 | 7 | 7 | 7 |
| Mid A | 7.5 | 6 | 6.5 | 7 | 6.5 |
| Maintainability senior | 7.5 | 6 | 6.5 | 6.5 | 6.5 |
| Inherited architect | 7 | 5.5 | 6 | 7 | 6.5 |
| Mean | 7.38 | 6.00 | 6.50 | 6.88 | 6.63 |

Junior A, hardest first:

- `pick.go:70` `keptInPick`: a level, a first-level key, that key moved under `env.pickAt`, and the name's addressed set, held at once
- `namefence.go:76` `refuseTwiceDrawnIn`: mirrors the keep rule in `keptInPick`, and nothing ties the two in code

Mid A, hardest first:

- `pick.go:79` `readUnder`: a key built at load in `addressedKeys` must equal one built at render through `pickKey.under`, and a mismatch is silent
- `node.go:70` `readsColumn`: four functions in three files must change together

Maintainability senior, hardest first:

- `render.go:146` `readField`: whether a read is kept in a pick rests on string keys from three places and on `env.pick` cleared at the right moment
- `path.go:190` `drawSteps`: a nil `pins` or `memo` names the mode, and `climbed` carries state across iterations

Inherited architect, would restructure first:

- `pick.go:179` `readName`: keeping one named pick needs `name.go`, `pick.go`, `env.go`, `render.go`, `path.go` and `record.go` held at once
- `node.go:52` `template`: filled in four phases by four functions

## 2026-10-09T11:09:34Z, PR #195 at 344023d, against 1c342bc

Ruling: better

| Seat | Vote |
|---|---|
| Mid A | better |
| Inherited architect | better |

Mid A, decided by:

- `shipped.go:61` `loadCallerPath`: `Fake` and `FakeRecord` get their segments from the one call that loads them, where each repeated the split and the load
- `node.go:30` `choice`: the `shared` comment says what the field counts, where it claimed `List` reads it
- `data-import/tsv.py:7` `write`: its check and message match the loader's one-row rule

Inherited architect, decided by:

- `shipped.go:61` `loadCallerPath`: the load-before-walk order is held by data flow, where a comment on `loadShippedAt` stated it
- `node.go:30` `choice`: the `shared` comment no longer sends a `--list` bug to the wrong field
- `README.md:163` `## Data`: the opening names the `geo` trees the section documents

## 2026-10-09T16:48:45Z, PR #201 at c3ef728, against 2652779

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | same | same | same |
| Inherited architect | same | same | same | same | same |

## 2026-10-09T16:54:01Z, PR #201 at 8b5a972, against 2652779

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | same | same | same |
| Inherited architect | same | same | same | same | same |

## 2026-10-09T17:21:57Z, PR #202 at 65b2de8, against 2652779

Ruling: worse

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | worse | same | same | worse |
| Inherited architect | same | worse | worse | worse | worse |

Mid A, decided by:

- Locality, Overall: `data.go:13` `loadSources`: one pass mixes lazy and eager loading through before/after snapshots, a `provides` closure and a reverse graph search, and the skip of the first source is unexplained
- Locality: `data.go:107` `mergeFolder`: a category must sit in one of two maps, `children` or `unloaded`, kept by deletes in four functions across two files
- Locality: `internal/datafiles/datafiles.go:83` `embeddedManifests`: a process-wide cache in a package that was otherwise pure

Inherited architect, decided by:

- Locality, Self-sufficiency: `data.go:13` `loadSources`: nothing says why replaced paths drag their readers in, or what the `!after[p]` case covers
- Locality: `index.go:113` `loadReached`: its rollback claims the next call fails the same way, which holds only while no parent table was linked to a rolled-back child
- Shape: `index.go:159` `reaching`: four near-synonyms, `reaching`, `reachedFrom`, `loadReached` and `referenced`, and `referenced` and `categoryUnder` return loaded categories too
- Shape: `data.go:40` `place`: shares its name with `compileInto`'s parameter, and returns a closure answering one question two ways
- Locality: `internal/datafiles/datafiles.go:83` `embeddedManifests`: hidden global state for a small saving

## 2026-10-09T17:32:44Z, PR #202 at fdc6a04, against 2652779

Ruling: worse

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | worse | same | same | worse |
| Inherited architect | same | worse | worse | worse | worse |

Mid A, decided by:

- Locality, Overall: `index.go:175` `loadReached`: one loop loads, puts back on failure, checks each entry before linking and again after the pipeline, and its rollback rests on an ordering invariant its comment argues
- Locality: `data.go:13` `loadSources`: whether a category loads in New means holding every source and every index entry together, through `standing` snapshots and `dependents`
- Shape: `index.go:36` `categoryAt`: a near-synonym of `categorySite`, beside `dependencies` and `dependents`, which differ by two letters and run in opposite directions

Inherited architect, decided by:

- Locality, Overall: `index.go:175` `loadReached`: five jobs in one queue loop, with a cross-call ordering invariant to hold
- Locality, Shape: `data.go:13` `loadSources`: one source can make another load early through identity-compared snapshots and a reverse graph over index entries
- Shape: `index.go:36` `categoryAt`: two near-synonym types for where a category sits, and three near-identical function names
- Self-sufficiency: `index.go:248` `staleEntry`: its note on linking cannot be read without knowing the pipeline, and `config.load` points at a paragraph-long decision anchor

## 2026-10-09T17:39:40Z, PR #202 at 0bdb100, against 2652779

Ruling: worse

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | worse | worse | same | worse |
| Inherited architect | same | worse | worse | same | worse |

Mid A, decided by:

- Locality, Overall: `data.go:13` `loadSources`: whether an indexed category loads in New depends on source order and what other sources hold, through before-and-after snapshots
- Locality: `index.go:119` `affectedBy`: trusts the manifest's `reads` to match the templates, with nothing beside the code checking it
- Locality, Shape: `index.go:174` `loadReached`: a rollback batch to reason about, with names that say less than `unloadedReads` and `linkedTables` did
- Shape: `index.go:16` `ErrLoad`: a public error every entry point depends on, in a file named for the index
- Shape: `internal/datafiles/datafiles.go:103` `decodeManifest`: a hand-written strict decoder doubles the package's responsibilities

Inherited architect, decided by:

- Locality, Overall: `data.go:13` `loadSources`: New's load set follows dependencies forward from templates and backward from the manifest's `reads`, and a stale `reads` leaves a broken reader for its first reach
- Locality: `index.go:201` `batch.load`: the unloaded entry is deleted three calls away, and `putBack` reverses it
- Locality, Shape: `data.go:62` `standing`: a `map[string]any` of nodes and entries compared by identity
- Shape: `index.go:1` `index.go`: fifteen units under generic names in a file named for the index, `ErrLoad` among them
- Shape: `internal/datafiles/datafiles.go:103` `decodeManifest`: a strict JSON decoder shares the tree walker's file with no seam

## 2026-10-10T09:09:41Z, PR #202 at d34cc42, against 2652779

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | better | same | better |
| Inherited architect | same | better | same | same | better |

Mid A, decided by:

- Locality, Overall: `data.go:12` `loadSources`: one path, each source indexed or walked then one `loadReached`, where `config.load` switched between a lazy and an eager mode
- Locality: `index.go:107` `loadReached`: a failed load puts back what it loaded and returns an error, where `loadShipped` panicked partway through
- Locality, Shape: `node.go:31` `folder.put`: two methods keep a name in `children` or `unloaded`, never both
- Shape: `index.go:29` `categoryAt`: `shipped.go` is only the embed, and `categorySite` embeds `categoryAt` in place of a duplicated `unloadedCategory`

Inherited architect, decided by:

- Locality: `data.go:12` `loadSources`: one load path, where `config.load` hid a mode switch between lazy and eager loading
- Locality: `index.go:107` `loadReached`: returns a load error, and names a manifest entry drifted from its table, where `loadShipped` panicked on a hand-regenerated Go file
- Locality: `node.go:23` `folder`: the children-or-unloaded rule stated once and kept by two methods

## 2026-10-10T09:21:22Z, PR #202 at b77ec94, against 2652779

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | same | same | better |
| Inherited architect | same | worse | same | same | worse |
| Maintainability senior | same | better | same | better | better |
| Junior A | same | better | better | same | better |

Mid A, decided by:

- Locality, Overall: `node.go:31` `folder.put`: two methods keep a name in `children` or `unloaded`, where `unloadedCategory.load` kept it by a separate delete
- Locality, Overall: `data.go:22` `addSource`: each source's own manifest decides how it loads, where adding any data path switched the whole shipped set to eager loading

Inherited architect, decided by:

- Locality, Overall: `index.go:109` `loadReached`: one function serves New and first reach, rolls back through `putBack`, and rests on facts held elsewhere
- Locality: `index.go:22` `placeIndex`: how sources merge depends on their order and on which kind each is, and the children-or-unloaded rule holds only while `put` is the one writer

Maintainability senior, decided by:

- Locality, Overall: `data.go:12` `loadSources`: every source goes through one path, where `config.load` branched between two load paths of different eagerness
- Locality: `index.go:15` `indexed`: an unloaded entry carries its own source, where `unloadedCategory.load` was wired to the global `shippedSource`
- Self-sufficiency, Overall: `internal/datafiles/manifest.go:56` `decodeManifest`: the index is data checked strictly, where `shippedEntry` told the reader to empty a generated literal by hand

Junior A, decided by:

- Locality, Shape: `node.go:23` `folder`: `put` and `putUnloaded` keep a name in one map, where `compileInto` and `unloadedCategory.load` kept it as a pair
- Locality, Shape: `data.go:12` `loadSources`: one load path, where `config.load` forked and `loadShipped` was a second, panic-only pipeline
- Shape: `data.go:81` `categorySite`: embeds `categoryAt`, where `unloadedCategory` repeated its fields

## 2026-10-10T11:11:16Z, PR #203 at 421bb49, against bf1becb

Ruling: worse

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | worse | worse | same | worse |
| Inherited architect | same | worse | worse | same | worse |

Mid A, decided by:

- Locality, Overall: `node.go:28` `folder.reads`: a third per-name map beside children and unloaded with no invariant tying it to them; every placement site must remember a separate setReads call (`data.go:36` addSource, `data.go:76` mergeFolder, `index.go:27` placeIndex)
- Locality, Shape: `resolve.go:96` `withReads`: the manifest's reads travels through folder, categorySite.reads and templateSite.category to feed one error clause, four files to hold for one sentence of error text
- Shape: `internal/datafiles/manifest.go:22` `Manifest.Reads`: reads as a load dependency the loader acts on, though it only feeds error text, and "reads" already means a template reading a name or column
- Shape: `data/geo/SE/fs.go:2` `SE`: package names SE, US, en_US, sv_SE; in Modules SE.FS sits beside sv_SE.FS with nothing saying which is geography
- Locality: `fejkdata.go:94` `New`: loads exactly what the options name, easier than the hidden config{shipped: true} default, though config.given brings back a smaller flag

Inherited architect, decided by:

- Locality, Shape, Overall: `node.go:27` `folder.reads`: a third per-name map that put and putUnloaded leave alone, so addSource, mergeFolder and placeIndex must each call setReads, and batch.load relies on placeIndex having done it; action at a distance for one error suffix
- Locality: `resolve.go:94` `templateSite.withReads`: reads travels folder, categorySite.reads, a *categorySite per template, then withReads, four hops across three files
- Shape: `data/geo/SE/fs.go:2` `SE`: bare package names SE and US do not say geography at WithDataFS(sv_SE.FS, SE.FS); the namespace-doubling rule lives only in README and test code
- Shape, Self-sufficiency: `internal/datafiles/manifest.go:22` `Manifest.Reads`: suggests it drives loading though it only feeds withReads; "by default" needs README goal 9.2
- Locality, Navigation: `data/modules.go:17` `Modules`: the hidden shippedFS default is gone; Modules lists the modules, errNoData names the fix, and the CLI loads data.Modules() in plain sight
- Locality: `fejkdata.go:40` `config.given`: WithDataFS() with no arguments differs from no option, learnt only from its comment

## 2026-10-10T11:24:33Z, PR #203 at 70e552c, against bf1becb

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | worse | same | same |
| Inherited architect | worse | worse | better | same | worse |
| Maintainability senior | worse | same | worse | same | worse |
| Junior A | same | worse | same | same | same |

Mid A, decided by:

- Locality: `fejkdata.go:94` `New`: loads only the modules its options name or fails with errNoData; the base silently added the embedded shippedSource in config.load
- Shape: `internal/datafiles/manifest.go:23` `Manifest.Reads`: Reads and categorySite.defaultModules suggest a loaded dependency, though only a hint reads them, and "by default" is never set against anything
- Locality, Shape: `data.go:12` `loadSources`: default modules reach a category by two routes, the walked map and indexed.defaultModules, and templateSite gains a pointer only to carry them
- Shape: `data/modules.go:18` `Modules`: package names SE, US, sv_SE, en_US are unidiomatic, and every embedded path repeats itself

Inherited architect, decided by:

- Locality, Overall: `data.go:12` `loadSources`: addSource fills a side map keyed by path that loadSources copies onto sites after the merge, so merge order and clashes must be reasoned about on the core load path
- Locality, Shape: `data.go:92` `categorySite.defaultModules`: the manifest's module list passes four carriers, set at two distant places and not by siteIn, so a future caller resolving siteIn sites gets a false "names no module" message
- Navigation: `data/geo/SE/geo/SE/address.json` `geo.SE.address`: every shipped file sits under a stuttered path
- Shape: `fejkdata.go:65` `WithDataFS`: the root no longer embeds data, datafiles.Source drops base, and data sits behind data/modules.go and five small packages
- Navigation, Shape: `internal/datafiles/manifest.go:23` `Manifest.Reads`: import paths that look resolved though nothing resolves them, generated by a test reached only through go:generate

Maintainability senior, decided by:

- Navigation, Overall: `data/geo/SE/geo/SE/address.json` `geo.SE.address`: the path repeats the namespace inside the module, one extra hop from category to file, two for geo
- Shape: `internal/datafiles/manifest.go:21` `Manifest.Reads`: reads sounds like a loaded dependency, and the same list is also defaultModules and walked
- Navigation, Shape: `data/modules.go:15` `go:generate`: regenerating a module's manifest runs a test one package up
- Shape: `data.go:20` `loadSources`: defaultModules reaches categorySite by two routes, and siteIn leaves it empty

Junior A, decided by:

- Locality: `data.go:12` `loadSources`: default modules pass through four files, an out-parameter map patched onto sites after the merge for walked sources and indexed.defaultModules copied in batch.load for indexed ones
- Locality: `fejkdata.go:94` `New`: reads straight through with no hidden default source, which only partly offsets the above

## 2026-10-11T09:52:08Z, PR #203 at 4c4bbcc, against bf1becb

Ruling: worse

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | worse | same | worse |
| Inherited architect | worse | same | worse | same | worse |

Mid A, decided by:

- Shape, Overall: `data/geo/SE/fs.go:2` `SE`: each module embeds a tree repeating its own name, and the package names SE, US, en_US, sv_SE are unidiomatic; five thin packages plus a list replace one embed
- Shape: `reference.go:124` `withDefaultModules`: "default modules" suggests modules that load by default, though nothing loads them; "by default" is spelled out only in the README
- Locality, Shape: `inline.go:40` `NewTemplate`: errors are decorated twice, by hand, at four entry points
- Locality: `fejkdata.go:101` `New`: the hidden shipped default is gone, offsetting the above

Inherited architect, decided by:

- Navigation, Overall: `data/sv_SE/fs.go:8` `FS`: every data file sits under a doubled folder, data/sv_SE/sv_SE/, data/geo/SE/geo/SE/, a stop at each hop of the 3am path
- Navigation: `data/modules.go:15` `go:generate`: the module list is written twice and the manifest writer lives in a root test run from the data package
- Shape: `data/geo/SE/fs.go:2` `SE`: a package named SE reads as Sweden beside sv_SE, and "module" means a Go package here
- Shape: `reference.go:126` `withDefaultModules`: one concept spelled reads, defaultModules and "read by default", the last defined only in the README
- Locality: `fejkdata.go:114` `New`: four call sites apply loadError, withDefaultModules and noDataNote in a fixed order, offset by the hidden shipped source being gone

## 2026-10-11T10:44:13Z, PR #203 at 36b5062, against bf1becb

Ruling: worse

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | worse | worse | worse | same | worse |
| Inherited architect | worse | worse | same | worse | worse |

Mid A, decided by:

- Locality, Shape, Overall: `index.go:110` `loadReached`: a reads parameter runs through four layers only to add a note to an error, and reads already means a template's reads
- Navigation: `internal/datafiles/datafiles.go:36` `Source.Mounted`: a shipped module's broken file is labelled geo/SE/address.json, a path that no longer exists
- Locality: `internal/datafiles/datafiles.go:77` `Source.Walk`: Walk adds the mount and Load removes it, two forms of a folder path in one type
- Locality: `fejkdata.go:68` `WithDataFS`: the shipped data no longer loads silently, a partial offset
- Shape: `reference.go:127` `withMissingModules`: a typo in manifest-less data still gets a note about modules

Inherited architect, decided by:

- Locality, Overall: `index.go:110` `loadReached`: reads threaded through six signatures for one error note
- Navigation: `internal/datafiles/datafiles.go:36` `Source.Mounted`: errors name sv_SE/address.json, a path that does not exist, where the base named the real data/sv_SE/address.json
- Navigation, Self-sufficiency: `data/svse/.fejkdata.json:26` `namespace`: a namespace no longer mirrors its folder, so the path alone no longer finds the file
- Self-sufficiency: `internal/datafiles/manifest.go:23` `Manifest.Reads`: its comment and withMissingModules' only make sense after the README
- Locality: `internal/datafiles/datafiles.go:77` `Source.Walk`: the mount is translated in opposite directions by Walk and Load

## 2026-10-11T11:30:01Z, PR #203 at 2a4694b, against bf1becb

Ruling: worse

Fell: Navigation. Under the floor of 7.0: Navigation 6.88, so the same ruling counts as worse.

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | worse | better | same | same | same |
| Inherited architect | worse | same | same | same | same |

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6 | 6 | 6 |
| Mid A | 7 | 5.5 | 6.5 | 6 | 6 |
| Maintainability senior | 7 | 6 | 6.5 | 6.5 | 6.5 |
| Inherited architect | 6.5 | 5.5 | 5.5 | 6.5 | 6 |
| Mean | 6.88 | 5.63 | 6.13 | 6.25 | 6.13 |

Mid A, decided by:

- Locality: `fejkdata.go:66` `WithDataFS`: every module is named at the call site, where the base silently started each generator from a package-level embed
- Navigation: `data/geose/fs.go:1` `geose`: a dotfile manifest decides the namespace and the folder follows a lowered, no-separator rule, one translation step from a failing path to its file
- Navigation: `internal/datafiles/datafiles.go:57` `Source.labelled`: a shipped file's error prints sv_SE (address.json), where the base printed the openable data/sv_SE/address.json
- Locality: `data.go:27` `addSource`: where a category lands depends on a field in a hidden file, a partial offset

Inherited architect, decided by:

- Navigation: `data/svse/fs.go:1` `svse`: the step from a dot path to a folder goes through the lowered-namespace rule, stated only in the README and each package doc
- Navigation: `internal/datafiles/datafiles.go:57` `labelled`: errors name sv_SE (address.json), not a path that opens as written
- Locality: `fejkdata.go:99` `New`: New loads exactly its options, cancelled by `data/svse/fs.go:1`'s dependency on geose that nothing in Go expresses

## 2026-10-11T13:08:34Z, PR #203 at fb2c809, against bf1becb

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | same | same | better |
| Inherited architect | better | better | same | better | better |

Mid A, decided by:

- Locality, Overall: `fejkdata.go:66` `WithDataFS`: the caller names every module and New refuses no data naming the fix, where the base prepended a package-level shippedSource behind config{shipped: true}
- Locality: `data/sv_SE/fs.go:19` `Modules`: sv_SE reading geo.SE is a Go import with a doc line, not only a template reference inside address.json
- Shape: `internal/datafiles/mount.go:13` `mounted`: a hand-built virtual fs.FS replaces a base string, balanced by Source losing a field and Walk, Load and Manifest turning path-agnostic

Inherited architect, decided by:

- Locality, Navigation, Overall: `data/sv_SE/fs.go:19` `Modules`: a locale reading its country's places is a Go import, one hop in code where the base needed the README or a trace through JSON references
- Locality, Self-sufficiency: `fejkdata.go:66` `WithDataFS`: every source is named at the call site, and leaving them all out gives an error that spells the fix
- Navigation: `data/modules.go:17` `Modules`: shipped data has a Go home inside data/, each module's manifest beside its files
- Shape: `internal/datafiles/mount.go:13` `mounted`: seven small types fake the folders above the mount, balanced by Source keeping one form and truthful per-module packages
- Self-sufficiency: `data/sv_SE/fs.go:1` `svse`: each module says in code which namespace it supplies and what it reads

## 2026-10-11T13:18:20Z, PR #203 at 3d4131b, against bf1becb

Ruling: worse

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | worse | same | same |
| Inherited architect | same | worse | worse | same | worse |
| Maintainability senior | same | worse | same | same | worse |
| Junior A | same | worse | worse | better | worse |

Mid A, decided by:

- Shape: `internal/datafiles/mount.go:13` `mounted`: a hand-built virtual fs.FS of five types replaces a base string joined in dirPath
- Locality, Shape: `internal/datafiles/datafiles.go:34` `Source.Mounted`: one field drives file reads, error labels and the manifest read, and a second Mounted call does nothing
- Locality: `data/sv_SE/fs.go:19` `Modules`: a locale reading its country's places is a Go import with a package comment
- Locality: `fejkdata.go:99` `New`: every source is named at the call site, where the base loaded shipped data implicitly
- Shape: `data/modules.go:17` `Modules`: six packages, five near-identical boilerplate

Inherited architect, decided by:

- Locality, Shape, Overall: `internal/datafiles/mount.go:13` `mounted`: a fake fs.FS of five types with made-up folders above the mount, where the base had a base string; where it rots first
- Locality: `internal/datafiles/datafiles.go:34` `Source.Mounted`: the mount point kept in Source.at and mounted.at, and labelled undoes it through underMount
- Locality, Self-sufficiency: `index.go:22` `placeIndex`: index keys carry the full namespaced path, which only the mount maps back, stated nowhere at either site
- Locality: `fejkdata.go:41` `config.given`: every source explicit and errNoData names the fix, a partial offset
- Navigation: `data/modules.go:14` `go:generate`: the manifest generator lives in a test of the parent package

Maintainability senior, decided by:

- Locality, Overall: `internal/datafiles/mount.go:13` `mounted`: a fake fs.FS inventing the folders above the mount, so tracing why a file opens means following three paths in Open, where the base prefixed one base string
- Locality: `internal/datafiles/datafiles.go:56` `labelled`: one field serves the manifest read, file opens and error labels, and labelled undoes the mount through code in mount.go
- Locality: `fejkdata.go:99` `New`: the hidden shipped default is gone, a partial offset

Junior A, decided by:

- Shape, Locality, Overall: `internal/datafiles/mount.go:13` `mounted`: about 130 lines and five types fake folders so a module's root shows up under its namespace, where prefixing Category.Folders looks like the obvious alternative
- Locality: `internal/datafiles/datafiles.go:34` `Source.Mounted`: at changes both fsys and how errors label files, and a second Mounted call does nothing silently
- Self-sufficiency: `data/sv_SE/fs.go:1` `svse`: each package doc states its namespace and what it reads, and Modules names exactly what it pulls in
- Self-sufficiency: `fejkdata.go:79` `errNoData`: the error names the call that loads the shipped data

## 2026-10-11T18:50:05Z, PR #209 at fbe2fde, against d157e45

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | same | same | better |
| Inherited architect | same | better | better | same | better |

Mid A, decided by:

- Locality, Overall: `cli/cli.go:318` `options`: the modules a run loads come in through Main and run, where the base fetched data.Modules() inside the flag handling
- Locality: `internal/datafiles/datafiles.go:56` `labelled`: reads Source.at, where the base type-asserted the FS to recover the mount point
- Locality, Shape: `internal/datafiles/mount.go:11` `mounted`: two types and one helper, no hidden read flag, where the base held five
- Locality: `internal/datafiles/datafiles.go:34` `Mounted`: the mount point is stored twice, and a second call is silently ignored
- Shape: `cli/cli.go:104` `no-shipped-data`: in a custom CLI the flag drops whatever Main was given, which only Main's doc says
- Shape, Self-sufficiency: `data-import/geo-us.py:219` `main`: the street share is a bare positional float, and places is rebound partway

Inherited architect, decided by:

- Shape, Locality: `internal/datafiles/mount.go:8` `mounted`: Open, ReadFile and ReadDir over one helper, where the base faked a tree in five types
- Locality: `internal/datafiles/manifest.go:53` `ManifestPath`: reads the explicit Source.at, though at is stored twice and only Mounted keeps them in step
- Locality: `cli/cli.go:318` `options`: the shipped set comes in through Main, run and options, where the base fixed it deep in the flag handling
- Shape: `cli/cli.go:104` `no-shipped-data`: once Main takes any modules, the flag's name promises less than it does
- Shape: `data-import/geo-us.py:211` `main`: places is rebound from every incorporated place to the shipped ones
- Locality: `cli/cli.go:651` `moduleVersion`: a pure function over the build info picks fejkdata's version by path

## 2026-10-11T19:02:27Z, PR #209 at 69af4c1, against d157e45

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | better | same | better |
| Inherited architect | same | better | better | same | better |

Mid A, decided by:

- Shape, Locality: `internal/datafiles/mount.go:11` `mounted`: serves Open, ReadFile and ReadDir with one stateless entry type, where the base faked a full tree with a read flag
- Locality: `internal/datafiles/datafiles.go:18` `Source`: the mount point is a field, where labelled and ManifestPath type-asserted the FS; a second Mounted is silently ignored
- Locality: `cli/cli.go:321` `invocation.options`: the modules and the command name arrive as parameters, where the base called data.Modules() in the flag logic
- Shape: `cli/cli.go:678` `versionLine`: the CLI is its own package and main is one line, partly offset by the version line's branches and the COMMAND placeholder

Inherited architect, decided by:

- Shape, Locality: `internal/datafiles/mount.go:11` `mounted`: two types and one pure underMount, where the base faked an fs.File tree in five types with a read cursor
- Locality: `internal/datafiles/manifest.go:53` `ManifestPath`: the manifest reads through s.at whether called before or after Mounted, removing the base's order dependence
- Locality: `internal/datafiles/datafiles.go:34` `Mounted`: a second call is a silent no-op and at lives twice; where it rots first
- Shape: `cmd/fejkdata/main.go:12` `main`: the binary is one line over a library package, where the base bound the CLI to data.Modules() inside the flag handling
- Locality: `cli/cli.go:667` `report`: rewrites the library's prefix inside the joined error text, a string-level contract with another package

## 2026-10-12T16:29:54Z, PR #216 at 52e0304, against 90ffcff

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | better | better | better |
| Inherited architect | same | better | same | same | better |

Mid A, decided by:

- Locality, Overall: `fejkdata.go:101` `New`: the seed is plain input, where the base drew it from crypto/rand through the swappable package-level randomBytes and drawSeed
- Self-sufficiency, Shape: `fejkdata.go:129` `config.misuse`: one named unit collects every option mistake, and errNoSeed tells the caller what to write
- Shape: `fejkdata.go:40` `config.dataGiven`: the name says what it tracks now that seeded sits beside it
- Self-sufficiency: `cli/cli.go:26` `usage`: --help states the --seed default and stays true for a custom CLI
- Self-sufficiency: `internal/jsonvalue/jsonvalue.go:29` `located`: a JSON syntax error names its line and column
- Shape: `record.go:216` `errChoiceRecord`: an inline errors.New became a named sentinel FakeRecord treats alike
- Locality: `Dockerfile:14` `release-tooling`: a /tested sentinel copy is an indirection, though its comment explains it

Inherited architect, decided by:

- Locality, Overall: `fejkdata.go:101` `New`: the seed is a required input and the package-level randomBytes global is gone; New reads straight through options, misuse, load, build
- Locality: `fejkdata.go:129` `misuse`: the base's two early returns become one unit joining every option mistake before any data loads
- Locality: `cli/cli.go:593` `run`: the CLI's fallback seed is a systemSeed parameter drawn once in Main, so everything that changes the output arrives through run's signature

## 2026-10-12T16:30:06Z, PR #216 at 52e0304

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 7 | 6 | 6.5 | 6.5 | 6.5 |
| Maintainability senior | 7 | 5.5 | 6.5 | 6.5 | 6 |
| Inherited architect | 7 | 6 | 6 | 7 | 6.5 |
| Mean | 7.00 | 5.75 | 6.38 | 6.50 | 6.25 |

Junior A, hardest first:

- `pick.go:179` `readName`: six pieces of state, with keptInPick's decision made at load through addressedKeys
- `path.go:190` `drawSteps`: climbed carries state between steps and pins swap mid-loop
- `table.go:253` `table.route`: six-field tableRoute plus fromRow and pinnedBelow held at once
- `node.go:65` `template`: filled in four phases by different files, with a change-together set
- `AGENTS.md:109` `misc.loglevel`: the decision title says keyed by keyword, the JSON keys by code

Mid A, hardest first:

- `pick.go:9` `pickKey`: keys built at load must match keys built at render, with heap-escape rules mixed in
- `render.go:146` `readField`: four read paths, and the name undersells it
- `path.go:190` `drawSteps`: order-dependent climbed and stepDownPins
- `datatype.go:230` `columnReadOf`: three spellings of a column read, with a four-function change-together contract
- `AGENTS.md:109` `misc.loglevel`: the decision title contradicts the JSON

Maintainability senior, hardest first:

- `render.go:146` `readField`: choosing named, kept or fresh needs env.pick, pickAt, under, levels and addressed at once
- `env.go:71` `enter`: frames pushed here must be found by frameOf later, order dependence across three files
- `path.go:190` `drawSteps`: climbed carries state from stepParent to the next stepChild
- `path.go:145` `compiledPath.walkEvery`: a capacity-clipping alias with no comment on why it is safe
- `index.go:109` `loadReached`: lazy loading mutates the shared tree and rolls back with putBack

Inherited architect, would restructure first:

- `pick.go:371` `keptInPick`: string pickKeys rebuilt at render must match addressedKeys built at load, and a miss silently draws afresh
- `node.go:253` `template`: one struct for six concepts, filled in four stages by four files
- `calc.go:219` `checkCalcFields`: calc lives in five places, and the root calc.go holds only load fences
- `datatype.go:222` `columnRead`: column-read resolution sits in datatype.go
- `cli/cli.go:505` `isPath`: copies the path grammar, the CLI's first rot point

## 2026-10-13T22:09:02Z, PR #220 at 909ddc5, against 891323d

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | worse | same | same | better |
| Inherited architect | better | worse | same | same | same |
| Maintainability senior | better | worse | same | same | same |
| Junior A | better | worse | same | better | better |

Mid A, decided by:

- Navigation: `README.md:32` `table of contents` and `README.md:118` `### What stdin renders`: a link row reaches every top-level section, and stdin's byte rules sit under a heading of their own instead of an unheaded block between the CLI examples and the flag table.
- Navigation: `README.md:1171` `Layout` row for `release-tooling/` and `README.md:1277` `Development`: a packaging failure leads straight to `packages.yml` or `package-repos.Dockerfile`.
- Locality: `release-tooling/goreleaser.yaml:60` `isEnvSet "OLDER_TAG"` and `release-tooling/goreleaser.yaml:61` `dockerfile: ../tooling/release-tooling/image.Dockerfile`: the config assumes the workflow's src/ and tooling/ checkouts, and OLDER_TAG is set by a shell step in `packages.yml:72` with no note where it is read.

Inherited architect, decided by:

- Locality: `release-tooling/goreleaser.yaml:60` `dockers_v2` tags: whether the image gets `latest` hangs on an env var only `.github/workflows/packages.yml:72` `Channels holding one version` sets, and that step's `--skip` keeps the one-version rule in a second file by a second mechanism.
- Locality: `release-tooling/goreleaser.yaml:6` `dist: ../dist`: the config holds only under the two-checkout layout of `packages.yml:42`, and the `snapshot` stage of `package-repos.Dockerfile:5` works only because it skips docker.
- Locality: `.github/workflows/test.yml:35` `Relevant changes`: the packaging path list is restated in README.md:1222 and deferred to by AGENTS.md:3, and the copies already differ ("Go code" against `'*.go' go.mod go.sum`).
- Navigation: `README.md:32` table of contents, `README.md:36` `## Install` and `README.md:118` `### What stdin renders`: a symptom such as a missing trailing newline now leads to a heading.
- Navigation: `README.md:1277` release paragraph: one paragraph traces the changelog heading, `publish_release.py`, the tag output and `packages.yml`, with the secrets and re-packaging.

Maintainability senior, decided by:

- Locality: `release-tooling/goreleaser.yaml:6` `dist` and `release-tooling/goreleaser.yaml:61` `dockers_v2.dockerfile`: `../dist` and `../tooling/...` resolve only under the two sibling checkouts `packages.yml:42` sets up, and the header explains `dist` but not `../tooling/`.
- Locality: `.github/workflows/packages.yml:72` `Channels holding one version` and `release-tooling/goreleaser.yaml:60` `latest` tag template: OLDER_TAG is set in one file and read through `isEnvSet` in another, and the same step handles an older tag a second way through `--skip`.
- Locality: `Dockerfile:18` `packaging`, `release-tooling/package-repos.Dockerfile:5` `snapshot` and `.github/workflows/packages.yml:82` `goreleaser-action`: one GoReleaser version pinned in three files, and `packages.yml:56` reads the Go version by `sed` over the Dockerfile's ARG line.
- Locality: `.github/workflows/test.yml:35` `Relevant changes`: the packaging path list is written here and again as prose in README.md:1222, which AGENTS.md:3 points the gate at.
- Navigation: `README.md:32` table of contents and `README.md:118` `### What stdin renders`: the stdin byte rules have a heading to jump to.
- Navigation: `README.md:1171` `## Layout` and `README.md:1277` `## Development`: a cold reader goes from a wrong apt version to `packages.yml`, `package-repos.Dockerfile` and `check-deb`.

Junior A, decided by:

- Navigation: `README.md:32` table of contents and `README.md:36` `## Install`: a reader with a symptom jumps to a named section, and the stdin byte rules sit under `README.md:118` `### What stdin renders`.
- Navigation, Self-sufficiency: `README.md:1171` `release-tooling/` in Layout and `README.md:1222` `## Development`: a failed install or Packages run leads to `release-tooling/package-repos.Dockerfile`, and each secret is named.
- Locality: `.github/workflows/packages.yml:72` `Channels holding one version` and `release-tooling/goreleaser.yaml:60` `isEnvSet "OLDER_TAG"`: whether the image gets `latest` is decided by a variable set in another file, with no note where it is read.
- Locality: `Dockerfile:18` `packaging`, `release-tooling/package-repos.Dockerfile:5` `snapshot` and `.github/workflows/packages.yml:82` `version`: one GoReleaser version pinned in three places, tied only by renovate.json.
- Self-sufficiency: `release-tooling/goreleaser.yaml:1`, `.github/workflows/packages.yml:48` and `release-tooling/package-repos.Dockerfile:1`: each non-obvious choice is explained where it is made.
- Self-sufficiency: `doc.go:5` package doc: the namespace sentence now has its subject.

## 2026-10-14T09:22:16Z, PR #222 at e492511, against c3cc251

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | same | same | same |
| Inherited architect | same | same | same | same | same |

## 2026-10-14T11:34:34Z, PR #225 at f734c9e, against f90b4d6

Ruling: worse

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | worse | same | same | same |
| Inherited architect | same | worse | same | same | worse |
| Maintainability senior | same | worse | same | worse | worse |
| Junior A | same | worse | same | worse | worse |

Mid A, decided by:

- Locality: `Dockerfile:26` `vulnerability-filing`: the filer's test reads the real todo.md inside docker build ., so a plan edit can turn the Go gate red
- Locality: `vulnerability-filing/file_vulnerabilities.py:24` `ROW`: the filer splices todo.md as text, assuming its row shape, the Next ID marker and the Details heading
- Locality: `.github/workflows/test.yml:106` `release`: a release now also waits on vuln.go.dev's answer, visible only in a needs list

Inherited architect, decided by:

- Locality, Overall: `Dockerfile:26` `vulnerability-filing`: the plan is copied into the merge-gate build, so a planning edit that changes the table's shape fails docker build .
- Locality: `vulnerability-filing/file_vulnerabilities.py:101` `file_items`: edits todo.md as text; a missing Next ID crashes with exit 1, which reads like a vulnerability already planned
- Locality: `.github/workflows/test.yml:69` `vulnerabilities`: whether a release happens depends on vuln.go.dev that day, and every PR shows a red job while one is known

Maintainability senior, decided by:

- Locality: `vulnerability-filing/file_vulnerabilities.py:101` `file_items`: finds the release by an unnamed regex group, never checks the Next ID match, and splices Details by a replace that does nothing when the heading is missing
- Locality, Self-sufficiency: `.github/workflows/test.yml:83` `File each one in todo.md`: one exit code holds the release and triggers the proposal, which must tell filed, planned and crashed apart by a git diff
- Locality: `Dockerfile:26` `vulnerability-filing`: copies todo.md into the gate build, and the path filter lists todo.md
- Self-sufficiency: `README.md:1213` "Development": says the build runs the release tooling's tests and leaves out the filer's
- Self-sufficiency: `vulnerability-filing/file_vulnerabilities.py:2` module docstring: builds on rank_todo.py, which the repository does not hold

Junior A, decided by:

- Locality, Overall: `Dockerfile:26` `vulnerability-filing`: the Go merge gate copies todo.md and files an item into it, so editing the plan can turn the build red
- Locality: `.github/workflows/test.yml:106` `release`: whether a push to main releases also depends on vuln.go.dev's answer that day
- Self-sufficiency: `vulnerability-filing/file_vulnerabilities.py:24` `ROW`: the regex and the Details splice encode todo.md's layout, which the script never shows
- Self-sufficiency: `README.md:1213` "Development": the gate paragraph leaves out the filer's tests while AGENTS.md now defers to it

## 2026-10-15T13:25:45Z, PR #227 at ee4ce67, against 5aca8a1

Ruling: worse

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | worse | worse | worse | same | worse |
| Inherited architect | worse | worse | worse | worse | worse |

Mid A, decided by:

- Navigation, Locality: `release-tooling/patch_release.py:36` `FILER`: the release script calls the filer by a relative path, and the release-tooling test stage copies that folder and moved to the full image with no word why
- Navigation: `README.md:1176` "Layout": says vulnerability-filing moves fixed items into CHANGELOG.md, while its docstring says patch_release.py owns it
- Navigation, Shape: `.github/workflows/packages.yml:69` "Channels holding one version": the latest release now comes from a script named for cutting patches
- Locality: `release-tooling/patch_release.py:187` `cut`: assumes main's checkout as working directory while building another tree
- Locality: `.github/workflows/test.yml:129` `plan`: release and planning are four jobs tied by outputs, an artifact and compound conditions
- Shape: `release-tooling/patch_release.py:177` `fixes`: None means still vulnerable, an empty string fixed nothing
- Shape, Locality: `vulnerability-filing/file_vulnerabilities.py:119` `release_for`: a three-way release rule, and resolve runs only on a clean report

Inherited architect, decided by:

- Locality, Self-sufficiency: `vulnerability-filing/file_vulnerabilities.py:228` `plan`: resolve runs only on a clean report, correct only because test.yml runs plan after release
- Locality, Shape: `release-tooling/patch_release.py:187` `cut`: parameters shadow module functions, a local plan shadows the module's, and it leans on main's checkout and leaves worktrees
- Navigation: `README.md:1176` "Layout": misattributes CHANGELOG.md writing; CHANGELOG.md now has three writers
- Navigation, Shape: `.github/workflows/packages.yml:69` "Channels holding one version": a latest-release query in a script named for patches
- Locality: `Dockerfile:22` `release-tooling`: the test stage copies vulnerability-filing for a relative-path subprocess
- Shape, Self-sufficiency: `vulnerability-filing/file_vulnerabilities.py:119` `release_for`: the release rule lives in one long module docstring sentence
- Locality: `.github/workflows/test.yml:93` `release`: job conditions combine five states
- Locality: `release-tooling/publish_release.py:44` `publish`: the tag check now precedes the published check, unexplained

## 2026-10-21T08:20:58Z, PR #238 at f743f3d, against e134ac5

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | same | better | better | better |
| Inherited architect | better | better | better | better | better |

Mid A, decided by:

- Shape: `release-tooling/patch_release.py:204` `cut`: its injected effects are `scanner`, `shipper` and `publisher`, so they no longer shadow the module's `scan`, `ship` and `publish`; the local `patch` no longer shadows `plan`.
- Shape, Self-sufficiency: `release-tooling/patch_release.py:190` `fixed_by_new_go`: returns the named sentinel `STILL_VULNERABLE` where e134ac5 returned a bare `None` that only the docstring explained.
- Navigation: `README.md:1305` "Layout" (`vulnerability-filing/`): says the filer names the fixed items and `release-tooling/` writes `CHANGELOG.md`, where e134ac5 said the filer moved them into it.
- Self-sufficiency: `release-tooling/patch_release.py:159` `carry_workflows`: its docstring says why `.github/` is copied from main, which the code alone did not show.

Inherited architect, decided by:

- Locality, Shape: `release-tooling/patch_release.py:204` `cut`: the parameters and locals that shadowed module functions now have their own names, so each name means one thing.
- Shape, Self-sufficiency: `release-tooling/patch_release.py:190` `fixed_by_new_go`: the sentinel `STILL_VULNERABLE` names what a bare `None` used to mean.
- Navigation, Shape: `README.md:1305` "Layout" (`vulnerability-filing/`): the line points at `release-tooling/` for `CHANGELOG.md`, where e134ac5 sent a reader to the wrong file.
- Self-sufficiency: `release-tooling/patch_release.py:159` `carry_workflows`: its docstring says why it copies main's workflows, which e134ac5 did not show.
- Self-sufficiency: `vulnerability-filing/file_vulnerabilities.py:33` `ROW`: reads harder, since the regex skips two unnamed cells that point at `todo.md`'s layout; outweighed by the places above.

## 2026-10-21T09:18:03Z, PR #239 at 5b98b19, against 798acf8

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | same | same | same |
| Inherited architect | same | same | same | same | same |

## 2026-10-21T09:37:39Z, PR #240 at 1fe0c57, against b1537e7

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | same | same | same |
| Inherited architect | same | same | same | same | same |

## 2026-10-21T15:03:54Z, PR #241 at 8758383, against 5154ed3

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | same | same | same |
| Inherited architect | same | same | same | same | same |

## 2026-10-22T00:31:47Z, PR #247 at 4d4554b, against e6a787e

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | worse | same | same | same |
| Inherited architect | same | worse | same | same | same |

Mid A, decided by:

- Locality: `data/sv_SE/organisationsnummer.json:5` `vat`: reads `{h}` and `{t}`, bound only in the category's `format`, and `data/sv_SE/vat.json:1` reaches it from outside, so a rename in `format` silently changes what `vat` renders
- Locality: `data/sv_SE/phone-area.tsv:2` `subscriber`: each row holds a reference into `phone-subscriber`, so that category's field names are load-bearing strings inside a 264-row table
- Locality: `data/sv_SE/company.json:29` `ab.written`: reads its form's name by the full path `{.company.ab.name}`, and only the changelog says that this draws a fresh name

Inherited architect, decided by:

- Locality: `data/sv_SE/company.json:28` `ab.written`: reads the absolute path `{.company.ab.name}`, so a bound company's form name is a fresh draw, and only the changelog's Breaking entry explains it
- Locality: `data/sv_SE/organisationsnummer.json:5` `vat`: reads names bound only in the top-level `format`, reached from `data/sv_SE/vat.json:1` from outside

## 2026-10-22T10:59:32Z, PR #249 at e21e6d6, against 67a8a92

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | same | same | same |
| Inherited architect | same | same | worse | same | same |

Inherited architect, decided by:

- Shape: `internal/builtinfunc/builtins.go:27` `builtins`: `fnr` is filed as a derivation but also draws its second individ digit and reads an operand, so the registry comment's two shapes, derivation and sample, no longer cover every entry
- Shape: `data/nb_NO/birth-day.json:1` `nb_NO.birth-day`: a public category named for a birthday that renders `0181`, the month plus 80, which only the README says

## 2026-10-23T02:54:37Z, PR #256 at 11c6e9f, against cdaae5b

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | same | same | same |
| Inherited architect | same | same | same | same | same |

## 2026-10-28T10:30:06Z, PR #263 at ff9c22d, against dcdb6c1

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | same | same | better |
| Inherited architect | better | better | same | same | better |

Mid A, decided by:

- Navigation, Overall: `release-tooling/changelog.py:1` module docstrings of `carried.py`, `changelog.py` and `go_release_notes.py`: at dcdb6c1 one `patch_release.py` held version parsing, changelog editing, git and docker; now each concern has a file whose first line says what it owns, so a wrong changelog section or a missing Breaking line leads to one file
- Locality, Overall: `release-tooling/patch_release.py:203` `cut`, with `Effects` at :53: takes the checkout as `root` and its effects as one named tuple, where at dcdb6c1 it took four unnamed callables and leaned on the working directory in `scan` and `carry_workflows`; the `worktree` context manager also removes the temporary checkout
- Locality: `Dockerfile:15` stage `lowest`: the lowest Go is an ARG checked against go.mod's `go` line, where at dcdb6c1 `1.22.12` sat in test.yml with nothing tying it to go.mod
- Locality: `release-tooling/patch_release.py:240` `unreleased_breaking`: `plan` still reads `Dockerfile` and goreleaser.yaml relative to the working directory while `cut` takes `root`, and `go_release_notes.systems` reads only the one-line `goos: [...]` form; partly offsets the gains above

Inherited architect, decided by:

- Locality: `release-tooling/patch_release.py:203` `cut`, with `Effects` at :53: the checkout is passed in as `root`, the effects tests replace are named fields, and the `worktree` context manager removes the release worktree; at dcdb6c1 `cut` took unnamed positional callables, leaned on the current directory and left its worktree behind
- Locality: `release-tooling/patch_release.py:152` `patch_tree`: raises a `ValueError` naming what it found, where dcdb6c1's `STILL_VULNERABLE` sentinel equal to `None` had every caller test it with `is`
- Navigation: `release-tooling/changelog.py:64` `reconcile`, beside `carried.py` and `go_release_notes.py`: a wrong changelog section, no patch cut, or a missing Breaking line each points to one file, where at dcdb6c1 all sat in one flat `patch_release.py`
- Locality: `Dockerfile:15` stage `lowest`: the lowest Go is an ARG checked against go.mod, where at dcdb6c1 it was a literal in test.yml nothing checked
- Locality: `release-tooling/patch_release.py:231` `plan` and :240 `unreleased_breaking`: the first place to rot; `cut` takes `root`, but `plan` reads files relative to the current directory and runs `git show` with no `cwd`, two conventions in one module
- Locality: `release-tooling/changelog.py:95` `record` and :74 in `reconcile`, with `go_release_notes.py:65` `breaking_lines`: deduplication and reconciliation match the exact text `breaking_lines` produces, so rewording it in one file quietly breaks the other; a new coupling
- Navigation: `release-tooling/carried.py:8` `GORELEASER`: the regex reading packages.yml's GoReleaser version copies `renovate.json`'s `matchStrings`, so a change to that step has to know both

## 2026-10-28T12:09:11Z, PR #265 at ece8375, against 1524d0e

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | worse | better | better | better |
| Inherited architect | same | same | better | same | better |

Mid A, decided by:

- Locality: `.github/workflows/packages.yml:7` `on.workflow_call.inputs.tag`: an empty tag turns the release workflow into a dry run, and a dozen distant expressions re-read that switch, so changing one step means holding "no tag publishes nothing" across the file, where 1524d0e had one path that always took a tag
- Shape, Self-sufficiency: `renovate.json:51` `packageRules`: the blanket `!github-actions` rule becomes rules naming exactly what waits, each description saying why, so a reader learns why an update did not merge itself without another document
- Locality, Shape: `release-tooling/goreleaser.yaml:60` `dockers_v2.tags`: one positive `LATEST`, passed in the goreleaser step's env and read by `skip_upload` too, replaces a negated `OLDER_TAG` set through `GITHUB_ENV` and a separate `--skip`; the step's new name says what it does
- Shape: `.github/workflows/test.yml:35` `changed()`: two copied diff blocks become one helper called twice, and the `gate` job says why it runs `always()`
- Locality: `.github/workflows/test.yml:54` `packages-dry-run`: the throwaway-key repository build has one path instead of a copy in the `test` job; partly offsets the dual-mode cost
- Self-sufficiency: `Dockerfile:37` stage `release-tooling`: copies packages.yml, renovate.json and the Dockerfile with nothing saying why; the reason is only in `carried_test.py`

Inherited architect, decided by:

- Shape: `release-tooling/goreleaser.yaml:60` `dockers_v2.tags`: `tags` and `skip_upload` read a positively named `LATEST` and each target says beside itself when it skips, where 1524d0e split the rule over two files as a negated `isEnvSet "OLDER_TAG"` and an outside `--skip`
- Shape: `.github/workflows/packages.yml:72` step `latest`: named for what it does and writes only `latest=true`, where "Channels holding one version" also wrote the skip flag and `OLDER_TAG`
- Shape: `.github/workflows/test.yml:35` `changed()`: two copied if/else blocks become two one-line outputs, and the `gate` job says why it runs on `always()`
- Locality: `.github/workflows/packages.yml:29` the `inputs.tag` branches: two modes and a dozen expressions switching on the tag, some inverted, make a reader hold both at every step; balanced by the package-repos build now having one caller
- Self-sufficiency: `Dockerfile:37` stage `release-tooling`: copies three files with no word why, which only `carried_test.py:15` explains; balanced by the new comments in packages.yml

## 2026-10-28T17:27:59Z, PR #269 at 5582bce, against 70ac017

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | same | better | same | better |
| Inherited architect | better | worse | better | same | same |
| Maintainability senior | better | same | better | better | better |
| Junior A | better | same | better | same | better |

Mid A, decided by:

- Navigation: `README.md:1486` "Development": names the `packaging` line of the `changes` step as the one list of files that trigger a dry run, where 70ac017 restated it in prose that could drift
- Navigation, Shape: `.github/workflows/test.yml:15` `changes`: change detection and the changelog check sit in a job named for them, and `test` only builds, where 70ac017 hid both inside `test`
- Shape: `.github/workflows/packages.yml:133` `dockerhub`: no per-step `if: inputs.tag` and no login step that explains a CI quirk; the dry run's limits come from its own read-only job
- Shape: `vulnerability-filing/file_vulnerabilities.py:115` `release_for`: `needs_minor` and its special case are gone, so it takes two inputs and holds one rule

Inherited architect, decided by:

- Locality: `.github/workflows/packages.yml:163` `repos` and `.github/workflows/packages.yml:204` `pages`: exactly one of `packages` and `packages-dry-run` always skips, so `repos` needs `!cancelled() && !failure()` and `pages` must repeat `needs.repos.result == 'success'`, with no word why; the next job below `repos` without `!cancelled()` skips silently on every release
- Locality: `.github/workflows/packages.yml:42` `packages`: the dry-run job's steps are an anchor back here, so each job carries the other mode's `inputs.tag` branches and a step edit for one mode changes both
- Locality, Shape: `.github/workflows/packages.yml:133` `dockerhub`: every per-step `if: inputs.tag` is gone, so the job reads straight through as release-only
- Navigation, Locality: `.github/workflows/test.yml:15` `changes` and `.github/workflows/test.yml:133` `release`: change detection is a named job, and `release` reads `needs.gate.result`, so whether main passed is decided in one place
- Navigation: `README.md:1486` "Development": points to the one list of packaging files instead of a hand-written copy
- Shape: `vulnerability-filing/file_vulnerabilities.py:115` `release_for`: the `needs_minor` property and the `module` parameter are gone

Maintainability senior, decided by:

- Navigation, Shape: `.github/workflows/test.yml:15` `changes`: change detection and the changelog check sit in a job of their own, `test` only builds, and the gate's step names each job's result, so a red gate leads to the failing job
- Navigation, Self-sufficiency: `README.md:1486` "Development": names the `packaging` line of the `changes` step instead of a hand-kept list that had already left out `go.mod` and `go.sum`
- Shape, Locality: `vulnerability-filing/file_vulnerabilities.py:115` `release_for`: `needs_minor` and the third parameter are gone, so the release choice is one rule, worded as the file's docstring words it
- Self-sufficiency: `renovate.json:74` the cache Actions' packageRule: says at the rule why a cache update waits for the maintainer
- Locality: `.github/workflows/packages.yml:42` `packages`: the steps anchored into the dry run keep `if: inputs.tag` guards that are dead in this job, and `repos` at `:163` needs `!cancelled() && !failure()`, offset by `dockerhub`'s dropped per-step guards

Junior A, decided by:

- Navigation, Shape: `.github/workflows/test.yml:15` `changes`: a job named for detecting changes, which `test` and `packages-dry-run` both read
- Navigation: `README.md:1486` "Development": points to the one list of packaging files
- Shape: `vulnerability-filing/file_vulnerabilities.py:115` `release_for`: one rule, two inputs
- Locality: `.github/workflows/packages.yml:42` `packages`: the anchor shares steps across both modes, which helps and costs about equally

## 2026-10-28T19:03:28Z, PR #270 at bea5b7c, against e192e2b

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | better | better |
| Inherited architect | better | better | better | better | better |

Mid A, decided by:

- Shape, Navigation: `Dockerfile:3` `latest`: named for what it is, the build on the latest Go, and for the CI target that runs it, where `portable` hinted at something it doesn't do
- Navigation: `.github/workflows/test.yml:52` `test`: each matrix leg is named for the Dockerfile target it builds, where one `vet + fmt + tests` job didn't say which half broke
- Locality, Self-sufficiency: `Dockerfile:52` `lowest-and-tooling`: each check sits in the stage it belongs to, and the final stage's comment says where a new check goes
- Self-sufficiency, Locality: `.github/workflows/packages.yml:166` `repos`: the comment says why its `if:` checks its needs' results itself, and the one at `:69` says who saves and who restores setup-go's cache
- Locality: `.github/workflows/test.yml:72` `go-caches`: the key names the target, so the two legs can't overwrite each other's cache
- Self-sufficiency: `README.md:1453` "Development": names both targets and what each runs, in the Dockerfile's and the workflow's words

Inherited architect, decided by:

- Navigation, Locality: `Dockerfile:52` `lowest-and-tooling`: a failed job's name leads straight to a stage of that name, and the format check no longer runs at the end of an unnamed final stage
- Locality, Shape: `data_test.go:757` `geoPlaceSet`: the typed `has` replaces a joined `street|code|locality|region` key that two callers rebuilt by hand
- Shape: `Dockerfile:3` `latest`: the latest-Go stage is named as the counterpart of `lowest`, matching the README, the matrix and `release-tooling/fixtures.py:4`
- Self-sufficiency: `.github/workflows/packages.yml:166` `repos`: the comment explains GitHub's skip rule, which a reader of the base had to know from GitHub's docs
- Self-sufficiency: `README.md:1453` "Development": names the two targets and what each runs, the GoReleaser config check included
- Self-sufficiency: `share_draws_race_test.go:5` `shareDraws`: a small cost; nothing says why the race build draws fewer, though `assertShare` scales its bounds with the draws

## 2026-10-28T19:10:18Z, PR #270 at bea5b7c

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 7 | 5.5 | 6.5 | 6 | 6 |
| Maintainability senior | 7 | 5.5 | 6.5 | 6 | 6 |
| Inherited architect | 7.5 | 5.5 | 6 | 7.5 | 6.5 |
| Mean | 7.13 | 5.50 | 6.38 | 6.38 | 6.13 |

Junior A, hardest first:

- `pick.go:9` `pickKey`: levels, addressed keys and moving a key under the template's key took three passes, with a heap-escape rule hidden in readUnder's index arithmetic
- `path.go:190` `drawSteps`: climbed and drawMemo.stepDownPins decide whether a step down draws afresh, rebuilt only through rows.Pins.Above
- `namefence.go:76` `refuseTwiceDrawnIn`: which template shape it refuses stays unclear without an example
- `datatype.go:230` `columnReadOf`: readsColumn couples four functions in three files
- `table.go:253` `table.route`: readsRow, pinnedBelow and fromRow combine into draw

Mid A, hardest first:

- `pick.go:179` `readName`: frames, base, pick, pickAt, the memo fields and the pins held at once, and readUnder changes the levels it is given
- `render.go:146` `readField`: three read paths, the fresh one with its own pins and frame
- `path.go:190` `drawSteps`: climbed and stepDownPins decide when a step down draws again
- `table.go:253` `route`: four booleans into draw and next, proven only with a truth table
- `arm.go:90` `compileArm`: a named read takes levelKeys from 0 and a fresh read from 1, with no word why

Maintainability senior, hardest first:

- `pick.go:28` `pickKey`: levels against addressed keys live in four files: pick.go, arm.go, resolve.go and namefence.go
- `namefence.go:76` `refuseTwiceDrawnIn`: the load-time proof that picks stay consistent, unprovable by reading
- `path.go:190` `drawSteps`: climbed, the step-down memo and route's flags decide together whether a row is drawn
- `datatype.go:230` `columnReadOf`: a four-function change-together set held only by a comment
- `env.go:71` `enter`: which frames a nested render sees, with comments on heap escape rather than visibility
- `path.go:145` `walkEvery`: a slice-capacity trick forces copy-on-append, with nothing saying why

Inherited architect, would restructure first:

- `pick.go:179` `readName`: pick, pin, memo and frame are four views of one fixed draw, held at once
- `node.go:65` `template`: filled in four phases by four files, with readsColumn's change-together set
- `render.go:56` `render`: a switch that renderEdges and contained in graph.go must mirror
- `format.go:1` `compileFormat`: the root format.go checks and compiles, it doesn't format
- `.github/workflows/test.yml:136` `release`: the Tests workflow also releases and plans vulnerability fixes
- `cli/cli.go:508` `isPath`: copies the path grammar

## 2026-10-28T19:15:31Z, PR #270 rerun at bea5b7c

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5 | 6 | 6 | 6 |
| Mid A | 7 | 5.5 | 6.5 | 6.5 | 6 |
| Maintainability senior | 7 | 5.5 | 6 | 6 | 6 |
| Inherited architect | 7 | 5.5 | 6.5 | 7 | 6.5 |
| Mean | 7.00 | 5.38 | 6.25 | 6.38 | 6.13 |

Junior A, hardest first:

- `pick.go:70` `keptInPick`: pick-key levels, addressed keys, the memo fields and the frame stack held at once to say whether a fresh read is kept
- `name.go:61` `bindNames`: the scope condition in the gather closure carries a rule stated nowhere near it
- `path.go:190` `drawSteps`: climbed and stepDownPins, beside walkEvery's unmarked slice aliasing
- `namefence.go:76` `refuseTwiceDrawnIn`: depends on pick.go's addressed keys, in another file
- `table.go:253` `route`: readsRow, pinnedBelow and draw tabulated by hand

Mid A, hardest first:

- `pick.go:9` `pickKey`: levels and addressed keys explained in one dense comment, with readUnder building them by hand
- `pick.go:179` `readName`: one name, one pick across categories is carried by frames a memo shares, stated at no read site
- `namefence.go:76` `refuseTwiceDrawnIn`: two walks mixed, and which programs it refuses needs the README
- `path.go:190` `drawSteps`: `..`, climbed, stepDownPins and pinnedBelow across three files and rows/pins.go
- `render.go:146` `readField`: three paths, and clearing env.pick only makes sense after pickKey

Maintainability senior, hardest first:

- `pick.go:79` `readUnder`: whether a read is kept depends on addressed keys gathered at load from other templates
- `namefence.go:346` `refuseTwiceDrawnIn`: recurses with refuseTwiceDrawn, and no sentence states the invariant they enforce
- `render.go:146` `readField`: why a fresh read forgets the pick lives in another file
- `datatype.go:230` `columnReadOf`: three-index slice appends with no stated reason, feeding four coupled readers
- `node.go:65` `template`: filled in four stages by four files, with no word on which field is valid when

Inherited architect, would restructure first:

- `pick.go:70` `keptInPick`: keeping a name's draw spans six root files plus internal/rows/pins.go
- `render.go:56` `render`: one of six node-kind switches a new kind must touch, kept in step with renderEdges by a comment
- `datatype.go:230` `columnReadOf`: column-read resolution filed under a type name
- `calc.go:51` `checkOperands`: the root calc.go only checks, sharing its stem with two other calc files
- `AGENTS.md:3` "Rules": the compose-service list omits cover, bench, dev, tidy and data-import

## 2026-11-04T20:15:28Z, PR #295 at ba315b6

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6 | 6.5 | 6.5 | 6.5 |
| Mid A | 7 | 5.5 | 6.5 | 6 | 6 |
| Maintainability senior | 7 | 5.5 | 6.5 | 6 | 6 |
| Inherited architect | 7 | 6 | 6 | 7 | 6.5 |
| Mean | 7.13 | 5.75 | 6.38 | 6.38 | 6.25 |

Junior A, hardest first:

- `namefence.go:280` `refuseFreshDraw`: a worklist, a seen set, a selector prepend and an early return on pointer identity held at once, and the result looks order-dependent
- `namefence.go:150` `readTwiceApart`: its last argument only gets its meaning one function down, in drawsAlong
- `namefence.go:422` `readsFieldApart`: the `both` condition stayed opaque, and freshFieldReads reads like a getter but fills a cache
- `pick.go:77` `landsInPick`: fresh and named keys match only through a levelKeys offset whose two call sites don't say why they differ
- `pick.go:196` `readName`: frames, base, pick, pickAt and four memo maps across three files, traced by hand
- `path.go:192` `drawSteps`: two silent modes, nil memo and nil pins, plus a climbed flag
- `columnread.go:24` `columnReadOf`: "this column is really a read" reaches four files, and a synthetic arm mirrors compileArm
- `name.go:61` `bindNames`: which node owns a scope is decided in a closure condition

Mid A, hardest first:

- `namefence.go:280` `refuseFreshDraw`: each continue is a rule whose reason lives in the README, and the selector prepend stayed opaque
- `namefence.go:456` `rendersField`: returns false mid-loop while reads may be true, so the answer looks order-dependent
- `namefence.go:422` `readsFieldApart`: assumes levels and tail line up by an index relation stated nowhere near it
- `pick.go:77` `landsInPick`: load and render share a key scheme that everything in namefence.go needs held in mind
- `pick.go:196` `readName`: frames change on a by-value env over a shared stack, and the lifecycle has no single statement
- `table.go:252` `route`: six fields combine conditionally, and tail[2:] is safe only through a proof elsewhere
- `columnread.go:24` `columnReadOf`: three spellings of one read, with dense slice building
- `cli/cli.go:569` `hasEmptySegment`: the stepUp toggle is a small puzzle its comment doesn't explain

Maintainability senior, hardest first:

- `namefence.go:280` `refuseFreshDraw`: a queue, a seen set and a drawsAlong guard live at once, with examples and no invariant
- `namefence.go:400` `refuseKeptAndFreshField`: the `both` condition can be traced but not justified, and level is shadowed
- `namefence.go:120` `refuseTwiceDrawnIn`: five sibling fences each define "could differ" their own way, with no map to the README's bullets
- `pick.go:77` `landsInPick`: a load fence and a render agree purely through key strings, and no type enforces that
- `path.go:192` `drawSteps`: how a path passes a table is split across routing, compiling and drawing
- `render.go:144` `readField`: a by-value env holds a pointer to a stack mutated out of sight
- `columnread.go:24` `columnReadOf`: three switch arms build start, category and tail from three shapes of read
- `resolve.go:96` `resolveTemplates`: each step fills a partially initialised struct, and the order is held by the pipeline, not by types

Inherited architect, would restructure first:

- `data.go:148` `pipeline.run`: the root's five unnamed strata show only here and in resolveTemplates, after about twelve files
- `namefence.go:23` `checkNameRead`: each refusal predicts what the memo will do, by hand, and each new read adds one
- `path.go:87` `compiledPath.walk`: one of five walkers that each encode how a path moves
- `render.go:54` `render`: one of six node-kind switches a new kind must reach, none failing at compile
- `node.go:65` `template`: fields filled phase by phase, so a reader must know what has run
- `record.go:323` `wholeLevels`: hand-copies what compileArm does
- `cli/cli.go:555` `isPath`: a copy of the grammar, since the CLI reads only the public API

## 2026-11-04T20:15:30Z, PR #295 rerun at ba315b6

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6 | 6.5 | 6.5 | 6.5 |
| Mid A | 7.5 | 6 | 7 | 7 | 6.5 |
| Maintainability senior | 7 | 5.5 | 6 | 6 | 6 |
| Inherited architect | 7 | 5.5 | 6 | 7 | 6.5 |
| Mean | 7.25 | 5.75 | 6.38 | 6.63 | 6.38 |

Junior A, hardest first:

- `namefence.go:280` `refuseFreshDraw`: levels, tail offset, leaf identity and arm identity held at once, and the selector prepend has no comment
- `namefence.go:422` `readsFieldApart`: triple nesting and the `both` expression stayed opaque, and level is shadowed
- `namefence.go:224` `sharedDraw`: a five-way decision in one loop, reached through a bool that stacks several disjuncts
- `pick.go:196` `readName`: load and render must agree on keys, with an allocation-driven quirk in its near-twin readUnder
- `env.go:72` `enter`: whether a frame opens depends on what an earlier read did
- `table.go:252` `route`: six fields with interacting bools, then translated into steps
- `cli/cli.go:555` `isPath`: a second copy of the path grammar, and nothing forces it to follow
- `columnread.go:24` `columnReadOf`: the targets argument exists only because b.target is not set yet

Mid A, hardest first:

- `namefence.go:280` `refuseFreshDraw`: keys, levels, tails and leaves held at once, and readAddressing takes six parameters
- `namefence.go:400` `refuseKeptAndFreshField`: the `both` condition depends on an indexing relation it doesn't state
- `namefence.go:23` `checkNameRead`: five fences in sequence, and nothing says how they divide the problem
- `pick.go:77` `landsInPick`: keys match only through levelKeys' two starts, tied together by prose alone
- `pick.go:196` `readName`: env.pick, pickAt, base, the frames and enteredFrames interact, found by tracing
- `path.go:119` `compileStep`: fromRow, pinnedBelow, up, nextLinked, climbed and at cross two files
- `name.go:61` `bindNames`: the gather closure's scope condition is dense for what the unit does
- `cli/cli.go:555` `isPath`: nothing visible stops it drifting from SplitPath

Maintainability senior, hardest first:

- `namefence.go:280` `refuseFreshDraw`: why each continue is safe stayed largely opaque, and the selector prepend has no explanation
- `namefence.go:400` `refuseKeptAndFreshField`: the `both` condition and the tail slice mix two coordinate systems
- `namefence.go:23` `checkNameRead`: five refusals with no statement of what they jointly protect, so the list's completeness can't be judged
- `pick.go:77` `landsInPick`: resolved only after several rereads with both levelKeys call sites open
- `path.go:192` `drawSteps`: several switch sites over step kinds, with flags and nils changing behaviour
- `render.go:144` `readField`: three read paths treat the pick and frames differently, and an escape-analysis rule can't be seen at call sites
- `columnread.go:24` `columnReadOf`: a four-way case where an empty category means "own record"
- `name.go:61` `bindNames`: real semantics in one scope condition, and a kind classification that depends on case order

Inherited architect, would restructure first:

- `namefence.go:23` `checkNameRead`: the fences statically re-model what render's memo does, each walk mirroring render its own way
- `env.go:33` `renderEnv`: who opens which frame takes three places held at once
- `path.go:192` `drawSteps`: its mode is an unnamed concept recovered from which arguments are nil
- `path.go:87` `compiledPath.walk`: a second walker in callerPathSteps is easy to leave unpatched
- `node.go:65` `template`: filled by stages whose order sits in pipeline.run
- `render.go:54` `render`: a child rendered here must also be listed in renderEdges, held by a comment and a panic
- `data/geo/SE/address.json:3` `street`: binds l inside the field its siblings read, correct but reading as a bug on the file the 3am question opens
- `internal/rows/rows.go:343` `Descendant`: ranges a map, sound only because linked tables are siblings with unique names, and nothing says so

## 2026-11-04T21:57:22Z, PR #296 at 3473360, against 6d1bafa

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | better | better |
| Inherited architect | better | better | better | better | better |

Mid A, decided by:

- Overall, Locality, Shape: `namefence.go:120` `walkRoutes`: one walk lists every read with its kind and place in the pick, where the older version had three walks with slightly different following rules; `route`'s fields valid only for some kinds and the `inPick` and `kept` state remain a cost
- Navigation, Self-sufficiency: `namefence.go:36` `checkNameRead`: its comment lists the two ways a name breaks its promise and maps each to the refuser that catches it
- Locality: `namefence.go:467` `freshFieldReads`: a plain function called at `resolve.go:115`, where a check used to fill `names.fresh` lazily
- Locality, Shape: `cli/cli.go:252` `recordFormat`: each format carries its own `write` and `empty`, where `writeRecords` branched on the format and `writeNoRecord` inferred its output
- Shape: `pick.go:40` `namedLevels`: this and `freshLevels` replace `levelKeys(path, from)` and its bare 0 or 1 with two truthful names
- Shape: `namefence.go:534` `readAddressing`: a method taking a `refReach` replaces a 7-argument function, and `refuseFreshDraw` shrinks into `refsReached` and `underSelector`
- Shape: `columnread.go:25` `columnReadOf`: splits into `readsOneArm` and `columnSource`, replacing one long function with a long guard
- Self-sufficiency: `pick.go:125` `namedPick`: its comment gives the pick's lifecycle, which the older version left the reader to reconstruct
- Self-sufficiency, Locality: `data.go:152` `pipeline.run`: its comment states the stage order and why it holds

Inherited architect, decided by:

- Navigation, Self-sufficiency, Overall: `namefence.go:36` `checkNameRead`: its comment lists the two ways a name breaks its promise and which refuser handles each, so a load error leads straight to the right fence
- Shape, Locality: `namefence.go:120` `walkRoutes`: one walk and one `routes` list feed every fence, where separate walkers each had their own rule; `route`'s partial fields, the `inPick` flag and the silent reset at `:141` are smaller costs than what it removes
- Locality: `resolve.go:115` `resolveTemplates`: `fresh` is computed up front by a free function, removing a hidden write that depended on call order
- Shape, Self-sufficiency: `pick.go:40` `namedLevels`: this and `freshLevels` replace `levelKeys(path, from)` with a bare 0 or 1, and each comment says why its levels start where they do
- Self-sufficiency: `data.go:152` `pipeline.run`: the new comment says why each stage must follow the one before
- Locality, Shape: `cli/cli.go:252` `recordFormat`: each format owns its writer and its zero-record output, so adding a format touches one table entry; `write` takes a `table` only the SQL writer uses
- Navigation, Self-sufficiency: `release-tooling/propose_plan.py:43` `propose`: about 30 lines of shell in the workflow are now a named script with a test file
- Shape: `columnread.go:37` `readsOneArm`: this and `columnSource` split the older `columnReadOf` into a test and a lookup whose names say which is which
- Shape, Locality: `namefence.go:41` `checkNameRead`: `names.pick(b)` and `refReach` replace a repeated struct literal, the 7-argument `readAddressing` and the nested loop in `refuseFreshDraw`

## 2026-11-04T22:20:35Z, PR #298 at 65f8f06

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 8 | 6 | 7 | 6.5 | 7 |
| Mid A | 7.5 | 6 | 7 | 7 | 6.5 |
| Maintainability senior | 7.5 | 5.5 | 6.5 | 7 | 6.5 |
| Inherited architect | 7 | 5.5 | 6 | 7 | 6.5 |
| Mean | 7.50 | 5.75 | 6.63 | 6.88 | 6.63 |

Junior A, hardest first:

- `namefence.go:349` `sharedDraw`: two parallel draw routes, keys and levels and the addressed set across five orderings; needs the README's Names section and the changelog to see what a fence protects, and a wrong change shows only in seeded output
- `namefence.go:120` `walkRoutes`: recursive walk with kept, fresh and apart state in a value struct; understood only in outline
- `pick.go:85` `landsInPick`: a named and a fresh read must make one key though their levels start at different nodes; the comment resolves it on a careful reread
- `render.go:144` `readField`: behaviour depends on frame-stack order, and `enter` and `renderFrame` act at a distance
- `path.go:192` `drawSteps`: pins swapped mid-walk after `..`, pins and memo nil by caller
- `table.go:244` `route`: `fromRow`, `readsRow`, `pinnedBelow` and six `tableRoute` fields, and two translations of a path
- `name.go:61` `bindNames`: closure `gather`'s scope condition decides where a name lives with no local explanation
- `columnread.go:45` `columnSource`: one fact has two sources by phase, `targets[b]` during load and `b.target` after

Mid A, hardest first:

- `namefence.go:406` `refuseFreshDraw`: several conditions at once, and the code doesn't show why the exclusion for a template not rendering `reached.ref` is safe
- `namefence.go:349` `sharedDraw`: predicates over key levels in an ordered case list; comments say what each case detects, not why the others are safe; also the unit least wanted to modify
- `namefence.go:490` `refuseKeptAndFreshField`: index arithmetic over `u.levels` and a long error hide a small predicate
- `namefence.go:120` `walkRoutes`: a load-time model of `readField`, kept in step by hand beyond `landsInPick`
- `pick.go:85` `landsInPick`: named and fresh keys match by where each level list starts; resolved after several rereads
- `path.go:192` `drawSteps`: `pins` swapped mid-loop, `climbed`, and nil `memo` and `levels` serve two modes
- `table.go:244` `route`: `selected`, `fromRow` and `pinnedBelow` combine, and `routeSteps`' `next != t` case means "left to a render's own draw" only by `route`'s comment
- `name.go:61` `bindNames`: a closure with an `item` flag and a terse scope condition, explained only in the README

Maintainability senior, hardest first:

- `namefence.go:406` `refuseFreshDraw`: a read is excluded for rendering `reached.ref`, a claim about render that takes simulating `readUnder` to check; also the unit least wanted to modify
- `namefence.go:490` `refuseKeptAndFreshField`: three nested loops around a nine-argument error, with `x` and `u` naming neither route
- `namefence.go:120` `walkRoutes`: a recursive closure deduped on three parts, with `readTwiceApart`'s offset stated only at `readsFieldApart`
- `pick.go:85` `landsInPick`: load and render agree through an off-by-one convention between string keys
- `env.go:72` `enter`: who opens a frame is spread over six units, and `base` silently hides frames
- `render.go:144` `readField`: three outcomes, and clearing `env.pick` takes a trace to believe
- `path.go:192` `drawSteps`: nil pins and nil memo are modes, and `climbed` changes the next step
- `record.go:313` `renderRecord`: a forged arm with no steps, safe only by the `boundWhole` condition

Inherited architect, would restructure first:

- `pick.go:85` `landsInPick`: a field read inside a pick is kept only where a read of the name addresses that key; the costliest correction to the map, with rereads across four files
- `namefence.go:120` `walkRoutes`: a hand-kept second model of `readField`, and with `scopeAround` and `neverNumeric` a node-kind switch that falls through silently
- `namefence.go:534` `readAddressing`: with `refuseFreshDraw` and `rendersField`, among the hardest places to read and first to rot
- `format.go:42` `checkTokens`: the file is named for formatting and mostly holds token checks
- `namefence.go:96` `route`: one name with `tableRoute`, and `pick`, `name` and `fresh` each carry more than one concept too
- `path.go:74` `compiledPath`: this and `callerPathSteps` walk one route twice
- `resolve.go:87` `targetOf`: `b.target` and `names.targets` hold one fact
- `cli/cli.go:559` `isPath`: copies `SplitPath`, marked and justified, and can still drift

## 2026-11-04T22:20:38Z, PR #298 rerun at 65f8f06

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 5.5 | 6.5 | 7 | 6.5 |
| Mid A | 7.5 | 6 | 7 | 7 | 6.5 |
| Maintainability senior | 7.5 | 6 | 7 | 7.5 | 6.5 |
| Inherited architect | 7.5 | 6 | 6 | 7 | 6.5 |
| Mean | 7.50 | 5.88 | 6.63 | 7.13 | 6.50 |

Junior A, hardest first:

- `namefence.go:349` `sharedDraw`: five ordered cases with neither why each holds nor why they come in that order, and a failed `childNamed` counts as true in `drawsAlong`; also the unit least wanted to modify
- `namefence.go:534` `readAddressing`: the exclusion rests on one sentence and double negatives across `rendersField`
- `namefence.go:490` `refuseKeptAndFreshField`: turns on the index arithmetic of `u.levels[j]`, opaque without a worked example
- `namefence.go:120` `walkRoutes`: threads `at` and `inPick`, and the default `routeApart` kind has no visible assignment
- `pick.go:85` `landsInPick`: load and render agree through a correspondence nothing enforces at the point of use
- `render.go:144` `readField`: frames are pushed from several places, and the combined stack discipline is written down nowhere
- `path.go:192` `drawSteps`: `climbed`, swapped `pins`, and nil receivers the call site doesn't show
- `table.go:244` `route`: flags and `at++` shift later steps, and `route` means something else in `namefence.go`

Mid A, hardest first:

- `namefence.go:349` `sharedDraw`: pick keys, levels, addressed keys and the tail offset all at once, and the order of five exits is part of the meaning
- `pick.go:85` `landsInPick`: two key spaces line up only by convention, and `readUnder` mixes an allocation concern into the logic
- `env.go:72` `enter`: frames taken from a memo, a base hiding older frames and a pop mark passed back, across two files
- `path.go:192` `drawSteps`: what it does depends on which of `pins`, `memo` and `levels` are nil, and the combinations are listed nowhere
- `table.go:244` `route`: `selected`, `readsRow`, `pinnedBelow` and `fromRow` combine, and `routeSteps`' `at` must match `followStep`
- `namefence.go:120` `walkRoutes`: why a table clears the pick isn't stated at that case
- `record.go:290` `recordColumns`: a column read is manufactured to reuse the pick machinery
- `name.go:61` `bindNames`: the closure's captured state is longer to hold than its line count suggests
- `namefence.go:36` `checkNameRead`: the unit least wanted to modify, since a missed case produces no error, only quietly mismatched output

Maintainability senior, hardest first:

- `namefence.go:534` `readAddressing`: what resolved it was neither code nor comment but the changelog's Breaking entry
- `namefence.go:349` `sharedDraw`: five rules whose order matters, and `levels` sit one index off from `tail`
- `pick.go:85` `landsInPick`: two key origins, the steepest concept in the project; the worked example made it land
- `env.go:72` `enter`: whether `renderFrame` opens a frame depends on an earlier `enter`, and the frame stack's rules have no owner
- `namefence.go:120` `walkRoutes`: a table silently resets the walk, and `at`, `levels` and `by` hold only for some kinds
- `path.go:192` `drawSteps`: nil encodes modes, and `climbed` changes what the next step does
- `table.go:244` `route`: several flags at once, plus an `at` index rule to keep in mind
- `resolve.go:97` `resolveTemplates`: eight ordered stages, and `target` assigned last makes two ways to get one fact
- `namefence.go:406` `refuseFreshDraw`: the unit least wanted to modify, grown case by case with no single stated invariant

Inherited architect, would restructure first:

- `render.go:144` `readField`: one named read runs through `readName`, `enter`, `drawSteps` and `landsInPick`, the most rereading of the session
- `namefence.go:349` `sharedDraw`: with `refuseFreshDraw`, `readAddressing` and `rendersField`, fences reason about what render would do, so the semantics live twice
- `node.go:66` `template`: stages fill its fields in the order `resolveTemplates` sets, which the type doesn't show
- `render.go:53` `render`: a child rendered must also be listed in `renderEdges`, a mirror kept by comment
- `namefence.go:96` `route`: one name with `tableRoute`, the most misleading of several, with `format`, `arm` and three `calc.go` files
- `record.go:271` `settleRecords`: a load stage in a file that is also serializer, public API and render
- `cli/cli.go:559` `isPath`: copies the grammar because the CLI reads only the public API

## 2026-11-09T17:09:39Z, PR #327 at 7d2b3a5

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 5.5 | 6.5 | 6.5 | 6.5 |
| Mid A | 7 | 5.5 | 6.5 | 7 | 6.5 |
| Maintainability senior | 7.5 | 5.5 | 6.5 | 6.5 | 6 |
| Inherited architect | 7.5 | 6 | 6 | 7.5 | 6.5 |
| Mean | 7.38 | 5.63 | 6.38 | 6.88 | 6.38 |

Junior A, hardest first:

- `namefence.go:349` `sharedDraw`: five ordered rules over pick-key levels, route kinds and the `resolvedNames` cache at once; the comments say what each refuses, not why that order
- `pick.go:87` `landsInPick`: fresh and named reads share one key space through `freshLevels` and `namedLevels`; clear only on a second read of its comment
- `namefence.go:490` `refuseKeptAndFreshField`: an error built from seven spellings, whose slots take tracing both callers
- `path.go:192` `drawSteps`: `climbed`, `memo.stepDownPins` and `table.route`'s six flags; resolved in part by the README's `..` sections
- `render.go:156` `readField`: why `env.pick` is cleared takes knowing how `enter` and the base marks interact, and `renderEnv` mixes a value with shared state
- `where.go:580` `drawIndex`: a weighted draw without replacement over sorted indexes, with a rounding correction, hard to check by eye
- `columnread.go:93` `columnSource`: three cases concatenate paths from three sources; the inline examples save it
- `format.go:80` `checkReads`: `own := len(names) - len(clause)` splits a list with no word on what lies on each side

Mid A, hardest first:

- `namefence.go:349` `sharedDraw`: pick-key levels, addressed keys and an ordered five-rule walk held at once, with the level reasoning defined in pick.go; also the unit least wanted to modify
- `pick.go:87` `landsInPick`: rests on how `namedLevels` and `freshLevels` align; the `pickKey` comment resolves it after rereads
- `where.go:580` `drawIndex`: a weighted draw without replacement over cumulative sums, with a rounding fallback, dense
- `render.go:156` `readField`: the comment on clearing `env.pick` doesn't say what breaks without it
- `path.go:145` `walkEvery`: a slice-capacity trick shares prefixes, commented but easy to break by tidying
- `table.go:250` `route`: `pinnedBelow` and `fromRow` decide a fresh draw, followed only with the README's `..` semantics
- `node.go:132` `position`: six values whose differences show only where they are used
- `columnread.go:77` `readsOneArm`: one boolean of about eight clauses

Maintainability senior, hardest first:

- `namefence.go:406` `refuseFreshDraw`: a breadth-first walk across categories that takes the whole pick-key model; the list it implements, the README's "Refused at `New`", sits far away and neither links the other
- `namefence.go:349` `sharedDraw`: an ordered walk of five cases where the order is the logic, and nothing shows why
- `namefence.go:490` `refuseKeptAndFreshField`: three nested loops, level-index arithmetic and a nine-argument error; not safe to change
- `pick.go:87` `landsInPick`: keys shift through `at.under(levels[0])`, and named and fresh levels start from different origins
- `where.go:635` `proveEveryDrawPasses`: the low end takes a name's upper bound with no word that it is deliberate, and `lengthEnd`'s `read == -1` means no name while its zero value reads name 0
- `path.go:192` `drawSteps`: `climbed` and `memo.stepDownPins` say what, never why
- `table.go:250` `route`: six flags, with `draw` derived from `readsRow` and `pinnedBelow`
- `format.go:80` `checkReads`: right only because `tokenReads` appends the clause's names last, an order no type enforces

Inherited architect, would restructure first:

- `render.go:53` `render`: a node kind's children are listed again in `renderEdges`, `paths`, `valueProof.prove`, `compileItem` and `drawSteps`, held in step by a comment and a render-time panic; rots first
- `data-import/geo-se.py:239` `streets`: the 3am answer, a road segment's postort from the nearest code centroid and a tätort override, is found only after ruling out the engine
- `internal/rows/rows.go:418` `Table.DrawIn`: `internal/rows` holds pinning, the parent-first draw and the link proof, not just a TSV, and its generic owner `O` breaks an import cycle nothing names
- `namefence.go:96` `route`: shares its name with `tableRoute`, as `template` and three `calc.go` files each cover two or three concepts
- `sampledraw.go:14` `sampleDraw`: "sample", the README's "alphabet calls" and "a builtin that draws each character from an alphabet" name one concept
- `data-import/geo-se.py:254` `main`: SE overrides `geo.COLUMNS`, so a street's weight counts segments where the schema says addresses, and US `municipality` is a county
- `env.go:33` `renderEnv`: a harmless-looking refactor moves every render's env to the heap, said only in comments and the allocation gate
- `README.md:2000` "Layout": the root's 29 source files fall in seven clusters that exist only as this section's line order, with `where.go` and `cli/cli.go` near 800 lines

## 2026-11-09T17:13:48Z, PR #327 rerun at 7d2b3a5

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5 | 5.5 | 6 | 5.5 |
| Mid A | 7 | 5.5 | 6.5 | 6 | 6 |
| Maintainability senior | 7 | 5.5 | 6 | 6 | 6 |
| Inherited architect | 7.5 | 6 | 6 | 7.5 | 6.5 |
| Mean | 7.13 | 5.50 | 6.00 | 6.38 | 6.00 |

Junior A, hardest first:

- `namefence.go:349` `sharedDraw`: a five-way ordered rule list whose order carries meaning no comment states, with `readsFieldApart`'s index arithmetic beside it; resolved in part by doc.go's vocabulary
- `pick.go:87` `landsInPick`: levels, keys moved under `at`, addressed keys and `namedLevels` against `freshLevels` held at once; the comment takes more than one read
- `pick.go:213` `readName`: the memo's entered frames and `renderEnv.base` decide which frame a read sees, and popping by mark is order kept by hand
- `render.go:156` `readField`: three branches, the fresh one split again on a reference head; why `env.pick` is cleared makes sense only after `landsInPick`
- `path.go:192` `drawSteps`: `climbed` and `memo.stepDownPins` carry state across steps, and nil arguments at its callers choose a mode no name states
- `table.go:250` `route`: four booleans combine into a routing decision whose combinations a reader enumerates alone
- `where.go:580` `drawIndex`: a weighted draw skipping drawn indexes with a rounding correction, and `-1` meaning none in `lengthEnd` and `fallback`
- `node.go:66` `template`: fields filled in stages by four functions, so which hold depends on how far loading has got; the stage comments mostly resolve it

Mid A, hardest first:

- `namefence.go:349` `sharedDraw`: a five-way switch whose cases depend on their order, under `checkNameRead`'s five refusals; why a template is refused takes the README's Names list; also the unit least wanted to modify
- `where.go:580` `drawIndex`: skips drawn indexes through cumulative odds, and `undrawnNear`'s rounding correction never says what goes wrong without it
- `pick.go:105` `readUnder`: whether a read reuses a pick spreads over `drawMemo`, `enteredFrame`, `stepDownPins` and the frame stack, with `renderEnv`'s `base` a hidden coupling
- `path.go:192` `drawSteps`: `climbed` and `stepDownPins` are hard to follow, and `render.go:44` passes two bare nils
- `table.go:250` `route`: `readsRow`, `pinnedBelow` and `fromRow` combine into routes worked out on paper
- `format.go:84` `checkReads`: `own := len(names) - len(clause)` relies on the layout `tokenReads` builds in another function
- `index.go:136` `load`: a queue that grows while consumed, rolled back by `putBack` on error; its comment resolves it on a second read

Maintainability senior, hardest first:

- `namefence.go:406` `refuseFreshDraw`: four helpers decide together whether a fresh read shares a draw, and no comment says how they combine; rebuilt from the README's Names section
- `namefence.go:349` `sharedDraw`: a five-case switch whose order is the meaning, with nothing saying which order is required or why
- `pick.go:87` `landsInPick`: a named read keys its levels from `""` and a fresh one from its head moved under `at`; the most expensive comment to absorb
- `where.go:635` `proveEveryDrawPasses`: `lo` takes the name's upper bound and `hi` its lower with no word why, and `-1` is a sentinel in `lengthEnd` and `fallback`
- `resolve.go:108` `resolveTemplates`: about twelve passes in a fixed order, with the facts on which needs which only in callee comments
- `path.go:192` `drawSteps`: two modes chosen by nil pointers, and `stepColumn` and `stepChild` mean nothing until table.go explains them
- `table.go:250` `route`: six fields and four flags combine, and the `pinnedBelow` rule takes two reads
- `format.go:80` `checkReads`: aligns the clause's names after the token's own reads, right only while `tokenReads` appends them in that order

Inherited architect, would restructure first:

- `README.md:2000` "Layout": the root's 29 engine files and about 45 tests sit in one flat directory, grouped only by this section's lines; the worst level
- `namefence.go:36` `checkNameRead`: five refusal routes over one walk, each new read kind adding one that must agree with `landsInPick`; rots first
- `data-import/geo.py:157` `address_json`: generates DK's and NO's address templates while SE's and US's are hand-written copies, recorded nowhere and found only by grep
- `data-import/geo-se.py:239` `streets`: the 3am bug's second suspect, in a second language, beside the engine's bound locality
- `namefence.go:96` `route`: shares its name with `table.route`, as `key`, `name`, `table`, `column` and `paths` each cover two concepts
- `sampledraw.go:14` `sampleDraw`: its name doesn't say it is the where clause's draw for alphabet builtins, beside `valueDraw` in where.go
- `internal/builtinfunc/builtins.go:32` `builtins`: confusable with `builtinfunc.go`, and the root, grammar and builtinfunc share stems such as `calc` with no stated rule for the split

## 2026-11-09T18:36:41Z, PR #328 at 35cf848, against 4cd2f6d

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | same | better |
| Inherited architect | better | better | better | better | better |

Mid A, decided by:

- Locality, Shape: `arm.go:67` `op`: the where clause's names have their own `clause` field instead of overwriting `operands`, and `reads()` lists every arm in one place
- Locality: `where.go:32` `lengthEnd`: an `*arm` that is nil for none replaces an index into a separate `reads` slice with -1 for none
- Locality, Shape: `resolve.go:124` `resolveTemplates`: draws pass between named stages as `bindingDraws`, and only the commit writes the bindings
- Navigation, Shape: `arm.go:93` `tokenDraw`: one draw behind one interface replaces three nullable fields that `expand` checked in turn
- Shape: `adddays.go:13` `prepareAddDays`: building the call and proving the day count are two functions, so `proveAddDays` no longer hides a write
- Navigation, Shape: `pathvalues.go:32` `valueWalk`: the path walk and length index left a 790-line `where.go`, and `alphabetDraw` names what it draws from
- Locality: `valueproof.go:16` `valueProof.draws`: a proof must be handed the draws still being resolved, a small cost the comment names

Inherited architect, decided by:

- Locality, Shape: `arm.go:67` `op`: `clause` is its own field, one `draw tokenDraw` replaces three per-kind fields, and `reads()` lists every arm a render reads
- Locality, Self-sufficiency: `where.go:32` `lengthEnd`: each end holds an `*arm`, nil where nothing is read, so no `reads` slice is threaded through every call
- Locality, Navigation: `resolve.go:124` `resolveTemplates`: three named stages pass draws explicitly, and only the commit writes the bindings; `bindingDraws.of` still falls back to `b.values`
- Shape: `adddays.go:13` `prepareAddDays`: preparing the call and proving the day count are separate units, and the panic stub is gone
- Navigation, Shape: `pathvalues.go:32` `valueWalk`: the walk and `lengthIndex` live in their own file, leaving the clause in `where.go`
- Shape: `alphabetdraw.go:14` `alphabetDraw`: the name says it draws from an alphabet, and `mayFallBack` sits on the type
- Self-sufficiency: `format.go:79` `checkReads`: `tokenReads` returns own and clause reads apart, so no index arithmetic splits one list
- Locality: `arm.go:103` `drawToken`: a type switch mirrors the `tokenDraw` interface, so a new draw type is added in two places

## 2026-11-10T19:49:53Z, PR #339 at 527e3ae, against 7a33428

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | better | better | better |
| Inherited architect | same | better | better | better | better |

Mid A, decided by:

- Locality, Shape: `arm.go:83` `newOp`: one function builds each op's call and draw, where three passes wrote the same op in place before
- Locality: `resolve.go:169` `buildOps`: stores each op whole and records a binding's draw in one `if`, not inside a switch arm
- Shape: `arm.go:37` `splitArm`: a read's text is called a spelling, not a name
- Self-sufficiency: `doc.go:27` "spelling": defines the term the renames use

Inherited architect, decided by:

- Locality, Shape: `arm.go:83` `newOp`: each op is built whole in one place; the one ordering need sits in its comment
- Locality, Shape: `resolve.go:139` `compileTemplates`: loses a stage, `prepareAddDays` and `buildDraws` becoming one `buildOps`
- Shape, Self-sufficiency: `node.go:93` `templateRefs.bySpelling`: the raw string is a spelling, and `doc.go:27` defines it

## 2026-11-10T20:42:56Z, PR #341 at 800aba4, against 33e465b

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | better | same | better |
| Inherited architect | same | better | better | better | better |

Mid A, decided by:

- Locality, Shape: `path.go:205` `drawSteps`: the caller names the kind of read through drawMode, where nil pins and nil memo meant it before
- Shape, Locality: `arm.go:166` `compileArm`: it builds each arm whole in one literal, where splitArm returned an arm with no steps
- Shape: `table.go:237` `tableRoute`: one then pathPos replaces next, rest and nextLinked, so compileStep assigns it whole

Inherited architect, decided by:

- Locality, Shape: `arm.go:166` `compileArm`: splitRead returns only text, head and tail, and an arm exists only once complete
- Locality, Self-sufficiency: `path.go:205` `drawSteps`: three named modes replace the nil-ness of pins and memo, checked in three places
- Shape, Locality: `table.go:237` `tableRoute`: one shared vocabulary with the walk's pathPos
- Self-sufficiency: `render.go:147` `readField`: the comment names the action at a distance, a reference clearing the pick in enter

## 2026-11-11T00:16:30Z, PR #343 at 8613dd6, against 0b9b2ce

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | same | same | better |
| Inherited architect | same | better | same | same | better |

Mid A, decided by:

- Locality: `loadfinds.go:9` `loadFinds`: what one load finds sits in one value behind one read rule, and only finish writes it into the nodes, where the base kept it in three homes, each with its own fallback to an earlier load
- Locality: `namefence.go:343` `refuseDrawnApart`: reads inner.target and outer.target off the nodes, where the base read one binding through targetOf and the other through targets, falling back unevenly
- Locality: `data.go:158` `pipeline.run`: the order of stages reads in one function, and its comment says which read p.finds and which the nodes, where the base hid the fences inside resolveTemplates
- Locality: `graph.go:139` `renderCount`: a nil loadFinds is a mode meaning only what was finished, and loadInline pairs the l it compiled into with the one it runs, a smaller cost than the split it replaces
- Locality: `record.go:279` `recordOf`: the guard t.templateFinds == nil says the load hasn't finished, where the base made the reader derive it from counts

Inherited architect, decided by:

- Locality: `loadfinds.go:9` `loadFinds`: one side table, written into the nodes only by finish, answers whether a field is written yet, where the base wrote templates in place and kept bindings and draws in two maps with their own lookups
- Locality, Shape: `resolve.go:151` `fenceTemplates`: the fences read b.addressed, b.target and b.values off the nodes, so each reads on its own, and resolvedNames drops from six fields to three
- Locality: `internal/rows/rows.go:288` `Link`: writes only its own table, since child tables come from the folder, where the base also wrote the parent's children, which putBack could leave stale
- Shape: `namefence.go:292` `readTwiceApart`: x.in.startOf(x.a.head, x.in.refs) hands a method its receiver's own field, which with the next place cancels the slimmer fences' gain
- Shape: `datatype.go:63` `checkColumns`: calls after finish pass a bare nil for l, a rule only of's comment states, and three spellings reach an entry with nothing saying why each call picks its own
- Locality: `columnread.go:133` `itemDatatype`: reads l.of(t).readsColumn while the next function reads t.readsColumn, and only pipeline.run's comment says which phase makes each right

## 2026-11-11T01:35:08Z, PR #345 at 4fc9122, against ab57ff0

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | worse | same | same |
| Inherited architect | same | better | worse | worse | same |

Mid A, decided by:

- Locality: `internal/engine/tree/node.go:69` `Template`: its syntax and what its load found are two named parts, and only `LoadFinds.Finish` writes the found part
- Locality: `table.go:18` `compileTable`: the compile steps return values that `Table.SetRows` and `Table.SetSyntax` store once, where they wrote the table's fields as side effects
- Shape: `where.go:246` `newValueDraw`: `tree.NewValueDraw` takes nine positional arguments, a bare bool and same-typed pairs that swap silently, where fields were set by name
- Shape: `internal/engine/tree/node.go:134` the getter block: dozens of one-line getters with receiver `r`, and call chains heavier than the field reads they replaced

Inherited architect, decided by:

- Locality: `internal/engine/tree/loadfinds.go:72` `LoadFinds.SetNameScope`: every write of a load's results goes through one file of named setters, and `Finish` alone gives a node its finds
- Locality: `internal/engine/tree/node.go:69` `Template`: the syntax and finds split shows the two lifetimes in the type, and `Finished()` names the check
- Shape: `where.go:246` `newValueDraw`: nine positional arguments, a bare bool and swappable `LengthEnd`s; `NewAlphabetDraw` and `NewPathStep` lose names the same way
- Shape: `internal/engine/tree/node.go:134` the getter block: about a hundred getters at the bottom of each file, away from their type, returning live maps and slices
- Self-sufficiency: `internal/engine/tree/pick.go:3` `PickKey`: its doc explains it through root functions a reader of `tree` can't reach without opening another package

## 2026-11-11T02:56:45Z, PR #346 at e8add15, against 196b26f

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | better | better |
| Inherited architect | better | better | better | same | better |

Mid A, decided by:

- Navigation, Locality: `internal/engine/render/render.go:14` `Walk`: drawing sits in a package of its own, exporting only `Walk`, `Pinned`, `Once`, `Record` and `Row`, and importing no `load`; a postal code beside another postort's street leads straight to `render/pick.go`, `render/path.go` and `render/table.go`, where the base mixed them among about 30 root files with compile, resolve and the fences
- Locality: `internal/engine/render/env.go:33` `renderEnv`: a render's frames and pick are private to `render`, where the base's `Fake`, `FakeRecord`, `RecordTemplate.Fake` and `structShape.fill` each built `renderEnv{frames: &frames}` by hand
- Locality, Self-sufficiency: `internal/engine/tree/pick.go:68` `LandsInPick`: the one rule load and render both call sits beside `PickKey`, with a comment saying why a named read and a fresh read share a key, where the base's tree comment pointed at root-only names
- Self-sufficiency, Shape: `internal/engine/tree/node.go:1` `tree`: the comments name `LoadFinds.Finish` and `SetSiblings`, which a reader of `tree` alone finds, where the base named unexported functions of another package; the getters sit beside their types
- Shape: `internal/engine/tree/alphabetdraw.go:11` `AlphabetDrawSpec`: the constructors' seven and five positional arguments became named fields, each with a comment
- Shape: `internal/engine/load/path.go:287` `CompilePath`: against, too light to flip the ruling: it is exported yet returns the unexported `compiledPath`, `load` exports about 40 fine-grained functions to the root, and the fences straddle the root and `load`
- Self-sufficiency: `internal/engine/load/columnread.go:36` `columnsAt`: against, minor: its comment names the root's unexported `checkNameReads`, which a reader of `load` cannot find there

Inherited architect, decided by:

- Locality, Shape: `internal/engine/render/render.go:14` `Walk`: the render state is unexported inside one package with four entry points and `render.Row`, and `render` imports no `load`, so a reader changing a draw holds only `tree` beside it
- Navigation: `internal/engine/tree/pick.go:80` `LandsInPick`: the 3am symptom is a named-pick question that lands in a 14-file `render/` package plus the shared key logic in `tree`, where the base kept `pick.go` and `env.go` among about 30 root files
- Locality: `internal/engine/tree/pick.go:52` `AddressedKeys`: the functions load and render must agree on moved from the root into the package both import, so the agreement lives where both sides see it
- Shape: `README.md:2020` "Layout": the root shrinks to 17 files, `load/` holds 18 and `render/` 14, each named for its phase, and one feature's file name repeats predictably across them
- Shape, Navigation: `internal/engine/load/name.go:186` `NamedReads`: against: it and `CompilePath` return unexported types the root fences read fields of, a seam cut where the fences happen to sit
- Locality, Navigation: `adddays.go:14` `proveAddDays`: against: the `{adddays()}` proof is split between the root and `load/adddays.go`, and the README line for root `adddays.go` still claims its date's one layout reads back
- Self-sufficiency: `doc.go:20` vocabulary: net same: the vocabulary names each unit's package, but `load` and `render` have no package doc, unlike `tree`

## 2026-11-11T03:34:30Z, PR #348 at e46a48e, against 451d71b

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | better | same | better |
| Inherited architect | same | better | better | same | better |

Mid A, decided by:

- Locality, Shape, Overall: `valueproof.go:213` `checkCalcs`: the calc fence is one pass reading operands through the same `proveArm` as the typed-column proof; the base split it across `checkFunc`, `CheckCalcNames` and a second numeric reasoner in `calc.go`
- Locality: `valueproof.go:203` `operand`: one closure serves proof and check, where the base repeated the fallback test inline beside `load.OperandNodes`
- Shape: `internal/engine/load/format.go:14` `checkFunc`: no longer takes `fields` to special-case calc

Inherited architect, decided by:

- Locality, Shape, Overall: `valueproof.go:215` `checkCalcs`: one phase and one entry point, covering fields and names alike, where the base's two phases made a 3am reader work out which had fired
- Shape: `valueproof.go:243` `zeroDivisor`: folds through `proven.OfCalc`, where the base's `constantValue` and `neverNumeric` were a second evaluator that could drift
- Locality: `valueproof.go:203` `operand`: one operand function serves both the proof and the check

## 2026-11-11T04:06:15Z, PR #350 at 6354987, against 2a1df89

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | same | better |
| Inherited architect | better | same | better | better | better |

Mid A, decided by:

- Navigation, Shape: `internal/engine/fence/fence.go:1` `package fence` gives the load-time checks one home, whose doc lists what it refuses; before they were spread over root files, `resolve.go` and `load/graph.go`.
- Locality, Shape: `struct.go:274` `compileRecord` makes one `fence.CheckFields` call where it built a `valueProof` and checked each field inline, and the field kinds sit beside the proof using them.
- Shape, Navigation: `internal/engine/load/graph.go:91` `RenderEdges`: load's graph file holds only the graph structure; the cycle and repeat checks moved to `fence/graph.go`.
- Locality, Shape: `resolve.go:10` `resolveCategoryTemplates`: the file only resolves; the name fences sit behind `fence.Templates`.
- Navigation: `data.go:158` `pipeline.run` reads as a list of `fence.*` stages, each naming the package to open.

Inherited architect, decided by:

- Navigation, Shape: `AGENTS.md:112` the architecture decision line names one package holding every proof and fence, so a reader chasing a load-time refusal searches one package.
- Navigation, Self-sufficiency: `data.go:158` `pipeline.run` prefixes every refusing stage with `fence.`, while the stages that change the tree have none, so the order comment reads straight against the code.
- Shape: `internal/engine/load/graph.go:91` `RenderEdges`: a package named load no longer holds two refusals.
- Shape, Self-sufficiency: `internal/engine/fence/fence.go:1` the package doc says in one sentence what the fences refuse, where before they sat in `resolve.go` beside resolving.
- Shape: `datatype.go:1` the root file shrank to the public `DataType` constants and matches its name.

## 2026-11-11T04:49:06Z, PR #351 at 6c1d030, against 634f31c

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | same | better |
| Inherited architect | better | better | better | same | better |

Mid A, decided by:

- Navigation, Shape: `README.md:2022` "Layout": the root lists only the public files, and one `internal/engine/` line says where the pipeline, the lazy load and the path draw live
- Locality, Shape: `render.go:13` `Generator.Fake`: locks and makes one call to `engine.Fake`, which takes the root as an argument rather than reaching into the generator
- Locality: `internal/engine/inline.go:101` `LoadStruct`: returns a value where `compileRecord` filled its receiver while it loaded
- Navigation: `internal/engine/pipeline.go:63` `pipeline.run`: each stage it names sits in the same file
- Shape: `record.go:214` `renderRecord`: `Column`, `Record` and `Template` now exist in both the root and the engine, a small step back

Inherited architect, decided by:

- Navigation, Shape: `README.md:2022` "Layout": the root went from 13 files to 7, each named after the API it exports
- Navigation, Locality: `render.go:13` `Generator.Fake`: lock, `engine.Fake`, prefix; the draw reads straight down from `internal/engine/draw.go` where it ran through three root files
- Locality: `fejkdata.go:118` `New`: each root entry point adds the `fejkdata: ` prefix exactly once
- Locality, Shape: `internal/engine/inline.go:103` `LoadStruct`: owns compile, load and the field checks, leaving `compileShape` only the reflect side
- Shape: `internal/engine/record.go:17` `Column`: duplicates the root's `Column` field for field, tied only by a conversion

## 2026-11-12T01:07:08Z, PR #362 at 60f8482, against 3f909f1

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | better | better |
| Inherited architect | better | better | better | better | better |

Mid A, decided by:

- Navigation, Shape: `internal/engine/fence/namefence.go:52` `nameRules`: the five rules sit in one table, each in a file named after it, where the base held them in one 590-line file behind a chain of ifs
- Locality: `internal/engine/tree/renderedge.go:9` `RenderEdges`: render and the edge list take a child through the same Rendered methods, where the base mirrored render by hand
- Locality, Self-sufficiency: `internal/engine/tree/loadfinds.go:50` `AfterFinish`: the phase has a name, and a read before Finish panics naming it
- Shape: `internal/engine/tree/read.go:11` `Read`: the type says what it holds, where `Arm` also named operands and clause reads
- Self-sufficiency: `internal/engine/fence/refusedrawnapart.go:39` `sharedDraw`: each case says why it comes before the next
- Navigation: `internal/engine/lazy.go:17` `placeIndex`: lazy loading has its own file
- Self-sufficiency: `internal/engine/fence/namefence.go:148` `walkRoutes`: a small step back, the table column case cites only an item number

Inherited architect, decided by:

- Navigation, Locality: `internal/engine/fence/namefence.go:52` `nameRules`: one table of five rules in order, each in its own file taking one `nameRead`; an error message leads to its file
- Locality, Navigation: `internal/engine/tree/renderedge.go:35` `RenderEdges`: render takes its children through the accessors the list is built from, where the base tied them by a comment
- Locality: `internal/engine/tree/loadfinds.go:50` `AfterFinish`: a read before Finish panics naming the template, where the base returned nil
- Shape: `internal/engine/tree/read.go:11` `Read`: says what it holds; `route.a` and `grammar.Token.Arms` still carry the old name
- Self-sufficiency: `internal/engine/fence/refusedrawnapart.go:39` `sharedDraw`: the reason for each case's place sits on the case
- Self-sufficiency, Navigation: `internal/engine/fence/namefence.go:105` `walkRoutes`: the comment says which edges the walk follows; the table column case shows a gap the base hid, citing only an item number
- Navigation: `internal/engine/lazy.go:107` `loadReached`: lazy loading sits in a file named for it
- Navigation, Shape: `internal/builtinfunc/fnr.go:64` `lastSixDigits`: a small step back, shared date helpers sit in a file that never calls them

## 2026-11-12T01:07:12Z, PR #362 at 60f8482

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 7 | 5.5 | 6 | 6.5 | 6 |
| Maintainability senior | 7.5 | 6 | 7 | 6.5 | 6.5 |
| Inherited architect | 7.5 | 6 | 6.5 | 7.5 | 7 |
| Mean | 7.25 | 5.75 | 6.50 | 6.63 | 6.38 |

Junior A, hardest first:

- `internal/engine/fence/refusefreshdraw.go:90` `rendersField`: three conditions, a walk across categories and an index slice at `p.bound` to hold at once
- `internal/engine/fence/namefence.go:112` `walkRoutes`: a recursive closure whose node cases treat the pick differently, and a table column case that cites only an item number
- `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: level slicing against `tail[:j]` that stayed half-opaque
- `internal/engine/render/pick.go:128` `readName`: frames and a memo mutated inside `enter`, out of the caller's sight
- `internal/engine/tree/pick.go:80` `LandsInPick`: the one function where load and render must agree on a pick's levels
- `internal/engine/fence/refusedrawnapart.go:39` `sharedDraw`: order-dependent cases, simulated level by level
- `internal/engine/load/table.go:210` `routeThrough`: the `climbed` logic for `..` and the step down after it
- `internal/engine/pipeline.go:59` `pipeline.run`: stage order decides what each helper's `l` means

Mid A, hardest first:

- `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: needs `route`, `placedAt`, `PickKey.Under` and `drawsAlong` open at once
- `internal/engine/fence/refusefreshdraw.go:21` `refuseFreshDraw`: three conditions across categories, and `p.bound` explained only in `pickReads`
- `internal/engine/fence/namefence.go:112` `walkRoutes`: `(at, inPick)` state whose meaning is decided in `placedAt` and `below`
- `internal/engine/render/pick.go:121` `readName`: the value a later read sees depends on which earlier read entered a frame
- `internal/engine/fence/refusedrawnapart.go:39` `sharedDraw`: load-bearing case order
- `internal/engine/fence/refusetwicedrawn.go:32` `readTwiceApart`: indexes `levels[common]`, safe only by an invariant no line states
- `internal/engine/tree/loadfinds.go:56` `LoadFinds.Of`: two phases, hidden ordering
- `internal/engine/fence/where.go:134` `proveEveryDrawPasses`: crossing bounds and five error spellings

Maintainability senior, hardest first:

- `internal/engine/fence/namefence.go:112` `walkRoutes`: three facts ride one recursive closure, and its keys mean nothing before `tree/pick.go` is read
- `internal/engine/fence/refusedrawnapart.go:39` `sharedDraw`: an order-dependent case ladder with a landing check outside the switch
- `internal/engine/fence/refusefreshdraw.go:21` `refuseFreshDraw`: a slice test ORed with a sub-walk, three levels of traversal
- `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: index arithmetic between two routes' levels
- `internal/engine/render/pick.go:128` `readName`: stack marks mutated through a pointer behind a value-passed env
- `internal/engine/tree/pick.go:80` `LandsInPick`: the semantic core of four fence files, in another package
- `internal/engine/render/path.go:26` `drawSteps`: the parameters it reads depend on `drawMode`
- `internal/engine/load/table.go:210` `routeThrough`: two flags computed in one pass that must hold together

Inherited architect, would restructure first:

- `internal/engine/fence/namefence.go:61` `checkNameRead`: seven of the fence's sixteen files are variants of one concern, told apart only by their doc comments
- `internal/engine/render/pick.go:128` `readName`: render's named pick has a static twin in the fence, kept in agreement by `LandsInPick`, `RenderEdges` and a comment
- `internal/engine/tree/loadfinds.go:56` `LoadFinds.Of`: reads depend on the phase, and `AfterFinish` is a nil that reads like a value
- `internal/engine/tree/pick.go:20` `PickKey`: level, key and addressed key are one idea under several names
- `internal/engine/render/render.go:19` `Pinned`: one name over a lookup in `rows` and a render here
- `cli/cli.go:124` `flagDefs`: one 776-line file holds flags, record writers, input and version

## 2026-11-13T20:58:37Z, PR #372 at 5a00a5c

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 5.5 | 6.5 | 6.5 | 6.5 |
| Mid A | 7 | 5.5 | 6.5 | 6.5 | 6.5 |
| Maintainability senior | 7 | 5.5 | 6.5 | 6.5 | 6 |
| Inherited architect | 7.5 | 6 | 6.5 | 7 | 6.5 |
| Mean | 7.25 | 5.63 | 6.50 | 6.63 | 6.38 |

Junior A, hardest first:

- `internal/engine/render/pick.go:124` `readName`: the frame stack, the mark, the base, the memo and the `BindsField` branch to hold at once
- `internal/engine/tree/pick.go:83` `LevelsUnder`: fresh and named levels start at different nodes, and `key` is a parameter only to save an allocation
- `internal/engine/fence/refusefreshdraw.go:21` `refuseFreshDraw`: three conditions, each delegating to another walk
- `internal/engine/fence/namefence.go:112` `walkRoutes`: a closure walk keyed by node, key and pick, whose `TableColumn` case cites a plan item
- `internal/engine/fence/refusedrawnapart.go:39` `sharedDraw`: switch cases justified only by their order
- `internal/engine/tree/loadfinds.go:56` `LoadFinds.Of`: one accessor reads the side table or the finished node by phase
- `internal/engine/render/render.go:127` `readField`: a fresh read clears `env.pick`, verified only in a second file
- `internal/grammar/where.go:58` `cutWord`: a scanner whose `inClause` flips mid-scan

Mid A, hardest first:

- `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: index arithmetic over two routes' levels, with no word on why each comparison proves the rule
- `internal/engine/render/pick.go:124` `readName`: frames, the memo and the pins held together, changing out of view
- `internal/engine/tree/pick.go:83` `LevelsUnder`: how fresh keys line up with named keys took three rereads
- `internal/engine/fence/namefence.go:112` `walkRoutes`: a recursive closure that walks a choice and a table differently, citing a plan item
- `internal/engine/fence/refusedrawnapart.go:39` `sharedDraw`: the case order is the invariant
- `internal/engine/pipeline.go:59` `run`: finds are read through `LoadFinds` before `Finish` and through the nodes after, and the wrong one panics
- `internal/engine/render/render.go:33` `render`: its type switch must stay in step with `tree.RenderEdges`, and nothing enforces it
- `internal/engine/load/node.go:193` `compileTemplate`: six positions decide whether a field becomes a column

Maintainability senior, hardest first:

- `internal/engine/fence/refusefreshdraw.go:21` `refuseFreshDraw`: three conditions whose sufficiency only the README states
- `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: index arithmetic over `u.levels[j]` beside two kinds of route
- `internal/engine/render/pick.go:124` `readName`: frames pushed and popped by mark, and a memo keeping frames across categories
- `internal/engine/tree/pick.go:83` `LevelsUnder`: the rule render and fence both depend on, behind a caller-built `key`
- `internal/engine/tree/loadfinds.go:56` `LoadFinds.Of`: the phase is chosen by a nil sentinel, and a wrong one shows only as a panic
- `internal/engine/fence/namefence.go:112` `walkRoutes`: a `TableColumn` special case whose reason is a plan item
- `internal/engine/render/render.go:127` `readField`: four paths, one of which sets `env.pick` to nil
- `internal/engine/load/name.go:81` `answerReads`: nested closures mix error building into the matching

Inherited architect, would restructure first:

- `internal/engine/tree/pick.go:83` `LevelsUnder`: the key rules load and render must agree on are spread over four files
- `internal/engine/tree/loadfinds.go:56` `LoadFinds.Of`: a nil `AfterFinish` switches the phase, checked only by a panic
- `internal/engine/pipeline.go:153` `settleRecords`: `fence.ColumnDatatype` computes load output from a package of proofs
- `perf_test.go:1` the root: 46 test files drown its 7 source files
- `data-import/geo.py:1` the import modules: hyphen against underscore tells script from module, stated nowhere

## 2026-11-13T21:00:19Z, PR #372 rerun at 5a00a5c

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 7 | 5.5 | 6.5 | 6 | 6 |
| Maintainability senior | 7.5 | 6 | 6.5 | 6.5 | 6.5 |
| Inherited architect | 7 | 5.5 | 6 | 6 | 6 |
| Mean | 7.13 | 5.63 | 6.38 | 6.13 | 6.13 |

Junior A, hardest first:

- `internal/engine/render/pick.go:124` `readName`: frame marks, entered frames, the memo and the `BindsField` early return to hold at once
- `internal/engine/tree/pick.go:83` `LevelsUnder`: key arithmetic whose comment mixes heap-escape notes into the semantics
- `internal/engine/fence/namefence.go:112` `walkRoutes`: three route kinds, a `seen` keyed by node, key and pick, and a reason that is a plan item
- `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: index juggling over two routes' levels
- `internal/engine/render/render.go:127` `readField`: a fresh read clears `env.pick`, a rule explained only by `env.go`
- `internal/engine/tree/loadfinds.go:56` `LoadFinds.Of`: a nil `*LoadFinds` means read from the nodes, and reading too early panics
- `internal/grammar/where.go:58` `cutWord`: a scanner whose quote flag applies only inside a clause
- `internal/rows/rows.go:419` `Table.DrawIn`: a recursive parent draw inside the loop

Mid A, hardest first:

- `internal/engine/tree/pick.go:83` `LevelsUnder`: a fresh read's keys must match a named read's, behind a 30-line comment
- `internal/engine/render/pick.go:124` `readName`: state changes out of sight, spread over `env.go` and `pick.go`
- `internal/engine/fence/refusefreshdraw.go:21` `refuseFreshDraw`: three conditions over four stacked helpers, readable only beside the README
- `internal/engine/fence/namefence.go:112` `walkRoutes`: when `inPick` carries over and when it resets sits in a bullet comment
- `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: index arithmetic resting on one easily missed sentence
- `internal/engine/render/env.go:73` `renderEnv`: who clears `pick` is said in another file's comment
- `internal/engine/tree/loadfinds.go:56` `LoadFinds.Of`: a value read from the finds or the node by phase

Maintainability senior, hardest first:

- `internal/engine/fence/refusedrawnapart.go:39` `sharedDraw`: each case works only because those before it did not match
- `internal/engine/tree/pick.go:83` `LevelsUnder`: level, key, at and addressed are four abstract terms layered on each other
- `internal/engine/fence/namefence.go:112` `walkRoutes`: an `inPick` flag that flips at table edges, and a skipped case whose reason is a plan item
- `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: index arithmetic with one comment as its only anchor
- `internal/engine/render/pick.go:124` `readName`: frames entered into another pick's memo, then popped by mark
- `internal/engine/tree/loadfinds.go:56` `LoadFinds.Of`: the stage decides what a call returns, hidden from the call sites
- `internal/engine/lazy.go:107` `loadReached`: the lock protecting the shared root sits in `fejkdata.go`

Inherited architect, would restructure first:

- `internal/engine/tree/pick.go:83` `LevelsUnder`: a string-keyed level algebra decides what a pick keeps, and cannot be checked locally
- `internal/engine/render/pick.go:124` `readName`: frame lifetime, memo and pins mix in one function
- `internal/engine/fence/namefence.go:112` `walkRoutes`: seventeen files in one package, ungrouped by name fence, value proof and graph
- `cli/cli.go:227` `parseArgs`: 794 lines hold flags and output writers in one file

## 2026-11-13T22:11:03Z, PR #373 at 227aa33c, against 296b777a

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | same | better |
| Inherited architect | better | better | better | same | better |

Mid A, decided by:

- Locality: `internal/engine/pipeline.go:57` `pipeline.run`: SettleRecords and Finish run before any fence, so a reader no longer tracks which side of Finish a fence sits on
- Locality, Shape: `internal/engine/tree/renderedge.go:34` `RenderEdges`: the LoadFinds parameter is gone, and with it the hidden ordering state through the fence API
- Navigation: `cli/cli.go:1` package `cli`: the 795-line cli.go is split into flags, input, records and report, so a symptom leads to one file by its name; versionLine and docsURL in report.go and pipeHint in flags.go are misplaced
- Navigation, Locality: `internal/engine/load/record.go:49` `ColumnDatatype`: datatype settling moved beside SettleRecords, which computes it, at the price of a documented seen guard
- Shape: `internal/grammar/scan.go:11` `scanner.find`: four bracket-and-quote loops share one walker; cutWord changing sc.quotes from its callback is less obvious
- Shape: `internal/engine/render/render.go:125` `readField`: readField and readName split into named branches, each comment on the branch it explains
- Navigation: `internal/fejktest/generator.go:1` package `fejktest`: locale tests sit beside their data and share helpers here; ShareDraws and ValidFnr have no doc comment

Inherited architect, decided by:

- Locality, Shape: `internal/engine/pipeline.go:57` `run`: every fence now reads finished nodes, removing the two-mode ordering trap
- Locality: `internal/engine/tree/renderedge.go:34` `RenderEdges`: no LoadFinds parameter and no AfterFinish sentinel for callers to pass wrongly
- Navigation, Shape: `cli/flags.go:115` `parseArgs`: cli.go split by concern, so a wrong --format csv row leads straight to records.go; versionLine, docsURL and pipeHint sit in the wrong file
- Navigation, Locality: `internal/engine/load/record.go:49` `ColumnDatatype`: moved next to SettleRecords; a provisional String for a self-reading column relies on CheckNoCycles refusing it later, and SettleRecords spells out fence.NodeSet's raw function type
- Shape: `internal/grammar/scan.go:11` `scanner.find`: one scanner for five loops; splitArgs and lastAsOutside use find as a for-each whose callback returns false, and cutWord changes sc.quotes mid-scan
- Shape: `internal/engine/render/render.go:125` `readField`: readField and readName become flat dispatches to named helpers
- Shape: `internal/rows/rows.go:419` `DrawIn`: the ancestor loop becomes one recursive call into the parent's DrawIn
- Self-sufficiency: `README.md:2235` "Development": the vulnerability-filing and waiting-patch accounts now point at docs/decisions.md, which a maintainer with a stalled release job must open

## 2026-11-13T23:43:00Z, PR #377 at 34b284d0

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6.5 | 6.5 |
| Mid A | 7 | 5.5 | 6.5 | 6 | 6.5 |
| Maintainability senior | 7 | 5.5 | 6.5 | 6.5 | 6.5 |
| Inherited architect | 7.5 | 6.5 | 6.5 | 7.5 | 7 |
| Mean | 7.13 | 5.75 | 6.50 | 6.63 | 6.63 |

Junior A, hardest first:

- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: frame stack, base, pick and the memo's entered frames held at once
- Shape: `internal/engine/tree/pick.go:83` `LevelsUnder`: level, addressed key, fresh and named levels layered on strings
- Locality: `internal/engine/fence/namefence.go:134` `routeWalk.walk`: mirrors render's pick logic with nothing tying the two together
- Self-sufficiency: `internal/engine/fence/refusefreshdraw.go:21` `refuseFreshDraw`: why the rule is sound needs the README's Names section
- Locality: `internal/engine/tree/loadfinds.go:52` `AfterFinish`: a nil sentinel splits state in time

Mid A, hardest first:

- Locality: `internal/engine/fence/refusedrawnapart.go:39` `sharedDraw`: each case holds only because the cases above it ran
- Locality: `internal/engine/render/pick.go:151` `readPath`: renderEnv copies share frameStack, so the owner of a write is unclear
- Shape: `internal/engine/tree/pick.go:97` `LandsInPick`: dense key rules, three rereads
- Shape: `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: index arithmetic over levels
- Locality: `internal/engine/pipeline.go:57` `pipeline.run`: the stage order is load-bearing and only comments state it
- Self-sufficiency: `internal/engine/fence/namefence.go:134` `routeWalk.walk`: cites a plan item the reader cannot open

Maintainability senior, hardest first:

- Locality: `internal/engine/fence/namefence.go:134` `routeWalk.walk`: its correctness is defined by render/pick.go
- Shape: `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: the meaning of index j is only implied
- Self-sufficiency: `internal/engine/fence/refusefreshdraw.go:21` `refuseFreshDraw`: p.bound slicing traced back to the binding
- Locality: `internal/engine/render/env.go:49` `openOwn`: -1 means no frame, and frame marks sit on a shared stack
- Locality: `internal/engine/fence/refusedrawnapart.go:39` `sharedDraw`: case order is unsafe to change and unenforced
- Shape: `internal/grammar/where.go:58` `cutWord`: a closure toggles quote state while cutting keywords

Inherited architect, would restructure first:

- Locality: `internal/engine/render/render.go:31` `render`: its type switch agrees with tree.RenderEdges only by a comment
- Shape: `internal/engine/fence/graph.go:34` `RepeatCheck`: a load-time check goes by four verbs: fence, refuse, prove, check
- Shape: `internal/engine/tree/table.go:29` `RowsTable`: Table names both the category node and its TSV rows
- Locality: `internal/engine/tree/loadfinds.go:50` `LoadFinds`: use before Finish is prevented by convention, not by type
- Self-sufficiency: `internal/engine/render/render.go:1` `render`: load and render have no package doc

## 2026-11-13T23:46:34Z, PR #377 rerun at 34b284d0

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6.5 |
| Mid A | 7 | 5.5 | 6 | 6 | 6 |
| Maintainability senior | 7.5 | 6 | 7 | 7 | 7 |
| Inherited architect | 7.5 | 6.5 | 6.5 | 7.5 | 7 |
| Mean | 7.25 | 5.88 | 6.50 | 6.63 | 6.63 |

Junior A, hardest first:

- Self-sufficiency: `internal/engine/fence/refusefreshdraw.go:21` `refuseFreshDraw`: why the algorithm decides the rule needs the README's Names list
- Shape: `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: the index mapping over levels had to be checked by hand
- Shape: `internal/engine/tree/pick.go:83` `LevelsUnder`: fresh and named keys line up only on the third read
- Locality: `internal/engine/fence/namefence.go:134` `routeWalk.walk`: route kinds, inPick and seen keys held at once
- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: frames kept in another pick's memo, mutated out of sight
- Locality: `internal/engine/tree/loadfinds.go:52` `AfterFinish`: a nil LoadFinds means read from the nodes

Mid A, hardest first:

- Locality: `internal/engine/tree/pick.go:83` `LevelsUnder`: three key spaces, called by load, fence and render
- Self-sufficiency: `internal/engine/fence/refusefreshdraw.go:90` `rendersField`: a fourth, negative condition followed only through the example
- Shape: `internal/engine/fence/refusekeptandfreshfield.go:76` `readsFieldApart`: rests on an index identity one comment states
- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: a shared frame stack mutated by mark and pop across four functions
- Shape: `internal/engine/load/name.go:16` `bindNames`: where a scope opens hangs on a flag set from the parent
- Locality: `internal/engine/lazy.go:107` `loadReached`: a worklist grows inside the loop from three sources

Maintainability senior, hardest first:

- Locality: `internal/engine/fence/refusefreshdraw.go:21` `refuseFreshDraw`: a cross-category queue, a cached path index and a selector special case
- Locality: `internal/engine/fence/refusedrawnapart.go:39` `sharedDraw`: each case is valid only because the earlier ones failed
- Locality: `internal/engine/tree/pick.go:83` `LevelsUnder`: one keying rule binds three packages, and takes a key to spare an allocation
- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: base, mark and memo identity work together across three functions
- Self-sufficiency: `internal/engine/fence/namefence.go:134` `routeWalk.walk`: the table-cell gap is explained only by a plan item
- Shape: `internal/engine/load/path.go:460` `compiledPath.walkEvery`: relies on full-slice-expression aliasing

Inherited architect, would restructure first:

- Shape: `internal/engine/render/pick.go:39` `namedPick`: the name-pick machinery spans render, tree and seven fences with two naming axes
- Locality: `internal/engine/tree/loadfinds.go:52` `AfterFinish`: the load phases are a nil sentinel, not types
- Shape: `internal/builtinfunc/reword.go:11` `reword`: says package fejkdata renders it, where internal/engine does
- Shape: `internal/engine/tree/table.go:30` `RowsTable`: t.Rows().Parent().Owner() reads as a table of rows of a table
- Navigation: `internal/engine/fence/fence.go:28` `fence`: fence imports load, so it is not a leaf

## 2026-11-14T15:04:14Z, PR #381 at ca568bcb

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 7 | 5.5 | 6.5 | 6.5 | 6.5 |
| Maintainability senior | 7.5 | 6 | 7 | 6.5 | 6.5 |
| Inherited architect | 7 | 5.5 | 6 | 6.5 | 6 |
| Mean | 7.13 | 5.63 | 6.50 | 6.38 | 6.25 |

Junior A, hardest first:

- Shape, Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: three chained conditions over routes, references followed into other categories and nested field renders that the seat couldn't instantiate as an example
- Self-sufficiency: `internal/engine/tree/pick.go:83` `LevelsUnder`: the key alignment of fresh and named reads needs three files and is tangled with heap-escape asides
- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: frame stack, mark, base and frames kept in the memo, all held at once
- Locality: `internal/engine/load/resolve.go:70` `CompileTemplates`: six stages write `LoadFinds` in an unstated order, read later through the nil `AfterFinish` sentinel
- Locality: `internal/engine/pipeline.go:58` `pipeline.run`: fence order is load-bearing, held only by a comment
- Shape: `internal/engine/load/name.go:89` `answerReads`: a recursive closure threading `besideField`, where error construction outweighs the check
- Locality: `internal/engine/lazy.go:133` `batch.load`: the queue grows while iterated, and partial loads are undone in the caller
- Locality: `internal/grammar/where.go:58` `cutWord`: a search predicate mutates the scanner's quote state

Mid A, hardest first:

- Locality, Self-sufficiency: `internal/engine/fence/names/refusedrawnapart.go:38` `sharedDraw`: its verdict needs the whole pick, level and addressed-key model and must match render's `LandsInPick`, with terms defined only by each other
- Shape, Self-sufficiency: `internal/engine/tree/pick.go:83` `LevelsUnder`: the one rule aligning fresh and named read keys only made sense after the `PickKey` doc's worked example
- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: frames are pushed into a shared stack, cached in another pick's memo and found again by `openOwn`
- Locality: `internal/engine/tree/loadfinds.go:56` `LoadFinds.Of`: node data lives in a side table or in the node depending on the load phase, with a nil `AfterFinish` sentinel and a panic on the wrong phase
- Locality: `internal/engine/pipeline.go:58` `pipeline.run`: the stage order silently decides correctness, and only the comment stops a harmless-looking reorder
- Shape: `internal/engine/load/path.go:93` `compileStep`: six parameters, two of them only for error text
- Locality: `internal/engine/lazy.go:107` `loadReached`: a queue that grows while consumed, rolled back with `putBack`

Maintainability senior, hardest first:

- Self-sufficiency, Locality: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: a three-condition rule over a cross-category walk with a negated `rendersField` exit, understood only with the README's Names list open
- Shape, Self-sufficiency: `internal/engine/fence/names/refusetwicedrawn.go:32` `readTwiceApart`: a dense boolean leaf flag and an unexplained one-sided `drawsDownTo` check
- Locality: `internal/engine/tree/pick.go:83` `LevelsUnder`: two level schemes, fresh and named, must line up between load and render, plus a parameter that exists only to save an allocation
- Shape: `internal/engine/fence/names/route.go:31` `route`: a struct of three kinds whose fields are valid only for some, guarded by callers rather than by the type
- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: frames kept in another pick's memo, `base` marks and `entered` clearing the pick make correctness depend on push and pop order
- Navigation, Shape: `internal/engine/fence/names/refusedrawnapart.go:38` `sharedDraw`: a five-exit level walk resting on an invariant stated only in an inline comment
- Locality: `internal/engine/load/path.go:119` `compiledPath.walkEvery`: a full-slice-expression aliasing trick that a cleanup could break
- Shape: `internal/engine/tree/loadfinds.go:52` `AfterFinish`: a nil pointer named like a phase constant, used as a mode switch

Inherited architect, would restructure first:

- Locality, Self-sufficiency: `internal/engine/tree/pick.go:83` `LevelsUnder`: load and render must build identical pick keys, an agreement held only by both calling this function
- Locality, Shape: `internal/engine/render/pick.go:51` `drawMemo`: one map per syntax feature accretes here, and the pick contract is split over tree, load, render and fence/names
- Shape: `internal/engine/tree/where.go:6` `ValueDraw`: the file stem, type, `Values()` and "filtered draw" are four names for one concept, and `pathvalues` beside it is unexplained
- Locality: `internal/engine/pipeline.go:58` `pipeline.run`: stage order is enforced by a comment, and fence reaches back into load's helpers
- Navigation, Locality: `data-import/geo-se.py:252` `streets`: a street's postort is assigned by distance, and that can't be told from an engine bug without running something
- Self-sufficiency, Navigation: `README.md:613` "Data": 540 lines of per-locale prose inside a 2405-line README that is also the navigation map
- Shape: `internal/engine/fence/names/rules.go:54` `nameRules`: five refusal rules over 13 files, and every new syntax feature adds here

## 2026-11-15T15:14:37Z, item-458 at b4a99eb2

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6 | 7 | 6.5 |
| Mid A | 7.5 | 6 | 7 | 6.5 | 6.5 |
| Maintainability senior | 7 | 6 | 6.5 | 7 | 6.5 |
| Inherited architect | 7.5 | 6.5 | 7 | 7.5 | 7 |
| Mean | 7.25 | 6.00 | 6.63 | 7.00 | 6.63 |

Junior A, hardest first:

- Self-sufficiency, Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: four concepts held at once across files, and why a landing read with a draw below counts as shared stays opaque
- Self-sufficiency, Locality: `internal/engine/tree/pick.go:83` `LevelsUnder`: aligning fresh and named read keys took two rereads, plus a parameter that only spares an allocation
- Locality, Shape: `internal/engine/fence/names/refusekeptandfreshfield.go:40` `refuseKeptAndFreshField`: a three-deep search whose error takes ten arguments
- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: a shared mutable frame stack with marks, a base cutoff and frames kept in another pick's memo
- Locality, Shape: `internal/engine/tree/loadfinds.go:52` `AfterFinish`: a nil sentinel decides where data comes from, and a wrong choice panics at runtime
- Shape: `internal/engine/load/path.go:105` `compileStep`: six parameters with in/out pointers
- Shape: `internal/engine/load/format.go:92` `checkRead`: an error that sometimes means a name may yet answer

Mid A, hardest first:

- Locality, Self-sufficiency: `internal/engine/tree/pick.go:83` `LevelsUnder`: three coordinate frames to hold, understood only after reading render and fence/names
- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: three early returns resting on vocabulary from three other files
- Self-sufficiency: `internal/engine/fence/names/refusekeptandfreshfield.go:72` `readsFieldApart`: completeness of the rule can't be judged without the README's Names section
- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: frames pushed, cached in another pick's memo and popped to a mark
- Locality: `internal/engine/tree/loadfinds.go:52` `AfterFinish`: the phase can't be seen at a call site
- Shape: `internal/engine/load/table.go:227` `routeThrough`: four booleans and four positions decide select, draw or step

Maintainability senior, hardest first:

- Locality, Self-sufficiency: `internal/engine/tree/pick.go:83` `LevelsUnder`: two coordinate systems and an allocation trick inside the rule that load and render must agree on
- Locality: `internal/engine/fence/names/refusedrawnapart.go:36` `sharedDraw`: each branch depends on vocabulary from three other files
- Locality: `internal/engine/render/env.go:36` `frameStack.enter`: which frame a name resolves in depends on stack depth, a memo and a -1 sentinel
- Locality, Shape: `internal/engine/tree/loadfinds.go:52` `AfterFinish`: a nil pointer used as a phase switch, hidden in call signatures
- Locality: `internal/grammar/where.go:58` `cutWord`: a scan predicate mutates the scanner's quote state
- Shape: `internal/engine/load/node.go:51` `position`: six values whose differences hide in one-line constant comments
- Locality: `internal/engine/pipeline.go:58` `pipeline.run`: the stage order decides correctness and only a comment guards it

Inherited architect, would restructure first:

- Locality, Shape: `internal/engine/tree/loadfinds.go:12` `LoadFinds`: phase-dependent `Of` with a nil `AfterFinish` sentinel and a panic on the wrong phase threads every load and fence function
- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: hidden state in `enteredFrames` and `steppedDown` kept across reads
- Shape: `internal/engine/load/node.go:66` `compileItem`: 17 files and about 180 functions in `engine/load` with no package doc
- Navigation: `internal/engine/fence/fence.go:16` fence verbs: prove, refuse and check name one concept
- Shape: `internal/engine/render/env.go:19` `frameStack`: also holds the reword fakes map, which the name hides
- Navigation: `data-import/geo-se.py:269` `main`: shared modules and scripts sit flat together

## 2026-11-15T15:18:51Z, item-458 rerun at b4a99eb2

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 7.5 | 6 | 7 | 7 | 6.5 |
| Maintainability senior | 7.5 | 6.5 | 7 | 7 | 7 |
| Inherited architect | 7.5 | 6.5 | 7 | 7.5 | 7 |
| Mean | 7.38 | 6.13 | 6.88 | 6.88 | 6.63 |

Junior A, hardest first:

- Locality, Self-sufficiency: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: four outcomes at once, and why "addressed" stops the walk needs the PickKey doc
- Locality, Self-sufficiency: `internal/engine/tree/pick.go:83` `LevelsUnder`: fresh and named levels, `at` and addressed keys took three rereads
- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: frames pushed into a memo owned by another pick and found again through `base`
- Locality, Self-sufficiency: `internal/engine/fence/names/refusekeptandfreshfield.go:40` `refuseKeptAndFreshField`: kept, fresh and deepest shared level held at once
- Locality: `internal/engine/tree/loadfinds.go:52` `AfterFinish`: a nil pointer decides whether a function reads in-progress finds or finished nodes
- Shape: `internal/engine/load/path.go:105` `compileStep`: six parameters, one only for error text

Mid A, hardest first:

- Locality, Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: three conditions over four helpers in other files, with a double negative in `rendersField`
- Locality: `internal/engine/tree/pick.go:83` `LevelsUnder`: a key built outside only to spare an allocation
- Locality: `internal/engine/render/env.go:36` `frameStack.enter`: a shared stack under a value-copied env, with `base`, `mark` and a -1 sentinel
- Locality: `internal/engine/render/path.go:57` `drawAcrossTables`: `climbed` carries state between steps, and a nil `keptDraws` means draw fresh
- Locality: `internal/engine/tree/loadfinds.go:52` `AfterFinish`: reads as real state at call sites

Maintainability senior, hardest first:

- Locality, Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: a static model of render's pick rules that nothing in the types ties to them
- Locality: `internal/engine/tree/pick.go:83` `LevelsUnder`: one keying rule load, render and the fences must all agree on
- Locality: `internal/engine/fence/names/routewalk.go:51` `routeWalk.walk`: one route followed through three files
- Locality: `internal/engine/render/pick.go:151` `namedPick.readPath`: frame base, mark, `enteredFrames` and `steppedDown` mutated through a pointer
- Shape: `internal/engine/load/path.go:105` `compileStep`: six parameters, its roles clear only after `compiledPath`
- Shape: `internal/engine/load/node.go:51` `position`: six values whose rules are spread across the compile functions

Inherited architect, would restructure first:

- Locality: `internal/engine/tree/loadfinds.go:52` `AfterFinish`: a named nil marks the phase, so every reader of load or fence must know which phase it runs in
- Locality: `internal/engine/render/pick.go:51` `drawMemo`: hidden memo and frame state one read leaves for another
- Locality, Navigation: `internal/engine/fence/names/rules.go:54` `nameRules`: every new token feature threads through five rules over pick-key levels
- Navigation: `data-import/geo-se.py:252` `streets`: nothing signposts the fork between data and engine for a mismatched postort
- Shape: `internal/engine/inline.go:103` `LoadStruct`: "inline" holds a struct load that is not an inline template

## 2026-11-15T16:41:02Z, PR #405 at 969f3d0e, against 6e467781

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | better | better |
| Inherited architect | better | better | better | better | better |

Mid A, decided by:

- Locality, Shape: `internal/engine/fence/fence.go:32` `Check`: owns the whole fence order and says why; the base wrote it into `pipeline.run`, which called five exported fence functions
- Locality: `internal/engine/pipeline.go:33` `pipeline.typedBy`: the field check runs inside `Check`, where the base's `typedByGo` flag left `LoadStruct` to call it afterwards
- Locality, Shape: `internal/engine/tree/loadfinds.go:50` `LoadFinds.Of`: the nil `AfterFinish` sentinel is gone, and callers pass what they read
- Navigation, Self-sufficiency: `internal/engine/load/doc.go:1` `package load`: lists the load passes in order with the file and function of each
- Navigation, Locality: `internal/engine/struct.go:17` `LoadStruct`: has its own file, and no longer writes into the caller's tags map
- Shape: `internal/engine/load/format.go:104` `readCheck`: names the two outcomes the base's `(missing bool, err error)` pair hid
- Locality: `internal/engine/tree/pick.go:82` `PlacedRead`: builds the key once, so `Key()` and `Levels()` can't disagree; the `atLen` slicing is subtle
- Shape: `internal/engine/load/node.go:59` `position`: two axes where the base had a flat six-value enum; `placeFormat` beside `inFormat` costs a little

Inherited architect, decided by:

- Navigation, Self-sufficiency: `internal/engine/load/doc.go:1` `package load`: a map of the load package for a reader coming in cold from a symptom
- Locality, Shape, Navigation: `internal/engine/fence/fence.go:32` `Check`: one entry point holds the order and its reasons, and no caller can skip a step
- Locality: `internal/engine/struct.go:17` `LoadStruct`: the tags map is cloned, and the field check moves inside the pipeline
- Locality, Shape: `internal/engine/tree/loadfinds.go:59` `Compiled`: each call site shows whether it reads during the load or after Finish; the comment in `load/record.go` now names `fence.Check` where the base named `CheckNoCycles`
- Locality: `internal/engine/tree/pick.go:89` `ReadAt`: keeps the key and the levels consistent; its note about the heap is cryptic
- Locality: `internal/grammar/where.go:59` `cutWord`: two scans, where the base's callback set `sc.quotes` partway through one
- Shape, Locality: `internal/engine/load/path.go:106` `compileStep`: a method taking two parameters where the base had a free function taking six
- Shape: `internal/engine/load/node.go:59` `position`: the place and whether Go types the struct are two axes
- Shape: `internal/engine/load/format.go:104` `readCheck`: a named struct replaces the implicit pair

## 2026-11-16T16:39:06Z, PR #414 at daaa1020

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 7.5 | 6 | 7 | 6.5 | 6.5 |
| Maintainability senior | 8 | 6.5 | 7 | 7 | 7 |
| Inherited architect | 7 | 6 | 6 | 7.5 | 6.5 |
| Mean | 7.38 | 6.00 | 6.63 | 6.75 | 6.50 |

Junior A, hardest first:

- Locality, Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:22` `refuseFreshDraw`: three conditions, a cross-category worklist and an exception to hold at once; needs the README's "Refused at `New`" open beside it
- Locality: `internal/engine/render/env.go:36` `frameStack.enter`: whether a frame is pushed, reused or skipped depends on base, memo and the read entering the category
- Self-sufficiency: `internal/engine/tree/pick.go:9` `PickKey`: named levels start at "" and fresh ones at the head; meaning mixed with a heap-escape rule
- Shape: `internal/rows/rows.go:17` `Table`: nothing says why it is generic

Mid A, hardest first:

- Locality, Overall: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: four ideas in one short loop, needing three other files open
- Locality: `internal/engine/fence/names/refusekeptandfreshfield.go:72` `readsFieldApart`: why oneEndsHere turns the leaf check on stays opaque
- Shape: `internal/engine/load/node.go:59` `position`: `place` means a different thing in `fence/names/routewalk.go`
- Self-sufficiency: `internal/engine/tree/pick.go:82` `PlacedRead`: the level model lives only here, met first in fence/names

Maintainability senior, hardest first:

- Locality: `internal/engine/render/pick.go:344` `namedPick.readPath`: frames from the stack or another pick's memo, order-dependent across three types
- Locality: `internal/engine/lazy.go:142` `batch.load`: whether LoadFinds survives putBack is not stated
- Shape: `data-import/word-dk.py:36` `lexemes`: `held` is a form here and a tag set in word-no.py
- Self-sufficiency: `data-import/wordtables.py:17` `word_json`: tripled braces mix the template language with f-string escapes

Inherited architect, would restructure first:

- Locality: `internal/engine/tree/pick.go:112` `LandsInPick`: load-time fences and render must agree through it, unchecked
- Locality: `internal/engine/render/render.go:33` `render`: a child must come from renderedge.go or the fences miss it, enforced only by a comment
- Shape: `internal/rows/rows.go:60` `Parse`: rows.go mixes parsing, proofs, linking and drawing
- Navigation: `README.md:1136` "Swedish places": the data-or-engine answer sits deep in a 2805-line README

## 2026-11-16T16:42:29Z, PR #414 rerun at daaa1020

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 7 | 5.5 | 6.5 | 6 | 6 |
| Maintainability senior | 8 | 6.5 | 7 | 7 | 7 |
| Inherited architect | 7.5 | 6.5 | 7 | 7.5 | 7 |
| Mean | 7.38 | 6.00 | 6.75 | 6.63 | 6.50 |

Junior A, hardest first:

- Locality: `internal/engine/tree/pick.go:82` `PlacedRead`: load and render must agree on its keys, and its shape rests on a heap-escape reason
- Locality: `internal/engine/render/pick.go:344` `namedPick.readPath`: frame stack, memo and pick state held at once
- Locality: `internal/engine/tree/loadfinds.go:316` `found`: a two-phase contract nothing at the call site shows
- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:223` `refuseFreshDraw`: needs the README's "Refused at `New`" list beside it

Mid A, hardest first:

- Locality, Overall: `internal/engine/tree/pick.go:82` `PlacedRead`: named and fresh levels line up only through hand-worked key arithmetic
- Locality: `internal/engine/render/env.go:36` `frameStack.enter`: a shared frame stack changed under a by-value env
- Shape: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: five rules in routes, levels and addressed keys, opaque below their summary
- Self-sufficiency: `data-import/wordtables.py:17` `word_json`: tripled braces mix template braces, f-string escapes and JSON

Maintainability senior, hardest first:

- Locality: `internal/engine/fence/names/refusefreshdraw.go:98` `refuseFreshDraw`: each condition hides its own walk; why `rendersField` is exempt stays opaque
- Locality: `internal/engine/load/path.go:384` `compiledPath.walkEvery`: slice aliasing whose break shows only in another file's allocation gate
- Shape: `data-import/word-no.py:27` `parts`: positional triples of tag sets unpacked by position
- Self-sufficiency: `internal/engine/doc.go:23` "Vocabulary": level and pick key only point to `tree.PickKey`

Inherited architect, would restructure first:

- Navigation: `data/modules.go:23` `go:generate`: the manifest generator is a test in `shipped_test.go`
- Locality: `internal/engine/tree/loadfinds.go:11` `LoadFinds`: two-phase node state every load function reads through
- Shape: `internal/engine/tree/node.go:69` `Template`: one name over three concepts
- Self-sufficiency: `internal/engine/render/pick.go:224` `namedPick`: render has no package doc for the frame, pick and pin lifecycle

## 2026-11-17T00:12:49Z, PR #416 at 068c3684, against 074d4cea

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | same | better |
| Inherited architect | better | better | same | same | better |

Mid A, decided by:

- Navigation, Locality, Shape: `data/locales_test.go:99` `shippedLocales`: one table holds what the shared tests expect of each locale, and a guard test fails when a shipped shared category has no test, where the base copied the same tests per locale
- Navigation, Shape: `data/locale_person_test.go:100` `TestLocalePersonHasAFirstNameOfItsSex`: each shared check has one home named by its category, and the per-locale files hold only what is particular to the country
- Locality, Shape: `data-import/wordtables.py:42` `rows`: the rude filter, argument parsing and writing happen once, where six imports each had drifted copies
- Shape: `data-import/word-no.py:26` `Tags`: a NamedTuple replaces a positional triple of tag sets
- Navigation: `README.md:2787` "Add a locale": a first step points to `shippedLocales` and names the test that fails until a locale has an entry

Inherited architect, decided by:

- Navigation, Locality: `data-import/wordtables.py:42` `rows`: one function holds the spelling and rude-word rule the seven imports each copied, with drift between the copies
- Navigation, Locality: `data/locales_test.go:99` `shippedLocales`: one entry per locale holds what the base spread over per-concept lists, guarded by a coverage test
- Locality: `data-import/wordtables.py:15` `Candidate`: an empty form means both no form and a dropped word, which works only because `spelled("")` is false, a contract nobody states
- Locality: `data-import/word-us.py:70` `main`: the shared `lower` admits non-ASCII lower-case letters where the base kept `[a-z]+` and the en_US test pins ASCII
- Shape: `data/locales_test.go:106` `shippedLocales`: the `everyday`, `company` and `legalForm` literals are positional, so which regexp is which needs the type open

## 2026-11-19T10:09:20Z, PR #428 at 38e2495, against f90b4d6

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | better | better |
| Inherited architect | better | better | better | better | better |

Mid A, decided by:

- Locality, Self-sufficiency: `internal/engine/tree/loadfinds.go:12` `LoadFinds`: a load writes what it finds into one side table that `Finish` copies into the nodes once, and an early read panics naming the phase, where f90b4d6's `template` trusted "Filled by" comments
- Navigation, Shape: `internal/engine/load/doc.go:1` `package load`: the doc lists the five stages in order with the file for each, where f90b4d6 held about 25 unexported files in the flat root package
- Navigation, Shape: `cli/flags.go:119` `parseArgs`: each concern of f90b4d6's 706-line `cli/cli.go` has a file named for it
- Navigation: `internal/engine/fence/names/rules.go:37` `nameRules`: each name-read refusal sits in a file named after its rule
- Shape: `internal/engine/tree/alphabetdraw.go:11` `AlphabetDraw`: a cost, outweighed: one feature spans same-named files in `tree`, `load` and `render`, with a getter per field

Inherited architect, decided by:

- Locality, Self-sufficiency: `internal/engine/tree/loadfinds.go:122` `LoadFinds.Finish`: a stage reads another's results only through its `LoadFinds`, and a node read before `Finish` panics naming the phase
- Locality, Navigation: `internal/engine/load/resolve.go:77` `CompileTemplates`: five numbered stages that only find things, with the refusals in `fence.Check`, where f90b4d6's `resolveTemplates` mixed resolving, compiling and checks
- Navigation, Self-sufficiency: `internal/engine/load/doc.go:1` `package load`: names each pass, its file and the order the pipeline calls them in
- Navigation, Shape: `cli/cli.go:1` `package cli`: 249 lines where f90b4d6's held 706, each concern in a file named for it
- Shape: `internal/engine/tree/where.go:6` `ValueDraw`: a cost: a spec struct plus ten one-line getters, and one feature spans four or five packages
- Shape, Self-sufficiency: `internal/engine/doc.go:15` Vocabulary: defines "read" and names `tree.Read`, where f90b4d6 used `arm.head` undefined

## 2026-11-19T10:09:20Z, PR #428 at 38e2495, against 5aca8a1

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | better | better |
| Inherited architect | better | better | better | better | better |

Mid A, decided by:

- Navigation, Shape: `internal/engine/load/doc.go:1` `package load`: the engine is split into `tree`, `load`, `fence` and `render`, and the doc lists the passes in order with the file for each, where 5aca8a1 held about 24 files in the root package
- Locality: `internal/engine/tree/loadfinds.go:12` `LoadFinds`: each stage records what it found in one per-load object that `Finish` writes into the nodes once, and a panic names the phase rule
- Locality: `internal/engine/tree/renderedge.go:13` `RenderedItem`: the renderer and the fences' edge list take a node's children from the same methods, where 5aca8a1 kept them in step by a comment
- Shape, Self-sufficiency: `internal/engine/fence/names/rules.go:58` `nameRules`: five named rules, one small file each, in a stated order
- Self-sufficiency: `internal/engine/fence/fence.go:31` `Check`: its doc says why the fences run in this order
- Shape: `internal/engine/tree/node.go:85` `Template`: a cost, outweighed: a long run of one-line getters and `Spec` constructors

Inherited architect, decided by:

- Navigation, Shape: `internal/engine/load/doc.go:1` `package load`: a symptom points to one package and then one file, where 5aca8a1's `table.go` alone mixed compile, link, route and draw
- Locality: `internal/engine/tree/loadfinds.go:52` `LoadFinds.Of`: a load writes into a side record and a read before `Finish` panics naming the phase; a stage must still know to read through `l.Of(t)`
- Locality, Self-sufficiency: `internal/engine/fence/fence.go:32` `Check`: the order of the load-time checks, and why, is written where they run
- Shape, Self-sufficiency: `internal/engine/fence/names/rules.go:54` `nameRules`: the five refusal rules are a named list, one file per rule
- Navigation, Shape: `cli/cli.go:1` `package cli`: 5aca8a1's 706-line file is split into files named for what they hold
- Shape: `internal/engine/tree/node.go:87` `Template.Columns`: a cost, outweighed: a getter per field, and one feature spans up to four files of the same name

## 2026-11-19T10:12:18Z, PR #428 at 38e2495, against 234e035

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | same | better | better |
| Inherited architect | better | better | same | better | better |

Mid A, decided by:

- Locality, Navigation: `release-tooling/patch_release.py:238` `plan`: a plain call of `file_vulnerabilities.plan` that returns typed pairs, where 234e035 ran the filer by path as a subprocess and read its exit code and stdout
- Locality: `release-tooling/file_vulnerabilities.py:169` `resolve`: returns what carried the vulnerabilities and their names and leaves the changelog wording to `changelog.py`, and `ROW` matches only inside the item table
- Locality, Self-sufficiency: `cli/records.go:183` `defaultTable`: calls the public `fejkdata.PathName`, where 234e035 kept a bracket-depth scanner of its own
- Locality: `internal/builtinfunc/builtinfunc.go:31` `builtin.checkArgs`: a check returns the numbers it parsed, though `p.ints[0]` and `p.floats[1]` say less by position and `tickPrep`, `datePrep` and `calcPrep` still parse again
- Self-sufficiency: `internal/rows/rows.go:91` `Table.Line`: names the header offset once, where 234e035 repeated a bare `r+2`
- Navigation: `release-tooling/file_vulnerabilities.py:1` the filer: sits beside `patch_release.py`, its only caller

Inherited architect, decided by:

- Locality, Navigation: `release-tooling/patch_release.py:235` `plan`: one call graph in one folder, where 234e035 held two programs and a text protocol between them
- Navigation, Locality: `.github/workflows/test.yml:117` `release`: one job runs report, check, publish, patch and plan in order, where 234e035's three jobs passed the report as an artifact and `plan` carried a long compound `if`
- Locality, Self-sufficiency: `release-tooling/file_vulnerabilities.py:1` module docstring and `item_rows`: says what the file knows of `todo.md`'s layout, and `retarget` and `release_for` search only the table's rows
- Locality, Self-sufficiency: `cli/records.go:183` `defaultTable`: calls `fejkdata.PathName`, where 234e035 held a second copy of the path grammar
- Self-sufficiency: `internal/rows/rows.go:91` `Line`: one documented function replaces about ten bare `r+2`
- Self-sufficiency: `internal/builtinfunc/builtins.go:65` `float`: a cost: which index of `p.ints` and `p.floats` is which lives only in `floatArgs`, and the parse-once rule is only partly applied

## 2026-11-19T10:15:27Z, PR #428 at 0e5122d, against 234e035

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | same | same | better |
| Inherited architect | better | better | same | worse | better |

Mid A, decided by:

- Locality: `internal/builtinfunc/builtinfunc.go:31` `builtin.checkArgs`: a builtin's numbers are parsed once, by the check that validates them, where 234e035 parsed the strings again in each use
- Locality, Navigation: `cli/records.go:183` `defaultTable`: calls `fejkdata.PathName`, so a path's last name has one home
- Locality: `struct.go:124` `compileShape`: each column slot keeps the name of the field it fills, and `fill` panics on a column in another's slot
- Locality: `internal/engine/load/graph.go:86` `containedCells`: the bare `r + 2` became `Rows().Line(r)`, though `parseRows` still counts from line 2 on its own
- Navigation: `release-tooling/file_vulnerabilities.py:1` the filer: folded into `release-tooling/`, where a reader looks for release checks

Inherited architect, decided by:

- Self-sufficiency: `internal/builtinfunc/builtins.go:64` `float`: the prep reads `p.floats[0]`, `p.floats[1]` and `p.ints[0]`, and that `ints[0]` is `dp` is said only in `floatArgs`; `tickPrep` and `bornPrep` shift their indexes the same way
- Self-sufficiency: `internal/builtinfunc/builtinfunc.go:31` `builtin.checkArgs`: its comment calls it the one parse of an arg, but `layoutOf`, `dayBounds` and `parseTickStart` still parse again at prep time
- Locality: `internal/rows/rows.go:91` `Table.Line`: each error message and `containedCells` ask the table for a row's line
- Locality, Navigation: `cli/records.go:183` `defaultTable`: calls `fejkdata.PathName`, where 234e035 kept a second parser of path syntax
- Locality: `struct.go:272` `structShape.fill`: each column carries its name and is checked against the drawn column's
- Navigation: `release-tooling/file_vulnerabilities.py:1` the filer: everything CI runs for a release is in one folder

## 2026-11-19T10:59:11Z, PR #432 at 0e3e00d6, against 6b757f80

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | worse | same | same |
| Inherited architect | same | same | worse | same | same |

Mid A, decided by:

- Shape: `data/misc/ip.json:2` `misc.ip`: the 8:1 IPv4/IPv6 mix was one `"weight": 8` and is now eight repeated `wide4` alternatives to count, and `wide4` and `wide6` are explained only in the README.

Inherited architect, decided by:

- Shape: `data/misc/ipv6.json:2` `misc.ipv6`: it draws only RFC 3849 documentation addresses, while an ordinary IPv6 address now sits under the opaque `misc.ip.wide6`, so the name that promises IPv6 lies and the honest one is hidden.
- Shape: `data/misc/ip.json:2` `misc.ip`: the 8:1 IPv4/IPv6 mix was one `"weight": 8` and is now eight repeated `wide4` alternatives to count, and `wide` is not explained in the data.
- Shape: `data/fr_FR/nonzero-number.json:1` `fr_FR.nonzero-number`: a public category that exists only so `fr_FR.nir` and `department.tsv` can draw padded numbers.

## 2026-11-19T16:29:25Z, PR #439 at 9a1fffcf, against f15385e0

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | better | better | better |
| Inherited architect | same | same | better | same | better |

Mid A, decided by:

- Shape: `internal/engine/load/path.go:178` `Paths`: the exported call takes no bare flag, and the unexported `walkPaths` names it `reachable`
- Self-sufficiency, Shape: `internal/engine/load/path.go:194` `walkPaths`: the comment says why the shared set stands in, and the `let` exclusion sits in one line
- Self-sufficiency: `fejkdata.go:125` `List`: the public doc says a `let` field is left out of the listing though Fake renders it
- Self-sufficiency: `data/misc/version.json:3` `let`: the data file says which fields are internals
- Shape: `data-import/recalled_names.py:8` `split`: the duplicate and name checks live in one function for three importers

Inherited architect, decided by:

- Shape: `internal/engine/load/path.go:178` `Paths`: the public call has no flag to decode at each call site, and the internal flag says what it means
- Shape: `data/misc/ipv6.json:3` `let`: helper fields no longer sit beside the fields callers use, and the listing agrees
- Shape: `data-import/recalled_names.py:8` `split`: one shared check instead of copies in each importer

## 2026-11-19T16:33:39Z, PR #439 at f0c2a1e9, against f15385e0

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | better | better | better |
| Inherited architect | same | same | better | same | better |

Mid A, decided by:

- Shape: `internal/engine/load/path.go:178` `Paths`: the exported call takes no bare flag, so callers no longer pass a `false` to decode
- Self-sufficiency: `data/misc/ipv6.json:3` `let`: the data file shows which fields are output and which are internal
- Shape: `data-import/recalled_names.py:8` `split`: the recalled-name checks live in one function for three importers
- Self-sufficiency: `internal/builtinfunc/isikukood.go:11` `isikukoodWeights`: the check-digit rule and its source sit beside the code

Inherited architect, decided by:

- Shape, Overall: `internal/engine/load/path.go:178` `Paths`: the public call has no flag to decode, and the private flag is named for what it covers
- Shape, Overall: `data-import/recalled_names.py:8` `split`: one shared check instead of copies in each importer

## 2026-11-20T07:28:39Z, PR #467 at 5125b795

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 4.5 | 5.5 | 6 | 5.5 |
| Mid A | 7 | 5.5 | 6 | 6 | 6 |
| Maintainability senior | 7.5 | 6 | 7 | 6.5 | 6.5 |
| Inherited architect | 7 | 6.5 | 6.5 | 7 | 7 |
| Mean | 7.13 | 5.63 | 6.25 | 6.38 | 6.25 |

Junior A, hardest first:

- Locality: `internal/engine/render/pick.go:150` `readPath`: frame stack, memo and step-down state held at once, with env.go open beside it
- Self-sufficiency: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: walks addressed and landing keys whose model sits in tree/pick.go, under goal numbers cited without a source
- Self-sufficiency: `internal/engine/tree/pick.go:67` `PlacedRead`: the comment mixes key alignment with heap-avoidance notes
- Locality: `internal/engine/render/render.go:140` `readField`: four-way dispatch, and `readSibling` resets `env.pick` out of sight
- Shape: `internal/engine/load/path.go:60` `compiledPath`: both the walker and the result, and `CallerPathSteps` repeats the walk
- Locality: `internal/engine/load/table.go:227` `routeThrough`: mirrors `drawAcrossTables` in render, read only with both open
- Locality: `internal/engine/tree/loadfinds.go:122` `LoadFinds.Finish`: a two-phase object whose order a panic enforces, not the types
- Locality: `internal/engine/lazy.go:107` `loadReached`: a queue that grows while it is iterated, put back on error
- Locality: `internal/engine/tree/renderedge.go:9` `RenderEdges`: a render child reached any other way escapes the fences, by convention only
- Shape: `internal/engine/tree/pathvalues.go:7` `LengthIndex`: the file's stem doesn't name the unit it holds

Mid A, hardest first:

- Locality: `internal/engine/render/pick.go:150` `namedPick.readPath`: memo, entered frames, pins and env held at once to read one name
- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: three ordered conditions that need the README's refusal list beside them
- Self-sufficiency: `internal/engine/tree/pick.go:112` `LandsInPick`: the key alignment is explained twice, differently, here and at `fence/names/route.go:22`
- Shape: `internal/engine/render/path.go:57` `drawAcrossTables`: two near-identical memos, `keptDraws` and `drawMemo`, differ only in key type
- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: three kinds of level and an early exit, read with `pickReads` and the path walk open
- Locality: `internal/engine/render/env.go:36` `frameStack.enter`: `base` and `mark` decide which frames a read sees, and the path taken changes their reach
- Locality: `internal/engine/tree/loadfinds.go:122` `LoadFinds.Finish`: side tables that panic before `Finish`, and nothing says why each lazy batch may start a fresh one
- Locality: `internal/engine/tree/renderedge.go:34` `RenderEdges`: the fences and the render agree by convention only

Maintainability senior, hardest first:

- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: the early return is sound only by a prose claim in `pickreads.go` that no code checks
- Locality: `internal/engine/render/pick.go:150` `readPath`: memoized frames and pins changed through pointers, shaped by heap constraints the types don't show
- Locality: `internal/engine/tree/pick.go:112` `LandsInPick`: a contract between load, render and fence that only tests tie together
- Shape: `internal/engine/load/table.go:227` `routeThrough`: four inputs over three helpers, and `pathPos.more` counts `fromRow` as more to walk
- Locality: `internal/engine/lazy.go:133` `batch.load`: a queue that grows while read, categories put before they are proven and taken back on error
- Self-sufficiency: `internal/grammar/where.go:59` `cutWord`: hand-written clause splitting whose edge cases can't be judged complete without the tests
- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: needs the README's "Refused at `New`" list beside it
- Locality: `internal/engine/render/render.go:153` `readSibling`: sets `env.pick = nil`, which correctness rests on, under a one-line comment
- Shape: `internal/engine/render/env.go:49` `openOwn`: returns -1 as a sentinel the name hides

Inherited architect, would restructure first:

- Locality: `internal/engine/tree/renderedge.go:9` `RenderEdges`: a child the render reaches any other way is missed by the cycle check, the repeat cap and the name fence
- Shape: `internal/engine/load/doc.go:1` package `load`: ten features cut across tree, load, render and fence, so one feature is four or five files in as many packages
- Navigation: `data/modules.go:31` `go:generate`: the manifests are written by a root-package test, not a generator command
- Shape: `internal/engine/lazy.go:107` `loadReached`: the eager load path lives in the file named for lazy loading
- Shape: `record.go:193` `RecordTemplate`: Record, Template and load each name two or three concepts
- Shape: `cli/report.go:45` `versionLine`: the version and the docs URL sit in the file named for error reports
- Locality: `internal/engine/tree/pick.go:112` `LandsInPick`: load and render must key named picks alike, across five packages with no one map
- Self-sufficiency: `internal/engine/fence/names/rules.go:37` rules list: comments defer to a 2089-line README for what the rules refuse
- Navigation: `data-import/geo-se.py:252` `streets`: the reason for placing a street by distance lives only in the decision log
- Navigation: `data-import/geo.py:1` module doc: the script and module naming rule of a 60-file flat folder is stated only here

## 2026-11-20T07:33:10Z, PR #467 rerun at 5125b795

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6 | 7 | 6.5 | 6.5 |
| Mid A | 8 | 6.5 | 7 | 7 | 7 |
| Maintainability senior | 7.5 | 6.5 | 7 | 6.5 | 7 |
| Inherited architect | 7 | 6 | 6 | 6.5 | 6.5 |
| Mean | 7.50 | 6.25 | 6.75 | 6.63 | 6.75 |

Junior A, hardest first:

- Locality: `internal/engine/fence/names/refusekeptandfreshfield.go:72` `readsFieldApart`: route kinds, pick levels, addressed keys and the rule order held at once, from three other files
- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: the intent sits in the README's refusal list, which no rule file points to
- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: its result rests on a selector case in `pickReads.keyAt`, found in another file
- Locality: `internal/engine/render/pick.go:150` `namedPick.readPath`: whether a second read reuses the pick depends on which frame an earlier step entered
- Shape: `internal/engine/render/path.go:47` `keptDraws.stepDownPins`: a second `stepDownPins` on `drawMemo` has the same name and another key type
- Self-sufficiency: `internal/engine/tree/pick.go:82` `PlacedRead`: "lands on or passes" is used before it is defined, among heap-escape asides
- Shape: `internal/engine/load/path.go:132` `compiledPath.walkEvery`: a slice-capacity trick that reads only after `run` and `compileStep`
- Locality: `internal/engine/tree/loadfinds.go:122` `LoadFinds.Finish`: which stage may read what lives in two comments

Mid A, hardest first:

- Locality: `internal/engine/tree/pick.go:112` `PlacedRead.LandsInPick`: named and fresh levels aligned by an offset whose meaning is only in prose, and fence and render both rest on it
- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: why each condition exists is only in the README's "Refused at `New`" list
- Locality: `internal/engine/render/render.go:140` `readField`: a by-value env carries a pointer to a frame stack that `enter` and `openOwn` change behind the caller
- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: early returns tied to level kinds defined in `pathwalk.go`, which nothing here points to
- Shape: `internal/engine/fence/names/routewalk.go:51` `routeWalk.walk`: `route` and `place` clash with `tableRoute` and `place` in load, so grep opens the wrong one
- Locality: `internal/engine/load/path.go:132` `compiledPath.walkEvery`: an edit must keep aliasing and heap properties the type checker can't see
- Locality: `internal/engine/lazy.go:107` `loadReached`: the queue grows inside `batch.load` while the outer loop runs

Maintainability senior, hardest first:

- Locality: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: transitive reach across categories crossed with a negative condition, under a rule order that is a contract
- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: an endless loop with three exits, safe by an invariant stated in one comment and enforced nowhere
- Locality: `internal/engine/tree/pick.go:82` `PlacedRead`: `atLen` and the slice-cutting exist to keep the env off the heap, woven into the semantics
- Locality: `internal/engine/render/pick.go:150` `namedPick.readPath`: a name keeps its pick through frames another pick's memo keeps alive
- Self-sufficiency: `internal/grammar/where.go:59` `cutWord`: a hand-rolled keyword scanner with no worked token
- Self-sufficiency: `internal/engine/load/node.go:91` `position.fieldPosition`: a place by typed-by-Go matrix with no example
- Locality: `internal/engine/lazy.go:107` `loadReached`: the comment says what a failed load puts back, not what it leaves behind
- Self-sufficiency: `data-import/geo-se.py:252` `streets`: the reason for the fourth-root reach is only in the decision log, and `municipality_of` has no docstring
- Self-sufficiency: `AGENTS.md:166` decision title: a block-index load is listed as decided, and no code holds it
- Shape: `internal/engine/render/pathvalues.go:13` `drawIn`: draws text from a length index, where `rows.Table.DrawIn` draws a row inside pins

Inherited architect, would restructure first:

- Navigation: `AGENTS.md:160` decision titles: `--emit` and the block index are listed beside built decisions, and no code holds either
- Locality: `internal/engine/tree/pick.go:112` `LandsInPick`: the pick-key agreement between load and render is held by prose, not by a type
- Shape: `internal/engine/render/render.go:14` `Walk`: it draws rows and choices, and `render.Pinned` renders where `rows.Pins.Pinned` looks a row up
- Shape: `internal/engine/load/doc.go:1` package `load`: one feature, such as `where`, is five files of one stem across the phase packages
- Shape: `inline.go:15` `Template`: three types share the name, and `format` is both the template key and the `--format` serialization
- Navigation: `data/geo/SE/locality.json:1` `key`: a Swedish locality is keyed by name where other countries key by code
- Navigation: `README.md:739` street caveat: "a street may sit under a neighbouring postort" reads as the cause of a mixed address, and the tables cannot pair one
- Locality: `internal/engine/render/env.go:36` `frameStack.enter`: load-computed keys meet render-time frames and memos, under heap rules kept by comment
- Self-sufficiency: `internal/engine/draw.go:36` `drawCallerPath`: the reason is a link into the decision log

## 2026-11-20T15:56:20Z, PR #472 at 16b6a1aa

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6 | 6.5 | 6.5 | 6.5 |
| Mid A | 7 | 6 | 7 | 6 | 6.5 |
| Maintainability senior | 7.5 | 6.5 | 7 | 7 | 7 |
| Inherited architect | 7 | 6 | 6 | 6.5 | 6.5 |
| Mean | 7.25 | 6.13 | 6.63 | 6.50 | 6.63 |

Junior A, hardest first:

- Shape, Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: a three-condition rule over transitive reference reach that I could trace but not predict.
- Locality, Shape: `internal/engine/fence/names/refusekeptandfreshfield.go:167` `readsFieldApart`: deepest-shared-level reasoning that spreads over route.go, pathwalk.go and pickreads.go.
- Shape, Locality: `internal/engine/render/env.go:230` `frameStack.enter`: pick state is pushed from a memo and changed through env copies, split across env.go and pick.go.
- Shape: `internal/engine/lazy.go:107` `loadReached`: the queue grows while iterated and `putBack` restores on error, so lazy loading depends on order.
- Shape: `internal/engine/render/path.go:251` `drawAcrossTables`: a `climbed` flag carried across steps and nil-means-fresh `keptDraws`.
- Locality: `internal/engine/render/render.go:33` `render`: correctness depends on an invariant in tree/renderedge.go that nothing enforces here.
- Self-sufficiency: `internal/engine/fence/names/pickreads.go:227` `keyAt`: the selector special case only made sense after reading the `pickReads` doc.

Mid A, hardest first:

- Locality, Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: a transitive walk of references across categories, gated by three conditions and checked against every other read's addressing, with its rationale in the decision log.
- Locality: `internal/engine/tree/pick.go:112` `LandsInPick`: load and render must agree on how fresh and named read keys align under `at`, with heap constraints alongside.
- Locality: `internal/engine/render/pick.go:150` `readPath`: frames kept in the memo and reached through a base pointer inside a value env, so state changes out of sight.
- Shape: `internal/engine/fence/names/route.go:31` `route`: the levels/at/by semantics must be held while reading readsFieldApart in another file.
- Locality: `internal/engine/render/path.go:57` `drawAcrossTables`: the climbed state across step kinds, plus nil versus memo-kept stepDownPins.
- Locality: `internal/engine/lazy.go:133` `batch.load`: a queue that grows during iteration, with putBack and a stop on parent mismatch.
- Self-sufficiency: `data-import/geo-se.py:252` `streets`: assigns streets to a postort by distance heuristics whose rationale is only in docs/decisions.md.
- Shape: `internal/grammar/where.go:59` `cutWord`: string-position scanning with an exception for " as" in a hand-rolled parser.

Maintainability senior, hardest first:

- Locality, Shape: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: an open-ended walk over four level kinds whose correctness rests on `PickKey` addressing defined in another package.
- Locality: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: a growing queue of reached references feeds three ordered conditions, one of which re-walks routes through `rendersField`.
- Shape, Self-sufficiency: `internal/engine/tree/pick.go:82` `PlacedRead`: the rule lining up fresh and named keys is hidden behind an `atLen` trick to avoid heap escape.
- Locality: `internal/engine/render/pick.go:150` `namedPick.readPath`: the shared mutable `frameStack` with mark, pop, base and `entered` has to be traced through `env.go`.
- Locality: `internal/engine/tree/loadfinds.go:52` `LoadFinds.Of`: nodes have two phases, and every reader must know whether it runs before or after `Finish`.
- Locality: `internal/engine/lazy.go:107` `loadReached`: a queue that grows while consumed, a reused `LoadFinds` and rollback on error make lazy loading hard to prove safe.
- Shape: `internal/engine/load/path.go:132` `compiledPath.walkEvery`: correctness depends on a three-index slice forcing copies, stated in one comment.
- Self-sufficiency: `data-import/geo-se.py:167` `street_delivery`: the heuristic's justification lives in `docs/decisions.md`, outside the code.

Inherited architect, would restructure first:

- Locality, Shape: `internal/engine/render/pick.go:38` `namedPick`: memo, pins and the frame lifecycle all have to be held at once to trust that `l.street` and `l.postal-code` share one row.
- Shape: `internal/engine/load/where.go:19` `clauseSpellings`: one clause's behaviour is split across grammar, tree, load, fence, names, render and avoid, so reading it means opening six packages.
- Locality: `internal/engine/tree/loadfinds.go:122` `LoadFinds.Finish`: the passes write into a side map that is copied into nodes later, so what a node holds depends on pass order elsewhere.
- Self-sufficiency, Navigation: `data-import/geo-se.py:252` `streets`: the cause of the 3am symptom, whose tie-break rationale is deferred to `docs/decisions.md` rather than stated.
- Shape: `internal/engine/fence/names/rules.go:14` `RefuseReads`: a growing set of one-file refusal rules for name ambiguities, where it rots first.
- Shape: `internal/engine/tree/pathvalues.go:8` `LengthIndex`: the file name says path values, but the unit is a length index, which cost one wrong turn.

## 2026-11-20T16:00:12Z, PR #472 rerun at 16b6a1aa

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 7 | 6 | 7 | 6.5 | 6.5 |
| Maintainability senior | 7 | 6 | 6.5 | 6.5 | 6.5 |
| Inherited architect | 8 | 6.5 | 6.5 | 7 | 7 |
| Mean | 7.25 | 6.00 | 6.63 | 6.50 | 6.50 |

Junior A, hardest first:

- Locality: `internal/engine/render/pick.go:150` `namedPick.readPath`: it changes the shared frame stack and stores entered frames in the memo, so its correctness depends on base marks set elsewhere.
- Self-sufficiency, Locality: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: three conditions checked through a queue that crosses categories, readable only with the README's Names refusals open.
- Shape: `internal/engine/tree/pick.go:82` `PlacedRead`: aligning named and fresh keys across levels took the long comment and several rereads by hand.
- Locality: `internal/engine/render/path.go:57` `drawAcrossTables`: a `climbed` flag and the step-down pins make the loop a small state machine.
- Shape: `internal/engine/load/table.go:227` `routeThrough`: the route state is spread across `drawsRow`, `past` and `stepOnto`, so one decision lives in four helpers.
- Locality: `internal/engine/lazy.go:107` `loadReached`: a work queue that grows through `needs` and rolls back with `putBack`, with its order inferred rather than stated.
- Locality: `internal/rows/pins.go:55` `Pins.pin`: it checks nothing and relies on the caller to call `clash` first.
- Self-sufficiency: `internal/engine/render/env.go:73` `renderEnv`: the rules against heap escape are prose only, so a change that breaks them still compiles.

Mid A, hardest first:

- Locality, Self-sufficiency: `internal/engine/tree/pick.go:112` `LandsInPick`: the kept-read rule shared by load and render needs named levels, fresh levels and the template-key offset held at once, plus a heap-driven key cut.
- Shape, Locality: `internal/engine/fence/names/refusefreshdraw.go:98` `refuseFreshDraw`: three conditions over a breadth-first walk across categories, with a fourth tucked into `rendersField`.
- Locality: `internal/engine/render/pick.go:150` `namedPick.readPath`: pushes, borrows and pops frames on a shared stack and moves `env.base` out of the caller's sight.
- Locality: `internal/engine/render/render.go:33` `render`: its switch must stay in step with `RenderEdges` in another file, or the fences silently miss a child.
- Locality: `internal/engine/lazy.go:105` `loadReached`: loading on first reach, with put-back on error, makes the outcome depend on which call reaches a category first.
- Shape: `internal/engine/fence/names/route.go:203` `route`: a dense invariant on `levels` and three route kinds to hold while reading every rule.
- Navigation, Self-sufficiency: `data-import/geo-se.py:252` `streets`: the actual source of the 3am mismatch is in a Python import, and its rationale is deferred to `docs/decisions.md`.

Maintainability senior, hardest first:

- Locality, Shape: `internal/engine/fence/names/refusefreshdraw.go:21` `refuseFreshDraw`: three conditions, a queue across categories, and keys and levels all had to be held at once.
- Self-sufficiency, Locality: `internal/engine/tree/pick.go:82` `PlacedRead`: a key-alignment rule shared by load and render, readable only through a long comment mixed with heap-escape notes.
- Locality: `internal/engine/render/pick.go:150` `namedPick.readPath`: frames pushed into a shared stack and kept in another pick's memo.
- Locality: `internal/engine/render/render.go:33` `render`: a child read here but missing from `tree.RenderEdges` silently escapes the fences, and only a comment says so.
- Shape: `data-import/geo-se.py:252` `streets`: the `Point` alias claims lon, lat while callers use lat, lon, and `find` is called in both orders side by side.
- Locality: `internal/engine/lazy.go:107` `loadReached`: transitive loading with `putBack` on error needs the whole batch held in mind.
- Locality: `internal/engine/load/resolve.go:77` `CompileTemplates`: five ordered stages write into staged hidden state in `LoadFinds`.
- Shape: `internal/builtinfunc/builtins.go:31` `builtins`: a registry whose entries carry long inline closures, with high fan-out per entry.

Inherited architect, would restructure first:

- Locality, Shape: `internal/engine/render/render.go:33` `render`: correctness of the fences depends on a comment saying every child must come through `tree/renderedge.go`'s `Rendered*` methods, and nothing enforces it.
- Locality: `internal/engine/render/pick.go:150` `namedPick.readPath`: a pick's consistency hangs on `frameStack.enter`/`pop` marks and memo frames, which I had to hold in my head across `env.go:36`.
- Locality: `internal/engine/tree/loadfinds.go:52` `LoadFinds.Of`: its result and whether it panics depend on which load phase has run, so staged order is hidden state.
- Shape: `internal/engine/load/doc.go:1` `package load`: one token kind (`where`, `reword`, `columnread`) is split across 4–5 same-stem files in `grammar`, `tree`, `load`, `render` and `fence`.
- Shape, Navigation: `data-import/geo-se.py:252` `streets`: it sits among 91 flat files mixing scripts, shared modules and tests, so I found it only through `geo.md`.
- Self-sufficiency: `data-import/geo-se.py:245` `reach_distance`: the fourth-root rule's reason is deferred to `docs/decisions.md`, so a cold reader cannot judge whether a misplaced street is a bug or by design.

## 2026-11-20T21:47:35Z, PR #474 at b0ebfb80

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 7.5 | 5.5 | 7 | 6 | 6.5 |
| Maintainability senior | 7.5 | 6 | 7 | 7 | 6.5 |
| Inherited architect | 6.5 | 5.5 | 6 | 5.5 | 6 |
| Mean | 7.13 | 5.63 | 6.63 | 6.13 | 6.25 |

Junior A, hardest first:

- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: three conditions and a cross-category walk in refsReached, readable only with README "Refused at New" open
- Locality: `internal/engine/tree/pick.go:86` `PlacedRead`: dotted string keys and `first[:atLen]` shaped to keep the render env off the heap, not by meaning
- Shape: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: the loop's early exit rests on an invariant that took several passes
- Locality: `internal/engine/render/pick.go:109` `framesFrom`: a pick's frames and pins change as the render descends; which scope a frame belongs to needs env.go inScopeOf
- Locality: `internal/engine/fence/names/refusekeptandfreshfield.go:72` `readsFieldApart`: kept versus fresh is defined in route.go
- Locality: `internal/engine/render/env.go:27` `renderEnv`: heap-escape limits checked only by perf_test.go
- Shape: `internal/engine/lazy.go:133` `batch.load`: queue-driven load that a parent mismatch stops
- Shape: `internal/engine/render/path.go:64` `drawAcrossTables`: two walk states, in a table and climbed after `..`

Mid A, hardest first:

- Locality: `internal/engine/tree/pick.go:67` `PlacedRead`: PickKey, levels, addressed keys and the head/tail split held at once, with the heap-escape `atLen` trick on top
- Locality: `internal/engine/render/pick.go:157` `readPath`: frame swaps, framesFrom's memo in `p.entered` and steppedDown pins; unclear that sibling fields reach one memo entry
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: two walk states, and `Pins.pin` checks nothing, so its contract spans three functions in two packages
- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: rendersField adds a fourth, negative condition the doc doesn't list; refsReached's queue grows while it loops
- Locality: `internal/engine/fence/names/route.go:31` `route`: a table renders apart for a reason that lives in render's pinning
- Locality: `internal/engine/tree/loadfinds.go:52` `LoadFinds.Of`: getters panic on the wrong side of Finish, which their call sites don't say
- Self-sufficiency: `internal/engine/load/node.go:91` `fieldPosition`: column versus under-column only made sense after the README's Data format section
- Shape: `internal/engine/lazy.go:133` `batch.load`: queue grows while iterated, with putBack on failure

Maintainability senior, hardest first:

- Locality: `internal/engine/tree/pick.go:86` `PlacedRead`: two key coordinate systems lined up, with the heap-escape `atLen` folded into the type
- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: three conditions, a cross-category reach walk and a negated exception needing route.go's kinds
- Locality: `internal/engine/render/pick.go:157` `readPath`: kept frames and memo key spread over three functions and env.go's openFrames.with
- Self-sufficiency: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: early return justified by an invariant whose source wasn't found
- Shape: `internal/engine/load/read.go:121` `compileNamedRead`: `Read.tail` is relative to the name while levels and steps span the path, and no type says which
- Locality: `internal/engine/load/path.go:132` `compiledPath.walkEvery`: three-index slice and compileStep's return are heap traps only the perf gate catches
- Self-sufficiency: `internal/engine/fence/names/pickreads.go:73` `keyOf`: agrees with grammar's JoinSegments only for the inputs it sees, which nothing states
- Locality: `internal/engine/render/render.go:32` `render`: the type switch must stay in step with tree.RenderEdges by convention only

Inherited architect, would restructure first:

- Self-sufficiency: `data-import/geo-se.py:252` `streets`: the 3am cause, placing a road segment under a neighbouring postort, which nothing in data/geo/SE points back to
- Shape: `internal/engine/tree/loadfinds.go:12` `LoadFinds`: tree holds cross-phase working state, not only node types
- Locality: `internal/engine/tree/pick.go:123` `LandsInPick`: one rule, a name keeps one pick, enforced across render, tree and fence/names that must agree
- Locality: `internal/engine/render/pick.go:157` `readPath`: the pick machinery split between render's pick.go and tree's pick.go
- Shape: `internal/engine/tree/pathvalues.go:8` `LengthIndex`: the file name says path values and holds a length index
- Locality: `internal/engine/render/where.go:27` `drawValues`: a where clause cut by phase across five packages with one stem
- Self-sufficiency: `README.md:18` "Each address takes its postal code from one town": reads as a promise that docs/locales/geo.md:148 contradicts
- Locality: `internal/engine/tree/renderedge.go:34` `RenderEdges`: a render path added without its Rendered method leaves a hole in three fences

## 2026-11-20T21:54:01Z, PR #474 rerun at b0ebfb80

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6.5 | 7 | 6.5 | 7 |
| Mid A | 7.5 | 6.5 | 7 | 7 | 7 |
| Maintainability senior | 7.5 | 6.5 | 7 | 6.5 | 7 |
| Inherited architect | 7 | 6 | 6.5 | 6.5 | 6.5 |
| Mean | 7.38 | 6.38 | 6.88 | 6.63 | 6.88 |

Junior A, hardest first:

- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: a loop with three exits resting on an unstated invariant, followed only with addresser, landingOn, keyOf and the levelKind walk held at once
- Locality: `internal/engine/tree/pick.go:67` `PlacedRead`: `p.first[:p.atLen]` looks like a bug until the comment's example
- Locality: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: refsReached grows `pending` while slicing it and follows routes across categories
- Shape: `internal/engine/fence/names/refusetwicedrawn.go:32` `readTwiceApart`: three listed conditions computed as one boolean handed to drawsDownTo
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: four nil combinations in pinsBelow only make sense after pins.go Above and stepDownPins
- Locality: `internal/engine/render/render.go:136` `readField`: dispatch order is the pick semantics, and the pick's visibility depends on which env copy is held
- Locality: `internal/rows/pins.go:55` `pin`: a deliberate off-by-one that pushes correctness onto callers
- Shape: `internal/engine/load/path.go:132` `walkEvery`: a three-index slice trick easy to break by tidying

Mid A, hardest first:

- Locality: `internal/engine/tree/pick.go:86` `PlacedRead`: Key and Levels rebuild keys from a sliced `atLen` prefix, understood only on a second read
- Locality: `internal/engine/render/pick.go:157` `readPath`: env passed by value and changed in copies, so which copy a change lands in needs every call traced
- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: what it refuses needs the README's Names list beside the code
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: a nil keptDraws means fresh, stated once and then relied on silently
- Locality: `internal/engine/load/table.go:227` `routeThrough`: interacting route flags make `..` across linked tables a hand simulation
- Shape: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: an early-return level walk over four level kinds
- Shape: `internal/engine/fence/names/route.go:43` `placedAt`: "level" here differs subtly from tree.PickKey levels
- Locality: `internal/engine/load/name.go:113` `readAnswerer.answer`: the branch order is the behaviour

Maintainability senior, hardest first:

- Locality: `internal/engine/tree/pick.go:67` `PlacedRead`: three key spaces held at once, with `at` stored as an `atLen` prefix of `first`, clear only on a third pass
- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: three conditions feed a cross-category worklist ending in a negative test, whose user-visible error needs the README beside it
- Shape: `internal/engine/fence/names/refusetwicedrawn.go:32` `readTwiceApart`: nearly the same boolean over route ends as readsFieldApart, and nothing says why they stay separate
- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: three early exits whose winner depends on their order
- Locality: `internal/engine/render/pick.go:157` `readPath`: renderEnv copies share the picks' backing slices, and renderAt writes the memo as a side effect
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: a nil keptDraws means fresh, invisible at the call sites
- Locality: `internal/engine/lazy.go:133` `batch.load`: a transitive queue load whose putBack had to be checked restores everything
- Shape: `internal/engine/load/path.go:132` `walkEvery`: a slice-capacity aliasing trick easy to simplify into a bug
- Self-sufficiency: `internal/engine/tree/read.go:11` `Read`: says levels run from the head, wrong for named reads whose levels start at ""

Inherited architect, would restructure first:

- Locality: `internal/engine/tree/pick.go:123` `LandsInPick`: which read a pick keeps is decided in tree, and per-pick state sits in render/pick.go, render/env.go, render/path.go and rows/pins.go
- Locality: `internal/engine/render/where.go:27` `drawValues`: one clause spans seven places across the phase packages
- Navigation: `README.md:1769` "Documentation": promises a table of the shipped data that doesn't exist
- Self-sufficiency: `data-import/geo-se.py:245` `reach_distance`: defers its why to docs/decisions.md
- Shape: `internal/engine/tree/pick.go:20` `PickKey`: semantics welded to an allocation gate, the heap constraint carried by three comments
- Shape: `cli/report.go:45` `versionLine`: report.go's name covers half what it holds
- Shape: `internal/engine/render/pick.go:38` `namedPick`: render/pick.go would read truer as namedpick.go, with keptDraws beside it

## 2026-11-21T02:24:39Z, PR #489 at 1909b699

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6 | 7 | 7 | 6.5 |
| Mid A | 7.5 | 6.5 | 7 | 7 | 7 |
| Maintainability senior | 8 | 6.5 | 7.5 | 6.5 | 7 |
| Inherited architect | 7 | 5 | 6 | 6 | 6 |
| Mean | 7.50 | 6.00 | 6.88 | 6.63 | 6.63 |

Junior A, hardest first:

- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: the PickKey level algebra, the route kinds and the walk held at once, and the comments don't give the argument that the walk suffices
- Locality: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: four hops across helpers to answer when a fresh draw can differ from the pick
- Locality: `internal/engine/tree/pick.go:67` `PlacedRead`: slice-length bookkeeping for the allocation gate hides the plain idea of aligning two key spaces
- Locality: `internal/engine/render/pick.go:157` `readPath`: frames entered across categories, with a repeat special case in scopeAround that nothing explains
- Shape: `internal/engine/fence/names/refusetwicedrawn.go:32` `readTwiceApart`: nested loops over bindings and reads, and a helper that calls sharedDraw again
- Locality: `internal/engine/lazy.go:133` `batch.load`: a work queue with a parent check and a putBack rollback whose invariant is undocumented
- Self-sufficiency: `internal/engine/load/node.go:91` `fieldPosition`: four places times typedByGo make a matrix that is written down nowhere

Mid A, hardest first:

- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:104` `rendersField`: the exclusion is correct only if you know how render draws a fresh read beneath a pick, which nothing there says
- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: an early exit that depends on what PickKey treats as equal, defined in another package
- Locality: `internal/engine/tree/pick.go:86` `PlacedRead`: compares prefix lengths instead of building keys, shaped by the allocation gate
- Locality: `internal/engine/fence/names/refusekeptandfreshfield.go:72` `readsFieldApart`: apart, fresh and kept route kinds and deepestShared held together
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: inside and climbed state with keptDraws and pinsBelow, where the order of a `..` step and a selector is easy to get wrong
- Locality: `internal/engine/load/table.go:227` `routeThrough`: fromRow, drawsRow, past and stepUpRoute interact when a selector is followed by `..`
- Shape: `internal/grammar/where.go:59` `cutWord`: a two-pass scan whose atWord has a special case for `{x as where}`
- Locality: `internal/engine/load/path.go:132` `walkEvery`: sibling walks stay correct only by capping a slice's capacity, which the code doesn't call out

Maintainability senior, hardest first:

- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:104` `rendersField`: its purpose comes only from the README's "Refused at New" list, and which template change would trip it stays unclear
- Locality: `internal/engine/tree/pick.go:67` `PlacedRead`: the at and atLen inline-array trick hides the plain meaning under an optimisation
- Locality: `internal/engine/fence/names/refusetwicedrawn.go:32` `readTwiceApart`: endsOnShared flips the meaning of the walk partway, with deepestShared and drawsDownTo open beside it
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: a two-state walk that decides which rows are pinned across linked tables, where the 3am bug would live
- Locality: `internal/engine/render/pick.go:157` `readPath`: renderEnv is passed by value and frames are opened in several places, so which frames are visible at renderAt takes a reread
- Locality: `internal/engine/lazy.go:133` `batch.load`: a transitive load with a parent check and a rollback order nobody would trust changing
- Self-sufficiency: `internal/engine/load/table.go:227` `routeThrough`: the meaning of `past` is implied, not stated
- Locality: `internal/engine/tree/renderedge.go:9` `RenderEdges`: a child taken any other way than Rendered escapes the cycle check, the repeat cap and the name fence

Inherited architect, would restructure first:

- Locality: `internal/engine/tree/pick.go:67` `PlacedRead`: the one rule for a named pick's keys is spread over tree, load, render and fence/names, with its shape bent by heap-escape constraints
- Shape: `internal/engine/tree/loadfinds.go:12` `LoadFinds`: tree holds load-stage scratch state and the shared pick rules, not only node types
- Locality: `internal/engine/render/pick.go:157` `readPath`: a named pick's frames carry across a category boundary and renderEnv is passed by value
- Locality: `internal/engine/fence/names/refusefreshdraw.go:104` `rendersField`: route kinds, the pick-key model and which fields a template renders held at once, with the purpose only in the README
- Locality: `internal/engine/render/where.go:27` `drawValues`: one where clause is sliced over tree, load, render, fence and grammar under one stem
- Navigation: `internal/engine/lazy.go:48` `callerPath`: a name that reads as a parse but loads a category as a side effect
- Self-sufficiency: `data-import/geo-se.py:252` `streets`: the 3am cause, placing a road segment under a neighbouring postort, which nothing in data/geo/SE points back to
- Shape: `cli/report.go:45` `versionLine`: report.go's name covers half of what it holds

## 2026-11-21T02:30:41Z, PR #489 rerun at 1909b699

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 8 | 7 | 7.5 | 7.5 | 7.5 |
| Mid A | 7 | 5.5 | 6.5 | 5.5 | 6 |
| Maintainability senior | 7.5 | 6.5 | 7 | 7 | 7 |
| Inherited architect | 7 | 6 | 6.5 | 6.5 | 6.5 |
| Mean | 7.38 | 6.25 | 6.88 | 6.63 | 6.75 |

Junior A, hardest first:

- Locality: `internal/engine/fence/names/refusefreshdraw.go:104` `rendersField`: a negative exception, false when the routes include the reference itself, that needed three rereads and stayed half understood
- Locality: `internal/engine/tree/pick.go:86` `PlacedRead`: NamedLevels and FreshLevels count from different starts, and `at` is kept as a prefix length of `first` for the allocation gate, so four kinds of key are held at once
- Locality: `internal/engine/render/pick.go:157` `readPath`: frames swapped in for another category and cached in `entered`, with a scopeAround special case that needs renderRepeat open beside it
- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: an endless loop over a path walk with three exits whose termination is argued only in inline comments
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: two walk states, and a nil `kept` that changes behaviour through method calls on a nil receiver
- Shape: `internal/grammar/where.go:59` `cutWord`: a hand-written clause scanner with a starts-inside-a-clause flag and a skip of `where` after ` as`
- Locality: `internal/engine/tree/loadfinds.go:52` `LoadFinds.Of`: a node is read through `Of` before `Finish` and through its own methods after, and the phase can't be seen at the call site
- Locality: `internal/rows/pins.go:55` `Pins.pin`: the loop stops at nearestPinned and moves `r` only when the parent isn't the stop, which is subtle

Mid A, hardest first:

- Self-sufficiency: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: understood only after reading the README's name-refusal list and the path walker in pathwalk.go
- Locality: `internal/engine/tree/pick.go:86` `PlacedRead`: aligns a fresh read's key with a named read's through slicing that exists only to avoid a heap allocation
- Locality: `internal/engine/render/pick.go:38` `namedPick`: the memo, the entered frames and a table row's pins change across reads, so a reader holds a four-step lifecycle while tracing readPath, draw and renderAt
- Shape: `internal/engine/fence/names/refusetwicedrawn.go:32` `readTwiceApart`: a three-way predicate whose `endsOnShared` line relies on operator precedence and a domain fact
- Self-sufficiency: `internal/engine/lazy.go:133` `batch.load`: a fresh LoadFinds per lazy load is safe, and no comment says why
- Self-sufficiency: `internal/engine/render/render.go:150` `readSibling`: clearing the pick is what makes every `{…}` draw afresh, and nothing nearby says so
- Shape: `internal/engine/tree/name.go:136` `NameScope.Kind`: infers repeat, category or choice item from the owner's shape, and the same rule sits in `opensScope` at `internal/engine/load/name.go:54` with no comment linking the two
- Locality: `internal/engine/load/path.go:132` `walkEvery`: a full-slice expression keeps each variant's append from overwriting, commented at the line

Maintainability senior, hardest first:

- Locality: `internal/engine/tree/pick.go:86` `PlacedRead`: two level-numbering schemes, `atLen` for the allocation gate and a one-level special case in Key, shared by render and the name fence
- Locality: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: a worklist across categories ANDed with three conditions, and its exclusion is written as a double negative
- Locality: `internal/engine/render/pick.go:38` `namedPick`: three caches behind pointers inside frames fill lazily while rendering, so what a frame holds at any moment costs a lot to know
- Shape: `internal/engine/fence/names/route.go:87` `drawsDownTo`: uses an index into the levels as a step count although the doc on `route` says no rule indexes levels
- Locality: `internal/engine/render/env.go:27` `renderEnv`: the by-value rule is enforced only by a comment and a distant allocation gate
- Self-sufficiency: `internal/engine/render/render.go:150` `readSibling`: setting the pick to nil would read as a bug without its comment
- Locality: `internal/engine/load/path.go:132` `walkEvery`: slice-capacity clipping for the same allocation pressure as in renderEnv
- Shape: `internal/engine/tree/name.go:136` `NameScope.Kind`: the order of its checks is load-bearing, and nothing says so

Inherited architect, would restructure first:

- Locality: `internal/engine/tree/pick.go:20` `PickKey`: pick semantics, which reads share a draw, are split between tree and render
- Locality: `internal/engine/render/pick.go:157` `readPath`: the pick's memo and frames sit apart from the keys in tree/pick.go
- Locality: `internal/engine/tree/loadfinds.go:52` `LoadFinds.Of`: a node is half built until Finish, and a new pass that writes finds widens that window
- Shape: `internal/engine/load/path.go:132` `walkEvery`: every file in load is one cell of a phase-by-feature matrix, and the tree, render and fence files of the same stem are needed to read it
- Shape: `internal/engine/fence/names/rules.go:54` `nameRules`: five ordered rules that must mirror the README's refused list, so every name feature adds a rule and a README line
- Shape: `render.go:13` `Fake`: the root file is named render but holds only Fake, beside the engine's render package
- Shape: `internal/rows/pins.go:55` `Pins.pin`: a pin set is `rows.Pins` here and `tree.PinSet` in render, and an inline array of eight is sized to the data's depth
- Self-sufficiency: `internal/engine/render/render.go:30` `render`: a child reached other than through a Rendered method of tree/renderedge.go is missed by the fences, and the rule is kept by memory

## 2026-11-21T12:04:58Z, PR #490 at 5b9c2a14, against 33b7fa80

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | same | better |
| Inherited architect | better | better | better | same | better |

Mid A, decided by:

- Navigation, Locality, Overall: `internal/shipped/shipped.go:1` package `shipped`: the code that writes the manifests, the listing and the pins sits in a package named for it and returns bytes one command writes, where the base's root tests wrote files under an environment variable
- Locality: `compose.yaml:31` `repin`: a service says what runs, where the base passed `REPIN` to every Go service
- Locality: `internal/shipped/listing.go:98` `Data.Listing`: takes the kinds bytes and a state factory and returns one error, where the base overwrote a shared generator's state and flipped flags on shared rows
- Shape: `internal/engine/index.go:38` `DrawnFrom`: finds a path's category with the engine's own walk, not by string surgery over index lines; it sits in a file named `index.go`, and `lastTable` in `internal/engine/load/path.go:63` holds the last variant's table after a choice
- Shape: `internal/shipped/shape.go:34` `shapeFacts.walk`: recursive closures are now named units, one file per generated output
- Navigation, Shape: `cli/build.go:17` `isFejkdataItself`: the version and docs-URL code has a file named for it, and help asks the build's module rather than the executable's name

Inherited architect, decided by:

- Navigation, Locality, Overall: `internal/shipped/shipped.go:1` package `shipped`: a stale manifest or a wrong listing row leads to one package whose functions return bytes, where the base kept the logic in tests that wrote files under `REGENERATE=1`
- Locality: `data/modules.go:31` `go:generate`: runs one command, where the base ran tests under an env var
- Locality: `internal/shipped/listing.go:98` `Data.Listing`: takes the kinds bytes and a state factory, where the base read the file itself and mutated a shared generator and row flags
- Navigation, Shape: `cli/build.go:17` `isFejkdataItself`: build-info code has a file named for it, and help picks its lead by the build's module, not a renamable binary name
- Shape: `internal/engine/index.go:38` `DrawnFrom`: walks the path the way the engine does, where the base guessed the category from string prefixes; the highest reading cost left is `internal/shipped/listing.go:130` `rowOf`, a three-tier fallback that cuts the path at its last dot

## 2026-11-27T19:34:08Z, item-359 at 347eee72

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6 | 6 | 6 |
| Mid A | 7 | 5.5 | 6.5 | 6.5 | 6.5 |
| Maintainability senior | 7 | 5.5 | 6.5 | 6.5 | 6 |
| Inherited architect | 7 | 6 | 6 | 7 | 6.5 |
| Mean | 7.00 | 5.63 | 6.25 | 6.50 | 6.25 |

Junior A, hardest first:

- Locality, Overall: `internal/engine/tree/pick.go:123` `LandsInPick`: load and render must agree on one key, with nothing in the types tying the callers together
- Locality, Overall: `internal/engine/render/path.go:64` `drawAcrossTables`: a two-state walk with pins replaced partway through
- Shape: `internal/engine/load/name.go:113` `readAnswerer.answer`: scope, shadowing and out-of-sight rules split across three helpers, with no comment on the whole
- Shape: `run.go:325` `runPlan.generator`: builds a stand-in data tree by hand and reseeds by a name hash
- Locality: `internal/engine/tree/loadfinds.go:53` `LoadFinds.Of`: which accessor is legal depends on the load phase
- Self-sufficiency: `internal/engine/fence/names/rules.go:53` `nameRules`: the reasons sit in docs/decisions.md and the README, not beside the code

Mid A, hardest first:

- Locality, Overall: `internal/engine/fence/names/refusefreshdraw.go:104` `rendersField`: three conditions and a worklist across categories on top of `PickKey` semantics defined elsewhere
- Locality, Overall: `internal/engine/tree/pick.go:86` `PlacedRead`: the `atLen` encoding follows an allocation gate rather than the concept
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: pin state traced through three files
- Self-sufficiency: `internal/grammar/where.go:59` `cutWord`: hand-written scanning with positional rules, and the README is the only spec
- Shape: `run.go:325` `runPlan.generator`: the stand-in trick is not explained in `FakeRun`'s doc

Maintainability senior, hardest first:

- Locality, Overall: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: the `rendersField` exception stayed opaque
- Locality, Overall: `internal/engine/tree/pick.go:86` `PlacedRead`: fence and render must agree on its key layout, and a mismatch would not crash
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: the comments say what happens, not why two states are needed
- Locality: `internal/engine/tree/renderedge.go:9`: rendering a child outside the `Rendered*` methods silently skips the checks, and `render/render.go:32` doesn't repeat it
- Shape: `run.go:149` `readNeeds`: a stringly typed map of template names and `/run.x` paths

Inherited architect, would restructure first:

- Locality, Overall: `internal/engine/tree/pick.go:123` `LandsInPick`: the one-pick invariant is split across load, render and fence/names
- Locality: `internal/engine/render/pick.go:38` `namedPick`: tuned to the allocation gates in `render/env.go:27`
- Shape: `internal/engine/fence/fence.go:32` `Check`: proof, prove, refuse and check name one family of verbs
- Shape: `render.go:13` `Generator.Fake`: the engine's twin is `internal/engine/draw.go:19`, under another file name

## 2026-11-27T19:39:09Z, item-359 rerun at 347eee72

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 6 | 6.5 | 6.5 | 6.5 |
| Mid A | 7 | 6 | 7 | 6.5 | 6.5 |
| Maintainability senior | 7.5 | 5.5 | 7 | 6 | 6.5 |
| Inherited architect | 7 | 6 | 6 | 7 | 6.5 |
| Mean | 7.13 | 5.88 | 6.63 | 6.50 | 6.50 |

Junior A, hardest first:

- Locality, Overall: `internal/engine/tree/pick.go:86` `PlacedRead`: three ideas at once, and `atLen` exists only to avoid a heap escape
- Locality, Overall: `internal/engine/render/pick.go:109` `framesFrom`: frames, the memo and `steppedDown` interact, and which frames are entered stayed half-opaque
- Locality: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: the mechanics need four or five files open
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: inside and climbed states traced against the pins
- Self-sufficiency: `internal/engine/fence/names/rules.go:54` `nameRules`: the reasons sit in docs/decisions.md and the README's names section
- Shape: `run.go:149` `readNeeds`: template names and `/run.x` strings share one key space

Mid A, hardest first:

- Locality, Overall: `internal/engine/tree/pick.go:123` `LandsInPick`: render and the name fence must agree on it, and a wrong change fails silently
- Locality, Overall: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: re-derives render's behaviour on the fence side
- Locality: `internal/engine/render/pick.go:157` `readPath`: frames, the `entered` map and the memo keys change what a later read sees
- Locality: `run.go:325` `runPlan.generator`: slices the TSV header by its first newline and stubs other categories, and nothing says so where it is built
- Locality: `internal/engine/tree/loadfinds.go:53` `Of`: every load function carries which phase it is in

Maintainability senior, hardest first:

- Locality, Overall: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: the `rendersField` exception is only correct relative to code two packages away
- Locality, Overall: `internal/engine/tree/pick.go:67` `PlacedRead`: two key systems, with the allocation trick stacked on the semantics
- Locality: `internal/engine/render/pick.go:94` `scopeAround`: two files open to know which `renderEnv` fields stay valid across by-value copies
- Locality: `internal/engine/tree/renderedge.go:9` `RenderEdges`: its tie to `render/render.go:30` is stated only in comments
- Self-sufficiency: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: states that a read addressing a level addresses every level above, and nothing shows where that holds

Inherited architect, would restructure first:

- Locality, Overall: `internal/engine/render/pick.go:157` `namedPick.readPath`: render's pick handling can't change without holding `fence/names` and `tree/pick.go` too
- Locality, Overall: `internal/engine/fence/names/route.go:43` `route.placedAt`: the fence re-walks paths by its own logic, so a new way of reading through a name must be taught to render and the fence separately
- Shape: `run.go:83` `planRun`: a full run planner at the root, where the API files are otherwise thin
- Shape: `internal/engine/tree/table.go:29` `RowsTable`: the pin set and the table each have two names
- Navigation: `internal/engine/doc.go:5` vocabulary: one token kind spans five packages and only load has a file index

## 2026-11-28T14:43:50Z, PR #554 at 722762ad, against ca5a99fc

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | better | better |
| Inherited architect | better | same | better | better | better |

Mid A, decided by:

- Shape, Self-sufficiency, Overall: `Dockerfile:90` `npm-package-lowest`: the older stage's name and comment said it ran the lowest Node, but it ran the latest; now it runs `node:22.3.0-slim`
- Locality, Self-sufficiency: `Dockerfile:95` `npm-package-lowest`: the stage reads the engines minimum from package.json and fails naming both versions, so the link is enforced beside the code
- Locality, Self-sufficiency: `renovate.json:142` `node` packageRule: its description says why the lowest-Node image stays pinned, at the cost of a third place to touch
- Navigation: `README.md:62` "Where each task starts": a one-hop route from a task to its section
- Self-sufficiency: `README.md:1932` "Versioning": the npm package row and scope sentence say what is a major for the package

Inherited architect, decided by:

- Shape, Self-sufficiency: `Dockerfile:90` `npm-package-lowest`: the older stage's name and comment were false; the newer stage runs Node 22.3.0 and checks it against engines
- Shape, Self-sufficiency: `Dockerfile:96` `npm-package-lowest`: the sed matches only a single-line engines minimum, so a range fails loudly with a confusing message
- Navigation: `README.md:62` "Where each task starts": a new index from an intent to a README section, a small gain
- Self-sufficiency: `renovate.json:142` `node` packageRule: the description names the stage and engines, but a pin by `enabled: false` with `matchCurrentValue` needs Renovate knowledge
- Self-sufficiency: `README.md:1932` "Versioning": the npm package row says what counts as a major

## 2026-11-28T14:49:04Z, PR #554 at 722762ad

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 7.5 | 6.5 | 7 | 7 | 7 |
| Maintainability senior | 7.5 | 6 | 7 | 6.5 | 6.5 |
| Inherited architect | 7 | 5.5 | 6 | 7 | 6.5 |
| Mean | 7.25 | 5.88 | 6.63 | 6.63 | 6.50 |

Junior A, hardest first:

- Locality, Overall: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: three conditions leaning on pick levels and routes defined in other files, with the reasons in the decision log
- Locality, Overall: `internal/engine/tree/pick.go:86` `PlacedRead`: the `atLen` allocation trick is mixed into the pick semantics that render and the fence share
- Locality: `internal/engine/render/pick.go:157` `readPath`: frames, a memo and pins, changed through by-value copies of the render environment
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: a two-state walk whose state a nil `keptDraws` switches
- Shape: `run.go:325` `runPlan.generator`: builds synthetic files and reseeds by a name hash, and its fixpoint is unexplained
- Self-sufficiency: `internal/engine/fence/names/refusekeptandfreshfield.go:40` `refuseKeptAndFreshField`: the rule only makes sense with the whole pick model in your head, and its place in the rule order is contract

Mid A, hardest first:

- Locality, Overall: `internal/engine/tree/pick.go:123` `LandsInPick`: render and the name fence both depend on it, and the safety argument lives in another package
- Locality, Overall: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: four files open to follow one rule, and a worklist across categories
- Locality: `internal/engine/render/pick.go:38` `namedPick`: shared maps changed through a by-value environment
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: an inside and climbed state machine over pins
- Locality: `internal/engine/load/table.go:227` `routeThrough`: when a path draws a row is spread over five small functions
- Locality: `internal/engine/load/resolve.go:77` `CompileTemplates`: five stages whose order only runtime panics enforce
- Shape: `internal/engine/load/node.go:57` `position`: where a datatype or null is allowed is never stated in one place
- Shape: `run.go:325` `runPlan.generator`: working by writing synthetic input files surprised the reader

Maintainability senior, hardest first:

- Locality, Overall: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: five concepts held at once, and it must agree with render's picks through one shared predicate
- Locality, Overall: `internal/engine/render/pick.go:38` `namedPick`: copying the environment doesn't isolate its shared picks
- Locality: `internal/engine/tree/pick.go:86` `PlacedRead`: byte-offset keys exist to avoid a heap escape, proven only in a test file
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: behaviour turns on a nil receiver
- Locality: `internal/engine/render/render.go:30` `render`: a child must come through a `Rendered*` method, enforced only by a comment
- Shape: `internal/proven/proven.go:19` `Facts`: the zero value is the strongest claim
- Self-sufficiency: `internal/grammar/where.go:59` `cutWord`: hand-written keyword scanning with a hidden rule
- Self-sufficiency: `run.go:325` `runPlan.generator`: what a template sees depends on files the function invents

Inherited architect, would restructure first:

- Locality, Overall: `internal/engine/render/pick.go:157` `readPath`: one pick is spread over render, tree and the name fence
- Locality, Overall: `internal/engine/render/render.go:30` `render`: the `Rendered*` invariant is a convention nothing enforces
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: pins and kept draws name one idea twice
- Shape: `internal/engine/tree/table.go:29` `RowsTable`: `tree.Table` and `rows.Table` collide, and the aliases work around it
- Shape: `internal/engine/doc.go:5` vocabulary: the phase-by-stem matrix of about 70 files has no feature index
- Shape: `run.go:325` `runPlan.generator`: real run planning at the root, where the API is meant to be a facade
- Self-sufficiency: `internal/engine/draw.go:19` `Fake`: the file holds entry points, not the drawing

## 2026-11-28T14:54:09Z, PR #554 rerun at 722762ad

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6.5 | 7 | 7 | 7 |
| Mid A | 7.5 | 6.5 | 7 | 7 | 7 |
| Maintainability senior | 7.5 | 6.5 | 7 | 7 | 7 |
| Inherited architect | 7.5 | 6.5 | 6.5 | 7.5 | 7 |
| Mean | 7.50 | 6.50 | 6.88 | 7.13 | 7.00 |

Junior A, hardest first:

- Locality, Overall: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: three predicates over levels, routes and picks defined in other files, applied across categories
- Locality, Overall: `internal/engine/tree/pick.go:86` `PlacedRead`: the `atLen` allocation trick sits inside the pick semantics that render and the fence share
- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: three exits that depend on the walk's level kind and on what a read addresses
- Locality: `internal/engine/render/pick.go:157` `readPath`: frames, a memo and pins passed through by-value copies of the render environment
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: a two-state walk whose state a nil `keptDraws` switches
- Shape: `run.go:325` `runPlan.generator`: replaces every category with an unmet need by an empty format, explained tersely

Mid A, hardest first:

- Locality, Overall: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: it holds the route walk, fresh against kept draws and whether two levels can differ
- Locality, Overall: `internal/engine/tree/pick.go:86` `PlacedRead`: render and the fences share it, and heap-escape constraints mix into its comment
- Locality: `internal/engine/fence/names/refusekeptandfreshfield.go:72` `readsFieldApart`: the same kept-against-fresh distinction as another rule, with the rule order as a hidden contract
- Locality: `internal/engine/render/pick.go:109` `namedPick.framesFrom`: which frames and pick are live at a point is state tracked by hand
- Shape: `internal/grammar/where.go:59` `cutWord`: a hand-written word cutter with rules for quoted text and `as`

Maintainability senior, hardest first:

- Locality, Overall: `internal/engine/tree/pick.go:86` `PlacedRead`: it decides what a pick keeps at render and what the fence proves at load, under an allocation constraint
- Locality, Overall: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: a claim that a read addresses every level above it is stated but enforced nowhere nearby
- Locality: `internal/engine/render/pick.go:38` `namedPick`: a memo, pins, entered frames and drawn values changed through copies
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: behaviour turns on a nil receiver
- Shape: `run.go:149` `readNeeds`: a fixed-point planner at the root, where the package is meant to be the API
- Self-sufficiency: `internal/engine/tree/loadfinds.go:12` `LoadFinds`: order dependence between a load and its node, enforced by panics

Inherited architect, would restructure first:

- Locality, Overall: `internal/engine/render/render.go:30` `render`: a child must come through a `Rendered*` method, enforced only by a comment
- Locality, Overall: `internal/engine/render/pick.go:157` `readPath`: one pick is spread over render, tree and the name fence
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: frame and pin state held in the environment by hand
- Shape: `run.go:83` `planRun`: a real planner in the public package
- Shape: `internal/engine/load/node.go:65` `place`: the name means a different thing in the fence's route walk
- Shape: `npm-package/wasm/records.go:147` `recordPath`: the lone-reference rule is written twice, in the CLI and the bridge
- Self-sufficiency: `internal/engine/doc.go:5` vocabulary: the invented words are defined only here

## 2026-11-28T17:37:49Z, PR #555 at a5ce57bd, against d63f02b9

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | better | better |
| Inherited architect | better | better | better | same | better |

Mid A, decided by:

- Locality, Shape: `npm-package/wasm/records.go:68` `drawRecords`: calls the CLI's parsers and `cli.RecordDrawer`, where the base kept its own copies of them
- Navigation, Self-sufficiency: `cli/report.go:12` `Stage` and `Outcome`: a wrong exit code or kind leads to one documented type and `failure`, where the base printed and returned a bare int
- Locality: `npm-package/wasm/main.go:94` `renderKind`: switches on the stage, where the base validated the arguments again and recompiled to guess why the CLI failed
- Locality: `npm-package/index.js:117` `render`: goes through `answer` as the other calls do, where the base cut the advice off stderr with a regexp
- Locality, Shape: `data/modules.go:36` `shipped`: one table gives namespace, files and `Modules`, where the base kept a second list in the bridge
- Shape: `cli/flags.go:62` `ParseSeed`: `--emit` and `--repeat` share one count parser and one message
- Shape: `cli/cli.go:201` `Execute`: its name tells it from `run`, where the base's `Run` differed by case alone

Inherited architect, decided by:

- Locality, Navigation, Overall: `npm-package/wasm/main.go:84` `stageKinds`: the npm error kind is read from the stage the CLI reports, where the base guessed it by validating the flags again and recompiling
- Locality, Overall: `cli/records.go:80` `RecordDrawer`: one copy of the lone-reference rule and of the flag parsers, where the base's bridge kept a hand copy of each
- Navigation, Shape: `cli/report.go:13` `Stage`: a failed run is a value with a named stage, exit code and separate advice
- Shape, Locality: `data/modules.go:36` `shipped`: one table, where a new locale had to be added to a second map by hand
- Locality: `cli/report.go:73` `failure`: the hardest place in the newer version, since the stage is rebuilt from wrapper types set elsewhere and a draw error under `--emit` lands in the output stage
- Locality: `python-package/fejkdata/__init__.py:12` `_SHELL_ADVICE`: repeats the CLI's two advice strings with no pointer to them
- Shape: `release-tooling/python_wheels.py:76` `notice_files`: its docstring says every release channel carries the list, and only the wheels read it
- Shape: `internal/engine/entry.go:19` `Fake`: the file's name matches the package doc's "entry point"

## 2026-11-28T22:07:34Z, PR #557 at 70dc8bbb

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6 | 7 | 6.5 | 6.5 |
| Mid A | 7.5 | 6 | 7 | 7 | 6.5 |
| Maintainability senior | 7 | 6 | 6.5 | 6 | 6.5 |
| Inherited architect | 7 | 6.5 | 6.5 | 7 | 7 |
| Mean | 7.25 | 6.13 | 6.75 | 6.63 | 6.63 |

Junior A, hardest first:

- Locality, Overall: `internal/engine/tree/pick.go:211` `PlacedRead`: a fresh read and a named read build keys that must line up level by level, and `atLen` exists only to keep the key off the heap
- Locality: `internal/engine/render/pick.go:109` `namedPick.framesFrom`: how frames open per entered scope is spread over two files
- Locality: `internal/engine/render/path.go:258` `drawAcrossTables`: a two-state walk tracked together with the pins that carry down to child tables
- Locality, Self-sufficiency: `run.go:325` `runPlan.generator`: stubs every category whose needs differ with an empty format, with no comment, and slices the table text on an unstated precondition
- Locality: `run.go:149` `readNeeds`: a fixpoint whose output feeds three later consumers
- Shape: `internal/engine/load/table.go:227` `routeThrough`: four interacting flags decide whether a linked table draws a row
- Locality: `internal/engine/lazy.go:107` `loadReached`: the root tree grows under the generator's lock, reachable from a read path
- Locality: `internal/engine/tree/loadfinds.go:250` `LoadFinds.Of`: whether a call is legal depends on the pipeline pass

Mid A, hardest first:

- Locality, Overall: `internal/engine/tree/pick.go:67` `PlacedRead`: two key systems lined up by a prefix, in a shape an escape-analysis constraint sets
- Locality, Overall: `internal/engine/render/pick.go:109` `namedPick.framesFrom`: a read caches frames out of sight, so two reads agree by which runs first
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: a nil `keptDraws` receiver changes the semantics with no sign at the call site
- Shape: `run.go:325` `runPlan.generator`: a build step disguised as a file system, with `needs` mixing template names and `/run.x` strings
- Locality: `internal/engine/tree/loadfinds.go:53` `LoadFinds.Of`: legal only in some stages, whose order another package's doc gives
- Shape: `internal/engine/load/node.go:57` `position`: near-synonym `place*` names each change how a bare scalar compiles
- Locality: `internal/engine/load/read.go:121` `compileNamedRead`: three branches tied to the pick keys of another package
- Self-sufficiency: `internal/rows/pins.go:52` `Pins.pin`: when two pins clash across linked tables needs the README beside it

Maintainability senior, hardest first:

- Self-sufficiency, Overall: `internal/engine/fence/names/refusekeptandfreshfield.go:40` `refuseKeptAndFreshField`: five ideas held at once, and the hazard the rule prevents is only in the README
- Locality: `internal/engine/render/pick.go:109` `namedPick.framesFrom`: memoizes into `entered` as a side effect of a read
- Locality, Overall: `run.go:325` `runPlan.generator`: relies on `dryLoad`'s fill order of `tables`, and writes stubs for a reason given nowhere
- Self-sufficiency: `internal/grammar/where.go:59` `cutWord`: a hand-written scanner with no grammar beside it
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: pins carried across table boundaries, and one guard in `Pins.pin` decides whether a row climbs
- Locality: `internal/engine/tree/loadfinds.go:53` `LoadFinds.Of`: order dependence across every load stage
- Locality: `internal/engine/lazy.go:48` `callerPath`: loads a category as a side effect of parsing a path
- Shape: `record.go:86` `csvField`: re-implements encoding/csv's quoting rule, which the CLI asks encoding/csv itself
- Shape: `recordwriter.go:144` `RecordWriter.before`: reads like a query, and sets `headed` through `firstHeader`

Inherited architect, would restructure first:

- Locality, Overall: `internal/engine/render/pick.go:157` `readPath`: render and the name fence must agree on what a pick keeps, and only part of that is shared code
- Locality: `internal/engine/tree/pick.go:123` `LandsInPick`: the one shared predicate, while the route walks mirror render's frames without one
- Locality: `internal/engine/lazy.go:107` `loadReached`: lazy loading grows the shared tree
- Shape: `internal/engine/tree/table.go:30` `RowsTable`: three table types to keep apart
- Shape: `run.go:17` `Emit`: `Template` holds a category path, one of three meanings of template
- Navigation: `README.md:2184` "Layout": the root's 50 test files bury the nine library files
- Self-sufficiency: `data/geo/SE/street.json:1` `parent`: street and postal code are siblings under locality, which only a decision title and `geo.md` say

## 2026-11-28T22:14:33Z, PR #557 rerun at 70dc8bbb

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6 | 6 |
| Mid A | 8 | 6.5 | 7 | 7.5 | 7 |
| Maintainability senior | 7 | 6 | 6.5 | 6.5 | 6.5 |
| Inherited architect | 7 | 6 | 6.5 | 7 | 6.5 |
| Mean | 7.25 | 6.00 | 6.63 | 6.75 | 6.50 |

Junior A, hardest first:

- Locality, Self-sufficiency, Shape: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: a level walk that needs helpers from three other files, and its reason sits behind a decision anchor
- Self-sufficiency, Locality: `internal/engine/tree/pick.go:86` `PlacedRead`: the meaning is fused with a heap-escape trick and needs about six terms at once
- Locality: `internal/engine/render/pick.go:38` `namedPick`: memo and frames change across reads and are entered lazily, so a read depends on the reads before it
- Locality, Shape: `run.go:325` `runPlan.generator`: blanks other categories, slices the table text on `dryLoad`'s order, and keeps two kinds of key in one map
- Locality: `internal/engine/lazy.go:107` `loadReached`: a queued batch load that changes the shared tree and puts entries back on failure
- Locality, Self-sufficiency: `internal/engine/render/render.go:32` `render`: children must go through `tree/renderedge.go`'s methods or the fences miss them, a rule no compiler holds
- Locality: `internal/engine/tree/loadfinds.go:12` `LoadFinds`: two-phase state that panics when read in the wrong phase
- Locality, Self-sufficiency: `struct.go:206` `structFields.embed`: checks after gathering by comparing counts, and `setText` panics on a proof made in `engine.LoadStruct`

Mid A, hardest first:

- Locality, Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: three conditions held at once over references reached across categories
- Shape, Self-sufficiency: `internal/engine/tree/pick.go:86` `PlacedRead`: lines up fresh-read and named-read keys, with `atLen` hiding the template key
- Locality, Navigation: `internal/engine/render/pick.go:109` `namedPick.framesFrom`: lazily made, shared frames with a lifetime rule the reader holds in mind
- Shape, Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: a two-state walk whose nil `keptDraws` receiver branches
- Shape: `internal/engine/load/table.go:227` `routeThrough`: four interacting flags decide draw, row and step up
- Locality: `internal/engine/tree/loadfinds.go:53` `LoadFinds.Of`: the same fact lives in two places by load phase
- Locality: `internal/engine/render/env.go:27` `renderEnv`: value semantics tied to the allocation gate in `perf_test.go`
- Shape: `internal/grammar/where.go:59` `cutWord`: a hand-written clause scan with quote and selector state

Maintainability senior, hardest first:

- Shape, Locality: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: a three-condition rule over a worklist crossing categories, which must match what render draws
- Shape, Self-sufficiency: `internal/engine/tree/pick.go:86` `PlacedRead`: the template key is the first `atLen` bytes of `first`, for a gate that lives in a test
- Locality: `internal/engine/render/pick.go:157` `namedPick.readPath`: frames, memo and pins meet, and the frames used depend on `BindsField`
- Shape, Locality, Self-sufficiency: `run.go:325` `runPlan.generator`: stub categories overwrite real paths, and an unguarded `strings.Index` relies on `dryLoad`'s order
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: an inside or climbed state machine with a nil receiver meaning fresh
- Locality: `internal/rows/pins.go:55` `Pins.pin`: checks nothing, so every caller must ask `clash` first
- Self-sufficiency: `internal/engine/load/node.go:91` `position.fieldPosition`: places crossed with `typedByGo` decide null and datatype handling, and the why is in the README
- Locality: `recordwriter.go:167` `RecordWriter.WriteHeader`: header, lines and `headed` state shared with `before` and `ending`

Inherited architect, would restructure first:

- Locality, Shape: `internal/engine/tree/pick.go:123` `LandsInPick`: the one string-keyed rule both render and the fence depend on
- Locality, Navigation: `internal/engine/render/pick.go:157` `namedPick.readPath`: swaps to another category's frames, the path of the 3am question
- Locality: `internal/engine/render/pick.go:109` `namedPick.framesFrom`: a lazily built frame cache per pick
- Locality, Self-sufficiency: `internal/engine/render/path.go:64` `drawAcrossTables`: a two-state walk with `pinsBelow`
- Locality, Shape: `internal/rows/pins.go:55` `Pins.pin`: trusts callers to ask `clash` first, in a package named for TSV rows
- Locality: `internal/engine/fence/names/rules.go:54` `nameRules`: re-simulates render's walk through `route.go`, so two walks must agree
- Navigation, Self-sufficiency: `data-import/geo-se.py:254` `streets`: the likely home of the 3am symptom, with its reason in the decision log
- Locality, Shape: `run.go:293` `runPlan.dryLoad`: reloads the data per template and renders parents twice, relying on the seed to agree
- Locality, Self-sufficiency: `internal/engine/render/render.go:32` `render`: its switch must mirror `tree/renderedge.go` by convention
- Locality, Self-sufficiency: `internal/engine/render/env.go:27` `renderEnv`: shaped by the allocation gate
- Shape: `run.go:18` `Emit`: `Template` is one of four meanings of template
- Shape, Locality: `cli/emit.go:52` `checkEmitFormat`: spells out the format list that `formatNames` derives
- Navigation, Shape: `internal/engine/lazy.go:48` `callerPath`: every `Fake` call's entry, filed under lazy

## 2026-11-29T01:23:53Z, PR #558 at 3792987c, against c7ec944e

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | better | better |
| Inherited architect | better | better | better | better | better |

Mid A, decided by:

- Navigation, Shape, Self-sufficiency, Overall: `internal/runplan/runplan.go:254` `Plan.Files`: a run's planning sits in one package the README's Layout lists, and its doc says why an empty category stands in
- Shape: `internal/runplan/runplan.go:29` `Plan`: `rows` and `unnamed` hold different things, where one `needs` set was told apart by a leading `/`
- Locality: `recordwriter.go:122` `writerState`: one state replaces two bools and a line count, and `firstHeader` no longer sets a flag
- Shape: `internal/engine/entry.go:40` `loadCallerPath`: its name says that it loads, and parsing is `parseCallerPath`
- Locality: `struct.go:209` `structFields.embed`: reads a returned `gathered`, where it compared the lengths of shared state before and after the walk
- Locality: `cli/cli.go:142` `system`: file creation and the file check come in as `create` and `isFile`
- Self-sufficiency: `internal/runplan/runplan.go:287` `Seed`: its doc says seeded output depends on this exact mix
- Shape: `internal/engine/references.go:33` `spelledReads`: one walk over a template's references, where there were two

Inherited architect, decided by:

- Locality, Shape: `internal/runplan/runplan.go:29` `Plan`: two maps replace the one `needs` map whose kinds three functions told apart by a leading `/`
- Locality, Shape, Navigation: `internal/runplan/runplan.go:254` `Plan.Files`: the old `generator` did four jobs; `run.go` now only orchestrates, and a refusal leads to one small package
- Self-sufficiency: `internal/runplan/runplan.go:248` `Plan.Files`: the doc gives the reason for the empty category, and a table without a header panics with a named invariant
- Locality: `recordwriter.go:122` `writerState`: one explicit state, where `firstHeader` flipped a hidden flag
- Locality: `struct.go:209` `structFields.embed`: `gathered` is returned, not inferred from shared state
- Shape, Navigation: `internal/engine/entry.go:40` `loadCallerPath`: sits beside the entry points under a name that says it loads
- Locality: `internal/engine/references.go:33` `spelledReads`: one walk over reference spellings, where there were two
- Self-sufficiency, Locality: `cli/flags.go:236` `checkNullText`: it and `csvField` each name the other side of the rule they share
- Self-sufficiency: `internal/engine/doc.go:10` vocabulary: says what a run's template is
- Locality: `cli/cli.go:142` `system`: disk access enters through one struct

## 2026-12-02T11:38:52Z, PR #587 at b1a57cdd, against 90a9631e

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | worse | better | same | same |
| Inherited architect | better | worse | same | same | worse |
| Maintainability senior | same | worse | same | same | same |
| Junior A | better | same | same | same | better |

Mid A, decided by:

- Locality: `internal/engine/load/pickslots.go:46` `pickWalk.render`: render now trusts a placement that a second load-time walk made by copying render's traversal, so a change to how render walks a pick needs a matching change in load.
- Shape: `internal/engine/tree/pick.go:82` `PlacedRead`: plain `at` and `levels` fields and a slice indexed by slot replace the older key trick and a map copied in and out.
- Navigation, Shape: `data-import/geo.py:1` module docstring: the people, address and tally helpers sit in three small modules, each with a one-line docstring.
- Navigation: `internal/engine/fence/idoperand.go:24` `valueProof.proveIDCalls`: a load error on an id call leads to one entry point and to a file named for each proof.
- Locality: `internal/builtinfunc/isikukood.go:19` `isikukoodPrep`: the sex digit is trusted to a proof in another package, while the date check still returns "", and only a comment elsewhere says why.
- Shape: `internal/engine/fence/iddate.go:15` `dateProof`: it repeats the walk of `digitProof` and `shapeProof`, and a `completed` flag makes two proofs of one body.

Inherited architect, decided by:

- Locality, Overall: `internal/engine/load/pickslots.go:9` `placeFreshReads`: three walks of what a pick renders must agree now, the names fence's routes, this load walk and render, where there were two before.
- Locality, Overall: `internal/engine/tree/pickslots.go:68` `PickSlots.Placed`: a site that the load walk misses returns kept=false with no error, so render draws afresh while the names fence believes the read is kept.
- Locality: `internal/engine/tree/read.go:15` `Read.levels`: a read carries two parallel indexes of one level, which must stay in step, and `internal/engine/render/record.go:30` `wholeSlots` hard-codes slot 0.
- Locality: `internal/engine/fence/iddate.go:15` `dateProof`: one `completed` flag switches what it proves, and it overlaps `internal/engine/load/adddays.go:23` `dateLayout`.
- Locality: `internal/engine/fence/iddigits.go:13` `digitProof`: four proofs each carry their own walk, and a new node kind needs adding to all four.
- Navigation: `data-import/geo.py:1` module docstring: it names the three smaller modules, so the address template is found by file name.
- Navigation: `internal/engine/fence/idcompleted.go:14` `checkIDCompleted`: each id proof sits in a file named for what it proves, and each error names its fix.

Maintainability senior, decided by:

- Locality: `internal/engine/load/pickslots.go:46` `pickWalk.render`: the load works out ahead what render used to decide at the read, so a change to render's walk needs a matching change here, and a drift gives no error.
- Locality: `internal/engine/render/record.go:30` `wholeSlots`: slot 0 is right only because `tree.NewPickSlots` gives the key "" that slot, a convention across two packages.
- Locality: `internal/engine/fence/idcompleted.go:18` `checkIDCompleted`: one `seen` map goes through three proofs, which each delete their own entries, and the builtins now panic where the fence must have run.
- Locality: `internal/engine/tree/pick.go:82` `PlacedRead`: plain data replaces the older key trick, a gain smaller than the cost of the extra load-side walk.

Junior A, decided by:

- Navigation, Overall: `data-import/geo.py:1` module docstring: it sends a reader to `geo_people.py`, `geo_address.py` and `geo_counted.py`, each named for what it holds, so a wrong address weight leads to `geo_address.address_json` without a scroll through one 18 KB module.
- Navigation: `internal/engine/fence/idoperand.go:24` `proveIDCalls`: a load error on an id call leads to one fence entry point and to a file named for each proof.

## 2026-12-02T12:39:17Z, PR #588 at b15a08d6, against b9420735

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | same | same | same | same |
| Inherited architect | same | same | same | same | same |

## 2026-12-03T13:51:16Z, PR #605 at 3e3eb75c, against 9c06f7f1

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | same | same | same |
| Inherited architect | same | better | same | same | same |

Mid A, decided by:

- Locality: `data-import/recalled_names.py:28` `ranked`: the ranking that `names-is.py` and `names-lt.py` each copied now lives once, beside `split` and `weighted`, and `names-hu.py` calls it too

Inherited architect, decided by:

- Locality: `data-import/recalled_names.py:28` `ranked`: the rule that weighs a published top list and then recalled names had two copies and has one, so changing it is one edit

## 2026-12-03T15:02:17Z, PR #605 at 447cffb6, against 9c06f7f1

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | same | same | same |
| Inherited architect | same | better | same | same | same |

Mid A, decided by:

- Locality: `data-import/recalled_names.py:28` `ranked`: the weighting that `names-is.py` and `names-lt.py` each copied lives once, and `names-hu.py` calls it too
- Locality: `data-import/greek_last_names.py:9` `feminine`: the Greek feminine endings are written once and `names-cy.py` and `names-gr.py` share them

Inherited architect, decided by:

- Locality: `data-import/recalled_names.py:28` `ranked`: the rule that weighs a published top list and then recalled names had two copies and has one, so changing it is one edit

## 2026-12-03T15:25:10Z, PR #605 at 06bf5ba8, against 9c06f7f1

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | same | same | same |
| Inherited architect | same | better | same | same | same |

Mid A, decided by:

- Locality: `data-import/recalled_names.py:28` `ranked`: the weighting that `names-is.py` and `names-lt.py` each copied lives once, and `names-hu.py` calls it too

Inherited architect, decided by:

- Locality: `data-import/recalled_names.py:28` `ranked`: the rule that weighs a published top list and then recalled names had two copies and has one, so changing it is one edit

## 2026-12-03T15:51:14Z, PR #605 at 62b464df, against 9c06f7f1

Ruling: same

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | same | same | same |
| Inherited architect | same | better | same | same | same |

Mid A, decided by:

- Locality: `data-import/recalled_names.py:28` `ranked`: the weighting that `names-is.py` and `names-lt.py` each copied lives once, and `names-hu.py` calls it too

Inherited architect, decided by:

- Locality: `data-import/recalled_names.py:28` `ranked`: the rule that weighs a published top list and then recalled names had two copies and has one, so changing it is one edit

## 2026-12-16T09:29:26Z, PR #678 at b3ad74c1

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6 | 6.5 | 6 |
| Mid A | 7 | 6 | 6.5 | 6.5 | 6.5 |
| Maintainability senior | 7 | 5.5 | 6 | 6 | 6 |
| Inherited architect | 7 | 6 | 6 | 6.5 | 6.5 |
| Mean | 7.00 | 5.75 | 6.13 | 6.38 | 6.25 |

Junior A, hardest first:

- Locality, Shape: `internal/engine/render/pick.go:13` `readUnder`: frames, scopes, picks, levels and slots to hold at once, and the load numbers the slots in another package
- Locality: `rowrun.go:94` `rowReader.redraw`: batches drawn ahead, predicted `{seq()}` counters and the unique redraw meet in one reader
- Locality, Shape: `internal/engine/fence/unique.go:109` `poolCount.count`: a value receiver whose `memo`, `inside` and `names` are shared and changed out of sight
- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: the exception in `rendersField` needs a worked example
- Locality: `run.go:303` `runOf.dryLoaded`: an error's class is decided by matching its text
- Shape: `cli/dataset.go:117` `invocation.datasetTemplate`: about ten `xxxSet` flags on copies that value receivers return
- Locality: `internal/engine/lazy.go:131` `loadReached`: the queue grows while it is processed, and `needs` mixes three kinds of entry
- Locality: `internal/drawstate/drawstate.go:93` `State.Rows`: shares the counters map with its parent, and `FixRow` changes a draw far away in `rows`

Mid A, hardest first:

- Locality: `internal/engine/tree/pick.go:82` `PlacedRead`: the pick-key rule holds only because the load's walk mirrors render's, across three packages
- Locality, Self-sufficiency: `internal/engine/fence/names/routewalk.go:51` `routeWalk.walk`: a third walk that must mirror render, and nothing at the place shows the rule set is complete
- Locality, Self-sufficiency: `rowrun.go:94` `rowReader.redraw`: concurrency, counter state and the uniqueness retry in about 150 lines, with the invariant spread over two packages
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: two states and pins carried down, over a `pin` that relies on a precondition in prose
- Locality: `internal/engine/lazy.go:131` `loadReached`: the queue grows while drained and `needs` over-approximates on purpose
- Shape: `cli/template.go:25` `template`: reassigns its own value receiver inside an if-init
- Shape, Locality: `run.go:303` `dryLoaded`: classifies an error by its text
- Shape: `internal/builtinfunc/builtinfunc.go:28` `builtin`: about twelve optional function fields define a builtin's behaviour

Maintainability senior, hardest first:

- Locality, Shape: `internal/engine/fence/unique.go:109` `poolCount.count`: passed by value with shared maps and a shared `*namesRead`, and its protocol with `recall` is split over two files
- Shape: `internal/engine/fence/unique.go:157` `descentOf`: steps back two at a time on an assumption about the steps that it never states
- Locality, Self-sufficiency: `rowrun.go:94` `rowReader.redraw`: `next`, `batch`, `ahead`, `stopped` and `before` interlock, and the counter model lives in `drawstate`
- Locality, Shape: `internal/drawstate/drawstate.go:93` `State.Rows`: returns a state that aliases the caller's counters map
- Locality, Self-sufficiency: `run.go:303` `runOf.dryLoaded`: depends on the wording of errors made elsewhere, which no comment there calls load-bearing
- Self-sufficiency: `internal/engine/render/pick.go:11` `readUnder`: needs the glossary in `internal/engine/doc.go` open beside it
- Shape: `internal/engine/render/path.go:64` `drawAcrossTables`: a two-state walk whose helper works on a nil receiver
- Locality: `internal/engine/lazy.go:131` `loadReached`: changes the tree from what look like read paths, safe only by a convention a comment states

Inherited architect, would restructure first:

- Shape, Navigation: `rowrun.go:12` `rowRun`: `rowrun.go` and `runrows.go` are near-anagrams for different jobs, and the root package mixes the API with the run machinery
- Locality: `internal/drawstate/drawstate.go:162` `FixRow`: a fixed row keyed by path string, set in `run.go` and read in `Table.Draw`
- Self-sufficiency: `runrows.go:111` `errReadRows`: names 512 MB in every build though only the wasm build has that limit
- Locality: `README.md:3109` "Adding a locale": a new locale touches eight places
- Shape: `internal/engine/doc.go:23` package doc: `internal/` holds 16 folders, six of one or two files, and the README's Layout leaves out `internal/mistakes`
- Shape: `run.go:19` `Emit`: one run member is called template, entry, emit and category

## 2026-12-16T09:31:32Z, PR #678 rerun at b3ad74c1

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6 | 6.5 | 7 | 6.5 |
| Mid A | 7 | 5.5 | 6.5 | 6.5 | 6 |
| Maintainability senior | 7 | 5.5 | 6 | 6.5 | 6 |
| Inherited architect | 7 | 6 | 6 | 7 | 6.5 |
| Mean | 7.13 | 5.75 | 6.25 | 6.75 | 6.25 |

Junior A, hardest first:

- Shape, Self-sufficiency: `internal/engine/fence/unique.go:546` `lineWeights`: `up`, `known` and `descentOf`'s steps back two at a time run through three helpers, and the comment gives only the idea
- Self-sufficiency: `internal/engine/fence/namesread.go:67` `within`: its bounds can't be checked without the walk of a read's levels
- Locality: `internal/engine/fence/namesread.go:160` `recall`: every copy of `poolCount` shares one `*namesRead`, so reads change out of sight under memo hits
- Locality: `rowrun.go:94` `redraw`: the redraw, the workers' counters and the early end of the workers meet here
- Locality: `internal/runplan/runplan.go:37` `Plan`: nine maps filled by a fixpoint in another file
- Shape: `uniquerows.go:162` `refuseRedrawn`: a search over a slice of closures whose names `most`, `held` and `holding` blur together

Mid A, hardest first:

- Self-sufficiency: `internal/engine/fence/namesread.go:67` `nameRead.within`: a one-line test over levels, draws and up-steps defined elsewhere, in a comment's private dialect
- Locality: `internal/engine/fence/unique.go:122` `countAlone`: `poolCount` is passed by value but its maps and `namesRead` are shared and changed underneath
- Shape: `internal/engine/fence/unique.go:157` `descentOf`: steps back two at a time, explained only by `reachOf` and `drawAfter`
- Locality: `rowrun.go:94` `rowReader.redraw`: unique redraws mix with workers that guess the counters ahead
- Locality: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: needs helpers from sibling files, and its four exits are half explained
- Locality: `internal/runplan/runplan.go:37` `Plan`: nine parallel maps filled to a fixed point by `inherit`
- Locality: `run.go:303` `dryLoaded`: sorts errors by their text
- Shape: `internal/engine/fence/namesread.go:30` `nameRead`: the name is two different types in `fence` and `fence/names`

Maintainability senior, hardest first:

- Self-sufficiency: `internal/engine/fence/namesread.go:67` `nameRead.within`: packs levels, draws and step-ups into one test that needs pick levels rebuilt from two other packages
- Locality: `internal/engine/fence/unique.go:109` `poolCount.count`: whether a node weighs as certain depends on which read got there first
- Shape: `internal/engine/fence/unique.go:157` `descentOf`: walks back over step pairs, clear only after `reachOf` and `drawAfter`
- Locality: `rowrun.go:94` `rowReader.redraw`: restores counters, may abandon the workers, and shares counter state with them
- Locality: `run.go:303` `dryLoaded`: a reworded message would silently change which errors count as the entry's own
- Shape: `internal/engine/fence/unique.go:474` `ownColumnReads`: two units share the name, and `fence.poolCount` and `load.valueWalk` are two walks of what a column prints that must agree
- Self-sufficiency: `internal/engine/fence/names/route.go:31` `route`: needs the five-rule list in `rules.go` open beside it

Inherited architect, would restructure first:

- Shape: `internal/engine/fence/unique.go:61` `WeighPool`: a probability model under the name "fence", which reads as a check
- Locality, Shape: `internal/engine/fence/unique.go:122` `countAlone`: odds counted over pins and step-downs, where weighing fixes pile up
- Locality: `internal/engine/render/table.go:9` `followStep`: a new step kind touches tree, load, fence and render, and one pick's state is split over three packages
- Shape: `internal/engine/doc.go:16` package doc: `internal` holds 16 folders and `fence` 19 entries
- Navigation: `README.md:2715` "Layout": accurate but 2,700 lines down, and it leaves out `internal/mistakes`

## 2026-12-16T19:46:12Z, PR #692 at 33447217

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6.5 | 6.5 | 6 |
| Mid A | 7.5 | 6 | 7 | 7 | 6.5 |
| Maintainability senior | 7 | 6 | 6.5 | 6 | 6 |
| Inherited architect | 7.5 | 6 | 6.5 | 7.5 | 6.5 |
| Mean | 7.25 | 5.88 | 6.63 | 6.75 | 6.25 |

Junior A, hardest first:

- Shape, Self-sufficiency: `internal/engine/fence/unique.go:152` `descentOf`: index arithmetic over path steps, and nothing near it states or checks how a step list is laid out
- Shape: `internal/engine/fence/weighing.go:151` `nameRead.within`: one boolean carries an off-by-one and a sentinel that `newNameRead` sets, and the reader maps each clause of the doc back to it
- Locality: `internal/engine/fence/names/refusedrawnapart.go:45` `sharedDraw`: its kinds are defined in other files, and its four conditions make sense only after `route.go`'s doc
- Locality: `internal/engine/render/pick.go:113` `framesFrom`: a memoized map of frames and a special case for a repeated template that owns its scope; the lifecycle comment on `namedPick` resolves it at a cost
- Locality: `rowrun.go:92` `rowReader.redraw`: concurrency and counter state to hold at once, and the counter model is in `drawstate.Steps`
- Locality: `internal/engine/load/pickslots.go:47` `pickWalk.render`: the third copy of the render walk, tied to the others only by `tree.RenderEdges`
- Locality: `run.go:303` `runOf.dryLoaded`: classifies a mistake by a substring of the error's text, an unwritten interface between packages
- Shape: `cli/template.go:25` `invocation.template`: reassigns a copy of its receiver, so the precedence between flags and stdin takes two passes

Mid A, hardest first:

- Locality, Self-sufficiency: `internal/engine/fence/names/refusedrawnapart.go:45` `sharedDraw`: four conditions over helpers in sibling files and three meanings of "key"; only the README's list of refusals says what the rule protects
- Locality: `internal/engine/load/pickslots.go:47` `pickWalk.render`: which reads a named pick keeps is decided at load, looked up at render and derived again by the name fence, and nothing local holds the three to each other
- Locality: `internal/engine/render/pick.go:162` `namedPick.readPath`: frames per scope filled lazily inside the pick, and a branch that decides whose frames apply
- Locality: `rowrun.go:92` `rowReader.redraw`: shared state changed in a fixed order while workers draw ahead, readable only beside `drawstate.go`
- Shape, Self-sufficiency: `internal/engine/fence/unique.go:152` `descentOf`: needs the order in which a path lists its steps, defined elsewhere, in a file whose name says unique and holds mostly pool counting
- Locality: `run.go:303` `runOf.dryLoaded`: a decision that depends on an error's text; beside it `FixRow` silently changes what `Rows.Draw` returns
- Shape: `internal/grammar/where.go:70` `cutWord`: keyword parsing by cutting strings with two exceptions; the grammar in its comment makes it readable
- Shape: `internal/engine/render/path.go:64` `drawAcrossTables`: a two-state walk whose nil receiver doubles as "draw fresh"; its doc resolves it

Maintainability senior, hardest first:

- Shape, Self-sufficiency: `internal/engine/fence/weighing.go:151` `nameRead.within`: a one-line bound whose `-1` and `<` no comment argues, so a change can't be checked from the code
- Shape, Self-sufficiency: `internal/engine/fence/unique.go:152` `descentOf`: index arithmetic that assumes a fixed pattern of steps, stated only in a trailing comment
- Locality, Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: needs the route model, the README's list of refusals and rules in other files at once
- Locality: `internal/engine/render/pick.go:113` `framesFrom`: the load numbers the slots that render indexes, and only a panic in `Placed` holds the two ends to each other
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: a state machine over linked tables where pins from `..` steps must survive the climb
- Locality: `run.go:303` `dryLoaded`: rewording an error message changes the control flow, and nothing points from the text to the check
- Locality: `run.go:230` `drawer`: a parent's row is pinned in one package and read silently in another, through `drawstate.FixRow`
- Shape: `internal/runplan/runplan.go:37` `Plan`: nine maps with near-synonymous names

Inherited architect, would restructure first:

- Navigation, Shape: `rowrun.go:61` `rowReader`: `rowrun.go` and `runrows.go` are near-anagrams with unrelated contents, and the run subsystem is eight root files with no folder of its own
- Locality: `internal/engine/doc.go:1` package doc: one template feature such as `where` spans five packages, and no index lists its files
- Locality, Self-sufficiency: `run.go:307` `dryLoaded`: classifies a failure by a substring of its text, where a typed error would hold
- Shape: `internal/rows/rows.go:508` `DrawIn`: one file of about 600 lines covers parsing, linking, drawing and selecting
- Shape: `internal/engine/tree/where.go:1` `ValueDraw`: the file is named after one of its two clients, since `unique` reads it too
- Self-sufficiency: `runrows.go:1` `errReadRows`: its message names a 512 MB limit that exists only under js/wasm

## 2026-12-17T22:29:58Z, PR #715 at 95ebdb6a, against 83e555ec

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | same | better |
| Inherited architect | better | same | better | same | better |

Mid A, decided by:

- Navigation, Locality: `internal/moduletest/locale.go:169` `ProveLocale`: each module's expectations sit in its own `module_test.go`, and a failing subtest names the shared test, where the base kept one table every locale shared.
- Locality, Shape: `internal/moduletest/locale_address.go:85` `localityParents`: a declared `Address.RegionAbbreviated` field replaces a country check inside the address test.
- Shape: `internal/moduletest/locale_fields.go:40` `fieldMistakes`: named, documented fields replace positional literals, and a wrong field's message names it; `drawsItsLargestMost` reads less truthfully.
- Locality: `internal/engine/fence/unique.go:773` `countRows`: sets `readFixed` on a shared weighing that `ReadsFixedRow` reads later, a flag set as a side effect of counting.
- Shape: `internal/engine/fence/unique.go:150` `firstRow`: the file grew from 614 to 960 lines, with far more concepts to hold at once.

Inherited architect, decided by:

- Navigation, Shape: `data/sv_SE/module_test.go:12` `TestModule`: each module's tests sit in its own folder, where the base had one flat folder of about 95 entries.
- Navigation: `internal/moduletest/locale.go:169` `ProveLocale`: the shared locale checks sit in one package, one file per category, so a failing check names its file.
- Shape: `internal/engine/fence/unique.go:620` `filteredOdds`: the file holds the whole pool count and weighing and grew from 613 to 959 lines; it did not outweigh the gain in `data/`.
- Locality: `internal/engine/fence/unique.go:773` `countRows`: `readFixed` reaches its caller only through an embedded weighing, and `WrittenBy`'s order in `internal/engine/sources.go:76` is what makes `RunWrote` true; this offsets the per-module expectations.

## 2026-12-24T00:25:23Z, PR #741 at fb05339f

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 6 | 6.5 | 6 |
| Mid A | 7 | 6 | 6 | 7 | 6.5 |
| Maintainability senior | 8 | 6 | 6.5 | 7 | 7 |
| Inherited architect | 7 | 6 | 5.5 | 7 | 6.5 |
| Mean | 7.25 | 5.88 | 6.00 | 6.88 | 6.50 |

Junior A, hardest first:

- Locality: `internal/engine/fence/given.go:289` `poolCount.jointly`: changes shared `weighing` state behind a value receiver
- Self-sufficiency: `internal/engine/fence/pickplan.go:304` `given.tableHeld`: assumes the whole model of held row and steps
- Shape: `internal/engine/fence/unique.go:83` `WeighPool`: the general weighing entry in a file named for uniqueness
- Locality: `run.go:318` `runOf.dryLoaded`: `mistake` is computed differently on each path

Mid A, hardest first:

- Locality: `internal/engine/fence/given.go:289` `poolCount.jointly`: nothing states who owns the state between its calls
- Self-sufficiency: `internal/engine/fence/pickplan.go:234` `poolCount.rowPicks`: several ways to return nil, one not in its doc
- Navigation, Shape: `internal/engine/fence/unique.go:131` `poolCount.count`: the core of the counting engine sits under a file named unique
- Self-sufficiency: `internal/engine/fence/weighing.go:190` `nameRead.within`: index arithmetic with -1 sentinels
- Locality: `internal/engine/record.go:224` `UniqueColumn.Weigh`: overwrites exported fields, and only a comment says once

Maintainability senior, hardest first:

- Locality: `internal/engine/fence/given.go:289` `poolCount.jointly`: mutates the given, the names' order, the memo and budgets
- Shape: `internal/engine/fence/pickplan.go:122` `planOf`: magic level -1 and a fallback spelled by a second argument
- Shape: `internal/engine/fence/unique.go:131` `poolCount.count`: general pool counting in a file called unique
- Self-sufficiency: `internal/engine/doc.go:37` "Vocabulary": holds none of the weighing's words
- Self-sufficiency: `internal/builtinfunc/reword.go:11` `RewordName`: names the wrong package as its renderer

Inherited architect, would restructure first:

- Shape: `internal/engine/fence/unique.go:83` `WeighPool`: a package of proofs also counts and weighs pools
- Locality: `runrows.go:17` `addRows`: a run changes the loaded tree
- Locality: `cli/dataset.go:137` `datasetOf`: restates what the library refuses
- Shape: `internal/runplan/runplan.go:16` `Emit`: one dataset entry under three names
- Self-sufficiency: `cli/dataset.go:382` `isEntryMistake`: defers to a plan item

## 2026-12-24T00:25:36Z, PR #741 rerun at fb05339f

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 5.5 | 6 | 6.5 | 6.5 |
| Mid A | 7 | 5.5 | 6 | 6 | 6 |
| Maintainability senior | 8 | 6 | 6.5 | 7 | 7 |
| Inherited architect | 7 | 5.5 | 5 | 7 | 6 |
| Mean | 7.38 | 5.63 | 5.88 | 6.63 | 6.38 |

Junior A, hardest first:

- Locality: `internal/engine/fence/given.go:289` `poolCount.jointly`: saves, clears and restores shared fields by hand
- Shape: `internal/engine/fence/pickplan.go:122` `planOf`: near-twin names, and a last return that means giving up
- Locality: `internal/engine/fence/clausecase.go:97` `weighsExactly`: depends on what was counted before and on a budget
- Shape: `internal/engine/fence/unique.go:672` `countRows`: several modes, one with a side effect

Mid A, hardest first:

- Locality: `internal/engine/fence/given.go:289` `poolCount.jointly`: writes look local and land in a shared `*weighing`
- Self-sufficiency: `internal/engine/fence/pickplan.go:257` `given.addsUp`: no way to tell why the conditions are complete
- Self-sufficiency: `internal/engine/fence/weighing.go:190` `nameRead.within`: level numbers with special values
- Shape: `internal/engine/fence/unique.go:672` `countRows`: small helpers chain deeply

Maintainability senior, hardest first:

- Locality: `internal/engine/fence/pickplan.go:122` `planOf`: a hand-kept model of what the renderer does
- Self-sufficiency: `internal/engine/fence/weighing.go:68` `weighing.recall`: "certain" is defined only in its last sentences
- Shape: `internal/engine/fence/unique.go:83` `WeighPool`: the general count and odds engine in a file named unique
- Locality: `run.go:318` `runOf.dryLoaded`: action across three layers
- Locality: `internal/engine/record.go:224` `UniqueColumn.Weigh`: returns a function and writes exported fields

Inherited architect, would restructure first:

- Shape: `internal/engine/fence/unique.go:83` `WeighPool`: a package of load-time refusals that a run calls to weigh
- Locality: `internal/engine/fence/unique.go:188` `descentOf`: restates how draws pick rows, tied to the renderer by nothing
- Shape: `rowrun.go:13` `rowRun`: mirror-image name of `runrows.go`
- Shape: `internal/engine/entry.go:54` `Fake`: "entry" means three things
- Self-sufficiency: `internal/engine/doc.go:37` "Vocabulary": lacks the fence's own words

## 2026-12-24T10:34:16Z, PR #682 at f71943f5, against 42a9dc9b

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | better | better |
| Inherited architect | better | better | better | better | better |

Mid A, decided by:

- Locality: `internal/engine/pool/count.go:23` "poolCount": the names read so far are a field passed by value and returned in Pool; before, a shared list was mutated in place.
- Navigation, Shape: `internal/engine/fence/unique.go:13` "checkUnique": the 870-line unique.go is a 28-line refusal, with the counting split into internal/engine/pool/.
- Locality, Self-sufficiency: `internal/engine/tree/rowpick.go:27` "RowWalk.Take": what a path step does to a row is a named RowMove, stated once for rendering and counting.
- Self-sufficiency: `internal/engine/calls.go:73` "drawCallerPath": the reason for walking the path twice is in the comment.
- Self-sufficiency: `internal/engine/pool/doc.go:10` "Vocabulary": it defines the terms needed to follow the counting.
- Locality: `internal/engine/record.go:230` "UniqueColumn.Weigh": it returns a WeighedColumn instead of changing its receiver and handing back a closure.
- Locality: `internal/engine/sources.go:123` "AddRows": one call replaces two that had to run in order.
- Navigation, Shape: `internal/runplan/runplan.go:19` "Entry": the older runplan.Emit shared its name with the public fejkdata.Emit.
- Navigation: `childrows.go:1` "childrows.go": childrows.go, rowreader.go and calls.go say more about their contents than the older names.

Inherited architect, decided by:

- Navigation, Shape, Locality, Overall: `internal/engine/fence/unique.go:131` "poolCount.count": at the base, unique.go held the fence and the whole counting engine in 871 lines; now a "cannot count" symptom leads to a package and then a file.
- Locality, Overall: `internal/engine/pool/namereads.go:62` "poolCount.after": name reads pass by value instead of through three ordered steps on a pointer, though after still relies on its call order.
- Locality, Self-sufficiency, Overall: `internal/engine/tree/rowpick.go:27` "RowWalk.Take": the rule for what each path step does to the row is written once and used by render and count.
- Locality: `uniquerows.go:146` "uniqueRows.refuse": it returns the warnings, so there is no second call that was only right after refuse had run.
- Self-sufficiency, Overall: `internal/engine/pool/doc.go:10` "package pool vocabulary": pool, odds, certain, given, guide, descent and held are defined beside the code that uses them.
- Self-sufficiency: `internal/engine/calls.go:76` "drawCallerPath": the comment says why the path is walked once without drawing.
- Navigation: `childrows.go:18` "runOf.addRows": childrows.go and rowreader.go say which is which, where runrows.go and rowrun.go were easy to confuse.
- Locality: `childrows.go:31` "engine.AddRows": one call replaces Add then WrittenBy.

## 2026-12-25T05:48:51Z, PR #759 at 7ee1a4ff

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7 | 5.5 | 5.5 | 6.5 | 6 |
| Mid A | 7.5 | 6 | 6 | 6.5 | 6.5 |
| Maintainability senior | 7.5 | 5.5 | 6.5 | 6.5 | 6.5 |
| Inherited architect | 7.5 | 6 | 6 | 7 | 6.5 |
| Mean | 7.38 | 5.75 | 6.00 | 6.63 | 6.38 |

Junior A, hardest first:

- Locality: `internal/engine/pool/pickplan.go:122` `planOf`: several bounds and fallbacks to hold at once
- Self-sufficiency: `internal/engine/pool/given.go:30` `given`: fields filled at different stages, and "held" has several meanings
- Shape: `internal/engine/fence/names/refusekeptandfreshfield.go:77` `readsFieldApart`: routes, level keys and one-letter names
- Locality: `internal/engine/render/pick.go:182` `renderAt`: pick, env and text state change together
- Locality: `internal/engine/load/path.go:158` `walkEvery`: clipped slices and a deferred restore
- Locality: `rowreader.go:94` `rowReader.redraw`: draws ahead, then restores the sequence counters
- Shape: `run.go:318` `dryLoaded`: a mistake flag that reads as an error
- Locality: `internal/engine/lazy.go:132` `loadReached`: loads on demand with a deferred rollback

Mid A, hardest first:

- Locality: `internal/engine/pool/pickplan.go:241` `given.rowPicks`: many conditions to hold at once
- Self-sufficiency: `internal/engine/pool/pickplan.go:122` `planOf`: why "weighs as certain" is safe is not shown
- Self-sufficiency: `internal/engine/pool/filtereddraw.go:212` `passing.addShares`: offset indexing and an upper-bound claim
- Self-sufficiency: `internal/engine/fence/names/refusetwicedrawn.go:11` `refuseTwiceDrawn`: every word is defined elsewhere
- Locality: `internal/engine/render/pick.go:182` `namedPick.renderAt`: depends on env.pick, set far away
- Shape: `internal/engine/tree/read.go:13` `Read`: parallel and offset slices
- Locality: `run.go:330` `runOf.dryDraw`: a dry draw adds rows that later entries read

Maintainability senior, hardest first:

- Locality: `internal/engine/pool/pickplan.go:122` `planOf`: a bound whose breaking shows nowhere near the change
- Locality: `internal/engine/pool/pickplan.go:241` `rowPicks`: two modes in one struct, switched by one nil field
- Locality: `rowreader.go:94` `rowReader.redraw`: the order between drawing ahead and stopping is rebuilt by the reader
- Self-sufficiency: `internal/engine/pool/namereads.go:129` `nameRead.within`: no example for each condition
- Self-sufficiency: `internal/engine/fence/names/refusedrawnapart.go:49` `sharedDraw`: four exits, with no reason for each
- Locality: `internal/engine/render/pick.go:162` `namedPick.readPath`: reuse depends on env state and load-time slots
- Shape: `internal/engine/tree/read.go:13` `Read`: twelve fields coupled by index
- Locality: `run.go:294` `dryLoad`: depends on entry order

Inherited architect, would restructure first:

- Locality: `run.go:245` `runOf.drawer`: fixes a row that a lower package reads from draw state
- Locality: `internal/rows/rows.go:485` `Rows.Draw`: reads that fixed row, which no signature shows
- Shape: `internal/engine/tree/read.go:13` `Read`: a wide struct, several fields meaningful for one kind only
- Locality: `internal/engine/tree/renderedge.go:15` `Choice.RenderedItem`: a rule on how a child is taken, held by a comment
- Shape: `internal/engine/load/resolve.go:82` `CompileTemplates`: named after another pass
- Self-sufficiency: `data-import/geo_address.py:19` "module docstring": says a postal code comes from the street's row, which is not so for Sweden

## 2026-12-25T05:57:34Z, PR #759 rerun at 7ee1a4ff

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 8 | 6 | 6.5 | 7 | 6.5 |
| Mid A | 8 | 5.5 | 6.5 | 6.5 | 6.5 |
| Maintainability senior | 7.5 | 6 | 6.5 | 7 | 6.5 |
| Inherited architect | 7 | 5.5 | 5.5 | 6.5 | 6 |
| Mean | 7.63 | 5.75 | 6.25 | 6.75 | 6.38 |

Junior A, hardest first:

- Locality: `internal/engine/pool/pickplan.go:310` `tableHeld`: a field overwritten by each read, with no word on whether that is meant
- Self-sufficiency: `internal/engine/pool/namereads.go:129` `nameRead.within`: sentinels and an off-by-one that take rereads
- Locality: `internal/engine/pool/given.go:277` `poolCount.jointly`: two modes and a budget split in one place
- Locality: `internal/engine/load/pickslots.go:47` `pickWalk.render`: the load walk must mirror render
- Self-sufficiency: `internal/engine/pool/filtereddraw.go:212` `passing.addShares`: the reader can't check that it is a bound
- Locality: `internal/engine/pool/pickplan.go:122` `planOf`: three kinds of result, one a silent fallback
- Locality: `rowreader.go:94` `rowReader.redraw`: counters restored and reseeded across workers

Mid A, hardest first:

- Locality: `internal/engine/pool/pickplan.go:122` `planOf`: one struct filled across several functions
- Self-sufficiency: `internal/engine/pool/namereads.go:129` `nameRead.within`: why it is safe is not shown
- Locality: `internal/engine/pool/given.go:277` `jointly`: conditional counting, two budget phases and row ancestry at once
- Self-sufficiency: `internal/engine/fence/names/refusetwicedrawn.go:37` `readTwiceApart`: explained only by how it differs from another function
- Locality: `internal/engine/render/pick.go:38` `namedPick`: slots numbered at load and read blind at render
- Self-sufficiency: `internal/engine/pool/filtereddraw.go:212` `passing.addShares`: dense bound arithmetic
- Shape: `run.go:330` `runOf.dryDraw`: a dry draw adds rows to the data

Maintainability senior, hardest first:

- Self-sufficiency: `internal/engine/pool/pickplan.go:241` `given.rowPicks`: conditions the reader can't check against the draw
- Locality: `internal/engine/pool/pickplan.go:122` `planOf`: state written across three functions
- Self-sufficiency: `internal/engine/pool/filtereddraw.go:212` `passing.addShares`: why it bounds every case is not shown
- Locality: `internal/engine/render/pick.go:162` `namedPick.readPath`: levels, slots, frames and pins at once
- Shape: `run.go:330` `runOf.dryDraw`: the name says no effect, and it adds rows
- Locality: `internal/engine/lazy.go:132` `loadReached`: batches taken, loaded and put back
- Shape: `internal/engine/load/pathvalues.go:25` `valueWalk`: a walker whose behaviour turns on three modes
- Locality: `internal/engine/load/path.go:131` `compileStep`: a walk that exists twice

Inherited architect, would restructure first:

- Self-sufficiency: `internal/engine/tree/read.go:13` `Read`: its doc does not state what a proof over it must handle
- Shape: `internal/engine/record.go:197` `UniqueColumn`: the loose engine files have no common name
- Locality: `cli/template.go:25` `template`: sets a flag on a value copy to change another function
- Navigation: `README.md:2067` "Functions": very large, repeating cells
- Shape: `write.go:159` "output formats": one list repeated across three layers
- Shape: `inline.go:87` `IsLonePath`: path helpers in a file named for inline templates
