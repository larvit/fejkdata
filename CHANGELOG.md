# Changelog

Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), with headings written
`## Unreleased` and `## 0.5.0 - 2026-11-20` from 0.5.0 on; the releases before it keep
their brackets. A release's `Breaking` section comes first and names each rejected spelling
with its replacement, and each removed path, column or flag.

## Unreleased

### Added

- `bg_BG`, `cs_CZ`, `de_AT`, `el_CY`, `el_GR`, `en_IE`, `fr_LU`, `hr_HR`, `hu_HU`, `is_IS`, `it_IT`, `kl_GL` and `nl_BE` now have phone numbers, in `phone`, `phone-mobile` and `phone-fixed`. They are drawn from each country's numbering plan, so a number may be a real subscriber's. The `en_IE` numbers lie in ranges kept for drama

### Fixed

- Under a name, `{c..country.mayor}` and then `{c..country.mayor.name}` now read the same row. This applies where the first token prints a whole row below a step up with `..`, and the second prints one cell of it. The `..` may stand in the tokens or in the name's own path, as in `{/city..country as c}{c.mayor} {c.mayor.name}`. Take a `city` and a `mayor` table that both have `country` as parent and `"format":"{name}"`. `{/city as c}{c..country.mayor} {c..country.mayor.name}` stopped with an internal error, and now prints a mayor's name twice. `{/city[OSL] as c}{c..country.city} {c..country.city.name}` printed `Oslo Oslo` each time, and now prints the name of any city in Oslo's country twice.
- A unique column now loads fast where its table's format has many reads like `{name|/c.x}{name|/d.x}`, whose alternatives each read a different name through another category. The load time doubled with each such read.
- A dataset whose `output` has the wrong shape, such as `{"csv":5}`, now fails under `--null-text` with the same error as without it. Before, the error said that `output`'s `text` takes no settings, and `{"csv":null}` ran.

## 0.10.0 - 2026-12-25

### Breaking

- A template, data file or manifest whose object writes a key twice, such as `{"format":"a","format":"b"}`, now fails to load in the Go library, the CLI and the npm and Python packages, and the error names each such key and the objects around it. Delete all but one. To print what 0.9.3 did, keep the last value, where the key first stood: the order of a record's columns follows it.
- `FakeTemplate`, `NewTemplate`, `FakeRecordTemplate` and `NewRecordTemplate` of the Go library return a list of warnings just before the error, and so does `FakeRun`. Where you wrote `text, err := f.FakeTemplate(template)`, write `text, warnings, err := f.FakeTemplate(template)`. `cli.RecordDrawer` returns the list too.
- Every call of the npm package returns a result object, `{ value, warnings, error }`, and none throws. Where you wrote `const fejkdata = await load()` and `const text = fejkdata.render(template, options)`, write `const { value: fejkdata } = await load()` and `const { value: text, error } = fejkdata.render(template, options)`. `fake`, `records`, `paths` and `isTemplate` each return such an object, so `if (isTemplate(text))` becomes `if (isTemplate(text).value)`. Where you caught a `FejkdataError` with `try` and `catch`, read `error`: it is `undefined`, or the `FejkdataError` with its `message`, `kind` and `exitCode`. An argument of the wrong type, which threw a `TypeError`, is now an `error` of the kind `"misuse"`. So is a template object that `records` can't write with `JSON.stringify`, such as one holding a `bigint` or itself. A WebAssembly program that doesn't start is now an `error` of the kind `"other"`. A result and its `warnings` are frozen. So is the object in the `value` of `load`, which holds `render`, `fake`, `records` and `paths`. A write to any of them throws in a module or other strict code.
- `render` and `paths` of the Python package return a `fejkdata.Result` with the fields `value`, `warnings` and `error`, and never raise. Where you wrote `text = fejkdata.render(template, seed=1, today=day)`, write `result = fejkdata.render(template, seed=1, today=day)` and read `result.value`. Where you caught `fejkdata.FejkdataError` with `try` and `except`, read `result.error`: it is `None`, or the `FejkdataError` with its `message` and `returncode`. A binary that doesn't run, which raised an `OSError`, is now an `error` whose `returncode` is `None`.
- `misc.territory`'s names of `US` and `GB` are `United States` and `United Kingdom`, where they were `US` and `UK`. `misc.territory[UK]`, which selected the row by name, no longer loads: write `misc.territory[GB]`.
- A typed column whose record's `format` binds it to a `unique` draw, such as `{n unique 2 joined ',' as q}`, or to a `where` clause that may fall back, such as `{n where not u as q}`, fails to load. The error names the column and the binding. Before, the column wrote the joined members, the `else` text or an empty value, such as `1,3` where JSON or SQL wants one number. Bind `n` without `unique` or `where`, or make the column text by dropping its `"datatype"`, or by writing `"datatype": "string"` where the column takes its datatype from a read.
- `output` is now an option of a template, so no field or column can be named `output`. A template or a data file with such a field fails to load, and the error says that a field cannot be named `output`; for a column under `columns`, it says that `output` is an option and to name the column otherwise. Where a field's text is a formatter's name, such as `csv`, it is read as the option and nothing fails at the field: a `{output}` that reads it fails to load, and a JSON object on stdin is written by that formatter. Rename the field.
- `-n` over a JSON object on stdin that holds its own top-level `repeat` now replaces that `repeat`: `echo '{"format":"{seq()} ","repeat":3}' | fejkdata -n 2` prints two renders, where it printed six. `--separator` replaces the object's top-level `separator` in the same way. To repeat a block of renders, nest it: put the repeating template in a field and read the field from the `format`.
- A JSON object on stdin that holds a top-level `repeat`, and fields beside its `format`, now writes that many records under a record `--format`. It failed before, naming the repeat.
- A token's `distinct N` is now `unique N`, so one word means "never the same value twice": write `{day unique 2 joined ','}` where 0.9.0 took `{day distinct 2 joined ','}`. A token that writes `distinct` before a count fails to load, and its error prints the token rewritten. A field, column, category, folder or bound name can no longer contain ` unique ` or end in ` unique`; rename it. A name may again contain ` distinct `, unless a digit follows its first one, as in `top distinct 10`.
- The README's Versioning section no longer says that a minor only adds before 1.0.0. Further down it also said that a minor before 1.0.0 may carry a major's changes. That rule holds, as semver allows for `0.y.z`: such a minor may make a change the section's table calls major, and its changelog section lists each one under Breaking. From 1.0.0 a minor only adds.
- A record that is only columns declares them under `columns`, as in `{"columns":{"id":"{seq()}","name":"{/sv_SE.first-name}"},"hidden":{…}}`, and takes no `format`. The old spelling, `{"format":"","id":"{seq()}","name":"{/sv_SE.first-name}"}`, an empty `format` with the fields beside it, fails to load, at any depth of a template or a data file. The error prints that record rewritten, with every record inside it, so paste that in its place; for a record that is a field of another template, it names that field first. A template takes `format` or `columns`, never both, and a field beside `columns` fails to load: a field that writes no column goes under `hidden`. A `format` with fields beside it, such as `{"format":"{first} {last}","first":…,"last":…}`, still writes those fields as columns. `columns` is now an option, so no field or name can be called `columns`. The hint for a path with no columns names the new spelling, as in `{"columns":{"price":"{/sv_SE.price}"}}`. In the npm package's types, `RecordRow` reads the keys of `columns`.
- Under `--emit` and in `FakeRun`, every template now draws each of its `hidden` fields once per record, after the record's columns, so that a child can read them. Where the template's `format` binds a hidden field to a name its columns read, as `{day as d}` binds `day`, that field keeps the name's pick and isn't drawn again. A template whose hidden fields are all bound so writes the rows it wrote before. Any other hidden field is now drawn once more per record: before, only a `{/path}` to it drew it. So a `{seq()}` in it counts on: an `id` column of `{seq()}` beside two such fields that nothing reads prints 1, 4, 7 where it printed 1, 2, 3. A random pick in it moves the rows after the first to other values under a seed. Where nothing reads such a field, delete it to get the old rows back.
- A seed draws other numbers from `phone-mobile` and `phone-fixed` of every locale but `de_DE`, `en_GB` and `en_US`, and from `phone` of `et_EE`, `fi_FI`, `fr_FR`, `lt_LT`, `lv_LV` and `sv_SE`. The shapes of the numbers, and how often each prefix is drawn, are as before. A `--data-path` file that replaces one of these categories must carry more, or the load fails on the first link, column or field it misses:
  - `fi_FI.phone-fixed-prefix`, `fi_FI.phone-mobile-prefix`, `lt_LT.phone-fixed-prefix` and `sv_SE.phone-area`: `"parent": "phone-subscriber-length"` and a `phone-subscriber-length` column. `lt_LT.phone-fixed-prefix` also needs a `subscriber-start` column.
  - The prefix tables of `da_DK` and `nb_NO`: a `prefix-digits` column.
  - `en_GB.phone-fixed-prefix` and the prefix tables of `fr_FR`: an `ndc-digits` column.
  - `fi_FI.phone-subscriber` and `sv_SE.phone-subscriber`: a `digits` field on each item.

  `phone-fixed` of `fi_FI`, `fr_FR`, `lt_LT` and `sv_SE`, and `phone-mobile` of `fi_FI`, `fr_FR` and `lt_LT`, no longer read their table's `subscriber` cell.
- Under `--emit` and in `FakeRun`, a typed column or a `{calc()}` that reads a column of another template's rows is proven by the field that wrote the column, where it was proven by the rows the run wrote. So a run loads or fails the same under every seed and count, where each column its templates read is proven by a field. A parent that is a table is still proven by its written rows. So is a column that the parent's `format` binds to a `unique` draw, such as `{n unique 2 joined ',' as q}`. So is a column that it binds to a where clause that may print its fallback or an empty text, such as `{n where not u else 'none' as q}`. A typed column's `{calc()}` that reads a column whose field holds a `null` item now always fails to load, where it loaded whenever no written row drew the null. To load again, take the `null` item out of the field that writes the column.
- A dot in `--table` names a schema: `--table auth.users` writes `INSERT INTO "auth"."users"` and `COPY "auth"."users"`, where it wrote `"auth.users"`, one table name holding a dot. So do the library's `SQL{Table: "auth.users"}`, `PGCopy{Table: "auth.users"}`, `Record.SQLInsert`, `Record.SQLInsertHeader` and `Record.PGCopyHeader`, and the Python package's `table`. A table name can no longer hold a dot, and under `sql` or `pgcopy`, `--table` refuses a name left empty beside one, as in `auth.`.
- `--emit` and `FakeRun` refuse a template that reads another template of the run by a path outside `/dataset`, such as `{.company as c}{c.id}` beside `--emit company=10`. Such a read drew a fresh company the run never wrote, so its id could point at no written row or at the wrong one. The error names the fix, here `/dataset.company`.
- A template fails to load unless the load can prove each id call's operand usable. `{fnr(x)}`, `{cpr(x)}` and `{hetu(x)}` need `x` to always print one digit. `{isikukood(x,d)}` and `{asmenskodas(x,d)}` need `x` to always print 1 or 2. Those two and `{personaskods(d)}` need `d` to be a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`. A date read through a name whose where clause may fall back needs the fallback to be such a day too. Such a template used to load and print no id where a render broke the rule. Some that always printed a valid id now fail too, as the load can't prove `{digits(1)}` a digit: write a digit as `{int(0,9)}`, and a date call with the layout `'20060102'`. Where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, the template still loads, and the id call prints no id.
- A template fails to load unless the load can prove the digits before `{cpr(x)}`, `{hetu(x)}` and `{fnr(x)}`. What comes before `{cpr(x)}` or `{hetu(x)}` must be a date written `DDMMYY`: fixed text such as `280568`, a `{born(min,max,'020106')}` or `{date(from,to,'020106')}` call, or a field whose format is one of these. Only fixed text without a digit, such as a `-`, may stand between that date and the call. The text before `{fnr(x)}` must always hold seven digits, written as fixed text, `{digits(n)}` or `{int(min,max)}`, in the template or in the fields that text reads. A template with too few digits there used to load and read the missing digits as zeros. Some templates that always printed a valid id now fail too, as the load can't prove a date split over tokens, such as `0707{yy}`: write the date as one text or one field.
- `en_US.phone` reads its area code from the new `en_US.phone-area`. A `--data-path` file that replaces `en_US.phone-area` now changes the area codes `en_US.phone`, `en_US.phone-mobile` and `en_US.phone-fixed` draw, and a seed draws other numbers from all three.
- `geo.DE.municipality.name` names every Kreis from Destatis' Gemeindeverzeichnis, with its kind put first unless the name says it. 0.9.0 spelled Kreise in several styles: `Stadt Salzgitter` is now `Kreisfreie Stadt Salzgitter`, `Freie und Hansestadt Hamburg` is `Kreisfreie Stadt Hamburg`, `Hansestadt Lübeck` is `Kreisfreie Stadt Lübeck`, `Stadt Berlin` is `Kreisfreie Stadt Berlin`, `Nordwestmecklenburg` is `Landkreis Nordwestmecklenburg`, and `Landkreis Heidekreis` is `Heidekreis`, as a name that says its kind doesn't get one added. Some names change in their body too, as Destatis spells them: `Landkreis Mühldorf am Inn` is `Landkreis Mühldorf a.Inn`, `Kreisfreie Stadt Weiden in der Oberpfalz` is `Kreisfreie Stadt Weiden i.d.OPf.` and `Kreisfreie Stadt Halle` is `Kreisfreie Stadt Halle (Saale)`. 86 of the 400 Kreise change, in `de_DE.address.municipality` too.
- `geo.DE.region`, `geo.DE.municipality` and `geo.DE.locality` weigh by a new `population` column, and drop `postal-codes`, which counted the postal codes each held. A Kreis weighs the people of its Gemeinden in Destatis' Gemeindeverzeichnis, a Land the sum of its Kreise's, and a place the people of the Gemeinde of its name, or else a share, by postal codes, of what its Kreis has left once the people of the places that have one are taken away. Berlin is drawn as a Land 4.4% of the time, not 1.3%, and Nordrhein-Westfalen 21.5%, not 5.9%. A seed draws other Länder, places and addresses, in `de_DE.address` and `de_DE.company` too.
- `geo.NO.street` and `geo.FI.street` hold one row for each postal code a street runs under in its locality, with that code in a new `postal-code` column, where they held one row per street. `fi_FI.address`, `geo.FI.address`, `geo.NO.address`, `nb_NO.address` and `nn_NO.address` print a street beside the postal code of the street row drawn, where they drew a postal code of the locality on its own. A `--data-path` table that replaces `geo.NO.street` or `geo.FI.street` without a `postal-code` column still loads, but those addresses then fail at their first reach. A row weighs the addresses under its code, or in Finland Posti's ranges under it. A Norwegian street draws as often as before. A Finnish street no longer counts a range under a postal code without residents, since such a code doesn't ship: 26 streets with no other range are gone, and 15 weigh less. 2,105 Norwegian and 1,770 Finnish streets run under more than one code, and their names now repeat inside a locality. A seed draws other values from those addresses and from the two street tables. The rebuild read the files Posti published by 1 December 2026, which changes some Finnish street rows and the weights of the house-number lengths.
- `geo.FR.street` holds the streets of the Base Adresse Nationale, as `name`, `locality`, `postal-code` and `addresses`, where it held 320 invented names that belonged to no place. Each commune ships the tenth of its street names with most addresses, at least ten or all it has. A street is one row for each postal code its addresses carry, and a row weighs the addresses under its code. `fr_FR.address` and `geo.FR.address` print a street of the commune they print, beside the postal code of the street row drawn. A `--data-path` file that replaces `geo.FR.street` with a flat table still loads, but `fr_FR.address` and `geo.FR.address` then fail at their first reach, since a street is now a child of `geo.FR.locality`. A commune with no street ships no place, and none of the 34,821 communes of 0.9.0 lost its place. A seed draws other values from `fr_FR.address`, `geo.FR.address` and `geo.FR.street`, and the rebuild from the Base Adresse Nationale of 1 December 2026 moves some weights of `geo.FR.postal-code` and some points of `geo.FR.locality`.
- `geo.DE.street` holds Germany's streets from OpenStreetMap, as `name`, `locality` and `postal-code`, where it held 408 invented names that belonged to no place. Each place ships a tenth of its street names, at least ten or all it has, and a street is one row for each postal code it runs under there: the 165,283 names of the shipped places are 179,494 rows. The extract counts no addresses, so each row is drawn as often as another, and a name under three postal codes is drawn three times as often as one under a single code. `de_DE.address` and `geo.DE.address` print a street of the place they print, beside the postal code of the street row drawn. A `--data-path` file that replaces `geo.DE.street` with a flat table still loads, but `de_DE.address` and `geo.DE.address` then fail at their first reach, since a street is now a child of `geo.DE.locality`. A place with no street ships no place, which leaves 11,387 of 13,110 places and 8,054 of 8,173 postal codes. A program showing a street credits "© OpenStreetMap contributors" and names the Open Database License (ODbL), under which a database made from the streets stays. A seed draws other places and addresses, in `de_DE.company` too.
- `geo.DK.street`, `geo.EE.street`, `geo.LT.street`, `geo.LV.street` and `geo.US.street` hold one row for each postal code a street runs under in its locality, with that code in a new `postal-code` column, where they held one row per street. `da_DK.address`, `en_US.address`, `et_EE.address`, `lt_LT.address`, `lv_LV.address` and the five countries' `geo` addresses print a street beside the postal code of the street row drawn, where they drew a postal code of the locality on its own. A `--data-path` table that replaces one of these street tables without a `postal-code` column still loads, but those addresses then fail at their first reach. A row weighs the addresses under its code, or in the US the street's road segments with an address range under it, so the split itself leaves how often a street is drawn as it was. 3 Danish, 1,651 Estonian, 390 Latvian, 5,681 Lithuanian and 62,620 US streets run under more than one code, and their names now repeat inside a locality. A seed draws other values from those addresses and from the five street tables. The rebuild read the Danish, Latvian and Lithuanian registers as they stood on 2 December 2026. 19 Danish street names and 1 Latvian one are new, 3 Danish ones are gone, and 416 Danish and 57 Latvian streets weigh a little differently. So do some house-number lengths in all three countries. The rebuild is also the first of `geo.US.street` since 0.9.0 dropped the names that are no street name. A US place ships a quarter of its street names, now a quarter of the names left, so 6 US street names are new and 10 are gone, across 16 places.
- A template fails to load unless the load can prove that the text before `{nir()}` ends in the thirteen characters the call completes. Those are thirteen digits, where the sixth and seventh may be `2A` or `2B`; any text may come before them. Fixed text, `{digits(n)}`, `{int(min,max)}` from 0 up between numbers of one length, and a `{born(min,max,'layout')}` or `{date(from,to,'layout')}` whose layout holds only `2006`, `06`, `01`, `02` and punctuation are proven, in the template or in the fields that text reads. Such a template used to load, and printed the text without a key wherever a render wrote other than those thirteen. One that reads a department's code and its commune through a name, as in `{/fr_FR.department as d}{d.code}{d.commune}`, is refused too, since the load doesn't follow a name from one read to the next: read `{/fr_FR.department.commune-code}` in its place. `fr_FR.nir` reads its place of birth from the new `fr_FR.department.commune-code`, so a seed draws other numbers from `fr_FR.nir` and its `body`.
- `{ascii(x)}` and `{slugify(x)}` fold each letter of the Bulgarian alphabet by the table of Bulgaria's 2009 Law on Transliteration. `ascii` gives `Zhelyazkov` for `Желязков`, where it gave an empty string, and `slugify` gives `zhelyazkov`. The law's rule for the ending `ия` isn't applied, so `Мария` becomes `Mariya`. `ascii` still drops other Cyrillic letters, such as `ё`, and `slugify` turns each into `-`.
- `{ascii(x)}` and `{slugify(x)}` fold each letter of the Greek alphabet, and each vowel with the tonos or diaeresis modern Greek writes, by ELOT 743, one letter at a time, except that `υ` is always `u`. `ascii` gives `Georgiou` for `Γεωργίου`, where it gave an empty string, and `slugify` gives `georgiou`. `αυ` and `ευ` become `au` and `eu`, where ELOT writes `av`, `af`, `ev` or `ef`, and `γγ` stays `gg`. `ascii` still drops the other Greek letters, such as `ϲ` and the polytonic `ἀ`, and `slugify` turns each into `-`.
- `fr_FR.nir` draws people born abroad too: `fr_FR.department` gains a row `99`, whose `commune-code` is `99` and the last three digits of INSEE's code for a country or territory, drawn evenly from the new `fr_FR.birth-country`, such as `99104` for Sweden. Such a NIR is valid. The department is now one of 102 codes, so a seed draws other values from `fr_FR.department`, its `commune-code`, `fr_FR.nir` and its `body` than in 0.9.2.
- `Emit` has a third field, `Per`, so a Go literal that lists its values without their names, as `Emit{"orders", 4}`, no longer compiles. Write `Emit{Template: "orders", Count: 4}`.
- A JSON array of two or more items alone on stdin now draws other values for a seed than 0.9.3 drew, in a text run: the CLI runs it as the field `stdin` of the template `{"format":"{stdin}","stdin":[…]}`, which `--print-template` prints. The values it can draw are the same.
- A template reads the rows another template of the run wrote at `/dataset.<template>`, no longer at `/run.<template>`: write `{/dataset.customers as c}` where 0.9.4 took `{/run.customers as c}`. A read under `/run` fails to load, and the error names the `/dataset` path to write.
- A run of linked templates keeps the root name `dataset` for the rows its templates read, no longer `run`. Data that holds a root category or folder named `dataset` is refused in every run of a dataset: under `--emit`, from a template on stdin, in `WriteEach`, in `FakeRowsEach` and in `FakeRun`. The error says to rename it. `New`, `List` and `--list` load and list such data as they did in 0.9.4. A root named `run` loads again.
- `dataset` at the top of the template being run now lists the templates of one run, so that template can't hold a field named `dataset`. `echo '{"format":"{dataset}","dataset":["a","b"]}' | fejkdata` fails with exit code 2, and the error says to give the field another name. A category in a data file may still hold such a field.
- `unique` beside a `format` is now an option, no longer a field, whatever it holds. In a record's column, `"unique": true` or `"unique": false` used to print as a field: `{"columns":{"a":{"format":"{unique}","unique":true}}}` printed `true`. Now that column is unique and its `{unique}` names no field, so it fails to load. In a record's column, a `unique` that holds anything but `true` or `false` fails to load. Anywhere else a field named `unique` fails to load, whatever it holds: in a choice item, in a field under a column, at a template's top level and in a data file's category. So do a column or a hidden field named `unique`, and a name `{… as unique}`. Give the field, the column or the name another name.
- `username` takes its first and last names from name tables, no longer from a short hand-written list, in `da_DK`, `de_DE`, `en_US`, `et_EE`, `fi_FI`, `fr_FR`, `lt_LT`, `lv_LV`, `nb_NO`, `nn_NO` and `sv_SE`. The tables are the locale's own, or `nb_NO`'s for `nn_NO`, and a `--data-path` override of one now changes usernames too. Each run of spaces, hyphens, apostrophes and full stops inside a name is written as one `-`, as in `ann-kristinjensen1993`, so a check that allows only letters, digits, `.` and `_` now refuses some usernames. A seed now draws other usernames. The handles made of other words, such as an adjective and a noun, stay hand-written.
- `(*Template).Fake`, `(*RecordTemplate).Fake` and `(*Generator).List` now return an `error` beside their value, which matches `ErrInternal` where fejkdata broke one of its own invariants and is `nil` otherwise: write `v, err := t.Fake()` where you wrote `v := t.Fake()`, `r, err := rt.Fake()` where you wrote `r := rt.Fake()`, and `paths, err := f.List()` where you wrote `paths := f.List()`.

