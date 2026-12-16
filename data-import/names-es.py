"""Rebuild data/es_ES/first-name.tsv and last-name.tsv from INE's name files (CC BY 4.0) and Wikidata's names (CC0).

    data-import/names-es.py [--first-min N] [--last-min N] [--cache DIR] [--out DIR]

- The first names are `nombres_por_edad_media.xlsx`, the people of each sex bearing each name on 1 January 2025. A
  compound name, such as `María Carmen`, is one name, as INE counts it.
- The last names are `apellidos_frecuencia.xls`, the people bearing each name as their first surname on the same day.
  A person has two surnames, and a table draws each by the same counts.
- A name borne by fewer than --first-min or --last-min people is dropped: the defaults keep each table under 60,000 rows.
  So is a name `tsv.NAME` says is not a name in letters.
- INE writes names in capitals without accents. Each word is capitalised, and `de`, `del`, `la`, `las`, `los`, `y` and `i`
  stay in lower case before another word. A word takes an accent or a diaeresis where Wikidata settles it, as
  `wikidata_names` says, among the people of Spanish citizenship. Only a word 200 people or more bear is asked about:
  a rarer one hardly has 5 of them in Wikidata. Labels are asked 500 at a time, since a batch of 1000 Spanish names
  takes Wikidata near its 60 second limit.
"""
import argparse
import functools
import re
from collections.abc import Iterable, Mapping
from pathlib import Path

import source
import tsv
import wikidata_names
import xls
import xlsx

FIRST = "https://www.ine.es/daco/daco42/nombyapel/nombres_por_edad_media.xlsx"
LAST = "https://www.ine.es/daco/daco42/nombyapel/apellidos_frecuencia.xls"
SHEETS = {"m": "Hombres", "f": "Mujeres"}
OUT = Path(__file__).resolve().parent.parent / "data" / "es_ES"
CACHE = Path(__file__).resolve().parent / "cache"
SPAIN = "Q29"
PARTICLES = {"de", "del", "la", "las", "los", "y", "i"}
ACCENTS = {"a": "á", "e": "é", "i": "í", "o": "ó", "u": "úü"}
ASKED = 200
BATCH = 500


def capitalised(name: str) -> str:
	words = name.lower().split()
	return " ".join(w if w in PARTICLES and i < len(words) - 1 else re.sub(r"(?:^|(?<=[-']))\w", lambda m: m[0].upper(), w) for i, w in enumerate(words))


def accented(word: str) -> list[str]:
	"""The forms of a word with one accent or diaeresis more."""
	forms = []
	for at, letter in enumerate(word):
		for marked in ACCENTS.get(letter.lower(), ""):
			forms.append(word[:at] + (marked.upper() if letter.isupper() else marked) + word[at + 1 :])
	return forms


def spelled(names: Iterable[tuple[str, int]], cache: str, bearers: wikidata_names.Bearers) -> dict[str, str]:
	"""Each word that 200 people or more bear, mapped to the form Wikidata's Spaniards write it in."""
	counts: dict[str, int] = {}
	for name, count in names:
		for word in name.split():
			counts[word] = counts.get(word, 0) + count
	forms = {word: accented(word) for word, count in counts.items() if count >= ASKED and word.lower() not in PARTICLES}
	return wikidata_names.written(forms, "es", SPAIN, cache, bearers)


def kept(rows: Iterable[tuple[str, int]], floor: int, cache: str, bearers: wikidata_names.Bearers) -> list[tuple[str, int]]:
	named = [(capitalised(name), count) for name, count in rows if count >= floor and tsv.NAME.match(name)]
	spelling = spelled(named, cache, bearers)
	return [(" ".join(spelling.get(word, word) for word in name.split()), count) for name, count in named]


def lasts(rows: Iterable[tuple[str, int]], floor: int, cache: str, bearers: wikidata_names.Bearers) -> list[dict[str, object]]:
	return [{"name": n, "count": c} for n, c in sorted(kept(rows, floor, cache, bearers))]


def firsts(rows: Mapping[str, Iterable[tuple[str, int]]], floor: int, cache: str, bearers: wikidata_names.Bearers) -> list[dict[str, object]]:
	named = [{"name": n, "sex": sex, "count": c} for sex, each in rows.items() for n, c in kept(each, floor, cache, bearers)]
	return sorted(named, key=lambda r: (str(r["name"]), str(r["sex"])))


def first_rows(data: bytes) -> dict[str, list[tuple[str, int]]]:
	"""The rows (name, count) of each sex, from the sheets whose rows are an order number, a name and a count."""
	return {
		sex: [(row[1], int(float(row[2]))) for row in xlsx.rows(data, sheet) if len(row) > 2 and row[0].isdigit()]
		for sex, sheet in SHEETS.items()
	}


def last_rows(data: bytes) -> list[tuple[str, int]]:
	"""The rows (name, first-surname count) of both sheets, the frequent names and the rarer ones."""
	return [(row[1], int(row[2])) for sheet in xls.sheet_names(data) for row in xls.rows(data, sheet) if len(row) > 2 and row[0].isdigit()]


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--first-min", type=int, default=22)
	p.add_argument("--last-min", type=int, default=34)
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	out = Path(a.out)
	out.mkdir(parents=True, exist_ok=True)
	first = source.fetch(FIRST, a.cache, "ine-nombres.xlsx", magic=b"PK")
	last = source.fetch(LAST, a.cache, "ine-apellidos.xls", magic=xls.SIGNATURE)
	tsv.write(out / "first-name.tsv", ["name", "sex", "count"], firsts(first_rows(first), a.first_min, a.cache, functools.partial(wikidata_names.given_bearers, batch=BATCH)))
	tsv.write(out / "last-name.tsv", ["name", "count"], lasts(last_rows(last), a.last_min, a.cache, functools.partial(wikidata_names.bearers, batch=BATCH)))


if __name__ == "__main__":
	main()
