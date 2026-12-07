"""Rebuild data/en_GB/first-name.tsv and last-name.tsv from the ONS's baby names and the NRS's surnames.

    data-import/names-gb.py [--cache DIR] [--out DIR]

Both sources are under the Open Government Licence v3.0. The credits are "Source: Office for National Statistics" and
"Source: National Records of Scotland, © Crown copyright".

- The first names are the ONS's "Baby names in England and Wales: from 1996", whose sheet Table_1 lists the girls and
  Table_2 the boys, with a rank and a count for each year from 1996 to 2025. A name's count is the sum of its counts
  over those years. The ONS writes `[x]` for a year where 2 or fewer babies bore the name, which adds nothing. A name
  that boys and girls both bear has a row under each sex.
- The last names are the NRS's "Most common surnames 2025", whose sheet "All Surnames for 2025" lists each surname with
  10 or more entries in Scotland's 2025 registers of births, marriages and deaths, and its number of entries. The NRS
  folds case, counting Macdonald and MacDonald as one, and writes `Mcdonald` and `O'brien`. The import writes a capital
  after a leading `Mc` or `O'`, as in `McDonald` and `O'Brien`, since that is how those names are spelled. It leaves a
  `Mac` name as the NRS writes it, since `Mackenzie` and `MacKenzie` are both in use.
- A name that `tsv.NAME` refuses is dropped, such as `A.J.` or `J.`.

Scotland's registers cover only part of the United Kingdom. The project principle on name tables takes an open file of
counts for part of a country over a language model's recall, so no surname is recalled. Scottish surnames such as
Macdonald weigh more than their share of the United Kingdom. Valid while no open file of surname counts covers more of
the United Kingdom.
"""
import argparse
import sys
from collections.abc import Iterator
from pathlib import Path

import source
import tsv
import xlsx

BABY_NAMES = "https://www.ons.gov.uk/file?uri=/peoplepopulationandcommunity/birthsdeathsandmarriages/livebirths/datasets/babynamesinenglandandwalesfrom1996/1996to2025/babynames1996to2025.xlsx"
SURNAMES = "https://nrscotland.gov.uk/media/e2fest4s/most-common-surnames-2025.xlsx"
SEX = {"f": "Table_1", "m": "Table_2"}
SURNAME_SHEET = "All Surnames for 2025"
SURNAME_HEADER = ["Year", "Rank", "Surname", "Number"]
REDACTED = "[x]"
OUT = Path(__file__).resolve().parent.parent / "data" / "en_GB"
CACHE = Path(__file__).resolve().parent / "cache"


def after_header(data: bytes, sheet: str, first: str) -> tuple[list[str], Iterator[list[str]]]:
	"""The header of a sheet, the first row whose first cell is first, and the rows after it."""
	rows = xlsx.rows(data, sheet, aligned=True)
	for row in rows:
		if row and row[0] == first:
			return row, rows
	sys.exit(f"{sheet}: no row starts with {first!r}")


def name(row: list[str]) -> str | None:
	"""The name in a row's first cell, stripped and with a straight apostrophe, or None where `tsv.NAME` refuses it."""
	text = tsv.straight(row[0].strip()) if row else ""
	return text if tsv.NAME.match(text) else None


def count(row: list[str], i: int) -> int:
	"""The count in a row's column i, 0 where the ONS redacted it or the row ends before it."""
	cell = row[i] if i < len(row) else ""
	return 0 if cell in ("", REDACTED) else int(cell)


def sums(data: bytes, sheet: str) -> dict[str, int]:
	"""Each name of an ONS baby names sheet with the sum of its counts over the years."""
	header, rows = after_header(data, sheet, "Name")
	counted = [i for i, label in enumerate(header) if label.endswith(" Count")]
	if not counted:
		sys.exit(f"{sheet}: the header {header} has no Count column")
	out: dict[str, int] = {}
	for row in rows:
		if n := name(row):
			out[n] = out.get(n, 0) + sum(count(row, i) for i in counted)
	return out


def firsts(cache: str) -> list[dict[str, object]]:
	"""The rows (name, sex, count): each name and sex with the sum of the ONS's counts for it."""
	data = source.fetch(BABY_NAMES, cache, "ons-babynames-1996to2025.xlsx", magic=b"PK")
	rows = [{"name": n, "sex": sex, "count": c} for sex, sheet in SEX.items() for n, c in sums(data, sheet).items()]
	return sorted(rows, key=lambda r: (str(r["name"]), str(r["sex"])))


def lasts(cache: str) -> list[dict[str, object]]:
	"""The rows (name, count) of the NRS's surnames."""
	data = source.fetch(SURNAMES, cache, "nrs-surnames-2025.xlsx", magic=b"PK")
	header, rows = after_header(data, SURNAME_SHEET, "Year")
	if header[:4] != SURNAME_HEADER:
		sys.exit(f"{SURNAME_SHEET}: the header is {header}, not {SURNAME_HEADER}")
	out = [{"name": recapitalise(n), "count": int(row[3])} for row in rows if (n := name(row[2:]))]
	return sorted(out, key=lambda r: str(r["name"]))


def recapitalise(surname: str) -> str:
	"""A surname with a capital after a leading `Mc` or `O'`, as in McDonald, which the NRS writes `Mcdonald`."""
	for prefix in ("Mc", "O'"):
		if surname.startswith(prefix):
			return prefix + surname[2:3].upper() + surname[3:]
	return surname


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	out = Path(a.out)
	out.mkdir(parents=True, exist_ok=True)
	tsv.write(out / "first-name.tsv", ["name", "sex", "count"], firsts(a.cache))
	tsv.write(out / "last-name.tsv", ["name", "count"], lasts(a.cache))


if __name__ == "__main__":
	main()
