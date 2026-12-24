# fejkdata

Fake data for tests. Related values match, like a postcode and its city. National ids pass
validation where possible.

```sh
pip install fejkdata
```

It needs Python 3.11 or later. It installs on Linux, macOS and Windows, on amd64 and arm64.
There is no source build, so pip doesn't find anything to install on another platform. The package
doesn't put a `fejkdata` command on your path.

```python
import fejkdata

result = fejkdata.render("{/sv_SE.person}", seed=1, today="2026-01-15")
print(result.value, result.warnings, result.error)
```

```text
Robert Strandberg [] None
```

No call raises. Each returns a result holding its `value`, its `warnings` and its `error`.
[Results and errors](#results-and-errors) says what they hold.

The value of `render` is what the [fejkdata CLI](https://github.com/larvit/fejkdata#cli) prints
for the same template, seed and day. The package carries the CLI and all its data. It
doesn't fetch anything when it runs, and it doesn't depend on any other package.

## Arguments

`render(template, *, seed, today, repeat=None, format=None, table=None, data_path=None,
no_shipped_data=False, separator=None, null_text=None)` returns a result whose value is a `str`.

- `template` is a string. It holds a format string or JSON text. Pass a dict through
  `json.dumps` first.
- `seed` is a whole number from 0 up. You must pass it by name. The same seed and day give
  the same text.
- `today` is a `datetime.date` or a string like `"2026-01-15"`. You must pass it by name
  too. Ages and dates count from this day.
- `repeat` is how many times to render the template. Without it, a JSON object keeps the
  `repeat` at its top, and any other template renders once.
- `format` is `"text"` or a record format: `"csv"`, `"json"`, `"ndjson"`, `"pgcopy"`, `"sql"`
  or `"tsv"`. Without it, a JSON object keeps the `output` at its top, and any other
  template renders as text.
- `table` is the table `"sql"` and `"pgcopy"` write to. A dot puts it in a schema, so
  `"auth.users"` writes `"auth"."users"`. Without `table`, `{/sv_SE.person}` writes
  to the table `person`, its last segment without any `[…]` selector, and any other record
  to `records`. An entry of a [`dataset`](#linked-rows) writes to a table too, named by the last
  segment of the entry's name, so `auth.users` writes to `users`. The entry's own `output` can
  name another table.
  Any other format ignores `table`.
- `data_path` is a folder of your own categories, as a string or a `pathlib.Path`, or a list
  of them. The folders layer over the shipped data, and the last one wins on a clash.
- `no_shipped_data=True` loads only the `data_path` folders.
- `separator` is the text between repeated renders. It is empty by default, and the CLI
  refuses it with a record format.
- `null_text` is what `"csv"` writes for a null column, instead of an empty field. The CLI
  refuses it under any other format. Write a text such as `\N` as `r"\N"`, since `"\N"` is
  a syntax error in Python.

Each of the last five passes the flag of its name, such as `--null-text`, and the
[CLI's flags](https://github.com/larvit/fejkdata#cli) say more.

```python
import json

person = {"format": "{/sv_SE.person as p}", "first": "{p.first}", "last": "{p.last}"}
rows = fejkdata.render(json.dumps(person), seed=1, today="2026-01-15", repeat=1000, format="csv").value
print(rows.splitlines()[:3])
```

```text
['first,last', 'Maryam,Frimodig', 'Thomas,Nilimaa']
```

```python
sql = fejkdata.render(json.dumps(person), seed=1, today="2026-01-15", repeat=2, format="sql", table="people").value
print(sql)
```

```text
INSERT INTO "people" ("first", "last") VALUES ('Maryam', 'Frimodig'),('Thomas', 'Nilimaa');

```

### Linked rows

A template can hold several record templates under the key `dataset`. Each one is an entry,
and an entry can read the rows of another. Each entry sets its own `repeat`, so the `repeat`
argument is refused. Several entries need `sql` or `pgcopy`, since the other formats can't
tell the entries' rows apart:

```python
shop = {
    "dataset": {
        "customers": {"columns": {"id": "{seq()}", "name": "{/sv_SE.person.first}"}, "repeat": 2},
        "orders": {"columns": {"id": "{seq()}", "customer": "{/dataset.customers.id}"}, "repeat": 3},
    },
    "output": "sql",
}
print(fejkdata.render(json.dumps(shop), seed=1, today="2026-01-15").value)
```

```text
INSERT INTO "customers" ("id", "name") VALUES ('1', 'Claudia'),('2', 'Catrin');
INSERT INTO "orders" ("id", "customer") VALUES ('1', '2'),('2', '1'),('3', '2');

```

## Paths

The value of `paths(*, data_path=None, no_shipped_data=False)` is every path the data offers, as a
list of strings in the order `fejkdata --list` prints them. Its two arguments mean what they
do for `render`, so a folder in `data_path` adds its paths to the list. A path has no leading
slash: a template writes `sv_SE.person` as `{/sv_SE.person}`.

```python
print(" ".join(path for path in fejkdata.paths().value if path.startswith("sv_SE.address.")))
```

```text
sv_SE.address.locality sv_SE.address.municipality sv_SE.address.postal-code sv_SE.address.region sv_SE.address.street sv_SE.address.street-number
```

## Results and errors

`render` and `paths` return a `fejkdata.Result`, and never raise. A result has three fields:

- `value` is what the call gives. It is `None` where `error` is set.
- `warnings` is a list of strings. It is empty unless a template written as records marks a column `unique` that joins several
  drawn parts, such as `{first}{last}` or `{/sv_SE.email}`, or that prints more text than fejkdata compares. A run of many rows
  of such a column may stop with an `error`, since two rows may print the same text.
- `error` is `None`, or a `fejkdata.FejkdataError` that says why the call gave no value.

Check `error`, not `value`: an empty string and an empty list are values too.

For a call the CLI refuses, the error's `message` is the CLI's error text, and its
`returncode` is the CLI's exit code. Three mistakes have a `returncode` of 2, as a mistake
at the CLI has: arguments the call doesn't take, such as a missing `seed`, a template that
is no string, and a `today` that is no date or string. For anything else, such as a
`data_path` of the wrong type or a binary that doesn't run, `returncode` is `None`, `message` is the text of what Python raised, and
`__cause__` holds what it raised.

```python
result = fejkdata.render("{/sv_SE.persn}", seed=1, today="2026-01-15")
if result.error:
    print(result.value, result.error.returncode, result.error.message)
```

```text
None 2 fejkdata: template: reference {/sv_SE.persn}: no entry "persn"
```

A `FejkdataError` is an `Exception`, so code that wants one raises it: `raise result.error`.

Ctrl-C still stops your program: a `KeyboardInterrupt` passes through a call.

The [README](https://github.com/larvit/fejkdata#readme) documents templates and the
shipped data.
