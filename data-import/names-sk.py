"""Rebuild data/sk_SK/first-name.tsv and last-name.tsv from the resident counts of three Slovak towns.

    data-import/names-sk.py [--cache DIR] [--out DIR]

- Prešov, Trenčín and Zvolen publish how many of their residents bear each first name by sex, and Prešov and Trenčín
  each surname by sex too, all under CC BY 4.0. They were read on 16 December 2026. A name's count is the sum of its
  towns' counts for one sex, so a name that both sexes bear has a row under each.
- A name and sex that fewer than 5 residents of the towns bear is left out, since such a name can point at a
  household.
- Zvolen's surname file holds no sex, so it gives no surnames: a woman's surname reads wrong on a man, and a surname's
  ending does not always tell the sex.
- Žilina publishes the same two files, but its server did not answer that day.
- Runs of spaces in a label are made one, and `’` is written `'`. A label that is not a name in letters, as `tsv.NAME`
  says, is dropped, and so is `neurčené`, "not determined".
- Valid while no open register counts the names of all Slovakia under a licence the project takes: one that does
  replaces the towns.
"""
import argparse
import json
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

import source
import tsv

# Zvolen's address takes the day in its folder's name, or none, and gives the latest file either way.
FIRST = (
	("presov-first.xml", "https://egov.presov.sk/Default.aspx?NavigationState=925:0::plac2171:_144151_5_1"),
	("trencin-first.xml", "https://egov.trencin.sk/Default.aspx?NavigationState=925:0::plac2171:_144151_5_1"),
	("zvolen-first.json", "https://opendata.zvolen.sk/set/mu-zv--pocet-obcanov-podla-krstnych-mien/resource/387aeff0-a32f-45a3-b8ff-c2405e7c165b"),
)
LAST = (
	("presov-last.xml", "https://egov.presov.sk/Default.aspx?NavigationState=935:0::plac2172:_144152_5_1"),
	("trencin-last.xml", "https://egov.trencin.sk/Default.aspx?NavigationState=935:0::plac2172:_144152_5_1"),
)
SEX = {"žena": "f", "muž": "m"}
UNDETERMINED = "neurčené"
FLOOR = 5
OUT = Path(__file__).resolve().parent.parent / "data" / "sk_SK"
CACHE = Path(__file__).resolve().parent / "cache"


def read_xml(body: bytes, column: str) -> list[tuple[str, str, int]]:
	"""The rows (name, sex, count) of a town's XML, whose name column is called column."""
	root = ET.fromstring(body)
	header = [c.get("name") for c in root.iter("column")]
	if header != [column, "Pohlavie", "Počet"]:
		sys.exit(f"the columns are {header}, not {[column, 'Pohlavie', 'Počet']}")
	return [(r.get("col_0", ""), r.get("col_1", ""), int(r.get("col_2", ""))) for r in root.iter("row")]


def read_json(body: bytes) -> list[tuple[str, str, int]]:
	"""The rows (name, sex, count) of Zvolen's JSON of first names."""
	detail = json.loads(body.decode("utf-8-sig"))["Detail"]
	header = [c["Name"] for c in detail["Columns"]]
	if header != ["KrstneMeno", "Pohlavie", "Pocet"]:
		sys.exit(f"the columns are {header}, not KrstneMeno, Pohlavie and Pocet")
	return [(r["KrstneMeno"], r["Pohlavie"], int(r["Pocet"])) for r in detail["Rows"]]


def summed(rows: list[tuple[str, str, int]]) -> list[dict[str, object]]:
	"""The rows (name, sex, count) of the towns' rows, each name and sex with the sum of its counts, where that is at least FLOOR."""
	counts: dict[tuple[str, str], int] = {}
	for name, sex, count in rows:
		if sex not in SEX:
			sys.exit(f"{name!r} has the sex {sex!r}, not {' or '.join(SEX)}")
		name = tsv.straight(" ".join(name.split()))
		if name.casefold() != UNDETERMINED and tsv.NAME.match(name):
			counts[(name, SEX[sex])] = counts.get((name, SEX[sex]), 0) + count
	return [{"name": name, "sex": sex, "count": n} for (name, sex), n in sorted(counts.items()) if n >= FLOOR]


def tables(cache: str) -> tuple[list[dict[str, object]], list[dict[str, object]]]:
	"""The rows of first-name.tsv and of last-name.tsv."""
	firsts: list[tuple[str, str, int]] = []
	for name, url in FIRST:
		if name.endswith(".json"):
			firsts += read_json(source.fetch(url, cache, name, magic=b"{"))
		else:
			firsts += read_xml(source.fetch(url, cache, name, magic="\ufeff<?xml".encode()), "Krstné meno")
	lasts: list[tuple[str, str, int]] = []
	for name, url in LAST:
		lasts += read_xml(source.fetch(url, cache, name, magic="\ufeff<?xml".encode()), "Priezvisko")
	return summed(firsts), summed(lasts)


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	out = Path(a.out)
	out.mkdir(parents=True, exist_ok=True)
	firsts, lasts = tables(a.cache)
	tsv.write(out / "first-name.tsv", ["name", "sex", "count"], firsts)
	tsv.write(out / "last-name.tsv", ["name", "sex", "count"], lasts)


if __name__ == "__main__":
	main()
