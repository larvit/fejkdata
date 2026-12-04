"""Rebuild data/en_IE/first-name.tsv and last-name.tsv from the Central Statistics Office's open data.

    data-import/names-ie.py [--cache DIR] [--out DIR]

The CSO's statistics are CC BY 4.0 ("Source: Central Statistics Office, Ireland"). Each table is a JSON-stat cube of
statistics by year by name, and its statistic of counts is the one whose label doesn't end in `Rank`.

- The first names are the tables VSA50 and VSA60, the names of the boys and of the girls in Ireland, listed in a year
  where 3 or more babies bore the name. A name's count is the sum of its counts over the years 1964 to 2025, and a name
  that boys and girls both bear has a row under each sex.
- The last names are the table VSA110, the surnames of the babies in Ireland in 2023, 2024 and 2025, listed in a year
  where 10 or more babies bore the surname. A surname's count is the sum of its counts over the three years.
- A name that `tsv.NAME` refuses is dropped, such as `A J` or `T.J.`.
- The surnames are babies', so a surname weighs how common it is among new babies. The CSO counts both first names and
  surnames, so no name is a language model's recall. Valid while the CSO keeps publishing these tables under CC BY 4.0.
"""
import argparse
import json
import sys
from pathlib import Path

import source
import tsv

URL = "https://ws.cso.ie/public/api.restful/PxStat.Data.Cube_API.ReadDataset/{table}/JSON-stat/2.0/en"
SEX = {"m": ("VSA50", "boys"), "f": ("VSA60", "girls")}
SURNAMES = ("VSA110", "surnames")
OUT = Path(__file__).resolve().parent.parent / "data" / "en_IE"
CACHE = Path(__file__).resolve().parent / "cache"


def sums(what: str, body: bytes) -> dict[str, int]:
	"""The name of each row of a CSO cube with the sum of its counts over the cube's years, a year with no count counted as 0."""
	cube = json.loads(body)
	if cube["id"][:2] != ["STATISTIC", "TLIST(A1)"] or len(cube["id"]) != 3:
		sys.exit(f"{what}: the dimensions are {cube['id']}, not the statistic, the year and the name")
	statistic = cube["dimension"]["STATISTIC"]["category"]
	counted = [i for i, code in enumerate(statistic["index"]) if not statistic["label"][code].endswith("Rank")]
	if len(counted) != 1:
		sys.exit(f"{what}: {len(counted)} statistics are not a rank, want 1 of counts")
	names = cube["dimension"][cube["id"][2]]["category"]
	_, years, rows = cube["size"]
	out: dict[str, int] = {}
	for n, code in enumerate(names["index"]):
		name = tsv.straight(names["label"][code].strip())
		if tsv.NAME.match(name):
			total = sum(int(cube["value"][(counted[0] * years + y) * rows + n] or 0) for y in range(years))
			out[name] = out.get(name, 0) + total
	return out


def firsts(cache: str) -> list[dict[str, object]]:
	"""The rows (name, sex, count): each name and sex with the sum of the CSO's counts for it."""
	rows = []
	for sex, (table, file) in SEX.items():
		counts = sums(file, source.fetch(URL.format(table=table), cache, f"cso-{file}-names.json", magic=b"{"))
		rows += [{"name": name, "sex": sex, "count": n} for name, n in counts.items()]
	return sorted(rows, key=lambda r: (str(r["name"]), str(r["sex"])))


def lasts(cache: str) -> list[dict[str, object]]:
	"""The rows (name, count) of the CSO's surnames."""
	table, file = SURNAMES
	counts = sums(file, source.fetch(URL.format(table=table), cache, f"cso-{file}.json", magic=b"{"))
	return [{"name": name, "count": n} for name, n in sorted(counts.items())]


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
