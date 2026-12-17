"""Rebuild data/sl_SI/first-name.tsv and last-name.tsv from the Statistical Office's name counts.

    data-import/names-si.py [--cache DIR] [--out DIR]

- The counts are the SiStat tables 05X1005S and 05X1010S, male and female first names, and 05X1015S to 05X1018S,
  surnames, the people bearing each name on 1 January 2026, under CC BY 4.0. A name fewer than 5 people bear is left
  out by the office.
- A first name of two words, such as `Aleksander Saša`, is one name, as the office counts it.
- A surname in capitals only is written with a capital first letter.
- A name `tsv.NAME` says is not a name in letters, such as the surname `K C`, is dropped.
"""
import argparse
import csv
import io
import json
from pathlib import Path

import source
import tsv

API = "https://pxweb.stat.si/SiStatData/api/v1/en/Data/{}.px"
ROOT = Path(__file__).resolve().parent.parent / "data" / "sl_SI"
CACHE = Path(__file__).resolve().parent / "cache"
FIRSTS = {"f": "05X1010S", "m": "05X1005S"}
LASTS = ["05X1015S", "05X1016S", "05X1017S", "05X1018S"]
QUERY = {
	"query": [{"code": code, "selection": {"filter": "item", "values": [value]}} for code, value in (("MERITVE", "1"), ("LETO", "2026"))],
	"response": {"format": "csv"},
}


def counts(table: str, cache: Path) -> list[tuple[str, int]]:
	"""The rows (name, count) of a table, skipping a name no count is given for and one that `tsv.NAME` refuses."""
	raw = source.fetch(API.format(table), cache, f"surs-{table}.csv", magic=b'"', data=json.dumps(QUERY).encode(), headers={"Content-Type": "application/json"})
	rows = list(csv.reader(io.StringIO(raw.decode("cp1250"))))[1:]
	return [(spelled(name), int(count)) for name, count in rows if count != "-" and tsv.NAME.match(name)]


def spelled(name: str) -> str:
	return name.capitalize() if name.isupper() else tsv.straight(name)


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out", default=str(ROOT))
	a = p.parse_args()
	out = Path(a.out)
	out.mkdir(parents=True, exist_ok=True)
	firsts = [{"name": n, "sex": sex, "count": c} for sex, table in FIRSTS.items() for n, c in counts(table, Path(a.cache))]
	lasts = [{"name": n, "count": c} for table in LASTS for n, c in counts(table, Path(a.cache))]
	tsv.write(out / "first-name.tsv", ["name", "sex", "count"], sorted(firsts, key=lambda r: (str(r["name"]), str(r["sex"]))))
	tsv.write(out / "last-name.tsv", ["name", "count"], sorted(lasts, key=lambda r: str(r["name"])))


if __name__ == "__main__":
	main()
