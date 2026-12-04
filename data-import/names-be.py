"""Rebuild data/nl_BE/first-name.tsv and last-name.tsv from Statbel's open data.

    data-import/names-be.py [--cache DIR] [--out DIR]

Statbel's open data is CC BY 4.0 ("Source: Statbel"). Both tables count all of Belgium. This script keeps the
Flemish Region: the provinces of Antwerp, West Flanders, East Flanders and Limburg, and the arrondissements of
Halle-Vilvoorde and Leuven in Flemish Brabant. The NIS codes of its municipalities start with 1, 3, 4, 7, 23 or 24.

- The first names are "First names of the total population by municipality", the population on 1 January 2026: the
  persons bearing a first name, by sex and municipality. Statbel publishes a name only where five or more persons of
  a municipality bear it. A name's count is the sum of its rows for one sex over the Flemish municipalities. A name
  that women and men both bear has a row under each sex.
- The last names are Statbel's table of the 10,000 commonest family names on 1 January 2026, with a column for each
  region. The script reads the Flemish Region column, which holds the names that 105 or more persons of the Region
  bear, with their counts.
- A name that `tsv.NAME` refuses is dropped, such as `Op 't Eynde`, whose `'t` has one letter after its apostrophe.
- `nl_BE` is Flemish Dutch, so the names of Brussels and of Wallonia are left out. Statbel counts both first and last
  names, so no name is a language model's recall. Valid while Statbel keeps publishing both tables under CC BY 4.0.
"""
import argparse
import sys
from pathlib import Path

import source
import tsv
import xlsx

FIRST_URL = "https://statbel.fgov.be/sites/default/files/files/opendata/Voornamen%20bevolking%20per%20gemeente/TA_POP_{sex}_2026.xlsx"
LAST_URL = "https://statbel.fgov.be/sites/default/files/files/documents/bevolking/5.10%20Namen%20en%20voornamen/5.10.1%20Familienamen/Family_names_2026.xlsx"
LAST_SHEET = "top10000_2026"
FIRST_COLUMNS = ["CD_REFNIS", "tx_descr_nl", "tx_descr_fr", "TX_FST_NAME", "MS_FREQUENCY"]
LAST_REGION = ["Flemish Region", "", "#"]
FLEMISH_CODES = ("1", "3", "4", "7", "23", "24")
SEX = {"m": ("MALE", "men"), "f": ("FEMALE", "women")}
OUT = Path(__file__).resolve().parent.parent / "data" / "nl_BE"
CACHE = Path(__file__).resolve().parent / "cache"


def firsts(cache: str) -> list[dict[str, object]]:
	"""The rows (name, sex, count): each name and sex with the sum of the numbers that Statbel publishes for it in the Flemish municipalities."""
	counts: dict[tuple[str, str], int] = {}
	for sex, (word, file) in SEX.items():
		rows = xlsx.rows(source.fetch(FIRST_URL.format(sex=word), cache, f"statbel-first-names-{file}.xlsx", magic=b"PK"))
		header = next(rows)
		if header != FIRST_COLUMNS:
			sys.exit(f"the columns of the {file} are {header}, not {FIRST_COLUMNS}")
		for code, _, _, name, count in rows:
			name = tsv.straight(name.strip())
			if code.startswith(FLEMISH_CODES) and tsv.NAME.match(name):
				counts[(name, sex)] = counts.get((name, sex), 0) + int(count)
	return [{"name": name, "sex": sex, "count": n} for (name, sex), n in sorted(counts.items())]


def lasts(cache: str) -> list[dict[str, object]]:
	"""The rows (name, count) of Statbel's Flemish Region column."""
	rows = xlsx.rows(source.fetch(LAST_URL, cache, "statbel-family-names.xlsx", magic=b"PK"), LAST_SHEET, aligned=True)
	header = next(rows)[3:6]
	if header != LAST_REGION:
		sys.exit(f"the fourth to sixth columns are {header}, not {LAST_REGION}")
	out = []
	for row in rows:
		if len(row) < 6:
			continue
		name = tsv.straight(row[4].strip())
		if tsv.NAME.match(name):
			out.append({"name": name, "count": int(row[5])})
	return sorted(out, key=lambda r: str(r["name"]))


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
