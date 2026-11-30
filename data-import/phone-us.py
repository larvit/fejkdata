"""Rebuild data/en_US/phone-area.tsv from NANPA's NPA database.

    data-import/phone-us.py [--source URL_OR_FILE] [--cache DIR] [--out FILE]

The report is a CSV of a date line, a header and one line for each area code of the North American Numbering Plan. The
output has a row for each code whose COUNTRY is `US`, whose USE is `G` (geographic; `N` is non-geographic, such as 800) and
whose IN_SERVICE is `Y`. The territories are in it, since the report names the US as their country.
"""
import argparse
import csv
import io
import sys
from pathlib import Path

import source
import tsv

SOURCE = "https://reports.nanpa.com/public/npa_report.csv"
OUT = Path(__file__).resolve().parent.parent / "data" / "en_US" / "phone-area.tsv"
OUTPUTS = {"area": OUT}
CACHE = Path(__file__).resolve().parent / "cache"
AREA_CODES = 378


def area_rows(report: bytes) -> list[dict[str, str]]:
	"""A row for each geographic area code of the US in service, in order."""
	_, table = report.decode("utf-8-sig").split("\n", 1)
	codes = {r["NPA_ID"] for r in csv.DictReader(io.StringIO(table)) if (r["COUNTRY"], r["USE"], r["IN_SERVICE"]) == ("US", "G", "Y")}
	return [{"area": code} for code in sorted(codes)]


def main() -> None:
	parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	parser.add_argument("--cache", default=str(CACHE))
	parser.add_argument("--source", default=SOURCE)
	parser.add_argument("--out", default=str(OUT))
	args = parser.parse_args()
	rows = area_rows(source.fetch(args.source, args.cache, "nanpa-npa-report.csv", magic=b"File Date"))
	if len(rows) != AREA_CODES:
		sys.exit(f"the report yields {len(rows)} geographic area codes of the US, and AREA_CODES says {AREA_CODES}")
	tsv.write(args.out, ["area"], rows)


if __name__ == "__main__":
	main()
