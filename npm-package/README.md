# fejkdata

Fake data for tests. Related values match, like a postcode and its city. National ids pass
validation where possible.

```sh
npm install @larvit/fejkdata
```

It runs in Node 22.3 or later, in Bun, in Deno and in a browser. It is an ES module with
TypeScript types.

```js
import { load } from "@larvit/fejkdata";

const { value: fejkdata } = await load();
const { value, warnings, error } = fejkdata.render("{/sv_SE.person}", { seed: 1, today: "2026-01-15" });
console.log(value, warnings, error);
```

```text
Robert Strandberg [] undefined
```

No call throws. Each returns a result: an object holding its `value`, its `warnings` and its
`error`. [Results and errors](#results-and-errors) says what they hold.

The value of `render` is what the [fejkdata CLI](https://github.com/larvit/fejkdata#cli) prints
for the same template, seed and day. The package is fejkdata built to WebAssembly, with all
its data. It doesn't fetch anything else when it runs, and it doesn't depend on any other
package. The [README](https://github.com/larvit/fejkdata#readme) documents templates and the
shipped data.

## Size and speed

An install downloads 19 MB and unpacks to 69 MB, nearly all of it the data. Install the
package as a dev dependency, `npm install --save-dev @larvit/fejkdata`, and keep it out of a
page's bundle.

`load` reads and compiles the WebAssembly, which takes about 0.3 seconds in Node. Every call
of `load` shares that one compile. In a browser it fetches `fejkdata.wasm` from beside `index.js`.
Serve `index.js`, `wasm_exec.js` and `fejkdata.wasm` from one folder, the last as
`application/wasm`.

A test runner that starts a worker per test file loads the 69 MB WebAssembly again in each
worker. That takes about 0.3 seconds a worker.

Each call of `render`, `fake`, `records` or `paths` loads the data it reads again, which takes
about 0.1 seconds before its first row. With `files`, each call also loads every file you
gave, read or not: about 0.65 seconds for a 0.47 MB file. Keep the files small.
Ask for many rows with `repeat`, not with many calls. One call returns at most 512 MB of
text. `records` counts 32 bytes for each cell on top of its text.

## Text

The value of `load()` is an object with four functions: `render`, `fake`, `records` and
`paths`. None of them keeps any state between calls.

The value of `render(template, { seed, today, repeat, format })` is a string.

- `template` is a string. It holds a format string or JSON text. Pass an object through
  `JSON.stringify` first.
- `seed` is a whole number from 0 to 2^64 - 1. The same seed and day give the same text. Write a
  seed above 2^53 - 1 as a bigint, such as `9007199254740993n`.
- `today` is a string like `"2026-01-15"`, or a `Date`, whose UTC day is read. Ages and
  dates count from this day.
- `repeat` is how many times to render the template. Without it, a JSON object keeps the
  `repeat` at its top, and any other template renders once.
- `format` is `"text"` or a record format. A record is one render of a JSON
  template, with a column for each of its fields. Records come as `"csv"`, `"json"`,
  `"ndjson"`, `"pgcopy"`, `"sql"` or `"tsv"`. Without `format`, a JSON object keeps the
  `output` at its top, and any other template renders as text.

You must pass `seed` and `today`. A render never reads the clock or the system's randomness.

```js
import { load } from "@larvit/fejkdata";

const { value: fejkdata } = await load();
const person = { format: "{/sv_SE.person as p}", first: "{p.first}", last: "{p.last}" };
const { value: rows } = fejkdata.render(JSON.stringify(person), { seed: 1, today: "2026-01-15", repeat: 1000, format: "csv" });
console.log(rows.split("\n").slice(0, 3).join(" | "));
```

```text
first,last | Maryam,Frimodig | Thomas,Nilimaa
```

## One value

`fake(path, { seed, today })` draws one value of a path, as a string. It refuses a template, so
`sv_SE.person as p` and `sv_SE.first-name where length 3` are errors.

Some paths are not where you might guess. A postcode and a city are parts of an address:

```js
import { load } from "@larvit/fejkdata";

const { value: fejkdata } = await load();
const day = { seed: 1, today: "2026-01-15" };
for (const path of ["sv_SE.address.postal-code", "sv_SE.address.locality", "en_US.address.postal-code", "en_US.address.region", "sv_SE.person.first"]) {
	console.log(path, fejkdata.fake(path, day).value);
}
console.log(fejkdata.paths().value.includes("sv_SE.postcode"));
```

```text
sv_SE.address.postal-code 854 01
sv_SE.address.locality Sundsvall
en_US.address.postal-code 29414
en_US.address.region SC
sv_SE.person.first Vinston
false
```

Each call draws afresh, so two calls give parts of two addresses. For a postcode and a city
that match, draw the whole address with `records("{/sv_SE.address}", …)`, as
[Rows as objects](#rows-as-objects) shows.

## Every path

The value of `paths()` is every path the loaded data holds, as `fejkdata --list` prints them.

```js
import { load } from "@larvit/fejkdata";

const { value: fejkdata } = await load();
console.log(fejkdata.paths().value.filter((path) => path.startsWith("sv_SE.address.")).join(" "));
```

```text
sv_SE.address.locality sv_SE.address.municipality sv_SE.address.postal-code sv_SE.address.region sv_SE.address.street sv_SE.address.street-number
```

## Template or path

`isTemplate(text)` tells whether a string is a template or a path. A string holding a brace
is a template, and so is a JSON string or array. Use it to choose between `render` and
`fake` for a string a user gave. It needs no `load`. Read its `value`: the result itself is
an object, so an `if` takes it as true whatever it holds.

```js
import { isTemplate } from "@larvit/fejkdata";

for (const text of ["sv_SE.person", "{/sv_SE.person}", "Hej {/sv_SE.first-name}", '["a", "b"]']) {
	console.log(text, isTemplate(text).value);
}
```

```text
sv_SE.person false
{/sv_SE.person} true
Hej {/sv_SE.first-name} true
["a", "b"] true
```

## Rows as objects

`records(template, { seed, today, repeat })` draws rows of a record template. The template
is an object, the same object as JSON text, or a lone reference such as
`"{/sv_SE.address}"`, which draws that path's record. Without the `repeat` option, the
`repeat` at the object's top counts the rows. With neither, you get one row. The value is an array of rows. Each row is an object with a key per column, in the template's
order. JavaScript puts a key that is a whole number, such as `"2"`, before the others.

A column's `datatype` sets its type in a row:

- An `integer` column is a `bigint`, so it stays exact above 2^53.
- A `number` column is a number, and a `boolean` column a boolean.
- A null is `null`.
- Any other column is a string.

A field that reads one reference, such as `"{/src.age}"`, takes the type of what it reads.
Give it a `datatype` to fix its type.

```js
import { load } from "@larvit/fejkdata";

const { value: fejkdata } = await load();
const template = {
	format: "{/sv_SE.person as p}",
	id: { format: "{seq()}", datatype: "integer" },
	name: "{p.first} {p.last}",
	member: { format: "{m}", m: ["true", "false"], datatype: "boolean" },
};
for (const row of fejkdata.records(template, { seed: 1, today: "2026-01-15", repeat: 2 }).value) {
	console.log(typeof row.id, row.id, row.name, typeof row.member, row.member);
}
```

```text
bigint 1n Embla Renström boolean false
bigint 2n Rebecca Rydell boolean false
```

In TypeScript, a row's type follows the template's fields where the template is written
`as const`. A template held in a plain variable types every column `string | number | bigint |
boolean | null`.

A lone reference gives a row with a key per field of the record it reads:

```js
import { load } from "@larvit/fejkdata";

const { value: fejkdata } = await load();
const [address] = fejkdata.records("{/sv_SE.address}", { seed: 1, today: "2026-01-15" }).value;
console.log(Object.keys(address).join(" "));
console.log(address["postal-code"], address.locality);
```

```text
street street-number postal-code locality municipality region
117 85 Stockholm
```

`JSON.stringify` and the snapshots of Node's test runner throw on a `bigint`. Turn it into a
string first, such as with `String(row.id)`.

### Linked rows

A template can hold several record templates under the key `dataset`. Each one is an entry,
and an entry can read the rows of another. The value of `records` is then an object with a key per
entry, which holds that entry's rows. Each entry sets its own `repeat`, so the `repeat`
option is refused.

```js
import { load } from "@larvit/fejkdata";

const { value: fejkdata } = await load();
const { customers, orders } = fejkdata.records({
	dataset: {
		customers: { columns: { id: "{seq()}", name: "{/sv_SE.person.first}" }, repeat: 2 },
		orders: { columns: { id: "{seq()}", customer: "{/dataset.customers.id}" }, repeat: 3 },
	},
}, { seed: 1, today: "2026-01-15" }).value;
console.log(JSON.stringify(customers));
console.log(JSON.stringify(orders));
```

```text
[{"id":"1","name":"Claudia"},{"id":"2","name":"Catrin"}]
[{"id":"1","customer":"2"},{"id":"2","customer":"1"},{"id":"3","customer":"2"}]
```

Every `customer` is the `id` of one of the customers. [Linked templates](https://github.com/larvit/fejkdata#linked-templates)
in fejkdata's main README says what an entry can hold.

`render` writes such a template too. It needs a record format, such as `csv`, as the
`format` option or the template's `output`. Several entries need `sql` or `pgcopy`, since the
other formats can't tell the entries' rows apart.

In TypeScript, pass such a template as an object. JSON text is always typed as a list of
rows.

## Your own data

`load({ data, files })` takes two options. Each call's value is a new object.

- `data` names the shipped modules to load, such as `["sv_SE"]`. Each module loads the
  modules it reads too. `sv_SE` reads `geo.SE` for its addresses. Without `data`, every shipped
  module loads. A name that is not a shipped module is an error, which lists the shipped
  modules.
- `files` maps a file name, such as `mydata/team.json`, to its text or bytes. A template
  reads that file as `{/mydata.team}`. The files lie over the shipped data, so a file at
  `sv_SE/color.json` replaces the shipped `sv_SE.color`. A file that doesn't load is an
  error of `load`, with the kind `"load"`.

```js
import { load } from "@larvit/fejkdata";

const { value: fejkdata } = await load({ data: ["sv_SE"], files: { "mydata/team.json": '["Red", "Blue"]' } });
console.log(fejkdata.render("{/sv_SE.first-name} plays for {/mydata.team}", { seed: 1, today: "2026-01-15" }).value);
console.log(fejkdata.paths().value.includes("en_US.person"));
```

```text
Maryam plays for Red
false
```

## Shipped paths

The TypeScript type `ShippedPath` is every path of the shipped data, such as
`"sv_SE.first-name"`. An editor completes a string of that type. A template reads the
path as `{/sv_SE.first-name}`.

## Results and errors

`load`, `isTemplate` and each function `load` gives return a result, and never throw. A
result is an object with three keys:

- `value` is what the call gives. It is `undefined` where `error` is set.
- `warnings` is an array of strings. It is empty unless a template written as records marks a column `unique` that joins several
  drawn parts, such as `{first}{last}` or `{/sv_SE.email}`, or that prints more text than fejkdata compares. A run of many rows
  of such a column may stop with an `error`, since two rows may print the same text.
- `error` is `undefined`, or a `FejkdataError` that says why the call gave no value.

Check `error`, not `value`: an empty string and `false` are values too. In TypeScript,
checking `error` narrows `value` to its type.

A result and its `warnings` are frozen. So is the object in the `value` of `load`, which
holds `render`, `fake`, `records` and `paths`. A write to any of them throws in a module or
other strict code.

An error's message says what is wrong. A template or data that the `fejkdata` CLI refuses
has the CLI's error text. An argument of the wrong type has the package's own. Its `kind`
says where the error arose:

- `"misuse"`: a mistake in the template, an argument or `load`'s options. An argument of
  the wrong type is misuse, such as a template that is neither a string nor, for `records`,
  an object. So is a call without the second argument, and a template object that
  `JSON.stringify` refuses, such as one holding a `bigint` or itself.
- `"load"`: the data doesn't load, or the template reads a module `data` left out.
- `"limit"`: the output passes 512 MB, or the rows a `dataset`'s entries read from each other
  do. Those rows count their text and 64 bytes a cell.
- `"internal"`: a state fejkdata's own code should never reach. It
  is a fault of fejkdata, never of the template or the data.
- `"other"`: anything else, such as a WebAssembly program that doesn't start. Where the
  runtime threw, the error's `cause` holds what it threw.

A test reads `kind`, not `exitCode`. `exitCode` is 2 for misuse, and for a
template that reads a module the `data` option left out. It is 1 for anything
else. `render` gives 1 for a mistake that only a format finds, as the CLI does, whatever
its kind.

A test doesn't check `instanceof FejkdataError` either. A test runner or bundler may load two
copies of the package, and then `instanceof` fails.

A `FejkdataError` is an `Error`, so code that wants an exception throws it: `if (error) throw error;`.

```js
import { load } from "@larvit/fejkdata";

const { value: fejkdata } = await load();
const { value, error } = fejkdata.render("{/sv_SE.persn}", { seed: 1, today: "2026-01-15" });
if (error) {
	console.log(value, error.kind, error.exitCode, error.message);
}
```

```text
undefined misuse 2 fejkdata: template: reference {/sv_SE.persn}: no entry "persn"
```

## Globals

The package loads through `wasm_exec.js`, the loader Go ships for its WebAssembly. It sets
`globalThis.Go`. Where the runtime has no `fs`, `process` or `path` global, it sets a stub
for each.
