"""The steps a country's geo import may share with another's: its options, fences and tables. `geo_people.py`,
`geo_address.py` and `geo_counted.py` hold the steps fewer imports share.

In this folder a file named with a hyphen, such as `geo-se.py`, is a script to run, and one named with an underscore
or a single word, such as this one, is a module the scripts import.
"""
import argparse
import collections
import io
import math
import re
import sys
import unicodedata
import zipfile
from collections.abc import Iterable, Mapping
from pathlib import Path
from typing import Any

import source
import tsv

# A table's row, each column under its name; a country's script adds keys of its own.
type Row = dict[str, Any]
# Each table's rows under the table's name, by the row's key.
type Tables = dict[str, dict[Any, Row]]

DATA = Path(__file__).resolve().parent.parent / "data" / "geo"
CACHE = Path(__file__).resolve().parent / "cache"
GEONAMES = "https://download.geonames.org/export/zip/{}.zip"
# What a register writes badly in a street name: a space at an edge or doubled, a trailing comma or semicolon, a
# remark in parentheses, the name said twice, or a UTF-8 byte pair read as Latin-1, as in Ã¤.
BADLY_WRITTEN = re.compile(r"^\s|\s$|\s\s|[,;]$|[()]|^(.+) \1$|[\u00c2-\u00f4][\u0080-\u00bf]")
# A low quotation mark or the replacement character stands where a letter was lost in transcoding, as in `All‚vägen`.
LOST_LETTER = "\u201a\u201e\ufffd"
COLUMNS = {
	"region": ["code", "name", "population", "timezone"],
	"municipality": ["code", "name", "region", "population"],
	"locality": ["name", "municipality", "population", "lat", "lon"],
	"postal_code": ["code", "locality", "addresses"],
	"street": ["name", "locality", "postal-code", "addresses"],
}


def parser(doc: str, country: str, street_share: float, **own: dict[str, Any]) -> argparse.ArgumentParser:
	"""A parser for the options every country's import takes, plus the script's own: each keyword names one option, with
	"_" standing for "-"."""
	options: dict[str, dict[str, Any]] = {"cache": {"default": str(CACHE)}, "out": {"default": str(DATA / country)}, "min_streets": {"type": int, "default": 10}, "street_share": {"type": float, "default": street_share}, **own}
	p = argparse.ArgumentParser(description=doc.splitlines()[0])
	for name in sorted(options):
		p.add_argument("--" + name.replace("_", "-"), **options[name])
	return p


def directories(args: argparse.Namespace) -> tuple[Path, Path]:
	"""The cache and out directories of the parsed options, both created."""
	cache, out = Path(args.cache), Path(args.out)
	cache.mkdir(parents=True, exist_ok=True)
	out.mkdir(parents=True, exist_ok=True)
	return cache, out


def centroid(rows: Iterable[Row]) -> tuple[float, float] | None:
	"""The mean lat and lon of the rows with a point, or None where no row has one."""
	points = [r for r in rows if r["lat"] is not None]
	if not points:
		return None
	return sum(r["lat"] for r in points) / len(points), sum(r["lon"] for r in points) / len(points)


