"""Rebuild data/nb_NO/phone-mobile-prefix.tsv and phone-fixed-prefix.tsv from Nkom's E.164 register.

    data-import/phone-no.py [--source URL_OR_FILE] [--cache DIR] [--out-mobile FILE] [--out-fixed FILE]

A row is the first four digits of an 8-digit number, when Nkom has assigned every one of the ten
thousand numbers behind them to a provider ("Tildelt") as mobile ("Mobilnummer") or fixed
("Fastnettnummer"). The row writes them in two pairs in `prefix`, and without the space in
`prefix-digits`, which `e164` and `national-number` read. A prefix only partly assigned is dropped, so no
number drawn from the tables lies in a block Nkom has left free or blocked. Every block of the
register is a whole number of thousands.
"""
import argparse
import csv
import io
import sys
from pathlib import Path

import source
import tsv

SOURCE = "https://stenonicprdnoea01.blob.core.windows.net/enonicpubliccontainer/numsys/nkom.no/E164.csv"
DATA = Path(__file__).resolve().parent.parent / "data" / "nb_NO"
CACHE = Path(__file__).resolve().parent / "cache"
MOBILE, FIXED = "Mobilnummer", "Fastnettnummer"
OUTPUTS = {MOBILE: DATA / "phone-mobile-prefix.tsv", FIXED: DATA / "phone-fixed-prefix.tsv"}


def assigned(register: bytes) -> dict[str, list[int]]:
	"""The four-digit prefixes whose ten thousand numbers are all assigned, per kind of number."""
	thousands: dict[str, set[int]] = {kind: set() for kind in OUTPUTS}
	for row in csv.DictReader(io.StringIO(register.decode("utf-8-sig"))):
		if row["Status"] != "Tildelt" or row["Kategori"] not in OUTPUTS:
			continue
		ends = [row[k].replace(" ", "") for k in ("Fra", "Til")]
		if not all(len(e) == 8 and e.isdigit() for e in ends):
			sys.exit(f"{row['Fra']} to {row['Til']} is not a range of 8-digit numbers")
		first, last = map(int, ends)
		if first % 1000 or (last + 1) % 1000:
			sys.exit(f"{row['Fra']} to {row['Til']} is not a whole number of thousands")
		thousands[row["Kategori"]].update(range(first // 1000, last // 1000 + 1))
	return {
		kind: sorted(prefix for prefix in {t // 10 for t in held} if all(prefix * 10 + i in held for i in range(10)))
		for kind, held in thousands.items()
	}


def row(prefix: int) -> dict[str, str]:
	return {"prefix": f"{prefix // 100:02d} {prefix % 100:02d}", "prefix-digits": f"{prefix:04d}"}


def main() -> None:
	parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	parser.add_argument("--cache", default=str(CACHE))
	parser.add_argument("--source", default=SOURCE)
	parser.add_argument("--out-mobile", default=str(OUTPUTS[MOBILE]))
	parser.add_argument("--out-fixed", default=str(OUTPUTS[FIXED]))
	args = parser.parse_args()
	prefixes = assigned(source.fetch(args.source, args.cache, "E164.csv", magic=b"\xef\xbb\xbf\"Fra\""))
	for kind, out in ((MOBILE, args.out_mobile), (FIXED, args.out_fixed)):
		tsv.write(out, ["prefix", "prefix-digits"], [row(n) for n in prefixes[kind]])


if __name__ == "__main__":
	main()
