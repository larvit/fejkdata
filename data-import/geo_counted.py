"""The tally of a country's addresses per locality, postal code and street, and the tables and address.json written from it.

A region, a municipality and a locality weigh their people, as in every other geo module, and not their addresses,
which count a summer house as much as a home. A postal code and a street weigh their addresses: the offices these
imports read count no people by postal code or street, and a draw then lands where the letters go. Where the office counts no people
for a locality, the locality shares, by its addresses, the people of its municipality that the office counts under no
locality, before any guess is made.
"""
import argparse
import collections
import sys
from collections.abc import Mapping
from pathlib import Path

import geo
import geo_address


class Counts:
	"""What a country's addresses count: per locality, its addresses, its postal codes and its streets; and over them
	all, the house numbers by number_range."""

	def __init__(self) -> None:
		self.addresses: collections.Counter[str] = collections.Counter()
		self.postal_codes: collections.Counter[tuple[str, str]] = collections.Counter()
		self.streets: collections.Counter[tuple[str, str, str]] = collections.Counter()
		self.numbers: collections.Counter[tuple[int, bool]] = collections.Counter()

	def count(self, locality: str, postal_code: str, n: int, street: str | None, number: tuple[int, bool] | None) -> None:
		"""Counts an address as n of its locality and postal code, and of its street under that code where it has a street
		and a house number. The house number counts once, however large n is."""
		self.addresses[locality] += n
		self.postal_codes[(locality, postal_code)] += n
		if street and number:
			self.streets[(locality, street, postal_code)] += n
			self.numbers[geo_address.number_range(*number)] += 1


def write_by_code[K](out: Path, regions: Mapping[str, geo.Row], municipalities: Mapping[str, geo.Row], localities: Mapping[K, geo.Row], postal_codes: Mapping[tuple[K, str], int], streets: Mapping[K, list[geo.Row]]) -> None:
	"""Writes the tables of a country that selects a row by its code. It weighs a region, a municipality and a locality
	by the population each row holds, and a postal code and a street by its addresses. localities holds each locality
	with an address, and postal_codes maps (locality, postal code) to the addresses they share.
	A locality with no street is dropped and logged, and so is a municipality or a region left with no row under it. The
	locality table has a lat and a lon column where a locality has a point."""
	of: dict[K, list[geo.Row]] = collections.defaultdict(list)
	for (locality, code), n in postal_codes.items():
		of[locality].append({"code": code, "locality": locality, "addresses": n})
	kept, dropped = geo.fence(regions, municipalities, localities, streets, of)
	geo.log_dropped_localities(dropped["locality"])
	for row in (*dropped["municipality"].values(), *dropped["region"].values()):
		print(f"{row['code']} {row['name']}: no locality with a street, dropped", file=sys.stderr)
	rows = sorted((row for locality in kept["locality"] for row in of[locality]), key=lambda r: r["locality"])
	point = ["lat", "lon"] if any("lat" in row for row in localities.values()) else []
	geo.write_tables(out, kept, rows, streets, region=["code", "name", "population", "timezone"], municipality=["code", "name", "region", "population"], locality=["code", "name", "municipality", "population", *point])


def write_counted(out: Path, args: argparse.Namespace, regions: Mapping[str, geo.Row], municipalities: Mapping[str, geo.Row], localities: Mapping[str, geo.Row], counted: Counts, letter: str = geo_address.UPPER, layout: str = geo_address.LAYOUT) -> None:
	"""Writes a country's tables by write_by_code, from the localities that hold a population, and its address.json
	from the counted house numbers, by address_json. Each street is one row per postal code, as paired_streets writes it."""
	streets = geo.paired_streets(counted.streets, args.street_share, args.min_streets, "addresses")
	write_by_code(out, regions, municipalities, {c: row for c, row in localities.items() if "population" in row}, counted.postal_codes, streets)
	(out / "address.json").write_text(geo_address.address_json(counted.numbers, letter, layout), encoding="utf-8")