### Added

- A run warns about each `unique` column that joins several drawn parts, such as `{first}{last}`, since two picks may join to one text and a long run may then stop before its last row. The CLI writes `fejkdata: warning: …` to stderr, which doesn't change the exit code. The Go calls that compile or write a template's text, and `FakeRun`, return the warnings as a list. The npm and Python packages return them in the result's `warnings`. A column with a `{seq()}` in its own `format` gets none, and neither does one whose values the load can list and deal out. A run of two rows or more also warns about a `unique` column that prints more text than the load compares, about 750,000 names, save under `FakeRows` and the npm package's `records` of a single template.
- `fo_FO.ptal` draws a Faroese P-tal, the personal number, for someone born over the last hundred years. It is written `DDMMYY-SSC`: the birth date, a serial and a check digit that is odd for a man and even for a woman. No test series was found, so such a number may be a living person's. `{ptal(x,d)}` prints one for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`: a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call. Where a `born` call or a `date` call counted from today draws a day outside those years, it doesn't print one. `fo_FO.sex-digit` holds the digit of each sex. A program showing the birth years credits "Statistics Faroe Islands" under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
- `misc.edge-name-script` draws a real name in Han, Arabic, Cyrillic, Greek, Hebrew, Devanagari or Thai, with its `script` and a `romanized` spelling.
- A record column takes `"unique": true`, and then no two rows of a run print the same value in it: `{"columns":{"code":{"format":"{letter}{digit}","letter":["A","B"],"digit":["1","2","3"],"unique":true}}}` under `--repeat 6` prints each of the six codes once, in an order the seed sets. A column of up to 65 536 values that the load can list is dealt so; any other is drawn again, the whole row, where an earlier row printed its value. The load counts the values the column can print. A run that asks for more rows than a dealt column has values exits with code 2 before it writes anything, and the error names the column, both numbers and `{seq()}` as the fix. A column drawn again is weighed by how often a draw prints each of its values. A run of N rows is refused the same way where a draw prints one of the column's N-1 likeliest values more than three times in four, or where the load can't rule that out. So a run may ask a column of evenly weighted values for about three quarters of them, and a column where a few values hold most of the weight for fewer. Several such columns in one record are judged together: their shares of a draw are added. A `where` whose length a name sets, or one `not containing` a name, is weighed for each text the name can print where the load can do that, and by the worst case otherwise. A column that reads another template's rows under `/dataset`, with or without a `where` clause, counts once each value those rows printed. So two children of eight parents that all print the same value are refused where their column prints that value alone. In an entry with a `per`, a column that reads its parent's row is drawn again and keeps that row's value. Where the parent's value can be told from the column's text, as in `{/dataset.customers.id}-{/letter}`, a row is judged only against the records of parents that print the same value. A column whose values the load can't count, such as one calling `int()` or `date()`, fails to load unless its own `format` holds a `{seq()}`. The values differ among the rows one template writes in one run: under `--repeat`, for each template of `--emit` on its own, in `Write`, `FakeRows`, `FakeRun`, `WriteEach` and `FakeRowsEach`, and in the npm and Python packages' `render`. `NewRecordTemplate` refuses a template with a unique column, since its `Fake` returns no error to say that a column has no value left; draw the rows with `FakeRows`. A struct's tag that holds `"unique": true` or `false` fails to load, since `FakeStruct` fills one struct a call. The load can't work out the odds of every read. It may judge a column too kindly where the column joins several drawn parts, and takes the worst case for some reads, such as a `where` that leaves a name out with `not`. In a column it judges too kindly, a row can still find no new value in 101 draws. The run then stops with an error naming the row, and exit code 2. That error and the refusal of a run both match the new `ErrTooManyRows`. The README's "Unique" section says what a column may hold.
- The template being run can declare the records one run writes together under `dataset`, each entry with its own `repeat`: `{"dataset":{"customers":{"columns":{"id":"{seq()}"},"repeat":2},"orders":{"columns":{"customer":"{/dataset.customers.id}"},"repeat":4}},"output":"sql"}` on stdin writes two customers and four orders that each name one of them. An entry holds a record or a reference to one, as `{"format":"{/customers}","repeat":2}`. Its key is the name a read under `/dataset` spells, and its table and file name. `"per":"customers"` beside an entry's `repeat` counts its rows for each row of `customers`. An entry's `output` sets settings of the run's format for that entry, such as its `table`. The template's own `output` takes no `table`, and the error says to set it in an entry's `output`. `--out-dir` writes such a template to one file per entry. `--repeat` is refused beside a `dataset`, and so is `--out-dir` beside a template without one.
- `--emit` now sets keys of that `dataset`. `--emit T=N` sets the `repeat` of the entry `T`, `--emit T=N/P` its `per` too, and `--table T=target` the `table` of its `output`. So `--emit` takes a template on stdin that declares a `dataset`, and adds an entry the dataset doesn't hold as `{"format":"{/T}"}`. With no template on stdin, a run prints what it printed before. `--emit` beside a stdin template with no `dataset` is still refused.
- `Generator.WriteEach(template, open)` writes a template that declares a `dataset`: it calls `open` with each entry's name and writes that entry's rows to the writer it gets. `Write` and `FakeRows` refuse such a template, and name `WriteEach` and `FakeRowsEach`.
- Go: `DeclaresDataset(template)` reports whether a template declares a `dataset`, the kind of template `WriteEach` and `FakeRowsEach` are for. Its error says what is wrong where a `dataset` isn't an object, a key other than `output` stands beside it, or an object in the template writes a key twice.
- Go: the constant `MaxRunRepeat` is the highest `repeat` a run takes, 9007199254740991. A run refuses a larger one.
- `Generator.FakeRowsEach(template, each)` draws the records of a template that declares a `dataset`: it calls `each` with each entry's name, its number of rows and a function that returns the next record.
- The npm package's `records` takes a template that declares a `dataset`, and returns each entry's rows by name: `{ customers: […], orders: […] }`. Its types follow the template where it is passed as an object.
- The npm and Python packages' `render` takes a template that declares a `dataset`. Several entries in one text need `sql` or `pgcopy`.
- In the npm package, a `dataset` whose entries read more than 512 MB of each other's rows, counting 64 bytes a cell beside its text, fails with the kind `limit`. Go's `js/wasm` build has `ErrReadRows` for it. No other build limits those rows, so neither the CLI nor the Python package does.
- `New` loads data in which a category reads `/dataset`, which failed to load in 0.9.4 outside a run. `List` leaves such a category out, and `Fake` of it fails with an error that matches `ErrLoad`. So `--list` works over a folder of a run's templates.
- `--print-template` prints the template that stdin and the flags make, as one JSON object, and exits without drawing: `printf '%s' '{/sv_SE.word}' | fejkdata -n 3 --separator ', ' --print-template` prints `{"format":"{/sv_SE.word}","repeat":3,"separator":", "}`. Piped back in without `-n`, `--separator`, `--format`, `--table`, `--null-text` and `--emit`, that template renders the same bytes for one `--seed` and `--today`. Beside `--emit` it prints the `dataset` those flags make.
- A template declares its formatter as `output`: `"csv"`, `"json"`, `"ndjson"`, `"pgcopy"`, `"sql"`, `"tsv"` or `"text"`, the default. A formatter's settings go in an object under its name, as in `{ "sql": { "table": "app.users" } }` and `{ "csv": { "null-text": "NULL" } }`. `output` counts at the top of the template being run: the one on the CLI's stdin, or the one Go's `Generator.Write` is given. `--format` replaces it, and `--table` and `--null-text` without `--format` each set one setting of it.
- The `repeat` at the top of the template being run is its row count, on a record too: `echo '{"columns":{"id":"{seq()}"},"repeat":2000000,"output":"csv"}' | fejkdata` writes two million rows. The rows are streamed, so the limit of 1 048 576 renders doesn't hold for it, and it takes any number below 2^53, from `-n` too. The limit still holds for a nested `repeat`.
- A JSON object on stdin whose `format` is one reference and nothing else, as `{ "format": "{/users}", "repeat": 1000 }`, is the record that path names under a record format, as `{/users}` alone is.
- Go: `(*Generator).Write(w, template)` writes a template as its own `repeat` and `output` say.
- Go: `(*Generator).FakeRows(template)` returns a function that draws the records `Write` writes for a template under a record format, one per call and in row order.
- The npm and Python packages' `render` writes a JSON object as its own top `repeat` and `output` say, where the caller gives no `repeat` or `format`. Python's `repeat` and `format` now default to `None`, where they were `1` and `"text"`.
- Under `--emit` and in `FakeRun`, a child reads a `hidden` field of its parent through `/dataset.<parent>`, as it reads a column: after `{/dataset.contacts as c}`, `{c.inbox}` reads the `inbox` that contact drew, though `contacts` holds it in `hidden` and writes no column for it. Such a read failed to load before. Where the child adds days to the value with `{adddays()}`, or reads it in a typed column's `{calc()}`, the load proves the value by the hidden field, as it does by the field of a written column. Where the parent's `format` binds the field to a `unique` draw, or to a where clause that may print its fallback or an empty text, the load proves the value by the rows the run wrote.
- Under `--emit` and in `FakeRun`, a template that reads another's rows can add days to a date column of the row it picked: after `{/dataset.orders as o}`, `{adddays(o.placed,3)}` prints the day three days after that order's `placed`. The load fails unless the field of `orders` that writes the column always prints a date: a field with a `null` item fails, as it does within one template. Before, such a template failed to load with `is not proven a date: it renders a table cell or a null`.
- `--repeat` takes any whole number from 0 to 9007199254740991, the largest below 2^53, and so does each `--emit` count, where 1048576 was the most. A larger number is refused, and the error names the range. `--repeat` streams each row. A linked run holds in memory every row a child may read, as before. The `repeat` of the npm and Python packages' `render` takes what `--repeat` does, and npm still refuses output past 512 MB.
- `phone-mobile` and `phone-fixed` of every locale hold an `e164` and a `national-number`. With `{/sv_SE.phone-fixed as p}` and `--seed 3`, `{p}` prints `023-971 02`, `{p.e164}` prints `+462397102`, with no spaces, and `{p.national-number}` prints `2397102`, the digits after the country code, without the trunk `0`. Both are the same number as `{p}` and `{p.international}`.
- New columns and tables serve those two fields. `prefix-digits` in the prefix tables of `da_DK` and `nb_NO`, and `ndc-digits` in `en_GB.phone-fixed-prefix` and both prefix tables of `fr_FR`, hold the code without its spaces. Both prefix tables of `fi_FI`, `lt_LT.phone-fixed-prefix` and `sv_SE.phone-area` gain a `phone-subscriber-length` column. It holds how many digits a subscriber number takes behind the row's code: a range such as `5-7` in `sv_SE` and `fi_FI`, and one count such as `6` in `lt_LT`. Each of the three locales gains a `phone-subscriber-length` table of those values. `lt_LT.phone-fixed-prefix` gains `subscriber-start`, the first digits of a subscriber number. Each item of `fi_FI.phone-subscriber` and `sv_SE.phone-subscriber` gains `digits`, the item's number without its spaces.
- Under `--emit`, `--table <template>=<target>` names one template's INSERT or COPY target, so `--table auth.users=auth.users` writes the template `auth.users` to `"auth"."users"` beside a template `public.users`, which writes to `"users"`. `--emit` refused any `--table` before.
- `invalid` is a fourth kind in `data-listing/paths.json`: values that are wrong on purpose. A path holds it only where `invalid` is a whole word of its name. `misc.edge-name` draws made-up names that break an assumption about names, such as `Ng`, `Orla O'Brien`, `Ida Null` or `Solheim, Ingrid`, and `misc.edge-name-invalid` draws names a validator should refuse, such as an empty name or one with markup. Each row's `breaks` column says which belief it breaks, or in the invalid table which rule, and `{/misc.edge-name as n}{n} {n.breaks}` prints both.
- `fr_FR.department.commune-code` prints a department's code and a commune number in it as five characters, such as `75056`, `2A004` or `97105`: the place of birth in a NIR.
- `en_US.ein` draws an employer identification number: one of the 83 prefixes the IRS assigns, a hyphen and seven digits.
- `en_US.phone-area` draws one of the 378 geographic area codes of the US that NANPA lists in service, territories included, each as often as another. `en_US.phone`, `en_US.phone-mobile` and `en_US.phone-fixed` read it, so their numbers start with one of 378 area codes, where they started with one of 21.
- `en_US.routing` draws an ABA routing number: a prefix from 01 to 12, 21 to 32 or 61 to 72, six digits, and the check digit that `{aba()}` writes.
- `de_AT`, Austrian German, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/de_AT.person}` renders e.g. `Emilia Jandl`. A first name weighs the births of 2010 to 2025 that Statistik Austria counts for it under its sex. A program showing it credits "Quelle: STATISTIK AUSTRIA", links CC BY 4.0 and the dataset, and says the rows are summed. A last name is a language model's recall, and its weight an estimate. `Frau` and `Mann` weigh Eurostat's counts of Austria's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".
- `nl_BE`, Flemish Dutch, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/nl_BE.person}` renders e.g. `Georges Zutterman`. A name weighs the people of the Flemish Region that Statbel counts for it on 1 January 2026, a first name under its sex. A program showing it credits "Source: Statbel", links CC BY 4.0, and says the first names are summed per name and sex and the family names cut to the Flemish column. `vrouw` and `man` weigh Eurostat's counts of Belgium's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".
- `bg_BG`, Bulgarian, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/bg_BG.person}` renders e.g. `Георги Иванов`. The names are a language model's recall, in Cyrillic, and their weights are estimates: a ranked name weighs 100000 over the square root of its rank. A woman bears the feminine form of a last name, `Иванова` for `Иванов`. `жена` and `мъж` weigh Eurostat's counts of Bulgaria's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".
- `hr_HR`, Croatian, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/hr_HR.person}` renders e.g. `Dušan Kasumović`. The names are a language model's recall, in the Latin alphabet, and their weights are estimates: a ranked name weighs 100000 over the square root of its rank. A last name is the same for both sexes. `žena` and `muškarac` weigh Eurostat's counts of Croatia's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026". `title` is `dr. sc.` and `dr. art.`.
- `el_CY`, Greek as written in Cyprus, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/el_CY.person}` renders e.g. `Ειρήνη Χρυσοστόμου`. The names are a language model's recall, in Greek letters, and their weights are estimates: a ranked name weighs 100000 over the square root of its rank. A last name has a feminine form where Greek writes one, and `person` draws the form of the first name's sex. `γυναίκα` and `άνδρας` weigh Eurostat's counts of Cyprus's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026". `title` is `Δρ.`.
- `cs_CZ`, Czech, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/cs_CZ.person}` renders e.g. `Michaela Kratochvílová`. The names are a language model's recall, in Czech letters, and their weights are estimates: a ranked name weighs 100000 over the square root of its rank. A woman bears the feminine form of a last name, `Nováková` for `Novák`. `žena` and `muž` weigh Eurostat's counts of Czechia's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026". `title` holds eight abbreviations that the Act on Higher Education Institutions names.
- `el_GR`, Greek as written in Greece, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/el_GR.person}` renders e.g. `Γεωργία Ιωακειμίδου`. The names are a language model's recall, in Greek letters, and their weights are estimates: a ranked name weighs 100000 over the square root of its rank. A first name is the form a register writes, such as `Γεώργιος`. A last name has a feminine form where Greek writes one, and `person` draws the form of the first name's sex. `γυναίκα` and `άνδρας` weigh Eurostat's counts of Greece's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026". `title` is `Δρ.`.
- `en_GB`, British English, with `first-name`, `last-name`, `national-insurance-number`, `person`, `phone`, `phone-fixed`, `phone-fixed-prefix`, `phone-mobile`, `phone-mobile-prefix`, `sex` and `title`. `{/en_GB.person}` renders e.g. `Esther Young`. The first names weigh the ONS's counts of the babies' names in England and Wales from 1996 to 2025, summed over the years, credited "Source: Office for National Statistics licensed under the Open Government Licence v3.0". The last names weigh National Records of Scotland's counts of the surnames in Scotland's 2025 registers, so Scottish names weigh more than their share of the UK, credited "Source: National Records of Scotland, © Crown copyright 2026. Contains public sector information licensed under the Open Government Licence v3.0.". `female` and `male` weigh the ONS's mid-2025 counts of the UK's women and men. `title` is `Dr`, `Miss`, `Mr`, `Mrs` and `Ms`. `national-insurance-number` draws a number such as `NK 61 68 05 B` with a prefix HMRC's manual says is not to be used, so none is a real person's. The npm package `stdnum` refuses it, and python-stdnum has no check for these numbers. `phone`, `phone-fixed` and `phone-mobile` draw numbers in the ranges Ofcom keeps for drama, such as `07700 900524`, so none rings a real phone.
- `en_IE`, Irish English, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/en_IE.person}` renders e.g. `Eibhlín Wilson`. The first names weigh the Central Statistics Office's counts of the babies' names in Ireland from 1964 to 2025, summed over the years, and the last names its counts of the babies' surnames of 2023 to 2025, credited "Source: Central Statistics Office, Ireland" under CC BY 4.0. `female` and `male` weigh Eurostat's counts of Ireland's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026". `title` is `Dr`, `Miss`, `Mr`, `Mrs` and `Ms`.
- `hu_HU`, Hungarian, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/hu_HU.person}` renders e.g. `Csordás Rebeka`, the last name first as Hungarian writes it. The 50 commonest boys' and girls' names of the children born in 2025 weigh the counts of the Hungarian Central Statistical Office's infographic, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), credited "Source: HCSO / ksh.hu" with an active link. Every other first name, and every last name, is a language model's recall, and its weight is an estimate. A first name ranked on from 51 weighs the smallest published count times 50 over its rank, and a last name 100000 over the square root of its rank. A last name is the same for both sexes. `nő` and `férfi` weigh Eurostat's counts of Hungary's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026". `title` is `dr.`.
- `it_IT`, Italian, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/it_IT.person}` renders e.g. `Emilio Zito`. The names are a language model's recall, in Latin letters, and their weights are estimates: a ranked name weighs 100000 over the square root of its rank. A last name is the same for both sexes, and one written in two words, such as `De Luca`, is left out. `donna` and `uomo` weigh Eurostat's counts of Italy's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026". `title` is a table under `sex`, so `Dott.ssa` and `Prof.ssa` go only before a woman's name, `Dott.` and `Prof.` only before a man's, and `Avv.`, `Arch.` and `Ing.` before either.
- `fr_LU`, French as written in Luxembourg, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/fr_LU.person}` renders e.g. `Mme Ella Mangen`. The first names are the national register's list of the names most given in 2020, under CC0, and then a language model's recall. The last names are a language model's recall. A name weighs an estimate, 100000 over the square root of its rank, and the rarer recalled names share the last rank's weight. `femme` and `homme` weigh Eurostat's counts of Luxembourg's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026". `title` is `Dr`, `M.` and `Mme`.
- `is_IS`, Icelandic, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/is_IS.person}` renders e.g. `Guðný Þórðardóttir`. A first name that Statistics Iceland counts, in its tables of the commonest 101 men's names and 101 women's on 1 January 2023, weighs that count, and every other first name is a language model's recall with an estimated weight. A last name ends in `son` for a man and `dóttir` for a woman, as Icelandic last names do after the father's first name, and is drawn from a language model's recall with an estimated weight. `first-name` has 409 rows for 408 names, and `last-name` has 240. Statistics Iceland asks to be credited, so a program showing the first names credits "Source: Statistics Iceland", and one showing `is_IS.sex` credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".
- `mt_MT`, Maltese, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/mt_MT.person}` renders e.g. `Maria Borg`. Every name is a language model's recall, and its weight is an estimate: the 80 commonest girls', boys' and last names weigh 100000 over the square root of their rank, and the rarer ones share the 80th's weight. A last name is the same for both sexes. `mara` and `raġel` weigh Eurostat's counts of Malta's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026". `title` is `Dr`.
- `is_IS.kennitala` draws an Icelandic personal id: a birth date, 14 or 15, a check digit and the century digit, from the series Registers Iceland's synthetic data has, so none is a real person's. `{kennitala(d)}` prints one from the day `d` reads, written `YYYYMMDD`: a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call. Where a `born` call or a `date` call counted from today draws a day outside those years, it doesn't print one. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".
- `de_AT.social-insurance-number` draws an Austrian social insurance number: a serial of three digits, a check digit and the birth date as `DDMMYY`, for someone born in the last hundred years. No test series was found, so such a number may be a living person's. `{socialinsurancenumber(d)}` prints one from the day `d` reads, written `YYYYMMDD`: a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call. Where a `born` call or a `date` call counted from today draws a day outside those years, it doesn't print one. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".
- `bg_BG.egn` draws a Bulgarian personal number, the EGN: the birth date as `YYMMDD` with its month raised by 20 for the 1800s and by 40 for the 2000s, two digits drawn evenly, a ninth digit that is even for a man and odd for a woman, and a check digit, for someone born in the last hundred years. No test series was found, so such a number may be a living person's. `{egn(x,d)}` prints one for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`: a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call. Where a `born` call or a `date` call counted from today draws a day outside those years, it doesn't print one. `bg_BG.sex-digit` holds the digit of each sex. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".
- `kl_GL`, Greenlandic, with `cpr`, `first-name`, `individ`, `last-name`, `person`, `sex` and `title`. `{/kl_GL.person}` renders e.g. `Ib Zeeb`, and `kl_GL.cpr` draws a CPR number as `da_DK.cpr` does. The names are Statistics Greenland's: each name that more than 24 people bear in Greenland, or of one sex for a first name, weighs its bearers in 2026. `first-name` has 458 rows for 454 names, and `last-name` has 261. A surname that ends in an apostrophe, `Uitsatikitsek'`, is left out. Statistics Greenland says "Data and content may be used with attribution", so a program showing the names or `kl_GL.sex` credits "Source: Statistics Greenland".
- `nl_BE.national-register-number` draws a Belgian national register number such as `85073003328`: the birth date as `YYMMDD`, a serial number, odd for a man and even for a woman, and two check digits, for someone born in the last hundred years. No test series was found, so a number may be a living person's. Also `{nationalregisternumber(x,d)}`, which prints the whole number, check digits included, for the sex digit that `x` reads and the `YYYYMMDD` date that `d` reads, and `nl_BE.sex-digit`, which makes a number agree with a sex bound as `s`. A program showing the birth years credits Eurostat with the link to its table and the date its counts were read, as `DATA-LICENSES.md` says.
- `hr_HR.oib` draws a Croatian personal identification number, the OIB: ten random digits and the control digit of ISO 7064 MOD 11,10. No test series was found, so such a number may be a living person's. `{oib()}` prints one.
- `mt_MT.identity-card-number` draws a Maltese identity card number: five digits of a birth registration number, the last two digits of the year the birth was registered and a letter for island and century, the format Identità states, which has no check digit. It draws for people born in the last hundred years, takes the year of birth as the year of registration, and no test series is published, so such a number may be a living person's. `{identitycardnumber(x,d)}` prints one for the island `x` reads, `Malta` or `Gozo`, and the day `d` reads, written `YYYYMMDD`: a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call. Where a `born` call or a `date` call counted from today draws a day outside those years, it prints no number. A program showing the islands or birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table and https://ec.europa.eu/eurostat/databrowser/view/demo_r_pjanaggr3/default/table, 16 December 2026".
- `el_CY.identity-card-number` draws a Cypriot identity card number: ten random digits, the format Microsoft Purview states, which has no checksum. No test series was found, so such a number may be a living person's.
- `el_GR.amka` draws a Greek AMKA, the social security number: the birth date as `DDMMYY`, three digits drawn evenly, a tenth digit that is odd for a man and even for a woman, and a Luhn check digit, for someone born in the last hundred years. No test series was found, so such a number may be a living person's. `{amka(x,d)}` prints one for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`: a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call. Where a `born` call or a `date` call counted from today draws a day outside them, it prints no number. `el_GR.sex-digit` holds the digit of each sex. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026".
- `cs_CZ.rodne-cislo` draws a Czech rodné číslo, the birth number: the birth date as `YYMMDD`, 50 added to a woman's month, a slash, three digits drawn evenly and, from 1954, a check digit, the first nine digits modulo 11, for someone born in the last hundred years. No test series was found, so such a number may be a living person's. `{rodnecislo(x,d)}` prints one for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`. A fixed day, or a `date` call with fixed bounds, outside 1880 to 2053 fails to load, and a day counted from today outside them prints no number. `cs_CZ.sex-digit` holds each sex's digit.
- `hu_HU.personal-identification-number` draws a Hungarian personal identification number, the személyi azonosító: a first digit by sex and century, the birth date as `YYMMDD`, three digits drawn evenly and a check digit, for someone born in the last hundred years. No test series was found, so such a number may be a living person's. `{personalidentificationnumber(x,d)}` prints one for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`: a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call; where a `born` call or a `date` call counted from today draws a day outside them, it prints no number. `hu_HU.sex-digit` holds each sex's digit.
- `en_IE.pps-number` draws an Irish Personal Public Service number: seven digits, a check letter and the letter `A`. No test series was found, so such a number may be a living person's. `{ppsnumber()}` prints one.
- `it_IT.codice-fiscale` draws an Italian codice fiscale, the tax code: six consonants, the birth year as two digits, the month's letter, the day plus 40 for a woman, a comune's code, a letter from `A` to `I`, `L` or `M` and three digits up to `M438`, and a check letter, for someone born in the last hundred years. No test series was found, so such a code may be a living person's. About one drawn code in four names no current comune, and a checker that reads Italy's list of comuni refuses such a code. `{codicefiscale(x,d)}` prints one for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`: a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call. A fixed day outside those years fails to load, and where a `born` call or a `date` call counted from today draws a day outside them, it prints no code. `it_IT.sex-digit` holds the digit of each sex. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 7 December 2026".
- `fr_LU.national-identification-number` draws a Luxembourg national identification number: the birth date as `YYYYMMDD`, three digits, a Luhn and a Verhoeff check digit, for someone born in the last hundred years. No test series was found, so such a number may be a living person's. `{nationalidentificationnumber(d)}` prints one from the day `d` reads, written `YYYYMMDD`: a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call. A fixed day, or a `date` call with fixed bounds, outside those years fails to load, and where a `born` call or a `date` call counted from today draws a day outside them, it prints no number. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 8 December 2026".
- The Go package docs of 22 shipped data packages say why a hand-written category draws what it does, such as which numbers `da_DK.cpr` draws and where `cs_CZ.title`'s words come from. `go doc github.com/larvit/fejkdata/data/da_DK` prints one. A package's doc covers only the choices the project recorded, so not every id or title has a paragraph.
- `misc.creditcard-invalid`, `misc.iban-invalid`, `fi_FI.henkilotunnus-invalid`, `fr_FR.nir-invalid`, `nb_NO.fodselsnummer-invalid` and `sv_SE.personnummer-invalid` draw values a validator should refuse, of the kind `invalid`. Each row's `breaks` column names the one rule the value breaks: its check, or its length. Each path takes the published test values of its valid path, or INSEE's example NIR, and holds each twice: once with a wrong check and once with a wrong length. So `{/sv_SE.personnummer-invalid as r}{r} {r.breaks}` may print `120419-2396 a personnummer ends in its Luhn check digit`.
- `fr_FR.birth-country` holds INSEE's 228 countries and territories abroad, keyed by the last three digits of their code, such as `104`, with the name INSEE gives, such as `Suède`. A program showing it credits "Source : Insee, Code officiel géographique au 1er janvier 2025, 04/03/2025".
- `--emit orders=5/customers` writes five orders for each customer, in the customers' order, and every read of `/dataset.customers` in an order reads its own customer, save a read with a `where` or a `unique`. In Go it is `Emit{Template: "orders", Count: 5, Per: "customers"}`, and `FakeRun`'s write function gets that emit with `Count` as the records to write in all. A run is refused where the template after the slash isn't in the run, is the one before the slash, or isn't read under `/dataset` by the one before the slash.
- A template written with `columns` may hold `"weight": "<column>"`, which names one of its columns or `hidden` fields. Under `--emit` and in `FakeRun`, a child then picks each row of that template by the number the column holds, as a table's `weight` column weighs its rows, so a few parents can draw most of the children. Outside a run it doesn't do anything. A `weight` that names no column or hidden field of its record fails to load.
- `nl_NL`, Dutch, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/nl_NL.person}` renders e.g. `Lia Beurskens`. A name weighs the candidates that bear it in the Netherlands' municipal elections of 2022 and 2026, a first name under its sex, from the Electoral Council's lists (CC0). `vrouw` and `man` weigh Eurostat's counts of the Netherlands' women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026".
- `nl_NL.bsn` draws a Dutch citizen service number such as `999996769`, one of the 906 test numbers opening with `99999` that the Netherlands identity data agency (RvIG) publishes and that pass the elfproef, the check-digit test of a BSN. No real person holds it, and no checker we read refuses it. A unique column takes at most 906 rows.
- `pl_PL`, Polish, with `first-name`, `last-name`, `person`, `pesel`, `sex`, `sex-digit` and `title`. `{/pl_PL.person}` renders e.g. `Roman Tutka`. The names are the PESEL register's counts of 20 January 2026: first names at least 5 people bear and last names at least 100 people of a sex bear. `kobieta` and `mężczyzna` weigh Eurostat's counts of Poland's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026". `title` holds `mgr`, `mgr inż.`, `inż.`, `lic.`, `dr` and `prof.`, written before about one name in 21, with weights that are estimates.
- `pl_PL.pesel` draws a Polish personal number, the PESEL, for someone born in the last hundred years. No test series was found, so such a number may be a living person's. `{pesel(x,d)}` prints one for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`.
- `pt_PT`, Portuguese as written in Portugal, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/pt_PT.person}` renders e.g. `Marcos Andrade`. The 20 first names of each sex registered most in Portugal in each year from 2017 to 2023 weigh their summed counts from the Instituto dos Registos e do Notariado, under CC BY-SA. Every other name is a language model's recall with an estimated weight.
- `pt_PT.nif` draws a Portuguese tax number such as `269491880`, which opens as a person's does, with 1, 2 or 3, and passes its check digit, so it may be a living person's. The new builtin `{nif()}` writes that check digit.
- `sk_SK`, Slovak, with `first-name`, `last-name`, `person`, `sex`, `sex-digit` and `title`. `{/sk_SK.person}` renders e.g. `Viera Kotľárová`. The name counts are those of the residents of three towns: first names from Prešov, Trenčín and Zvolen, and last names from Prešov and Trenčín, all under CC BY 4.0. A name that fewer than 5 residents of one sex bear is left out. `žena` and `muž` weigh Eurostat's counts of Slovakia's women and men, credited "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026". `title` holds `Ing.`, `Mgr.`, `Bc.`, `MUDr.`, `MVDr.`, `JUDr.`, `PhDr.` and `RNDr.`, written before about one name in 21, with weights of ours.
- `sk_SK.rodne-cislo` draws a Slovak rodné číslo, such as `041213/1676`, for someone born in the last hundred years. No test series was found, so such a number may be a living person's.
- `misc.edge-string` draws strings that often break software, such as `null`, `=1+1`, a zero-width space and an SQL injection. `{/misc.edge-string-kind[sql-injection].edge-string}` draws one kind, and `misc.edge-string-control` draws strings with a tab, a line break, a NUL, or a space at either end. Most come from the Big List of Naughty Strings, and some are rude.
- Every change to `misc`'s odd values, or to how the formats write them, is now tested against
  PostgreSQL and MySQL: each value is loaded and compared with what comes back. MySQL reads them from
  `sql`, under `ANSI_QUOTES` and `NO_BACKSLASH_ESCAPES` in its `sql_mode`, and from `csv`, `tsv` and
  `ndjson`, loaded with `ESCAPED BY ''`. PostgreSQL reads them from `sql`, `pgcopy`, `csv` and `ndjson`,
  and from `tsv` with its backslashes doubled. PostgreSQL refuses a NUL, and `tsv` writes a tab or a line
  break as a space.
- `ro_RO`, Romanian, with `first-name`, `last-name`, `person`, `sex`, `sex-digit` and `title`. `{/ro_RO.person}` renders e.g. `Sabina Stoica`. The names are a language model's recall, and their weights are estimates.
- `ro_RO.cnp` draws a Romanian personal number, the CNP, for someone born in the last hundred years. No test series was found, so such a number may be a living person's. `{cnp(x,d)}` prints one for a sex and a birth day.
- `sl_SI`, Slovene, with `first-name`, `last-name`, `person`, `sex`, `sex-digit` and `title`. `{/sl_SI.person}` renders e.g. `Silva Virtič`. The names are those of the Statistical Office of Slovenia's counts.
- `sl_SI.emso` draws a Slovenian personal number, the EMŠO, for someone born in the last hundred years. No test series was found, so such a number may be a living person's. `{emso(x,d)}` prints one for a sex and a birth day.
- `es_ES`, Spanish, with `first-name`, `last-name`, `person`, `sex` and `title`. A person has two surnames, the first of each parent. The names are those of Spain's statistics office (INE), with their counts.
- `es_ES.dni` draws a Spanish DNI number with its check letter. No test series was found, so such a number may be a living person's. `{dni()}` prints the letter of the eight digits before it; fewer digits read as if zeros came first.
- `sv_AX`, Swedish on Åland, with `first-name`, `last-name`, `person`, `sex` and `title`, and `phone` and `henkilotunnus`. Fixed numbers are under Åland's area code 018. The names are ÅSUB's counts, filled out with a language model's recall.
- `fo_FO`, Faroese, with `first-name`, `last-name`, `person`, `sex` and `title`. The names are Statistics Faroe Islands' counts, filled out with a language model's recall.
- `ErrInternal` matches the error of any call of the Go library that met a state fejkdata's own code should never reach, which used to panic. No call panics for it now, nor does a function a call returns, such as the one `FakeRows` gives. A panic of a function you passed in, such as `Write`'s writer or `WriteEach`'s `open`, passes through unchanged. The CLI prints it with the advice to report it and exits 1. The npm package gives its `FejkdataError` the kind `"internal"`.

### Changed

- `ascii` folds `ǎ`, `ǧ`, `ș` and `ț`, and their capitals, to `a`, `g`, `s` and `t`, where it dropped them. `slugify` folds them the same way, where it changed them to `-`.
- `email` in `da_DK`, `en_US` and `sv_SE` may now end in a birth year, such as `jenny.samuelsson1992`. `sv_SE.email` also draws from more first and last names, number suffixes and example domains, and counts 4 million values where it counted 1 million. A column of any of the three marked `unique` can run a million rows. **This changes what a seed draws** from these paths and every path under them.
- `username` in `da_DK`, `de_DE`, `en_US`, `et_EE`, `fi_FI`, `fr_FR`, `lt_LT`, `lv_LV`, `nb_NO`, `nn_NO` and `sv_SE` may now end in a birth year or in two, three or four digits, such as `anna.lind1989` and `varm_orn4127`. The load counts at least 2 million values for each, where it counted about 14,000 to 67,000. A unique column of one can hold a million rows. **This changes what every seed prints** from these paths and from every path that reads them.
- The rows of the template being run are drawn on every CPU: `-n` in the CLI, and the row count of `render` in the Python package. The npm package draws them on one CPU. The bytes don't depend on the number of CPUs, and the environment variable `GOMAXPROCS` sets how many a run uses. **This changes what every seed prints**, in the CLI, in `--emit` and `FakeRun`, and in the Python and npm packages: each row now draws from the seed and its row number, where every row drew on from the row before it. So what one row draws no longer changes the next row. The rows of each `--emit` and `FakeRun` template are drawn on every CPU too. A `{seq()}` or `tick` still counts in row order. Where a row counts more or fewer times than the first row did, the rows from around that row on are drawn on one CPU. `Fake`, `FakeRecord`, `FakeStruct` and a template's `Fake` print what they printed.
- The npm package's `records` and Go's `cli.RecordDrawer` draw each row as `render` and `Write` draw it under a record format, from the seed and its row number.
- The npm package's `records` reads the `repeat` at the top of a template when the `repeat` option is left out, and takes an object whose `format` is one reference to a record. It refused both before. Go's `cli.RecordDrawer` takes such templates too, and its caller counts the rows.
- `--emit` and `FakeRun` hold in memory, of each row a child may read, only the first column and the columns a child reads, where they held every column. Where that leaves any row of a template as one empty cell, they still hold every column of that template's rows. A run of 100,000 posts with 500-letter bodies, whose child reads each post's `id` and `community_id`, held 54 MB and now holds 4 MB.
- A run of `--emit` or `FakeRun` loads the data once, where it loaded it again twice for each template. `--emit` loads it once more before its run starts. In the library's benchmark, `FakeRun` with one template that reads `en_US.address` and six that read only its rows, one record each and none written out, took 1.6 s and now takes 0.23 s. A category that reads `/dataset.<template>` now loads when a template of the run first reaches it. One that no template reaches must still compile, but a reference in it to a column its parent lacks no longer fails the run.
- The error for `{w as l}{l.country}` over `"w": ["{/who.de}", "{/who.us}"]` now names the first reference and two fixes: a field on each item, or a table of one row per item. That path steps through a choice whose items are references, and still fails to load. The old error said that no variant carried `country`, though both categories did. The README's new "A locale per row" shows the table.
- The README's goals have a new goal 2, that one template language covers almost any test-data job, and list the goals to maintain last at each level. Most goals have a new number, and the package docs that cite one follow. No value changes.
- A `unique` column that reads one name more than once is now judged as a run draws it. Two reads that draw different parts of a name, such as `{p.first}` and `{p.last}` of a `p` whose category holds several items, share the name's pick, and the load used to judge each as a draw of its own. So it could admit a run that stopped at a row with no new value in 101 draws, and now refuses that run before it writes anything. It also refuses some runs that used to finish: a run is refused where a draw prints one of its likeliest values more than three times in four, and those odds are now worked out as a run draws them. Ask for fewer rows, or add a `{seq()}`. A lone `..` after a name, such as `{t..region.town}`, was judged by its worst case, and is now judged by its odds, so a run of it that would finish is no longer refused. The load still takes the worst case for two such reads in four cases. A run wrote the name's table. The two reads share a draw under the name's own that the load doesn't follow, such as a row drawn under the row a selector gave the name. The name is bound after a `..`, as `t` is in `{/street..town as t}`, and one read prints from its row while another steps up from it. Or the picks of the column's names, their rows and items, make more than 65 536 combinations.

## 0.9.5 - 2026-12-23

### Changed

- The binaries, packages and image are built with GoReleaser v2.20.7.

## 0.9.4 - 2026-12-11

### Changed

- The binaries, packages and image are built with GoReleaser v2.20.6.

## 0.9.3 - 2026-12-08

### Changed

- The binaries and image are built with Go 1.27.5.

## 0.9.2 - 2026-12-06

### Changed

- The binaries, packages and image are built with GoReleaser v2.20.5.

## 0.9.1 - 2026-12-04

### Changed

- The binaries, packages and image are built with GoReleaser v2.20.4.

## 0.9.0 - 2026-11-29

### Breaking

- `geo.DK.street`, `geo.FI.street`, `geo.LT.street`, `geo.SE.street` and `geo.US.street` drop the 352 rows that are not street names: `Poste restante` (in 332 Finnish localities), a name said twice such as `Busö Busö`, a name with a letter lost such as `All‚vägen`, a description such as `Kvartersvägar och parkeringsvägar på Lars Kaggsgatan`, and a name with a trailing comma, a doubled space or a remark in parentheses such as `Addison Ln,`, `Leopoldo  Godovskio g.`, `Island Avenue (Glp)` and `Kolonihaverne Ved Lykkesholmsvej (Nord)`. Two `geo.FI.street.swedish-name` values written badly, `Sandviksalle´n` and `Svartholmen (Drumsö)`, are the Finnish name now. A seeded draw of a street, or of `geo.DK.address`, `geo.FI.address`, `geo.LT.address`, `geo.SE.address`, `geo.US.address`, `da_DK.address`, `fi_FI.address`, `lt_LT.address`, `sv_SE.address` or `en_US.address`, may print another value.
- A first name with a row under both sexes needs its sex in a selector: `sv_SE.first-name[Aaron]` names two rows and fails, as `en_US.first-name[Taylor]` does, so write `sv_SE.sex[m].first-name[Aaron]`. The tables now hold every first name down to a few bearers, so 679 `sv_SE`, 271 `fi_FI`, 759 `fr_FR` and 1,871 `en_US` first names that had one row now have two.
- A record's columns come in the order its template lists its fields, not in name order: `{"format":"","zip":"…","city":"…"}` writes `zip,city`, where it wrote `city,zip`. A table's columns come in the order of its header. This holds in every `--format` and in `Record.Columns()`. A seed draws the same values, and only their places change. A load that lists columns by position, such as `LOAD DATA` or a `\copy` with a column list, must list them as the template does; one that reads the CSV header or a JSON object's keys is unaffected. A struct that `FakeStruct` fills is unaffected.
- `{ascii(x)}` and `{slugify(x)}` fold the Vietnamese letters: `Nguyễn` becomes `Nguyen`, not `Nguyn`, and slugs to `nguyen`; `Đặng` becomes `Dang`, not `Dng`.
- `misc.territory[EH].tld` is empty, not `.eh`, so a draw of `misc.territory.tld` is empty once in 241: the root zone has never delegated `.eh`, and `misc.tld` doesn't hold it.
- The `phone-mobile` and `phone-fixed` prefix tables of `da_DK`, `de_DE`, `fi_FI`, `fr_FR`, `lt_LT` and `nb_NO` are now `phone-mobile-prefix` and `phone-fixed-prefix`: write `{/de_DE.phone-fixed-prefix[030].name}` where you wrote `{/de_DE.phone-fixed[030].name}`. `phone-mobile` and `phone-fixed` draw a full number. Rename a `--data-path` file that replaces a prefix table to `phone-mobile-prefix.json` or `phone-fixed-prefix.json`: under the old name it replaces the full-number category instead. In `da_DK` and `nb_NO` the load then passes and `phone` stops using your prefixes, and in the other four it fails for want of `national`.
- `phone` of `de_DE`, `et_EE`, `fi_FI`, `fr_FR`, `lt_LT`, `lv_LV` and `sv_SE` reads the full-number `phone-mobile` and `phone-fixed`. A `--data-path` file that replaces either one now changes what `phone` draws, and must carry `national`, and `international` too in all but `et_EE` and `lv_LV`. `phone` keeps its formats, its shares of mobile and fixed and its columns, but a seed draws other numbers from it in five of the seven.
- `en_US.last-name` spells 193 names as Wikidata's people of United States citizenship with that family name mostly have them, such as `O'Brien`, `MacDonald`, `D'Angelo` and `St. John`, where it wrote `Obrien`, `Macdonald`, `Dangelo` and `Stjohn`. `fr_FR.last-name` gives 639 names their accents the same way, such as `Lefèvre`, `François` and `Lévêque`, where it wrote `Lefevre`, `Francois` and `Leveque`. A selector must use the new spelling: write `en_US.last-name[O'Brien]` where you wrote `en_US.last-name[Obrien]`, and `fr_FR.last-name[Lefèvre]` where you wrote `fr_FR.last-name[Lefevre]`. A name with no form that at least 5 of those people, and more than half of them, have stays as before. The locale pages say which forms the import tries. The rows move, so a seed draws other last names.

### Added

- `--emit <template>=<count>` writes several linked templates in one run, such as customers and their orders. Give it once per template. A template reads the rows of another through `{/run.<template>}`, so `{/run.customers as c}{c.id}` in `orders` is the id of a customer the run wrote. A template that another one reads is written first, and each template's rows stay together. `--format sql` and `pgcopy` write every template to stdout, each to the table named by the last segment of its path. With more than one template, `csv`, `tsv`, `ndjson` and `json` need the new `--out-dir <folder>`, which gets one file per template. In Go, `FakeRun` does the same with `Emit`, and `ErrRun` marks a run it refuses. A template that reads `/run` loads only in a run, so keep a run's templates in a data directory of their own. A run refuses data that holds a root category or folder named `run`.
- In Go, `cli.Execute(args, stdin, stdout, modules...)` runs the CLI over the arguments and streams you give it, where `cli.Main` reads the process's own. It prints no failure. It returns an `Outcome`: the exit code, the error, the stage that failed (`arguments`, `template`, `load`, `output` or `internal`), and the line of advice, kept out of the message.
- In Go, `cli.ParseSeed`, `cli.ParseToday` and `cli.ParseRepeat` read a seed, a day and a count of renders as `--seed`, `--today` and `--repeat` do.
- In Go, `cli.RecordDrawer(f, template)` draws a template's records as `--format` does: the record a path names where the template is one reference and nothing else, else the template's own columns.
- In Go, `data.Named()` returns each shipped module's `Modules` by its namespace, such as `sv_SE` or `geo.SE`, to load only the modules a caller names.
- An npm package: `npm install @larvit/fejkdata`, then `(await load()).render(template, { seed, today })` returns what the CLI prints for the same template, seed and day. `render` also takes `repeat` and `format`. The package is the CLI built to WebAssembly, with all the shipped data. It is an ES module with TypeScript types, runs in Node 22.3 or later, Bun, Deno and a browser, and doesn't depend on any other package.
- The npm package exports the TypeScript type `ShippedPath`, every path of the shipped data, so an editor completes a path.
- The npm package's `load` also takes `data`, the shipped modules to load, and `files`, your own data files laid over them. What it returns has `fake(path, { seed, today })` for one value and `records(template, { seed, today, repeat })` for rows as objects. An `integer` column is a `bigint`. `paths()` lists the loaded paths as `fejkdata --list` does. The package exports `isTemplate(text)`, which tells whether a string is a template or a path. A `FejkdataError` has a `kind`: `"misuse"`, `"load"`, `"limit"` or `"other"`. TypeScript types a row of an object template from its fields, where the template is written `as const`.
- A Python package on PyPI: `pip install fejkdata`, then `fejkdata.render(template, seed=…, today=…)` returns what the CLI prints for the same template, seed and day. `render` also takes `table`, `data_path`, `no_shipped_data`, `separator` and `null_text`, each passing the CLI flag of its name. The package carries the CLI and all the shipped data. It installs on Linux, macOS and Windows, on amd64 and arm64, and needs Python 3.11 or later. It doesn't put a `fejkdata` command on the path.
- `fejkdata.paths()` in the Python package returns every path the data offers, as `fejkdata --list` prints them. It takes `data_path` and `no_shipped_data` as `render` does, so a Python author who layers a folder over the shipped data sees which paths load.
- Every locale draws a full mobile number from `phone-mobile` and a full fixed one from `phone-fixed`, such as `sv_SE.phone-mobile` and `sv_SE.phone-fixed`, in the national form, each with `national` and `international`. `en_US.phone-fixed` reads `en_US.phone-mobile`, since a US number doesn't show its kind.
- `{isin()}`, `{cusip()}` and `{aba()}` compute the check digit of an ISIN, a CUSIP and a US routing number from the characters rendered before them.
- `{vin(WMI)}` renders a whole VIN of a manufacturer code, with a valid check character.
- `misc.isin` and `misc.cusip` draw an ISIN and a CUSIP with a valid check digit.
- `misc.bic` draws a BIC, a bank identifier code, with ISO 9362's structure and no test, passive or reverse billing location.
- `fr_FR.first-name` has the row `M'Hamed` and `fr_FR.last-name` the row `N'Diaye`. The name imports used to drop a name with a one-letter part before an apostrophe, such as `N'Diaye`, and now keep it, written with the ASCII apostrophe. A lone initial is still dropped.
- The name tables of `sv_SE`, `fi_FI`, `fr_FR` and `en_US` hold every first name borne by at least 5 people (`en_US`: 50) and every last name borne by at least 50 (`sv_SE`), 5 (`fi_FI`), 200 (`fr_FR`) or 500 (`en_US`), where they held the commonest 2,000 per sex and 5,000. `sv_SE.first-name` goes from 4,000 rows to 47,889 and `fr_FR.last-name` from 5,000 to 54,262. A seed draws other names than before, and with them other sexes, ids and emails.
- `NewRecordWriter(w, format)` writes records in Go as the CLI's `--format` does, with each format's framing: the `[` and `]` of JSON, an `INSERT` per 1000 rows and the `\.` that ends a COPY block. The format is `CSV{}`, `JSON{}`, `NDJSON{}`, `PGCopy{Table: …}`, `SQL{Table: …}` or `TSV{}`, and its fields are its options. `Write(record)` writes one record and `Close()` ends the output. `WriteHeader(record)` writes a CSV or TSV header alone, for a file with no rows.
- `--null-text T` sets the text `--format csv` writes for a null column, such as `NULL`, which MySQL's `LOAD DATA` reads as null. `csv` quotes any value equal to T, so it loads as text. The flag is refused under any other `--format`, and for a T that `csv` would quote. In Go, `CSV{NullText: T}` writes the same, and writes a T that `csv` would quote in quotes.

### Changed

- `--format pgcopy` and `Record.PGCopyLine` write a NUL character as `\000`, so PostgreSQL refuses the row and names its line. A raw NUL made `psql` cut the row short and load a corrupted one. The README says what `csv`, `sql` and `tsv` do with a NUL.
- The error for a `{` that is never closed names both fixes: write `{{` for a literal brace, or close the token with `}`.
- `--list`, `--help` and `--version` exit `1` and name the failure when stdout can't be written, as on a full disk. They exited `0`.
- `misc.territory[KZ].capital` is `Astana`, not `Nur-Sultan`. `misc.territory[PW].capital` is `Ngerulmud`, not `Melekeok`, the state it lies in.

## 0.8.0 - 2026-11-21

### Added

- The README's [For coding agents](https://github.com/larvit/fejkdata#for-coding-agents) section has a snippet
  to paste into a project's `AGENTS.md`, and the shell lines an agent runs: find a path with `--list`, render it,
  fix a reference that lacks its leading slash as the error says, and repeat a run with `--seed` and `--today`.
- `data-listing/paths.json`, every path `--list` prints for the shipped data with its `kind` (`real`, `valid` or
  `invented`, or several), an `example` rendered with seed 1, and its `source`. A field of a category has its own
  kind and source where they differ from the category's. `docs/shipped-paths.md` lists every path the same
  way. A program reads the file from the module at the version it pins, from this release on.

### Changed

- `fejkdata --help` opens with the README's lead and the two commands people run most,
  `echo '{/sv_SE.person}' | fejkdata` and `fejkdata --list`. A CLI that another module builds on `cli.Main`
  prints the usage alone, whatever its name.
- The package description that brew, scoop, apt, dnf and apk show, and the Go package comment that pkg.go.dev
  shows, open with "Fake data for tests. Related values match, like a postcode and its city."

## 0.7.0 - 2026-11-20

### Breaking

- Rename the option `let` to `hidden`: a template written with `let` fails to load, and the error says to
  use `hidden`. `let` stays reserved, and a field or a name can no longer be `hidden` or `let`, which
  breaks a `{/x as hidden}` or a field `hidden` that loaded before.
- A field in `hidden` is left out of the listing at any depth: `--list` and the `.fejkdata.json` index no longer
  show it or any path below it. A read of its path still draws it. A record writes no column for a
  `hidden` field. These fields, which only other fields read, moved into `hidden`, so their paths left the listing:
  `misc.ip.wide4.o`, `misc.ipv6.g` with `.n` and `.t`, `misc.mac.local.n`, `misc.version.n`, `.pre` and
  `.suffix`; `company-coined.a` and `.b` in `da_DK`, `de_DE`, `fi_FI`, `nb_NO` and `sv_SE`; `price.amt` and
  `.cents` or `.ore` in `da_DK`, `de_DE`, `en_US`, `fi_FI`, `nb_NO` and `sv_SE`; and
  `sv_SE.organisationsnummer.group`, `.head` and `.tail`. Already a `hidden` field, `sv_SE.person.birth` with
  `.date` and `.sign` left the listing too. A `--format csv` of a category whose every field moved, such as
  `misc.version`, fails with `ErrNoColumns` and names the one-column record to write instead.

### Added

- `lt_LT`, Lithuanian, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/lt_LT.person}` renders e.g.
  `Ona Kazlauskienė`. The 50 commonest first names of each sex weigh the people born since 1900 in the State Enterprise
  Centre of Registers' Population Register (CC BY 4.0), and a program showing them credits "Valstybės įmonė Registrų
  centras". Every other first name and every last name is a language model's recall, ranked and weighted by rank; the
  weights are estimates. A woman bears a feminine form of a last name, the unmarried such as `Kazlauskaitė` or the
  married `Kazlauskienė`. `lt_LT.sex` carries Lithuania's population on 1 January 2025 from Eurostat, and a program
  showing it credits "Source: Eurostat". The Go package is `github.com/larvit/fejkdata/data/lt_LT`, and the CLI
  carries it.
- `et_EE.phone`, an Estonian phone number such as `5123 4567`, or `+372 5123 4567` in its `international` form, drawn from
  the ranges of the Estonian numbering plan: mobile numbers ten times as often as fixed ones.
- `lt_LT.phone`, a Lithuanian phone number such as `0 612 34567`, mobile ten times as often as fixed, with `national`
  and `international` (`+370 612 34567`) fields. Lithuania's numbering plan keeps no range for fiction, so a
  number may be a real subscriber's. A fixed number reads `lt_LT.phone-fixed`, the plan's 47 area codes of a
  city or district, selected by its code with the trunk 0, as `phone-fixed[037]`; a mobile one reads
  `lt_LT.phone-mobile`.
- `lv_LV`, Latvian, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/lv_LV.person}` renders e.g.
  `Anna Bērziņa`. First names weigh the persons of the Office of Citizenship and Migration Affairs' register
  (CC0 1.0) by their first given name, and a program showing them credits "Avots: Pilsonības un migrācijas lietu
  pārvalde". Last names are a language model's recall, ranked and weighted by rank; the weights are estimates. A
  woman bears the feminine form of a last name, such as `Bērziņa`. `lv_LV.sex` carries Latvia's population on
  1 January 2025 from Eurostat, and a program showing it credits "Source: Eurostat". The Go package is
  `github.com/larvit/fejkdata/data/lv_LV`, and the CLI carries it.