class Nearest[T]:
	"""Nearest point by an equirectangular distance, over a degree grid."""

	def __init__(self, points: Iterable[tuple[float, float, T]], cell: float = 0.05) -> None:
		self.cell = cell
		self.grid: dict[tuple[int, int], list[tuple[float, float, T]]] = collections.defaultdict(list)
		for lat, lon, value in points:
			self.grid[(int(lat // cell), int(lon // cell))].append((lat, lon, value))

	def find(self, lat: float, lon: float) -> T | None:
		ci, cj = int(lat // self.cell), int(lon // self.cell)
		best: T | None = None
		best_d = math.inf
		ring = 0
		while ring < 400:
			for i in range(ci - ring, ci + ring + 1):
				for j in range(cj - ring, cj + ring + 1):
					if max(abs(i - ci), abs(j - cj)) != ring:
						continue
					for plat, plon, value in self.grid.get((i, j), ()):
						d = (plat - lat) ** 2 + ((plon - lon) * math.cos(math.radians(lat))) ** 2
						if d < best_d:
							best, best_d = value, d
			if best is not None and math.sqrt(best_d) < ring * self.cell * math.cos(math.radians(lat)):
				return best
			ring += 1
		return best


def cleanly_written(name: str) -> bool:
	"""Whether a register's street name is written as a person would write it. Refused: a name BADLY_WRITTEN matches,
	one with a LOST_LETTER, a control character or a spacing accent such as the `´` of `Syre´nvägen`, and an empty one.
	Odd names a register really holds pass, such as `S:t Olofsgatan`, `M/S Nadias väg`, `10 1/2 St NW` and `Lidosta "Rīga"`."""
	return bool(name) and not BADLY_WRITTEN.search(name) and not any(c in LOST_LETTER or unicodedata.category(c) in ("Cc", "Sk") for c in name)


def top_streets[K](count: Mapping[tuple[K, str], int], share: float, minimum: int, column: str) -> dict[K, list[Row]]:
	"""count maps (locality, street name) to a count. Returns, per locality, rows for its most-counted names, share of
	them rounded up and at least minimum, ties broken by name; each row holds its count under column."""
	of = collections.defaultdict(list)
	for (locality, name), n in count.items():
		of[locality].append((n, name))
	return {locality: [{"name": name, "locality": locality, column: n} for n, name in sorted(named, key=lambda s: (-s[0], s[1]))[:max(minimum, math.ceil(len(named) * share))]] for locality, named in of.items()}


def paired_streets[K](count: Mapping[tuple[K, str, str], int], share: float, minimum: int, column: str) -> dict[K, list[Row]]:
	"""count maps (locality, street name, postal code) to a count. Returns, per locality, the names top_streets keeps by
	their counts summed over postal codes, as one row per postal code of each name, sorted by code; each row holds the
	code under "postal-code" and the pair's count under column.

	A source that files a street's addresses under postal codes gives one row per code, so an address record that binds
	a locality as `l` prints `{l.street.name}` and `{l.street.postal-code}` from one street row, and the two agree. The
	street table stays a sibling of the postal-code table under the locality: under the postal-code table,
	`locality.street` would stop loading and a country's tree would differ from Sweden's, which no source pairs. The
	share of names is picked by a name's count over all its codes, so pairing doesn't change which names ship. A country
	that ships only some of its codes loses the rows under the others, as Finland does under a postinumero without
	residents. Valid while a street row needs one postal code."""
	total: collections.Counter[tuple[K, str]] = collections.Counter()
	codes: dict[tuple[K, str], list[tuple[str, int]]] = collections.defaultdict(list)
	for (locality, name, code), n in count.items():
		total[(locality, name)] += n
		codes[(locality, name)].append((code, n))
	return {
		locality: [{"name": row["name"], "locality": locality, "postal-code": code, column: n} for row in rows for code, n in sorted(codes[(locality, row["name"])])]
		for locality, rows in top_streets(total, share, minimum, column).items()
	}


def fence[K](regions: Mapping[str, Row], municipalities: Mapping[str, Row], localities: Mapping[K, Row], streets: Mapping[K, object], postal_codes: Mapping[K, object]) -> tuple[Tables, Tables]:
	"""Meet the loader's fence that every parent row has a child row. Keeps each locality with entries in both streets
	and postal_codes, then each municipality and region left with a child.

	regions and municipalities map a code to a row; a municipality row names its region under "region". localities,
	streets and postal_codes map a locality's key to its row, its streets and its postal codes. A locality row holds
	name, municipality, population, lat and lon, plus its country's own keys.

	Returns kept, then dropped: each maps "locality", "municipality" and "region" to that table's rows."""
	kept: Tables = {"locality": {k: loc for k, loc in localities.items() if streets.get(k) and postal_codes.get(k)}}
	municipality_codes = {loc["municipality"] for loc in kept["locality"].values()}
	kept["municipality"] = {c: m for c, m in municipalities.items() if c in municipality_codes}
	region_codes = {m["region"] for m in kept["municipality"].values()}
	kept["region"] = {c: r for c, r in regions.items() if c in region_codes}
	every: dict[str, Mapping[Any, Row]] = {"locality": localities, "municipality": municipalities, "region": regions}
	dropped = {table: {k: row for k, row in rows.items() if k not in kept[table]} for table, rows in every.items()}
	return kept, dropped


def exit_on_dropped_parents(dropped: Tables) -> None:
	"""Exits where fence dropped a municipality or a region, naming each; a country whose every one must ship calls it."""
	if dropped["municipality"] or dropped["region"]:
		sys.exit(f"municipalities without a locality: {sorted(dropped['municipality'])}; regions without a municipality: {sorted(dropped['region'])}")


def in_capitals(name: str) -> bool:
	"""Whether a word of name is five capitals or more, as in a street name a source writes in capitals. A shorter
	word in capitals is an acronym or a Roman numeral: IOGT-vägen, Karl XII gatan."""
	return any(len(w) >= 5 and w.isupper() for w in name.split())


def log_dropped_localities(rows: Mapping[Any, Row]) -> None:
	"""Logs each locality row as dropped, by its key, plus its name where that differs."""
	for key, row in rows.items():
		label = key if key == row["name"] else f"{key} {row['name']}"
		print(f"{label}: no street or no postal code, dropped", file=sys.stderr)


def geonames(cache: Path, country: str) -> list[Row]:
	"""GeoNames' postal codes of a country (CC BY 4.0), each with its place name, municipality code and point."""
	z = zipfile.ZipFile(io.BytesIO(source.fetch(GEONAMES.format(country), cache, f"{country}.zip", magic=b"PK")))
	rows = []
	for line in z.read(f"{country}.txt").decode("utf-8").splitlines():
		f = line.split("\t")
		lat, lon = (float(f[9]), float(f[10])) if f[9] and f[10] else (None, None)
		rows.append({"code": f[1], "locality": f[2], "municipality": f[6], "lat": lat, "lon": lon})
	return rows


def write_tables(out: Path, kept: Tables, postal_codes: Iterable[Row], streets: Mapping[Any, Iterable[Row]], **columns: list[str]) -> None:
	"""Writes out's region, municipality, locality, postal-code and street TSVs: the rows fence kept, sorted by key,
	postal_codes' rows sorted by code, and streets' rows for each kept locality. Each table takes COLUMNS' columns,
	unless a keyword names the table, with "_" standing for "-"."""
	columns = {**COLUMNS, **columns}
	for table in ("region", "municipality", "locality"):
		tsv.write(out / f"{table}.tsv", columns[table], [row for _, row in sorted(kept[table].items())])
	tsv.write(out / "postal-code.tsv", columns["postal_code"], sorted(postal_codes, key=lambda r: r["code"]))
	tsv.write(out / "street.tsv", columns["street"], [s for locality in sorted(kept["locality"]) for s in streets[locality]])
