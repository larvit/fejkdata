"""Rebuild data/fr_FR/birth-country.tsv from INSEE's Code officiel géographique.

    data-import/birth-country-fr.py [--source URL_OR_FILE] [--cache DIR] [--out FILE]

A NIR of a person born abroad holds 99 where the department goes, then the last three digits of INSEE's code for the
country of birth. The table holds those three digits and INSEE's name for each country and territory the file lists,
since a person born in Greenland or Hong Kong carries the territory's code. It leaves out France, 99100, which isn't
abroad.
"""
import argparse
import csv
import io
import sys
from pathlib import Path

import source
import tsv

SOURCE = "https://www.insee.fr/fr/statistiques/fichier/8377162/v_pays_territoire_2025.csv"
OUT = Path(__file__).resolve().parent.parent / "data" / "fr_FR" / "birth-country.tsv"
CACHE = Path(__file__).resolve().parent / "cache"
FRANCE = "99100"


def countries(text: str) -> list[dict[str, str]]:
	reader = csv.DictReader(io.StringIO(text))
	if not {"COG", "LIBCOG"} <= set(reader.fieldnames or []):
		sys.exit("INSEE's file lacks a COG or LIBCOG column; where insee-pays-2025.csv in the cache is an error page, delete it")
	rows = []
	for row in reader:
		cog = row["COG"]
		if len(cog) != 5 or not cog.startswith("99") or not cog.isdigit():
			sys.exit(f"INSEE's file holds the code {cog!r} under COG, where a country's is five digits opening 99")
		if cog != FRANCE:
			rows.append({"code": cog[2:], "name": row["LIBCOG"]})
	codes = [r["code"] for r in rows]
	twice = sorted({c for c in codes if codes.count(c) > 1})
	if twice:
		sys.exit(f"INSEE's file lists the code 99{twice[0]} twice")
	return sorted(rows, key=lambda r: r["code"])


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--source", default=SOURCE)
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	rows = countries(source.fetch(a.source, a.cache, "insee-pays-2025.csv").decode("utf-8-sig"))
	tsv.write(a.out, ["code", "name"], rows)


if __name__ == "__main__":
	main()
