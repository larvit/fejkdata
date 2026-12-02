"""Rebuild data/kl_GL/first-name.tsv and last-name.tsv from Statistics Greenland's name tables.

    data-import/names-gl.py [--cache DIR] [--out DIR]

- The first names are the Statbank's table NAXT5, each with its sex, and the last names its table NAXT1, in 2026.
  A table gives a count only where more than 24 people bear the name (of a sex, for NAXT5), and the counts are the
  bearers (Statistics Greenland, "Data and content may be used with attribution", bank.stat.gl). A name below that
  floor is missing from the tables, so they hold the commoner names alone.
- The tables' placeholder `Ikke-navngivet`, Danish for a person not yet named, is dropped, and so is a label that is
  not a name in letters, as `tsv.NAME` says: `Uitsatikitsek'` of NAXT1 ends in an apostrophe.
"""
import argparse
import json
import sys
from pathlib import Path
from typing import Any

import source
import tsv

BANK = "https://bank.stat.gl/api/v1/en/Greenland/NA/"
OUT = Path(__file__).resolve().parent.parent / "data" / "kl_GL"
CACHE = Path(__file__).resolve().parent / "cache"
JSON = {"Content-Type": "application/json"}
PLACEHOLDER = "Ikke-navngivet"
SEXES = {"M": "m", "K": "f"}


def query(*selections: tuple[str, list[str]]) -> bytes:
	"""The request for every value of the variables named with ["*"], and the values listed of the others, as json-stat2."""
	body = [{"code": code, "selection": {"filter": "all" if values == ["*"] else "item", "values": values}} for code, values in selections]
	return json.dumps({"query": body, "response": {"format": "json-stat2"}}).encode()


def check(cube: dict[str, Any], ids: list[str], sizes: list[int | None]) -> list[str]:
	"""The names of the cube's first dimension in its order; exits unless the cube has these dimensions, and these sizes where a size is not None."""
	if cube["id"] != ids or any(want is not None and got != want for got, want in zip(cube["size"], sizes)):
		sys.exit(f"the table answers {cube['id']} of sizes {cube['size']}, not {ids} of sizes {sizes}")
	index = cube["dimension"][ids[0]]["category"]["index"]
	return sorted(index, key=index.get)


def kept(name: str) -> bool:
	return name != PLACEHOLDER and bool(tsv.NAME.match(name))


def firsts(cube: dict[str, Any]) -> list[dict[str, object]]:
	"""The rows (name, sex, count) of the published first names; exits where the table publishes none."""
	names = check(cube, ["first name", "unit", "sex", "time"], [None, 1, 2, 1])
	sexes = cube["dimension"]["sex"]["category"]
	if sexes["label"] != {"M": "Men", "K": "Women"}:
		sys.exit(f"the table labels its sexes {sexes['label']}, not M for Men and K for Women")
	rows = [
		{"name": name, "sex": SEXES[code], "count": cube["value"][i * 2 + sexes["index"][code]]}
		for i, name in enumerate(names) if kept(name) for code in SEXES
		if cube["value"][i * 2 + sexes["index"][code]] is not None
	]
	if not rows:
		sys.exit("the table of first names publishes no count")
	return sorted(rows, key=lambda r: (str(r["name"]), str(r["sex"])))


def lasts(cube: dict[str, Any]) -> list[dict[str, object]]:
	"""The rows (name, count) of the published last names; exits where the table publishes none."""
	names = check(cube, ["surname", "rank", "time"], [None, 1, 1])
	rows = [{"name": name, "count": cube["value"][i]} for i, name in enumerate(names) if kept(name) and cube["value"][i] is not None]
	if not rows:
		sys.exit("the table of last names publishes no count")
	return sorted(rows, key=lambda r: str(r["name"]))


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	year = ("time", ["2026"])
	first = json.loads(source.fetch(BANK + "NAXT5.px", a.cache, "stat-gl-NAXT5-2026.json", magic=b"{", data=query(("first name", ["*"]), ("unit", ["0"]), ("sex", ["*"]), year), headers=JSON))
	last = json.loads(source.fetch(BANK + "NAXT1.px", a.cache, "stat-gl-NAXT1-2026.json", magic=b"{", data=query(("surname", ["*"]), ("rank", ["0"]), year), headers=JSON))
	out = Path(a.out)
	out.mkdir(parents=True, exist_ok=True)
	tsv.write(out / "first-name.tsv", ["name", "sex", "count"], firsts(first))
	tsv.write(out / "last-name.tsv", ["name", "count"], lasts(last))


if __name__ == "__main__":
	main()