- `lv_LV.personas-kods`, a Latvian personal code such as `16117519997`, drawn over the last hundred years by
  Eurostat's counts of people under 18, 18 to 64 and 65 to 99. A person born from 1 July 2017 gets a code that starts
  with `32` and holds no date. A code passes the check digit as python-stdnum computes it, but the Office of
  Citizenship and Migration Affairs names no test series and no unassigned range, so a code may be a living
  person's. Also `{personaskods(d)}`, which prints a whole code for the `YYYYMMDD` date `d` reads. A program
  showing the birth years credits "Source: Eurostat", as `DATA-LICENSES.md` says.
- `lv_LV.phone`, a Latvian phone number such as `29 123 456`, or `+371 29 123 456` in its `international` form. It is
  drawn from the Latvian numbering plan's mobile range 2XXXXXXX ten times as often as its fixed range 6XXXXXXX. The plan
  reserves no range for fiction or tests, so a number may be a real subscriber's.
- `lv_LV.company`, an invented name such as `SIA "Elektro"` and a legal form: an `SIA`, `IK`, `AS`, `PS` or `KS`, each
  drawn as often as the Register of Enterprises' open data (CC0 1.0) counts the merchants of that form in the Commercial
  Register that have no termination date. The abbreviation and the quotes sit where the register's names of that form
  put them. The name shapes and the words of `company-word` and `company-coined` come from the register's names, and a
  word weighs the names that hold it. Also `lv_LV.date`, a date from 1970 to 2029 such as `02.04.2019`, and
  `lv_LV.email`, built like `de_DE.email`, with a `reserved` path.
