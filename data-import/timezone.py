"""Rebuild data/misc/timezone.tsv from the IANA tzdb tarball (public domain) and GeoNames (CC BY 4.0).

    data-import/timezone.py [--source URL_OR_FILE] [--cities URL_OR_FILE] [--cache DIR] [--out FILE] [--territories FILE]

The offset is the zone's standard offset, the first field of its Zone rule's last
continuation line, with a Link resolved to its target. The weight is the population
GeoNames records in the zone's cities of 15,000 or more, never below that threshold,
so a drawn zone is one people live in.

The zones come from tzdb's `zone.tab`, which tzdb calls a backward-compatibility aid, and not from `zone1970.tab`.
That file merges the countries whose clocks have agreed since 1970 into one row, `DE,DK,NO,SE,SJ Europe/Berlin`, so
Sweden's only zone would be Berlin's. `zone.tab` holds one country code a row and lists `Europe/Stockholm`. Valid while the tarball ships `zone.tab`.

Over 300 seeded draws of `misc.territory[US].timezone`, the four zones most Americans live in took 278 where an even
weight gave them 44, and `America/Indiana/Petersburg`, a town of 2,400, fell from 17 to 0 (goal 3.3). Valid while a
draw weighted this way lands where people live. A zone whose territory `misc.territory` doesn't ship is dropped, 17
of them, Antarctica's ten included, so that `timezone` can be the territory's child.
"""
import argparse
import csv
import io
import re
import sys
import tarfile
import zipfile
from collections.abc import Collection, Iterator, Mapping
from pathlib import Path
from typing import Any

import source
import tsv

SOURCE = "https://data.iana.org/time-zones/tzdata-latest.tar.gz"
CITIES = "https://download.geonames.org/export/dump/cities15000.zip"
OUT = Path(__file__).resolve().parent.parent / "data" / "misc" / "timezone.tsv"
TERRITORIES = Path(__file__).resolve().parent.parent / "data" / "misc" / "territory.tsv"
CACHE = Path(__file__).resolve().parent / "cache"
COLUMNS = ["offset", "territory", "weight", "zone"]
REGIONS = ["africa", "antarctica", "asia", "australasia", "backward", "etcetera", "europe", "northamerica", "southamerica"]
# GeoNames' own cutoff, so a zone it records no city in weighs less than one would.
FLOOR = 15000


def member(tar: tarfile.TarFile, name: str) -> str:
	try:
		f = tar.extractfile(name)
	except KeyError:
		f = None
	if f is None:
		sys.exit(f"{name}: the tarball no longer holds it as a file; the tzdb layout has moved")
	return f.read().decode("utf-8")


def offsets(tar: tarfile.TarFile) -> tuple[dict[str, str], dict[str, str]]:
	"""Every zone's standard offset, and every link's target."""
	std, links = {}, {}
	for name in REGIONS:
		zone = None
		for raw in member(tar, name).splitlines():
			line = raw.split("#")[0].rstrip()
			if not line.strip():
				continue
			if line.startswith("Zone"):
				f = line.split()
				zone, std[f[1]] = f[1], f[2]
			elif line.startswith("Link"):
				f = line.split()
				links[f[2]], zone = f[1], None
			elif line[0] in " \t" and zone:
				std[zone] = line.split()[0]
			else:
				zone = None
	return std, links


def resolve(zone: str, std: Mapping[str, str], links: Mapping[str, str]) -> str | None:
	for _ in range(10):
		if zone in std:
			return std[zone]
		if zone not in links:
			return None
		zone = links[zone]
	return None


def utc_offset(raw: str) -> str | None:
	"""±HH:MM from a tzdb STDOFF field, which writes the minutes and seconds only when it has them."""
	m = re.match(r"^(-)?(\d{1,2})(?::(\d{2})(?::(\d{2}))?)?$", raw)
	if not m or (m.group(4) or "00") != "00":
		return None
	return f"{'-' if m.group(1) else '+'}{int(m.group(2)):02d}:{m.group(3) or '00'}"


def population(body: bytes) -> dict[str, int]:
	"""The population GeoNames records per timezone, summed over its cities."""
	with zipfile.ZipFile(io.BytesIO(body)) as z:
		text = z.read("cities15000.txt").decode("utf-8")
	per: dict[str, int] = {}
	for city in csv.reader(io.StringIO(text), delimiter="\t", quoting=csv.QUOTE_NONE):
		if len(city) > 17 and city[17] and city[14].isdigit():
			per[city[17]] = per.get(city[17], 0) + int(city[14])
	return per


def rows(tar: tarfile.TarFile, territories: Collection[str], pop: Mapping[str, int]) -> Iterator[dict[str, Any]]:
	std, links = offsets(tar)
	for line in member(tar, "zone.tab").splitlines():
		if line.startswith("#") or not line.strip():
			continue
		fields = line.split("\t")
		if len(fields) < 3:
			sys.exit(f"zone.tab: {line!r} has {len(fields)} fields; a row names a territory, a location and a zone")
		territory, zone = fields[0], fields[2]
		if territory not in territories:
			continue
		raw = resolve(zone, std, links)
		if raw is None:
			sys.exit(f"{zone}: the tarball gives it no Zone rule and no Link to one")
		offset = utc_offset(raw)
		if offset is None:
			sys.exit(f"{zone}: standard offset {raw!r} is not a ±HH:MM the table can spell")
		yield {"offset": offset, "territory": territory, "weight": max(pop.get(zone, 0), FLOOR), "zone": zone}


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--source", default=SOURCE)
	p.add_argument("--out", default=str(OUT))
	p.add_argument("--cities", default=CITIES)
	p.add_argument("--territories", default=str(TERRITORIES))
	a = p.parse_args()
	shipped = {r["alpha2"] for r in csv.DictReader(io.StringIO(Path(a.territories).read_text(encoding="utf-8")), delimiter="\t")}
	pop = population(source.fetch(a.cities, a.cache, "cities15000.zip", magic=b"PK"))
	body = source.fetch(a.source, a.cache, "tzdata-latest.tar.gz", magic=b"\x1f\x8b")
	with tarfile.open(fileobj=io.BytesIO(body)) as tar:
		table = sorted(rows(tar, shipped, pop), key=lambda r: r["zone"])
		print(f"tzdb {member(tar, 'version').strip()}", file=sys.stderr)
	linked = {r["territory"] for r in table}
	if missing := shipped - linked:
		sys.exit(f"no zone for {sorted(missing)}; a parent row without a child is a load error")
	if (floored := sum(1 for r in table if r["weight"] == FLOOR)) > len(table) // 2:
		sys.exit(f"{floored} of {len(table)} zones fell to the floor; GeoNames' population or timezone column has moved")
	tsv.write(a.out, COLUMNS, table)


if __name__ == "__main__":
	main()
