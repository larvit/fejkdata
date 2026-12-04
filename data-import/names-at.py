"""Rebuild data/de_AT/first-name.tsv and last-name.tsv from Statistik Austria's newborn names and a language model's recall.

    data-import/names-at.py [--cache DIR] [--out DIR]

- The first names are Statistik Austria's open data OGDEXT_VORNAMEN_1 (CC BY 4.0, "Quelle: STATISTIK AUSTRIA"):
  the first given names of the children born in Austria, by year of birth, sex and political district. From 2010 on
  it counts every child, before that only those with Austrian nationality, so the years 2010 to 2025 are summed. A
  name's count is the sum of its rows for one sex over the years and the districts. A name that girls and boys both
  bear has a row under each sex. The label `Mädchen`, German for "girl", is dropped, and so is a label that is not a
  name in letters, as `tsv.NAME` says.
- The last names are a language model's recall of names common in Austria, as no open register publishes them.
  `LAST_RECALLED` lists the commoner ones from the most to the least common, then a line `=`, then the rarer ones in
  no order. A commoner name has the count 100000 over the square root of its rank, and the rarer ones share the count
  of the last rank. These counts are estimates, not published figures.
- The first names are those of 16 years of newborns, not of Austria's adults. Adding 2026, once Statistik Austria
  publishes it, is a later widening.
- Valid while this file is the only open source of Austrian first names with counts, and no open register counts
  Austrian surnames: a register of the whole population replaces the first names, and one of surnames the recall.
"""
import argparse
import csv
import io
import sys
from pathlib import Path

import recalled_names
import source
import tsv

URL = "https://data.statistik.gv.at/data/OGDEXT_VORNAMEN_1.csv"
COLUMNS = ["C-JAHR-0", "C-WOHNBEZIRK-0", "C-GESCHLECHT-0", "F-VORNAME_NORMALISIERT", "F-ANZAHL_LGEB"]
YEARS = range(2010, 2026)
SEX = {"1": "m", "2": "f"}
PLACEHOLDER = "Mädchen"
OUT = Path(__file__).resolve().parent.parent / "data" / "de_AT"
CACHE = Path(__file__).resolve().parent / "cache"

LAST_RECALLED = """
Gruber Huber Bauer Wagner Müller Pichler Steiner Moser Mayer Hofer
Leitner Berger Fuchs Eder Fischer Schmid Winkler Weber Schwarz Maier
Schneider Reiter Mayr Schmidt Wimmer Egger Brunner Lang Baumgartner Auer
Binder Lechner Wolf Wallner Aigner Ebner Koller Lehner Haas Schuster
Hofmann Stadler Maurer Haider Kaiser Strasser Fritz Schober Resch Ortner
Walter Mayerhofer Posch Steindl Kern Brandstätter Zimmermann Krenn Pfeiffer Neumann
Holzer Pircher Payer Kogler Hauser Kainz Kofler Zechner Schiller Sailer
Rainer Riedl Sommer Graf Köck Thaler Prinz Hackl Kolar Scheiber
Lackner Frank Pühringer Schweiger Koch Hinterleitner Wiesinger Schmied Seidl Steininger
Mair Weiß Bachmann Pölzl Haberl Schreiner Berghofer Eibl Hartl Obermayr
=
Aichinger Zach Ammann Angerer Bruckner Danner Dorfer Eisenbauer Feichtinger Fellner
Fleischmann Forster Gasser Gebhart Grabner Greiner Grill Gufler Hager Hammer
Handl Harrer Hartmann Hasler Heiss Hell Hirsch Hirschmann Hochleitner Hollaus
Hörmann Hutter Jäger Jandl Kainer Karner Keller Kirchner Klammer Klein
Knapp Kohl Kopf Kratochwill Krainer Kreuzer Kronberger Kuhn Kurz Lahner
Lampl Lindner Lipp Lugmayr Mandl Marx Mattersberger Mauerhofer Meier Mitter
Mörth Nagl Novak Nowak Oberhauser Ofner Pacher Pammer Penz Perner
Pernthaler Pesendorfer Plank Plattner Pointner Polz Prader Preiner Pucher Rabl
Radl Rauch Rieder Rosner Rupp Sattler Sauer Scharf Schindler Schlager
Schlögl Schmölzer Schnabl Siegl Sonnleitner Spitzer Stangl Steiger Stocker Strobl
Stumpf Tauber Trattner Unterweger Vogl Wieser Wild Wurm Zangerl Zeiler Ziegler
"""


def firsts(cache: str) -> list[dict[str, object]]:
	"""The rows (name, sex, count): each name and sex with the sum of the numbers that Statistik Austria publishes for it from 2010 to 2025."""
	text = source.fetch(URL, cache, "statistik-austria-vornamen.csv").decode("utf-8-sig")
	rows = csv.reader(io.StringIO(text, newline=""), delimiter=";")
	header = next(rows)
	if header != COLUMNS:
		sys.exit(f"the columns are {header}, not {COLUMNS}")
	counts: dict[tuple[str, str], int] = {}
	for year, _, sex, name, count in rows:
		if int(year) not in YEARS:
			continue
		if sex not in SEX:
			sys.exit(f"{year}: {name!r} has the sex code {sex!r}, not 1 or 2")
		name = tsv.straight(name.strip())
		if name != PLACEHOLDER and tsv.NAME.match(name):
			counts[(name, SEX[sex])] = counts.get((name, SEX[sex]), 0) + int(count)
	return [{"name": name, "sex": sex, "count": n} for (name, sex), n in sorted(counts.items())]


def lasts(recalled: str = LAST_RECALLED) -> list[dict[str, object]]:
	"""The rows (name, count) of the recalled last names."""
	return [{"name": name, "count": n} for name, n in sorted(recalled_names.weighted("last names", recalled, 100000))]


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	out = Path(a.out)
	out.mkdir(parents=True, exist_ok=True)
	tsv.write(out / "first-name.tsv", ["name", "sex", "count"], firsts(a.cache))
	tsv.write(out / "last-name.tsv", ["name", "count"], lasts())


if __name__ == "__main__":
	main()