- `lt_LT.company`, an invented name such as `UAB "Alfa"` and a legal form: a `UAB`, `MB`, `ŽŪB` or `AB`, each drawn as
  often as the Register of Legal Entities' open data (CC BY 4.0) counts the entities of that form. The abbreviation and
  the quotes sit where the register's names of that form put them. The name shapes and the words of `company-word` and
  `company-coined` come from the register's names, and a word weighs the names that hold it. A program showing the data
  credits "Valstybės įmonė Registrų centras". Also `lt_LT.date`, a date from 1970 to 2029 such as `2019-04-02`, and
  `lt_LT.email`, built like `de_DE.email`, with a `reserved` path.
- `et_EE`, Estonian, with `first-name`, `last-name`, `person`, `sex` and `title`. `{/et_EE.person}` renders e.g.
  `Liis Tamm`. Both name tables are a language model's recall, ranked and weighted by rank; the weights are
  estimates. A woman bears the feminine form of a Russian last name, such as `Ivanova`. `et_EE.sex` carries Estonia's population on 1 January 2025 from
  Eurostat, and a program showing it credits "Source: Eurostat". The Go package is
  `github.com/larvit/fejkdata/data/et_EE`, and the CLI carries it.
- `fr_FR`, French: `first-name` by sex, `last-name`, `title`, `sex` and `person`, such as `Danielle Faucher`. A first name
  weighs the children who got it as their first one in 1944 to 2023, and a last name the people born in 1891 to 2000 who
  bear it, from INSEE (Licence Ouverte 2.0); `sex` weighs femme and homme by the population on 1 January 2025 from
  Eurostat (CC BY 4.0, provisional). A program showing the counts credits "Source : Insee, Fichier des prénoms,
  08/07/2024" and "Source : Insee, Fichier des noms de famille, 22/05/2018", and for the sexes "Source: Eurostat", as
  `DATA-LICENSES.md` says.
