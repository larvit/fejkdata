"""Rebuild data/nl_NL/bsn.tsv from RvIG's test citizen service numbers.

    data-import/bsn-nl.py [--cache DIR] [--out DIR]

A burgerservicenummer (BSN) is nine digits that pass the elfproef: 9×d1 + 8×d2 + … + 2×d8 − d9 divides by 11 (RvIG,
"Logisch Ontwerp BSN"). RvIG, which keeps the numbers, publishes under CC0 the spreadsheet "Testdataset testnummers
inclusief omnummertabel GBA-V". Its note says to take test cases' numbers from that renumbering table, since they can
never belong to a person, and for general tests those that open with `99999`. `bsn.tsv` holds each number opening with
`99999` on the sheet "Test-BSN's" that passes the elfproef, so a draw is never a living person's number. The one such
number there that fails it, listed for error cases, is left out. Valid while RvIG publishes the spreadsheet.
"""
import argparse
import io
import re
import sys
import xml.etree.ElementTree as ET
import zipfile
from pathlib import Path

import source
import tsv

URL = "https://www.rvig.nl/sites/default/files/2023-05/Testdataset%20testnummers%20inclusief%20omnummertabel%20GBA-V.ods"
SHEET = "Test-BSN's"
TABLE = "{urn:oasis:names:tc:opendocument:xmlns:table:1.0}"
TEST_NUMBER = re.compile(r"99999[0-9]{4}")
OUT = Path(__file__).resolve().parent.parent / "data" / "nl_NL"
CACHE = Path(__file__).resolve().parent / "cache"


def elfproef(number: str) -> bool:
	return sum(int(d) * w for d, w in zip(number, (9, 8, 7, 6, 5, 4, 3, 2, -1))) % 11 == 0


def numbers(body: bytes) -> list[str]:
	"""The sheet's general test numbers that pass the elfproef."""
	content = ET.fromstring(zipfile.ZipFile(io.BytesIO(body)).read("content.xml"))
	sheets = [t for t in content.iter(TABLE + "table") if t.get(TABLE + "name") == SHEET]
	if not sheets:
		sys.exit(f"the file has no sheet {SHEET}")
	cells = ("".join(c.itertext()).strip() for c in sheets[0].iter(TABLE + "table-cell"))
	found = sorted({c for c in cells if TEST_NUMBER.fullmatch(c) and elfproef(c)})
	if not found:
		sys.exit(f"the sheet {SHEET} holds no number opening with 99999 that passes the elfproef")
	return found


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	out = Path(a.out)
	out.mkdir(parents=True, exist_ok=True)
	body = source.fetch(URL, a.cache, "rvig-testnummers.ods", magic=b"PK")
	tsv.write(out / "bsn.tsv", ["number"], [{"number": n} for n in numbers(body)])


if __name__ == "__main__":
	main()
