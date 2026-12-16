"""Rebuild data/misc/territory.tsv from datasets/country-codes (PDDL).

    data-import/territory.py [--source URL_OR_FILE] [--cache DIR] [--out FILE]

- ISO 3166-1 codes territories, so the table is `misc.territory`, and there is no `misc.country` table. A second table of
  the 195 sovereigns would hold a `DK` row beside the territory's `DK` row, both with Denmark's capital, currency, flag and
  TLD: two owners for one fact. Splitting the columns is worse: with `capital` on the territory alone, a country row
  could no longer name Copenhagen.
- A territory names its sovereign in a column, from the register's `is_independent`. The column can't be a `parent`,
  since a table is never its own parent, so a test proves that every value names a row. `EH`, the one territory the
  register records no state for, stands alone: naming a sovereign for it would be a claim of fejkdata's own.
- `currency` is a column, not a link to `misc.currency`. A `parent` demands a child for every parent row, and ISO 4217
  registers codes no territory's row can name: the funds codes, and VED beside VES, of which Venezuela's row names one.
- `tld` is a column too, and `misc.tld` a table of its own, as tld.py says.
"""
import argparse
import csv
import io
import re
import sys
from collections.abc import Iterator
from pathlib import Path

import source
import tsv

SOURCE = "https://raw.githubusercontent.com/datasets/country-codes/main/data/country-codes.csv"
OUT = Path(__file__).resolve().parent.parent / "data" / "misc" / "territory.tsv"
CACHE = Path(__file__).resolve().parent / "cache"
COLUMNS = ["alpha2", "alpha3", "calling-code", "capital", "currency", "flag", "languages", "name", "numeric", "sovereign", "tld"]
SOVEREIGN = re.compile(r"^(?:Part of|Territor(?:y|ies) of|Crown dependency of|Commonwealth of|Associated with) ([A-Z]{2})$")
STANDALONE = {"In contention", "International"}
# Values the source lacks or gets wrong, keyed by alpha2. For GB and US its "CLDR display name" is CLDR's short
# alternative, "UK" and "US", so their names are CLDR 48's standard English ones.
FIXUPS = {
	"EH": {"tld": ""},
	"GB": {"name": "United Kingdom"},
	"KZ": {"capital": "Astana"},
	"PW": {"capital": "Ngerulmud"},
	"TR": {"currency": "TRY"},
	"US": {"name": "United States"},
}


def flag(alpha2: str) -> str:
	return "".join(chr(0x1F1E6 + ord(c) - ord("A")) for c in alpha2)


def calling_code(dial: str) -> str:
	first = re.sub(r"[^0-9-]", "", dial.split(",")[0])
	return first if re.match(r"^\d+-\d{3}$", first) else first.split("-")[0]


def languages(field: str) -> str:
	return ",".join(p for p in field.split(",") if p)


def sovereign(alpha2: str, independent: str) -> str:
	"""The alpha-2 of the state `is_independent` names, or the territory's own where it names none."""
	m = SOVEREIGN.match(independent)
	if m:
		return m.group(1)
	if independent == "Yes" or independent in STANDALONE:
		return alpha2
	sys.exit(f"{alpha2}: is_independent {independent!r} names no sovereign this script can read")


def rows(text: str) -> Iterator[dict[str, str]]:
	for r in csv.DictReader(io.StringIO(text)):
		alpha2 = r["ISO3166-1-Alpha-2"]
		row = {
			"alpha2": alpha2,
			"alpha3": r["ISO3166-1-Alpha-3"],
			"calling-code": calling_code(r["Dial"]),
			"capital": r["Capital"],
			"currency": r["ISO4217-currency_alphabetic_code"].split(",")[0],
			"flag": flag(alpha2),
			"languages": languages(r["Languages"]),
			"name": r["CLDR display name"] or r["official_name_en"],
			"numeric": r["ISO3166-1-numeric"].zfill(3),
			"sovereign": sovereign(alpha2, r["is_independent"]),
			"tld": r["TLD"],
		}
		row.update(FIXUPS.get(alpha2, {}))
		has_tld = row["tld"] or "tld" in FIXUPS.get(alpha2, {})
		if has_tld and all(row[c] for c in ("alpha2", "alpha3", "calling-code", "capital", "currency", "name")):
			yield row


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--source", default=SOURCE)
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	table = sorted(rows(source.fetch(a.source, a.cache, "country-codes.csv").decode("utf-8")), key=lambda r: r["alpha2"])
	shipped = {r["alpha2"] for r in table}
	for r in table:
		if r["sovereign"] not in shipped:
			sys.exit(f"{r['alpha2']}: sovereign {r['sovereign']} is no row of the table, so its territories could not select it")
	tsv.write(a.out, COLUMNS, table, blank=("tld",))


if __name__ == "__main__":
	main()