- `fr_FR.nir`, a French NIR such as `271121647338041`, drawn over the last hundred years by INSEE's counts of under 18,
  18 to 64 and 65 and over. It passes the key check but INSEE publishes no test series and no unassigned range, so a
  number may be a living person's. Also `{nir()}`, which prints the key of the 13 characters before it,
  `fr_FR.sex-digit`, which makes a number agree with a sex bound as `s`, and `fr_FR.department` and
  `fr_FR.nonzero-number`, which `fr_FR.nir` reads. A program showing the birth years credits "Source : Insee, Bilan
  démographique 2025", as `DATA-LICENSES.md` says.
- `fr_FR.phone`, a French phone number such as `06 39 98 12 34`, mobile ten times as often as fixed, with `national`
  and `international` (`+33 6 39 98 12 34`) fields. Every one lies in a root the Arcep's plan national de numérotation
  keeps for fiction, so none reaches anyone. It reads `fr_FR.phone-mobile`, the root `06 39 98`, and
  `fr_FR.phone-fixed`, the roots `01 99 00`, `02 61 91`, `03 53 01`, `04 65 71` and `05 36 49`.
- `fr_FR.company`, an invented name such as `Terra Bâtiment SAS` and a legal form: a sole proprietor (`EI`), whose name
  is a first and a last name with no abbreviation, or an `SARL`, `SAS`, `SNC` or `SA`, each drawn as often as INSEE's
  Sirene register counts active legal units of that form; the `SCI` and the other forms aren't drawn. The name
  shapes, the 120 commonest trade words and the roots come from the register's names, and a word weighs the names
  that hold it. A program showing the data credits "Source : Insee, Sirene, StockUniteLegale, 1er novembre 2026", names
  the Licence Ouverte 2.0 and says that the data is reduced to five legal forms and derived from the register's names.
  Also `fr_FR.date`, a date from 1970 to 2029 such as `02/04/2019`, and `fr_FR.email`, built like `de_DE.email`.
- `et_EE.company`, an invented name such as `Saare Technologies OÜ` and a legal form: a sole proprietor (`FIE`), whose
  name is one person's first and last name, or an `OÜ`, `UÜ`, `AS` or `TÜ`, each drawn as often as the e-Business
  Register counts the businesses of that form entered in it. Any other name carries its abbreviation after it or before
  it, such as `AS Audio Restoran`, as often as the register's names of that form do. The non-profits and the other forms
  aren't drawn. The name shapes and the words of `company-word` and `company-coined` come from the register's names, and
  a word weighs the names that hold it. A program showing the data credits "Source: e-Business Register, Centre of
  Registers and Information Systems (RIK)", names CC BY 4.0 and says that the data is reduced to five legal forms and
  derived from the register's names.
  Also `et_EE.date`, a date from 1970 to 2029 such as `02.04.2019`, and `et_EE.email`, built like `de_DE.email`.
- `et_EE.isikukood`, an Estonian personal identification code such as `36805280109`, drawn over the last hundred
  years by Statistics Estonia's counts of people under 18, 18 to 64 and 65 to 99. It passes the check digit but the
  regulation names no test series and no unassigned range, so a code may be a living person's. Also
  `{isikukood(x,d)}`, which prints a whole code for the sex digit `x` reads and the `YYYYMMDD` date `d` reads, and
  `et_EE.sex-digit`, which makes a code agree with a sex bound as `s`. A program showing the birth years credits
  "Source: Statistics Estonia", as `DATA-LICENSES.md` says.
- `lt_LT.asmens-kodas`, a Lithuanian personal identification code such as `36707114290`, drawn over the last hundred
  years by Eurostat's counts of people under 18, 18 to 64 and 65 to 99. It passes the check digit but the
  Population Register publishes no test series and no unassigned range, so a code may be a living
  person's. Also `{asmenskodas(x,d)}`, which prints a whole code for the sex digit that `x` reads and the `YYYYMMDD` date
  that `d` reads, and `lt_LT.sex-digit`, which makes a code agree with a sex bound as `s`. A program showing the birth years
  credits "Source: Eurostat", as `DATA-LICENSES.md` says.
- `misc.ip.documentation`, `.private` and `.cidr`, which draw only reserved addresses and blocks: RFC 5737's
  192.0.2.0/24, 198.51.100.0/24 and 203.0.113.0/24, and RFC 1918's 10.0.0.0/8, 172.16.0.0/12 and 192.168.0.0/16.
  Also `misc.ipv6`, inside RFC 3849's 2001:db8::/32, and `misc.mac.local`, a locally administered unicast address.
  `misc.ip` still draws an address a real host may hold, now through `misc.ip.wide4` and `.wide6`, so a seed draws
  a different `misc.ip` than before.
- `url.reserved` and `email.reserved` in `da_DK`, `de_DE`, `en_US`, `fi_FI`, `nb_NO`, `nn_NO` and `sv_SE`, and
  `et_EE.email.reserved` and `fr_FR.email.reserved`, which draw only `example.com`, `example.org` and
  `example.net`, or a subdomain of one, so
  no value reaches a real site or mailbox. Each of those `url`s, and `en_US.email` and `sv_SE.email`, still draw
  registrable domains such as `example.se` and `example.io` by default, in the same shares as before. A seed draws a
  different `url` in each of the seven locales, and a different `email` in `en_US` and `sv_SE`, than before.
- `PathName` returns the final name of a path, selectors left out, such as `currency` for `misc.currency[US Dollar]`; the
  CLI takes its default `--table` from it.
- `word`, `sentence` and `paragraph` for `da_DK`, `de_DE`, `fi_FI`, `nb_NO` and `nn_NO`, with `word.noun`, `.verb`,
  `.adj` and `.adv` drawing one part of speech and the tables `word-noun`, `word-verb`, `word-adj` and `word-adv` they
  draw from, built from Norsk ordbank (Språkbanken, CC BY 4.0), COR (Dansk Sprognævn,
  CC0), Kotus's Nykysuomen sanalista (CC BY 4.0) and Wikidata's German lexemes (CC0). The Norwegian and Danish words
  carry a noun's and an adjective's `definite` and a verb's `present`, such as `huset` and `løper`, and a German
  noun its `plural`, such as `Häuser`; the Finnish list gives no forms. A program showing the Norwegian or Finnish
  words credits Språkbanken or Kotus, as `DATA-LICENSES.md` says.
- `word`, `word-noun`, `word-verb`, `word-adj`, `word-adv`, `sentence` and `paragraph` for `fr_FR`, with a noun's `plural`,
  such as `chevaux`, from the English Wiktionary's French entries as kaikki.org extracts them (CC BY-SA 4.0). A
  program showing them credits Wiktionary's contributors and shares any change to them under the same licence, as
  `DATA-LICENSES.md` says.
- `word`, `word-noun`, `word-verb`, `word-adj`, `word-adv`, `sentence` and `paragraph` for `et_EE`, with a noun's
  nominative `plural`, such as `majad`, from Wikidata's Estonian lexemes (CC0).
- `word`, `word-noun`, `word-verb`, `word-adj`, `word-adv`, `sentence` and `paragraph` for `lv_LV`, with a noun's
  nominative `plural`, such as `mājas`, from Tēzaurs.lv (CC BY-SA 4.0). A program showing them credits the Artificial
  Intelligence Laboratory, IMCS, University of Latvia and shares any change to them under the same licence, as
  `DATA-LICENSES.md` says.
- `word`, `word-noun`, `word-verb`, `word-adj`, `word-adv`, `sentence` and `paragraph` for `lt_LT`, with a noun's
  `plural`, such as `mamos`, from the English Wiktionary's Lithuanian entries (CC BY-SA 4.0). A program
  showing them credits "Wiktionary contributors" and shares any change to them under the same licence, as
  `DATA-LICENSES.md` says.
- `month` and `weekday` for `da_DK`, `de_DE`, `en_US`, `fi_FI` and `nb_NO`, Unicode CLDR's stand-alone names, such as
  `January`, `tirsdag`, `tammikuu` and `Donnerstag`, selected by 1 to 12 and 1 (Monday) to 7.
- `price`, `time`, `url`, `username` and `color` for `da_DK`, `de_DE`, `fi_FI`, `nb_NO` and `nn_NO`, each as the country
  writes it: a price as `1.234,50 kr.` in Denmark and `1 234,50 €` in Finland, a time as `15.04` in Finland and `15:04` in
  Germany, and a colour name in the locale's language or, two draws in three, a hex code.
- `color`, `month`, `price`, `time`, `url`, `username` and `weekday` for `et_EE`, `fr_FR`, `lt_LT` and `lv_LV`, written as
  the country writes them: a price as `1 234,50 €`, a time as `15:04`, and `month` and `weekday` as CLDR's stand-alone
  names, such as `jaanuar`, `lundi`, `sausis` and `Pirmdiena`. Each `url` carries a path `reserved` that draws only
  `example.com`, `example.org` and `example.net`, or a subdomain of one, and its default `url` also draws registrable
  domains such as `example.ee`.
- `de_DE.company`, drawing a sole proprietorship, a partnership or a corporation as often as Destatis counted legal units
  of that kind in 2024, and the forms of a group evenly. Also `de_DE.email` and `de_DE.date`, such as `02.04.2019`. A program showing the counts credits "© Statistisches Bundesamt (Destatis), 2025", names the licence
  Datenlizenz Deutschland – Namensnennung 2.0 (`dl-de/by-2-0`), links it, and says that the groups are split and the
  counts reduced to six legal forms.
- `geo.DE`, Germany's Länder, Kreise, places and postal codes from GeoNames, with `de_DE.address` printing one
  place with a street and house number, such as `Hauptstraße 12\n01945 Tettau`. A place weighs the postal codes it
  holds, a count of postal codes rather than of people, as GeoNames publishes no population. The streets are invented: a
  language model's recall of street names common in Germany, each drawn as often as another and belonging to no
  place, as no open register is known to cover the country whole. A program showing the places credits
  "Postal codes from GeoNames, www.geonames.org". The Go package is `github.com/larvit/fejkdata/data/geo/DE`, which
  `data/de_DE` imports, and the CLI carries it.
- `geo.EE`, Estonia's maakonnad, municipalities, localities, postal codes and streets, with `et_EE.address` printing
  one place with a street and a house number, such as `Sarapuu tn 70\n76901 Tabasalu alevik`. A region, a municipality
  and a locality are selected by EHAK code, as `{/geo.EE.locality[0784]}`, and a region or a municipality by its
  name too. A region, a municipality and a locality weigh their people in Statistics Estonia's
  census of 2021, and a postal code and a street their addresses in the Land and Spatial Development Board's address
  data. Tallinn is one place, without its linnaosad. A place whose addresses are farms' names has no street
  and ships no place, which leaves out most külad and the municipalities Kihnu, Muhu, Ruhnu and Vormsi. A program
  showing the places credits "Haldus- ja asustusjaotus: Maa- ja Ruumiamet 01.11.2026" and "Source:
  Statistics Estonia", and passes the population columns on under
  [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). The Go package is
  `github.com/larvit/fejkdata/data/geo/EE`, which `data/et_EE` imports, and the CLI carries it.
- `geo.LT`, Lithuania's apskritys, municipalities, localities, postal codes and streets, with `lt_LT.address` printing
  one place with a street and a house number, such as `Pramonės g. 30\nLT-17107 Šalčininkai`. A region, a
  municipality and a locality are selected by their code in the Address Register, as `{/geo.LT.locality[31003]}`,
  and a region or a municipality by its name too.
  A municipality weighs its residents at the start of 2026, as the State Data Agency counts them, a region its
  municipalities', and a locality its share, by its addresses, of its municipality's. A postal code and a street weigh their addresses in the Centre of Registers' register, an address as one and
  each of the premises at it as one more. A place with no street ships no place, which leaves out most small kaimai. A locality has no `lat` or
  `lon`. A program showing the places credits "VĮ Registrų centras, Adresų registras" and "Valstybės duomenų
  agentūra", links
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) and says the data was changed, as `DATA-LICENSES.md`
  describes. The Go package is `github.com/larvit/fejkdata/data/geo/LT`, which `data/lt_LT` imports, and the CLI
  carries it.
- `geo.LV`, Latvia's novadi and state cities, municipalities, localities, postal codes and streets, with
  `lv_LV.address` printing one place with a street and a house number, such as `Strautu ceļš 32\nJelgava, LV-3001`. A
  region and a municipality are selected by ATVK code or name, as `{/geo.LV.region[0051000]}`, and a locality by its
  code in the State Address Register, as `{/geo.LV.locality[100003003]}`. A region, a municipality and a
  locality weigh their people at the start of 2026, as the Central Statistical Bureau counts them. A postal code and a
  street weigh their addresses in the State Land Service's register, a building as one and each apartment in it as one
  more. A place whose addresses are houses'
  names has no street and ships no place, which leaves out most ciemi and 141 pagasti. A program showing the places
  credits "Izmantoti Valsts adrešu reģistra informācijas sistēmas dati" and "Centrālā statistikas pārvalde, Oficiālās
  statistikas portāls", links
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) and says the data was changed, as `DATA-LICENSES.md`
  describes. The Go package is `github.com/larvit/fejkdata/data/geo/LV`, which `data/lv_LV` imports, and the CLI
  carries it.
- `de_DE`, German, with `de_DE.person` and the tables it reads: `de_DE.first-name`, `de_DE.last-name`,
  `de_DE.sex` (`Frau` and `Mann`) and `de_DE.title` (`Dr.`, `Prof.` and `Prof. Dr.`). A first name that
  girls and boys both bear has a row under each sex, and a person's first name and sex agree. The first
  names are the city of Munich's open data of newborns' names for 2013 to 2025, weighing a name by the sum
  of the counts published for it, and `sex` carries Germany's population on 1 January 2025 from Eurostat.
  The last names are a language model's recall of names common in Germany, with estimated weights, as no
  open register of them was found. A program showing the first names credits "Datenquelle: Landeshauptstadt
  München, Statistisches Amt", names the licence Datenlizenz Deutschland – Namensnennung 2.0 (`dl-de/by-2-0`),
  links the dataset and says the files are summed; one showing the sex counts credits "Source: Eurostat". The Go package is
  `github.com/larvit/fejkdata/data/de_DE`, and the CLI carries it.
- `de_DE.steuer-id`, a German Steueridentifikationsnummer of ELSTER's test series. Its leading zero is one
  the Federal Central Tax Office doesn't give any number it issues. Of the first ten digits, one appears
  twice or three times, and the eleventh is the check digit of ISO 7064 MOD 11,10. A checker that refuses a
  leading zero refuses every number. The builtin `{steuerid()}` draws one.
- `de_DE.phone`, a German phone number such as `01511 2345678`, mobile ten times as often as fixed. Its
  `national` and `international` (`+49 1511 2345678`) fields are the two spellings of one number. It reads
  `de_DE.phone-mobile`, the 81 blocks in the Bundesnetzagentur's list of assigned mobile blocks, and
  `de_DE.phone-fixed`, the 5200 area codes that the Bundesnetzagentur's Vorwahlverzeichnis of 2022-07-27
  marks active, each with its Ortsnetz as `name`, selected as `phone-fixed[030]`. A number has the length
  the Bundesnetzagentur's plans give a number allocated now, and `de_DE.phone-subscriber` draws its
  subscriber number. The plans publish no register of assigned numbers, so a real subscriber may hold a
  number. A program showing the codes or blocks credits "Datenquelle: Bundesnetzagentur", names the
  licence Datenlizenz Deutschland – Namensnennung 2.0 (`dl-de/by-2-0`), links both lists and says the
  data was changed.
- `sv_SE.paragraph`, three to six `sv_SE.sentence` joined by a space, as `en_US.paragraph` joins its own.
- The README's per-locale notes moved to one page per folder of `data/` under `docs/locales`, listed in the README's Locale pages table; the release archives ship the pages.
- `geo.FR`, France's régions, départements, communes and postal codes, with `fr_FR.address` printing one place
  with a house number and a street, such as `94 Rue des Hirondelles\n14490 Balleroy-sur-Drôme`. A commune is selected by
  its INSEE code, as `{/geo.FR.locality[75056]}`, and weighs its people in INSEE's legal populations of 2023. Paris, Lyon
  and Marseille are one commune each. A postal code weighs the commune's addresses under it in the Base Adresse
  Nationale. Mayotte and the overseas collectivities ship no place. The streets are invented: a language model's
  recall of street names common in France, each drawn as often as another and belonging to no place. A program
  showing the places credits "Source : Insee, Fichier d'ensemble des populations en 2023, 18/12/2025" and "Source :
  Base Adresse Nationale, 20/11/2026". The Go package is `github.com/larvit/fejkdata/data/geo/FR`, which `data/fr_FR`
  imports, and the CLI carries it.

## 0.6.1 - 2026-11-20

### Changed

- The binaries, packages and image are built with GoReleaser v2.20.3.

## 0.6.0 - 2026-11-15

### Breaking

- `{/place as n}{n.tag} {n.zip}` fails to load where a `tag` cell of the table `place` reads
  `{/place.zip}`. It loaded and printed two postal codes that could differ, as a template's
  field reading the same reference was already refused. Drop `{n.zip}`, or write
  `{/place.zip}` for a second draw.
- `sv_SE.personnummer` is a table under `sex`, where it was a choice: `--format csv` and
  `FakeRecord` give its columns `sex`, `number`, `child`, `adult`, `senior` and `centenarian`, and
  a seed draws another number than it did. For the one number, write
  `{"format":"","personnummer":"{/sv_SE.personnummer}"}`. `sv_SE.sex[f].personnummer` draws a woman's number, and
  `{/sv_SE.sex as s}{s.first-name} {s.personnummer}` a name and a number that agree. The columns
  `child` to `centenarian` draw one age band each, as in `sv_SE.personnummer.centenarian`, and the
  new `sv_SE.personnummer-date` is the date and separator a number starts with.
- Every `address` record, of a locale and of a `geo` country, has the columns `municipality` and
  `region`, so its `--format csv` rows are two columns wider: `{/sv_SE.address as a}{a.locality}, {a.municipality}, {a.region}` prints
  such as `Kiruna, Kiruna, Norrbottens län`. Only `en_US.address` had a `region`, a state's
  abbreviation, and it gains `municipality`, the county. A tree of your own standing in for
  `geo.<CC>.address` needs both columns before a locale's `address` loads.
- `sv_SE.ip`, `en_US.ip`, `sv_SE.version` and `en_US.version` are gone: write `misc.ip` and
  `misc.version`, which draw the same values.
- `geo.FI.locality` and `geo.FI.municipality` have a `swedish-name` column, as `geo.FI.street` has,
  so their `--format csv` rows are a column wider. A locality's is the Swedish name Posti gives it,
  such as `Helsingfors` for `Helsinki`, and a municipality's is Statistics Finland's, such as `Åbo`
  for `Turku`. Each is the Finnish name where the source gives no Swedish one.

### Added

- `nn_NO`, Norwegian in the Nynorsk standard: `nn_NO.month` and `nn_NO.weekday`, Unicode CLDR's
  names such as `januar` and `tysdag`, `nn_NO.title`, and `person`, `fodselsnummer`, `phone`,
  `email`, `company`, `address` and `date`, which draw what `nb_NO` and `geo.NO` draw.
  `nnno.Modules()` returns `nbno`'s modules too.
- `fi_FI.henkilotunnus-issued` and `{hetu(x,'issued')}` draw a henkilötunnus with an individual
  number from 002 to 899, the range DVV issues, for a checker that refuses 900 to 999. Such a
  number may be a living person's.

### Changed

- Loading a country's streets is faster: on one machine the CLI's first `en_US.address` took
  about 110 ms where it took 170 ms. A render's output and every load error stay as they were.

### Fixed

- `{iban(CC)}` draws the account check digits of BE, ES, FI and NO, and an SE IBAN with the
  IBAN ID of a bank in Bankinfrastruktur i Sverige's clearing number table, so a validator
  that checks those digits too accepts it. A seed draws other IBANs than before, and other
  values after an `{iban(CC)}` in the same render.

## 0.5.0 - 2026-11-14

### Breaking

- A `calc` fails to load where an operand is never a number, or a divisor is
  always zero, through what it reads, not only through its own fixed text. This
  holds for an operand that is `"NaN"` or `"Inf"` (`1 / x` with `x` set to
  `"Inf"` printed `0`), that joins a `distinct` draw into text, or that reads a
  path, name or table whose every value is fixed text that is not a number, and
  for a divisor that reads only fixed text, such as `"0"`. Write a number
  instead.
- A where clause's `length` that reads a name, as `{x where length n}` does,
  fails to load where `n` binds a draw that leaves out a string read from a
  name, as `{w where not t as n}` does, or binds a field holding such a draw.
  This holds wherever `n` is bound, and even where a value always remains. 0.4.0
  refused only some of these, by where `n` was bound, and loaded the rest, some
  to panic at render. Leave out quoted strings instead, as `not '1'`. An `else`
  doesn't help, since a fallback is text even where it names a number, and where
  the string must come from a name, no spelling keeps that `length`.
- `fejkdata.Column` is an alias of `engine.Column`, as `DataType` is an alias of
  its type, so `%T` and reflection print `engine.Column` instead of
  `fejkdata.Column`. Its fields are the same.

### Added

- `{tick(start,step,jitter,'layout')}` prints a time that steps with each render: `start` plus `step` seconds
  per render and 0 to `jitter` seconds, which must be below `step`, so renders ascend in time. `start` is a
  day or a UTC timestamp.
- `date` takes bounds relative to the caller's date, `{date(today-30,today+14,'2006-01-02')}`, with
  `WithToday` or `--today` as `today`.
- `--format pgcopy` writes the records as PostgreSQL's `COPY` text for `psql`: a `COPY "table" (…) FROM STDIN;`
  line, a tab-separated row per record with `\N` for null and a backslash, tab, CR or LF escaped, then
  a line of `\.`. `--table` names the target. The library gains `Record.PGCopyHeader(table)` and `Record.PGCopyLine()`.
  A million rows load in about a fifth of the time `--format sql` takes.
- `fi_FI`, Finnish, with `fi_FI.person` and the tables it reads: `fi_FI.first-name`, `fi_FI.last-name`,
  `fi_FI.sex` (`nainen` and `mies`) and `fi_FI.title` (`tohtori` and `professori`). A first name that
  women and men both bear has a row under each sex, and a person's first name and sex agree. The
  names are the 2,000 commonest first given names of each sex and the 5,000 commonest last names in
  DVV's name statistics of 4 August 2026, each with the Finnish citizens bearing it, and `sex` carries
  Statistics Finland's population of 31 December 2025. Both are CC BY 4.0, so a program showing their
  counts credits "Lähde: Digi- ja väestötietovirasto" and "Source: Statistics Finland". The Go package
  is `github.com/larvit/fejkdata/data/fi_FI`, and the CLI carries it.
- `fi_FI.henkilotunnus`, a Finnish personal identity code such as `131052-9085`: a birth date of
  someone aged 0 to 99, the century sign `-` or `A`, an individual number from 900 to 999 that is
  odd for a man and even for a woman, and the control character DVV defines. DVV issues the
  numbers 002 to 899, so a drawn code is no living person's, but a checker may refuse it as
  synthetic. The share of dates aged 65 or over is Statistics Finland's. Its `birth` field is the
  date, and `fi_FI.individ` holds a digit of each `fi_FI.sex`'s parity.
- `fi_FI.phone`, a Finnish phone number such as `040 234 5678` or `09 234 5678`, ten times as often
  mobile as fixed. Its `national` and `international` (`+358 40 234 5678`) fields spell it, and its
  area code and length follow Traficom's Regulation 32 V/2025 M.
- `fi_FI.phone-fixed`, keyed by the area code of each telecommunications area, and `fi_FI.phone-mobile`,
  keyed by the mobile codes the regulation's Annex 1 shows as fully assigned, as in
  `fi_FI.phone-fixed[09]`. `fi_FI.phone-subscriber` holds the subscriber numbers they draw.
- `fi_FI.date`, a date from 1970 to 2029 such as `2.4.2019`, with no zero before a one-digit day or month.
- `fi_FI.email`, a lower-case ASCII address at `example.com`, `example.org` or `example.net`, or a
  subdomain of one. Half of its local parts are a first and a last name drawn from `fi_FI.first-name`
  and `fi_FI.last-name`.
- `fi_FI.company`, an invented name and a legal form: a sole trader, whose name has no abbreviation,
  or a limited company (Oy), limited partnership (Ky), general partnership (Ay) or co-operative (osk),
  such as `Pohjanniemi Rakennus Oy`. Each form is drawn as often as Statistics
  Finland counted enterprises of it in 2024. `fi_FI.company.tmi`, `.oy`, `.ky`, `.ay` and `.osk` each
  draw one form, and `{/fi_FI.company as c}{c.legal}` prints the abbreviation of the same pick. The name
  reads `fi_FI.company-coined`, `fi_FI.company-word` and `fi_FI`'s names. Statistics Finland's counts are
  CC BY 4.0, so a program showing them credits "Source: Statistics Finland".
- The builtin `{hetu(x)}` completes a henkilötunnus. It reads the last six digits emitted, the date,
  and adds the century sign of that date's year, an individual number from 900 to 999 with the
  parity of the digit `x` reads, and the control character. The year is the latest one not after the date of
  `WithToday` or `--today` that bears the year digits. It adds nothing where `x` is not one digit
  or that year lies outside 1800 to 2099. `{/fi_FI.henkilotunnus.birth}{hetu(s.individ.digit)}`
  agrees with a bound sex `s`.
- `IsLonePath` reports whether the text after a reference's `/` is one path and
  nothing else, so `{/users}` is a lone reference, and `{/users as u}` is not.
- `fi_FI.address` prints a Finnish address, such as `Huvilakatu 34\n00700 Helsinki`, from `geo.FI`:
  Finland's maakunnat, kunnat, postitoimipaikat, normal postinumerot and streets, from Posti's postal
  code files, Statistics Finland and GeoNames. `geo.FI` is the Go package `data/geo/FI`, and
  `fifi.Modules()` returns it beside `fifi.FS`. A street's `swedish-name` is the Swedish name Posti
  gives it, or its Finnish name where Posti gives none. Åland ships no place, since Posti's files hold
  no street there. Posti's terms ask that whoever passes the data on make sure the recipient knows
  those terms and the day each file was downloaded: DATA-LICENSES.md links the terms and names the
  days. A program showing the data credits "Source: Statistics Finland" and "Postal codes from
  GeoNames, www.geonames.org".
- The image carries `LICENSE`, `DATA-LICENSES.md` and `WORDNET-LICENSE.txt` under
  `/usr/share/doc/fejkdata/`, as the packages do.

## 0.4.3 - 2026-11-12

### Changed

- The binaries, packages and image are built with GoReleaser v2.20.2.

## [0.4.2] - 2026-11-11

### Changed

- The binaries, packages and image are built with GoReleaser v2.20.1.

## [0.4.1] - 2026-11-11

### Changed

- The binaries and image are built with Go 1.27.4.

## [0.4.0] - 2026-11-10

### Breaking

- `let` is an option, so a field can no longer be named `let`; give it another name.
- A `null` or a `datatype` in the fields of a template inside a column, as in
  `"ride": {"format":"{n}","n":null}`, now counts: `null` was text and `datatype` did nothing there.
  A bare number or boolean there stays text.
- A column that reads one field through a name, as `"len":"{p.len}"` does, now has that field's
  datatype and null, so an integer `len` is written `3` where it was written `"3"`. Write
  the column as `{"format":"{p.len}","datatype":"string"}` to keep the text, with a null written `""`. A choice whose
  items hold different datatypes of that field fails to load; give them one datatype.
- `en_US.word` and `en_US.sentence` draw from WordNet 3.0, about 70,000 words where 271 were hand-written, so what a
  seed draws changes and a word may be long or rare. `en_US.word`'s format is now `{any}`, a pick between the four
  parts of speech, and both categories read the new tables `en_US.word-noun`, `word-verb`, `word-adj` and `word-adv`.
  A program embedding the `en_US` module carries WordNet's licence, `WORDNET-LICENSE.txt`, as the release archives and
  packages do.
- `sv_SE.person` gains the columns `personnummer` and `samordningsnummer`, which spell the person's `birthdate` and
  sex: `{/sv_SE.person as p}{p.birthdate} {p.personnummer}` prints e.g. `1932-04-16 320416-2394`. They sort by name
  among the other columns, so `--format csv` and `--format sql` write them: add them to the table, or read by header.
  `birthdate` draws `sv_SE.personnummer`'s four age bands, counted from `WithToday` or `--today`, where it drew 1930 to
  2025 evenly, so what a seed draws changes, and changes again with the date. The format binds the date, `{birth as b}`,
  and the new paths are `sv_SE.person.birth`, `birth.date`, `birth.sign`, `personnummer`, `samordningsnummer` and
  `samordningsnummer.birthday`, the birth date's day of the month.
- A field, column, category, folder or bound name can no longer contain ` where ` or ` distinct `, or end in
  ` where` or ` distinct`, since ` where ` now opens a filter and ` distinct ` a draw of distinct values; rename it.
- `geo.SE.locality` places four postorter in the kommun of the SCB småort holding their centre, where their postal
  codes named another: Lönneberga in 0860 Hultsfred, not 0884 Vimmerby; Axmar in 2180 Gävle, not 2182 Söderhamn; Rökå
  in 2418 Malå, not 2481 Lycksele; and Torsö in 1083 Sölvesborg, not 1493 Mariestad. Each weighs that småort's people,
  57 to 129, where it weighed 200, so `sv_SE.address` draws them less often, and what a seed draws changes.

### Added

- A `where` clause draws only among the values that pass it, keeping their weights:
  `{/en_US.word where length 5 and not containing 'x'}`. The conditions are `length 5`, `length 4 to 6`,
  `not 'cat', 'dog'` and `not containing 'cat'`. A length may read a name, `{n as k}{/en_US.word where length k}`,
  and `as` after the clause binds the filtered draw. A path whose values are not fixed text, or a clause no
  value can pass, fails to load.
- A `where` clause also filters `{base64(n)}`, `{digits(n)}`, `{hex(n)}`, `{lower(n)}`, `{nanoid(n)}`, `{ulid()}`,
  `{upper(n)}` and `{uuid()}`, drawing a value that holds none of its strings: `{hex(4) where not containing '7958'}`.
  `not` and `not containing` may read a name, as in `{code as c}{hex(4) where not containing c}`. Where the strings a
  name holds leave no value, `else 'none'` names what prints; without `else`, a path prints an empty string and a
  call a value of its own shape, such as the Nil UUID for `{uuid()}`.
- `distinct N` draws N different values in one pick, each by its weight among those not drawn yet, and each value
  of a nested choice counts on its own. `{day distinct 2 joined ','}` prints them joined, as `TU,MO`, and
  `{/en_US.word distinct 3 as w}` binds them, read as `{w[1]}` to `{w[3]}`, also inside `calc`, `adddays` and
  `where length`. It comes after a `where` clause and before `as`. Asking for more values than the path can draw
  fails to load.
- `{reword(text, /en_US.word)}` replaces each word of `text` with a drawn word of its length, or the nearest
  length the words hold, in the case of the word it replaces. Digits and punctuation stay, and a word reads as one
  fake throughout a render, in every call reading the same words.
- `{adddays(d,n)}` prints the date `d` plus `n` days, keeping its time of day: `{start as s}{len as n}{s},{adddays(s,n)}`
  prints an end `n` days after the start it shows. A third argument, `{adddays(d,n,'layout')}`, prints it in another layout.
- The option `let` holds fields that write no column: `{"format":"{a}","let":{"a":"{/x}"},"b":"{a}"}`
  has the one column `b`. A record holding every field in `let` fails with `ErrNoColumns`.
- `misc.creditcard-test` and `misc.iban-test` draw only numbers published for testing:
  Stripe's test card for each of seven brands, and Stripe's test IBAN for each of BE, DE, ES,
  FI, NO and SE, with Danske Bank's fictive example for DK. Both are tables, so `misc.creditcard-test[visa]`
  and `misc.iban-test[SE]` select one row.
- `en_US.word.noun`, `.verb`, `.adj` and `.adv` draw one part of speech, and `en_US.word.verb.present` draws a verb and
  prints its third person, such as `carries`. `en_US.word.any` prints what `en_US.word` prints. They read the tables
  `en_US.word-noun`, `word-verb`, `word-adj` and `word-adv`.
- `en_US.paragraph`, three to six sentences of `en_US.sentence`.
- `da_DK.date`, a date from 1970 to 2029 such as `2.4.2019`, with no zero before a one-digit day or month.
- `da_DK.email`, a lower-case ASCII address at `example.com`, `example.org` or `example.net`, or a
  subdomain of one. Half of its local parts are a first and a last name drawn from `da_DK.first-name`
  and `da_DK.last-name`.
- `da_DK.company`, an invented name and a legal form, ENK (a sole proprietorship, whose name has no
  abbreviation), ApS, A/S, I/S or K/S, such as `Nordholm Holding ApS`. Each form is drawn as often as
  Statistics Denmark counted enterprises of it in 2024, except that I/S and K/S, which it counts together,
  are drawn evenly. `da_DK.company.enk`, `.aps`, `.as`, `.is` and `.ks` each draw one form, and
  `{/da_DK.company as c}{c.legal}` prints the abbreviation of the same pick. The name reads
  `da_DK.company-coined`, `da_DK.company-word`, `da_DK`'s names and `geo.DK.locality`. Statistics Denmark's
  counts are CC BY 4.0, so a program showing them credits "Kilde: Danmarks Statistik".
- The README's [Load into a database](https://github.com/larvit/fejkdata#load-into-a-database)
  section pipes records into PostgreSQL, SQLite, MySQL and MongoDB.
- `da_DK`, Danish, with `da_DK.person` and the tables it reads: `da_DK.first-name`, `da_DK.last-name`,
  `da_DK.sex` (`kvinde` and `mand`) and `da_DK.title` (`dr.` and `professor`). A first name that girls
  and boys both bear has a row under each sex, and a person's first name and sex agree. The top 20
  girls' names, boys' names and last names carry Statistics Denmark's counts of 1 January 2026, and
  `sex` carries its population on that day. Every other name is a language model's recall of a name
  common in Denmark, with an estimated count, as no good online source of Danish name counts was
  found. Statistics Denmark's tables are free to reuse with a source credit, so a program showing
  them credits "Kilde: Danmarks Statistik". The Go package is
  `github.com/larvit/fejkdata/data/da_DK`, and the CLI carries it.
- `geo.DK`, Denmark's places: its regions and kommuner from Statistics Denmark, and every postdistrikt
  holding a street address in Danmarks Adresseregister, each with its postnumre and its streets. A
  kommune's `code` is four digits as the address register writes it, `0101`, and a region's is
  `1084`, as DAGI, the register of Denmark's divisions, writes it. `da_DK.address` prints `geo.DK.address`, a street, a house number, a postnummer and a
  postdistrikt, such as `Vestergade 12\n8000 Aarhus C`. A program showing the addresses credits
  Klimadatastyrelsen. The Go package is `github.com/larvit/fejkdata/data/geo/DK`, which
  `data/da_DK`'s `Modules()` also returns.
- `--format tsv`, and `Record.TSVHeader` and `Record.TSVLine` in the library, write records as the
  TSV file of a table, so a later run draws from an earlier run's records. A brace in a value is
  written doubled, a tab or a line break as a space, and a null column as an empty cell.
- `da_DK.cpr`, a Danish CPR number such as `070761-4285`: a birth date of someone under 100, drawn
  by Statistics Denmark's shares of under 18, 18 to 64 and 65 and over, a seventh digit that the
  CPR office's table of century digits allows for the year, and a last digit that is even for a
  woman and odd for a man, such that the ten digits pass the office's modulus 11 check. The office
  publishes no test series and no unassigned range, so a number may be a living person's. Its
  `birth` field is the date, and `da_DK.individ` holds a digit of each `da_DK.sex`'s parity.
- The builtin `{cpr(x)}` completes a CPR number. It reads the last six digits emitted, the date,
  and adds a seventh digit that the year of that date allows, an eighth and a ninth it picks, and a
  check digit with the parity of the digit `x` reads. The year is the latest one not after the date
  of `WithToday` or `--today` that bears the year digits. It adds nothing where `x` is not one digit
  or that year lies outside 1858 to 2057, the years the office's table writes.
  `{/da_DK.cpr.birth}-{cpr(s.individ.digit)}` agrees with a bound sex `s`.
- `da_DK.phone`, a Danish phone number such as `41 23 45 67`, mobile ten times as often as fixed,
  grouped in pairs as the Danish Language Council (Dansk Sprognævn) writes it. Its `national` and
  `international` (`+45 41 23 45 67`) fields are the two spellings of one number. It reads
  `da_DK.phone-mobile` and `da_DK.phone-fixed`, tables of the three-digit prefixes that Annex 1 of
  Executive Order No. 1883 of 7 December 2020 on the Overall Danish Numbering Plan allocates to
  mainly mobile or mainly fixed numbers, each keyed by its prefix as written, `phone-mobile[34 2]`.
  A number's `block` is that prefix and its `subscriber` the last five digits. Neither the order nor
  the authority's guide to it lists the numbers assigned to providers, so a number may be a real
  subscriber's.
- `fejkdata.Builtins()` returns each way a template calls a builtin function, sorted, with its
  arguments named, such as `hex(n)`, `iban(CC)`, `seq()` and `seq(name)`. `--help` lists them and
  explains names: `{/path as p}` draws once and prints nothing, and every `{p}` and `{p.field}`
  reads that one pick. It also links the README's Names, Functions, Data format and Your own data
  sections. The links point at the README of the fejkdata release the binary was built with, such
  as `.../blob/v0.4.0/README.md#names`. A build from anything else, such as a development build, a
  pseudo-version or a replaced module, links the latest README.
- The README's [Ratios and rules](https://github.com/larvit/fejkdata#ratios-and-rules) section shows
  80% `active` as a weighted choice and a currency that follows its country as a named pick. The
  README now also says a drawn `misc.creditcard` number or `{iban(CC)}` may be a real card's or
  account's.

### Changed

- `geo.US`'s Utqiaġvik is written in NFC, as every other shipped value is, so its `ġ` is one code
  point and the name is nine code points long.
- A token reading a field beside the field that holds it, as `{b}` does in
  `{"format":"{a}","a":"x{b}","b":"y"}`, still fails to load, and the error now states the rule and
  names the fix.

## [0.3.0] - 2026-11-05

### Breaking

- `New` requires `WithToday(day)`, the date to treat as today, beside `WithSeed`: add
  `fejkdata.WithToday(time.Now())` for the current date, or a fixed day to repeat a run's output on a
  later day. Without it `New` fails and names the option.
- `sv_SE.personnummer` draws four age bands as often as SCB counted them in
  Sweden at the end of 2024, up to age 113, and counts ages from `WithToday` or `--today`, where it drew
  evenly from 1930 to 2025. What a seed draws changes, and changes again with the date: give `WithToday` or
  `--today` a fixed day to repeat a run on a later day. `sv_SE.personnummer` spells `+` from the year the
  holder turns 100, so a system reading it must accept the `+`. It is now a choice of four age bands, where
  a format string stood.
- `misc.territory.country` is now `misc.territory.sovereign`. It still holds the alpha-2
  code of the state a territory belongs to: `{/misc.territory[GL].sovereign}` is `DK`.
  The column sorts by name, so `--format csv` writes it after `numeric`, where `country`
  came after `capital`: read by header, not by position.
- `sv_SE.person` gains a column, `birthdate`, a date from 1930-01-01 to 2025-12-31, drawn apart
  from any `personnummer`. It sorts first, so `--format csv` writes it before `first` and
  `--format sql` inserts it: add the column to the table, or read by header.
- `sv_SE.sex`, `en_US.sex` and `nb_NO.sex` draw a woman or a man as often as each sex occurs in the
  population, where they drew them evenly. Each gains a `count` column, the people of that sex: in Sweden
  at the end of 2024, in Norway on 1 January 2026 and in the United States on 1 July 2024. What a seed
  draws changes, and `--format csv` and `--format sql` write the new column for a lone `{/sv_SE.sex}`:
  add it to the table, or read by header.
- `geo.SE.locality` weights 24 postorter by the population of the SCB småort 2023 each lies in,
  50 to 199 people, where the table weighted each 200. `sv_SE.address` draws those postorter less
  often, and what a seed draws changes.
- `sv_SE.company` and `nb_NO.company` gain a field and record column, `legal`, the legal-form word of
  the company: `{/sv_SE.company as c}{c} ({c.legal})` reads both from one pick. `legal` is empty for an
  enskild näringsidkare and an ENK. `--format csv` and `--format sql` write the column for a lone
  `{/sv_SE.company}` or `{/nb_NO.company}`: add it to the table, or read by header. An item of
  `sv_SE.company.registered` is now one wording of one form, weighted by the form's registrations and
  the wording's share, so what a seed draws changes. `{c.registered}` beside `{c}` or `{c.legal}` no
  longer loads: read `{c}` for the bound company, or write `{/sv_SE.company.registered}` for a second one.
- A load refuses `{n.w}` beside a read of `n` that reads `w` through a name of `n`'s category, such as
  the format `{w as r}{r}`, since the two could print different draws. A pair that shares no draw, such
  as a constant `w`, still loads. The error says how to write each meaning.
- A load refuses `{n.path}` beside a read of `n` that renders a reference to `path`, or to a path above
  it, also where `path` runs into a table linked to the one `n` binds: a reference draws afresh, so the
  two could print different draws. `{/sv_SE.company as c}{c} {c.ab.name}` no longer loads: drop
  `{c.ab.name}` to keep one pick, or write `{/sv_SE.company.ab.name}` for a second draw. Nor does
  `{/region as r}{r} {r.municipality.name}` where the table `region`'s format is
  `{/region.municipality.name}`. Nor does `{/region as r}{r} {r.municipality}`, where `municipality`'s format is `{name}`: `path` lands
  on a level above the reference's target, and that level's format reads the target. A reference to a
  constant, with no choice on the way, still loads, and so does a `path` whose level's format doesn't
  read the target.
- A load refuses a read such as `{r.legal}`, where `r` is bound to a field holding a choice and the
  `legal` of an item reads a name that item binds. Such a template loaded, then failed when drawn. Bind
  the name outside the choice, or read `{r}` whole.
- A load refuses two reads of `n` where one reads a field from the pick and the other draws that field
  afresh: `{n}` beside `{n.w}`, where `n`'s format is `{w.a}` and `w`'s is `{a}`, and `a` isn't a
  constant. The two could print different values. Read `{n.w.a}` in place of `{n.w}` to keep one draw,
  or write `{/cat.w}` for a second draw, where `n` binds `/cat`.
- `geo.SE`: a road segment inside a tätort leans towards the postort the tätort is named after, so Stockholm
  holds 1580 street names where it held 363, and a postort beside it, such as Solna, holds fewer. Five postorter
  join `locality`: Hjorted, Läckeby, Löderup, Mjöhult and Sövde. Seeded Swedish addresses change.
- `sv_SE.word` and `sv_SE.sentence` draw from SALDO, Språkbanken's Swedish dictionary, about 108,000 words where 233 were
  hand-written, so what a seed draws changes and a word may be long or rare.
- `--format sql` writes up to 1000 rows per INSERT, one statement per line, where it wrote one INSERT
  per row. A script counting lines or splitting statements on newlines sees fewer of them. A statement fails
  whole, so one row a constraint refuses, such as a repeated value in a `UNIQUE` column, loses up to 1000
  rows where it lost one: drop the constraint while loading, or load through a category of your own whose values are unique.

### Added

- `--today DAY` gives the CLI the date to treat as today, as `YYYY-MM-DD`; it defaults to the
  system's date.
- `{born(min,max,'layout')}` draws a birthdate by age, counted from `WithToday` or `--today`.
- `{luhn(n)}` computes the check digit over the last `n` digits, as a twelve-digit personnummer needs.
- A load accepts `{n}` beside `{n.w.z}` where `n`'s format is `{w.a} {w.b}` and `w` is a template that
  isn't a choice, and `{n}` beside `{n.w}` where `n`'s format is `{w}-{w}` and `w` is a constant. It
  refused both, though the two reads share no draw that can differ.
- `sv_SE.word.noun`, `.verb`, `.adj` and `.adv` draw one part of speech; `sv_SE.word.noun.definite`,
  `sv_SE.word.verb.present` and `sv_SE.word.adj.definite` each draw a word and print one form of it. `sv_SE.word.any` prints what
  `sv_SE.word` prints. They read the tables `sv_SE.word-noun`, `word-verb`, `word-adj` and `word-adv`.
- `Record.SQLInsertHeader(table)` and `Record.SQLValues()`, the two parts a program joins into a
  multi-row INSERT. `SQLInsert(table)` still writes one row's statement.
- `sv_SE.licenseplate`, a Swedish registration number, `ABC 123` or `ABC 12A` at even odds.
  It is valid, not real: a drawn plate may be on a real car. Its three letters never form one
  of the 99 combinations that Transportstyrelsen's page listed as blocked in March 2026, and
  never include I, Q or V. The last character of `ABC 12A` is never O. Its fields are `old`
  and `current`, one form each, and the parts they join: `old-number`, `001` to `999`,
  `current-number`, `00` to `99`, and `last`, the final letter. `sv_SE.licenseplate-letters`
  holds the three-letter combinations, in its field `letters`.
- `sv_SE.bankgiro`, a bankgiro number of seven or eight digits, `991-2346` or `5555-5551`, and
  `sv_SE.plusgiro`, a plusgiro number of two to eight digits, `12 34 56-6`. The last digit of each
  is a Luhn check digit. Wikipedia and convention give the plusgiro length and spelling.
- `sv_SE.bankaccount`, a clearing number and an account number that passes the check its bank
  demands, `1522-8923497`, from Bankinfrastruktur i Sverige AB's list of clearing numbers and
  Bankgirot's "Bankernas kontonummer" of 2024-02-22. `{/sv_SE.bankaccount[5000]}` selects a
  clearing number, and a row's fields are `clearing`, `bank` and `number`. The 15 clearing numbers
  `9565` to `9569` and `9600` to `9609` are not shipped, since that document doesn't publish their
  check. The drawn numbers are valid, not real: one may belong to a real account.
- `sv_SE.personnummer-12` and `sv_SE.samordningsnummer-12`, the twelve-digit form of each, century
  first and no hyphen, `199001012385`. The Luhn check digit covers the last ten digits, which
  `sv_SE.samordningsnummer-12`'s field `ten` holds.
- `sv_SE.sni`, SCB's SNI 2025 industry codes, the 835 five-digit ones, selected by a code such as
  `62.100` and drawn as the code and its Swedish label.
- `sv_SE.ssyk`, SCB's SSYK 2012 occupation codes, the 429 four-digit ones, selected by a code such as
  `2512` and drawn as the code and its Swedish label.
- `sv_SE.car`, a make and a model such as `Volvo XC60`, weighted by Mobility Sweden's registrations of
  new passenger cars in 2025. It holds the 119 models with 500 or more registrations.
- `sv_SE.month`, CLDR's Swedish month names, selected by 1 to 12: `{/sv_SE.month[1]}` is `januari`.
- `sv_SE.weekday`, CLDR's Swedish weekday names, selected by 1 (Monday) to 7: `{/sv_SE.weekday[7]}` is `söndag`.
- `sv_SE.holiday`, the thirteen public holidays of lag (1989:253), selected by a code such as
  `nationaldagen`. It holds no dates and leaves out the law's entry for every Sunday.
- `sv_SE.territory`, the Swedish name of each `misc.territory` row, selected by its alpha-2 code.
- `sv_SE.bloodtype`, a blood type at Sweden's shares, `A+` 37 percent down to `AB-` 1 percent, from
  sv.wikipedia's Blodgrupp article.
- `{bgmod11(x)}`, a builtin that prints a random digit and the check digit that complete the digits
  emitted so far, after the literal digits `x`, to a number Bankgirot's 11-modul accepts.

### Changed

- Installing with Homebrew needs a newer Homebrew than before. If Homebrew can't read the cask,
  run `brew update` and install again.

### Fixed

- A record naming a choice, such as `{/sv_SE.bankgiro}` under `--format csv`, gives an error matching
  `ErrNoColumns`, and the CLI adds the same hint on quoting as for a category with no fields.
- A choice item whose format reads only a name the item binds, such as `{/ab as w}{w.legal}`, draws
  without a panic. It loaded, then panicked when drawn.

## [0.2.1] - 2026-11-04

### Changed

- The binaries, packages and image are built with GoReleaser v2.20.0.

## [0.2.0] - 2026-10-28

### Breaking

- `{ascii(x)}` and `{slugify(x)}` fold 129 more Latin letters to base letters, most of
  Latin Extended-A, part of Latin Extended-B and `ẞ`, where they dropped them: `Wałęsa`
  becomes `Walesa`, not `Wasa`, and slugs to `walesa`.
- `sv_SE.company` loses its fields `base` and `suffix`. No field in this release gives a
  bound company its name or its legal form. `registered` draws among the legal forms,
  and each form (`ab`, `e`, `hb`, `brf`, `ek`, `kb`) holds a `name` and, but for `e`, a
  `written` company. A form's `name` draws a fresh name; it doesn't read the one inside
  a company already drawn. The category reads `sv_SE.first-name`, `sv_SE.last-name` and
  `geo.SE.locality`, which `sv_SE` already carried.
- `sv_SE.company` draws its legal form by Bolagsverket's new registrations of 2025, and
  builds its name in a shape, a pattern of words, that the register's active companies'
  names have. What a seed draws changes.
- `sv_SE.company` spells a legal form as the register's active companies do, in the
  spellings that 1% or more of a form's names use. An aktiebolag ends `AB` or
  `Aktiebolag`. A handelsbolag ends `Handelsbolag` or `handelsbolag`, or starts
  `Handelsbolaget`. A kommanditbolag ends `Kommanditbolag` or `kommanditbolag`, or starts
  `Kommanditbolaget`. An ekonomisk förening ends `Ekonomisk förening`,
  `ekonomisk förening`, `ek. för.` or `Ek. för.`. A bostadsrättsförening starts
  `Bostadsrättsföreningen`. An enskild näringsidkare has no legal-form word. `HB`, `KB`
  and `Brf` are under 1% of the names, so they don't ship.
- `sv_SE.phone` loses its fields `a`, `b`, `c` and `prefix`, and no field replaces them.
  `sv_SE.phone-area` now draws an area code and `sv_SE.phone-subscriber` subscriber digits,
  and `sv_SE.phone` reads both. A fixed number's area code is one of the 264 geographic area
  codes in PTS's numbering plan of 2024-01-08, not one of 20. Its subscriber number has any
  length the plan allows that code, five to eight digits, grouped as Språkrådet writes them,
  `08-16 01 01` or `031-668 01 50`, and starts with no `0`. What a seed draws changes.

### Added

- `{slugify(x)}`, a transform that makes a name safe in an email or a URL: `Anna Lena`
  becomes `anna-lena`. [Transforms](https://github.com/larvit/fejkdata#transforms) states
  the rules.
- `sv_SE.phone.national` and `sv_SE.phone.international`, the two spellings of one
  number: `070-123 45 67` and `+46 70 123 45 67`. Bind a number to read both,
  `{/sv_SE.phone as p}{p.national} {p.international}`.
- `sv_SE.phone-area`, a table of PTS's 264 geographic area codes, keyed by the code as
  Swedes write it, such as `08` or `0480`, with its `ndc` without the `0`, the `name` of its
  place and a `subscriber` number that fits it. `sv_SE.phone-subscriber` holds
  subscriber numbers by length, in the fields `digits-5-6`, `digits-5-7`, `digits-6-7` and
  `digits-6-8`.
- The README's [quick starts](https://github.com/larvit/fejkdata#quick-start) for bulk fixtures and Go tests each render one person whose name, sex,
  personnummer, email and address agree.
- `sv_SE.organisationsnummer`, a Luhn-valid Swedish organisation number such as
  `556047-3521`. Its first digit is the group digit Bolagsverket gives aktiebolag (5),
  handelsbolag and kommanditbolag (9) or föreningar (7, 8). A drawn number may belong to
  a real organisation. Its `vat` field is that organisation's VAT number.
- `sv_SE.vat`, `SE`, an organisation number's ten digits and `01`. It passes the format
  and the checksum, not a VIES lookup.
- `nb_NO`, Norwegian in the Bokmål standard, with `nb_NO.person` and the tables it reads:
  `nb_NO.first-name` and `nb_NO.last-name`, holding the names that 200 or more persons bear
  in Statistics Norway's count of 2025, weighted by those persons; `nb_NO.sex`, `kvinne` and
  `mann`; and `nb_NO.title`, `dr.` and `professor`. A first name that women and men both
  bear has a row under each sex, and a person's first name and sex agree. Statistics
  Norway's tables are CC BY 4.0, so a program showing the names credits "Kilde:
  Statistisk sentralbyrå".
- `nb_NO.fodselsnummer`, a Norwegian national identity number from Skatteetaten's synthetic
  series: a birth date from 1940 to 2025 with 80 added to the month, three individ digits and
  the two check digits Skatteetaten defines. A checker that requires a month of 1 to 12
  refuses it. Its `birth` field is the date and the first individ digit. It reads
  `nb_NO.birth-day`, the 365 days of a year as `ddmm`, and `nb_NO.individ`, the five digits
  that each `nb_NO.sex` allows its last individ digit.
- The builtin `{fnr(x)}` completes a fødselsnummer. It reads the last seven digits emitted,
  the date and the first individ digit, and adds a second individ digit, the third that `x`
  reads, and the two check digits. It adds nothing where `x` is not one digit.
  `{/nb_NO.fodselsnummer.birth}{fnr(s.individ.digit)}` agrees with a bound sex `s`.
- `nb_NO.phone`, a Norwegian phone number such as `46 12 34 56`, mobile ten times as often as
  fixed, grouped in pairs as the Language Council of Norway (Språkrådet) writes it. Its `national` and `international`
  (`+47 46 12 34 56`) fields are the two spellings of one number. It reads `nb_NO.phone-mobile`
  and `nb_NO.phone-fixed`, tables of the four-digit prefixes behind which Nkom's E.164 register has
  assigned every number to providers, keyed by the prefix as written, `phone-fixed[56 12]`. A number's `block`
  is that prefix and its `subscriber` the last four digits. Nkom's data is NLOD 2.0, so a
  program showing a number credits Nkom as DATA-LICENSES.md asks.
- `nb_NO.date`, a date from 1970 to 2029 such as `02.04.2019`.
- `nb_NO.email`, a lower-case ASCII address at `example.com`, `example.org` or `example.net`, or
  a subdomain of one. Half of its local parts are a first and a last name drawn from `nb_NO.first-name` and `nb_NO.last-name`.
- `nb_NO.company`, an invented name and a legal form, ENK (a sole proprietorship, whose name has no
  abbreviation), AS, DA, SA, ANS, ASA or KS, such as `Nordicvik Holding AS`. Each form is drawn as often as
  Enhetsregisteret held active units of it, and `nb_NO.company.as`, `.enk`, `.da`, `.sa`, `.ans`, `.asa` and
  `.ks` each draw one form. The name has a shape the register's names of
  the form have, and reads `nb_NO.company-coined`, `nb_NO.company-word`, `nb_NO`'s names and
  `geo.NO.locality`, so a name may hold a poststed, such as `Bergen Nordicvik AS`.
  Enhetsregisteret's data is NLOD 2.0, so a program showing a company credits Brønnøysundregistrene, and
  Kartverket where the name holds a poststed, as DATA-LICENSES.md asks.
- `geo.NO`, Norway's places, in the package `github.com/larvit/fejkdata/data/geo/NO` (`geono`):
  `region` (fylke), `municipality` (kommune), `locality` (poststed), `postal-code` (postnummer)
  and `street`, from every street address in Kartverket's address register, with populations
  from Statistics Norway, and an `address` record binding one poststed. Both publish under
  CC BY 4.0, so a program showing an address credits Kartverket and Statistics Norway as
  DATA-LICENSES.md asks.
- `nb_NO.address`, such as `Storgata 12B\n0155 Oslo`, printing `geo.NO.address`, with the columns
  `street`, `street-number`, `postal-code` and `locality`. `nbno.Modules()` returns `geono`'s
  module too.
- `sv_SE.company-word`, the trade words that 100 or more of Bolagsverket's active companies'
  names carry, and `sv_SE.company-coined`, made-up one-word names.

### Changed

- A patch of the latest release follows an update to Go, a Go minor included, to a module
  fejkdata requires, or to GoReleaser, once the tests pass with it. Until 1.0.0, a Go minor
  may stop supporting an older system, such as a macOS version; the changelog section of
  the release that first ships the Go minor names each one under Breaking.

## [0.1.2] - 2026-10-20

### Security

- The binaries and image are built with Go 1.27.3.

## [0.1.1] - 2026-10-17

### Security

- The binaries and image are built with Go 1.27.2.
- The binaries no longer carry Go 1.27.1's known vulnerabilities: GO-2026-6599 (CVE-2026-94448), GO-2026-6600 (CVE-2026-97030), GO-2026-6603 (CVE-2026-78659), GO-2026-6604 (CVE-2026-56857), GO-2026-6605 (CVE-2026-56866), GO-2026-6607 (CVE-2026-97031), GO-2026-6608 (CVE-2026-94440), GO-2026-6609 (CVE-2026-78667), GO-2026-6610 (CVE-2026-78660), GO-2026-6611 (CVE-2026-78669), GO-2026-6612 (CVE-2026-78663), GO-2026-6613 (CVE-2026-94439), GO-2026-6617 (CVE-2026-97032).

## [0.1.0] - 2026-10-13

The first release: a Go library and a CLI that render locale-aware fake data from JSON
templates, and the data they ship with. The
[README](https://github.com/larvit/fejkdata/blob/v0.1.0/README.md) documents each part.
Install the CLI with `go install github.com/larvit/fejkdata/cmd/fejkdata@v0.1.0`, or the
library with `go get github.com/larvit/fejkdata@v0.1.0`. Before 1.0.0 a minor may break,
and any release may change what a seed draws, so pin one exact version
([Versioning](https://github.com/larvit/fejkdata/blob/v0.1.0/README.md#versioning)).

### Added

- The CLI, `fejkdata`, renders exactly the template on its stdin and adds nothing:
  `echo '{/sv_SE.person} hihi' | fejkdata` prints e.g. `Sara Eriksson hihi`. `--seed`
  repeats a run's output while the version and data stay the same, and without it each
  run takes a new seed; `-n` renders the template that many times, and `--list`
  prints the paths the data offers.
  `--data-path` layers a directory of your own data over the shipped set, and
  `--no-shipped-data` loads that directory alone. `--format json|ndjson|csv|sql` writes
  a record's columns, one record per row. The CLI exits `0` on success, `1` on a runtime
  error such as data that fails to load, and `2` on misuse.
- The library, `github.com/larvit/fejkdata`, for Go 1.22 or later on a 64-bit target.
  `New` loads the modules `WithDataFS` names and the folders `WithDataPath` names, drawing
  from the seed `WithSeed` gives. Without a seed, `New` fails and names `WithSeed`;
  without data, it fails and names `WithDataFS`. The same seed repeats the draws
  while the version and data stay the same. `Fake` renders a path, and `FakeTemplate`
  and `NewTemplate` render a template. `FakeRecord`, `FakeRecordTemplate` and
  `NewRecordTemplate` render a record, whose `JSON`, `CSVHeader`, `CSVLine` and
  `SQLInsert` methods write its columns as the CLI does. `FakeStruct` fills a struct's
  `fake:"…"` tagged fields. `List` gives the paths `Fake` renders, direct descents only,
  and `IsTemplate` tells an inline template from a path. Data that fails to load gives
  an error matching `ErrLoad`, and a record with no fields gives one matching
  `ErrNoColumns`.
- Package `github.com/larvit/fejkdata/cli` is the `fejkdata` command:
  `cli.Main(modules...)` runs it over the modules given, so
  `cli.Main(append(data.Modules(), mydata)...)` builds a CLI carrying your own data.
  That CLI names itself by the file it runs from, and its `--version` prints its own
  module's version before fejkdata's.
- The template language
  ([Data format](https://github.com/larvit/fejkdata/blob/v0.1.0/README.md#data-format)).
  Every value in a data file is a string, a choice, a template, a table, a number or a
  boolean. A `{…}` token reads a sibling field, a name, or a reference from the data
  root, the file's folder or the folder above (`{/sv_SE.person.last}`, `{.x}`, `{..x}`),
  or it calls a builtin. Every `{…}` draws afresh, and a name is the one way to keep a
  pick: `{/sv_SE.person as p}{p.first} {p.last}` is one person. The builtins draw check
  digits (`luhn`, `mod11`, `ean`), samples (`digits`, `int`, `float`, `uuid`, `ulid`,
  `iban`, `date`, `time` and more), a counter (`seq`), arithmetic (`calc`) and
  transforms (`lowercase`, `uppercase`, `ascii`). `New` refuses data that breaks the
  grammar, could mean two things or cannot render a valid value.
- Records ([Records](https://github.com/larvit/fejkdata/blob/v0.1.0/README.md#records)):
  a template seen as columns. A column is a string unless it declares a `datatype`,
  `integer`, `number` or `boolean`, and a `null` item draws it as null.
- Tables ([Table](https://github.com/larvit/fejkdata/blob/v0.1.0/README.md#table)): a
  category naming a `rows` TSV beside it, with the options `key`, `name`, `weight` and
  `parent`. A path selects a row by key or name, `misc.territory[SE]`, descends to a
  linked table, `geo.SE.locality[Lund].street`, and steps up to the parent row,
  `{/misc.timezone[Europe/Oslo]..territory.name}`.
- Data sources ([Data](https://github.com/larvit/fejkdata/blob/v0.1.0/README.md#data)):
  a directory is a namespace, and each JSON file in it a category. A `.fejkdata.json`
  manifest at a source's root may carry a `namespace`, the dot path the source mounts
  under, and an `index`, with which each category loads on the first call reaching it.
- The shipped data, in Go packages that each export `FS` and `Modules()`:
  `github.com/larvit/fejkdata/data/en_US` (package `enus`), `…/sv_SE` (`svse`),
  `…/misc`, `…/geo/SE` (`geose`) and `…/geo/US` (`geous`). `data.Modules()`, from
  `github.com/larvit/fejkdata/data`, lists every one, and the CLI carries them all.
  [`DATA-LICENSES.md`](https://github.com/larvit/fejkdata/blob/v0.1.0/DATA-LICENSES.md)
  names each source.
  - `sv_SE` and `en_US`: an `address`, a `person` and more per locale. `sex`,
    `first-name` and `last-name` are tables weighted by bearers, from SCB, the SSA and
    the Census Bureau. A person's first name and sex agree, and so does an `en_US`
    person's title; `person.prefix` is null where a person has no title.
    `sv_SE.personnummer` and `sv_SE.samordningsnummer` draw Skatteverket's test series.
    `en_US.ssn` and `en_US.itin` draw the ranges the SSA and the IRS assign, with the
    columns `area`, `group` and `serial`, and `en_US.phone` draws an exchange NANPA may
    assign.
  - `misc`: IANA's registries of HTTP methods, protocols, ports and root-zone TLDs, the
    HTTP status codes, ISO 3166-1 territories, ISO 4217 currencies with their CLDR
    symbols, ISO 639 languages, the syslog severities, mime-db's media types, tzdb's
    zones weighted by the people living in each, user agents and cars, all as tables;
    and coordinates, credit card numbers, RFC 3339 instants, emoji, MAC addresses,
    ObjectIds and UUIDs.
  - `geo.SE` and `geo.US`: five linked tables per country, `region`, `municipality`,
    `locality`, `postal-code` and `street`, weighted by population and address counts
    and built from SCB, GeoNames, Trafikverket NVDB, the US Census Bureau and Wikidata,
    and an `address` record that draws a street and a postal code inside one
    locality; `sv_SE.address` and `en_US.address` print it. Every Swedish postort
    (postal town) the import can place ships with all its streets. A US place ships
    only if it is incorporated and holds most of some postal code's land. Of those
    places, every state capital but Honolulu ships, as does every place of 100,000
    people or more and a tenth of all of them drawn by population. Each US place
    carries a quarter of its streets, at least ten.
