"""Rebuild data/geo/FR/*.tsv and address.json from the Base Adresse Nationale (BAN) and INSEE's legal populations.

    data-import/geo-fr.py [--cache DIR] [--min-streets N] [--street-share F] [--out DIR]

- BAN's address file holds every address in France, each with its commune, code postal, house number and point. A
  commune is a locality, keyed by its INSEE code, since many communes share a name. Its codes postaux are the ones its
  addresses carry, each weighted by those addresses, and its point is the mean of theirs. BAN files an address of
  Paris, Lyon or Marseille under its arrondissement; all of each city is one place, as a letter addresses it.
  address.json weighs each length of house number, bare or followed by bis, by BAN's addresses. An address with another
  suffix, such as ter or a, counts for no length.
- A street is a street name of a commune in BAN, a row for each code postal its addresses carry, weighted by the
  addresses under that code that have a house number of 1 to 9999. The address record prints the code of the street
  row it draws. A name that geo.cleanly_written refuses, such as an empty one, is left out. A commune ships its most-addressed street
  names, STREET_SHARE of them rounded up and at least --min-streets, or all it has where that is fewer. A commune with
  no street ships no place. An address under an arrondissement counts for its city, so a city holds its arrondissements'
  streets together.
- INSEE's file of legal populations names each commune, with its département and région, and gives its municipal
  population. A département is a municipality and a région a region, and each weighs the people of its communes
  here. A commune without people, such as the villages destroyed at Verdun, ships no place. Neither does a commune the
  file leaves out: those of Mayotte, and those outside the régions, such as Saint-Pierre-et-Miquelon's.
- STREET_SHARE is a tenth because all the street names are 2.18 million rows in 59 MB, and a tenth of each commune's, at
  least ten, is 403,000 rows in 13.4 MB, fewer than the 475,000 of geo.US's streets. A commune ships the names with most
  addresses, so the streets a test author finds are the ones people live on. On 2026-11-30 the CLI's first
  `fr_FR.address` took 180 to 240 ms with them, over goal 8.1's 100 ms. Item 01a2849b-6c75-7224-b7a0-1d8440b5b8dc ends
  that by loading a table by block. Valid while the first reach of a country stays unnoticed beside a test run.
"""
import collections
import csv
import gzip
import io
import sys
import zipfile
from collections.abc import Iterable, Iterator, Mapping
from dataclasses import dataclass, field
from pathlib import Path

import geo
import geo_address
import source
import tsv

BAN = "https://adresse.data.gouv.fr/data/ban/adresses/latest/csv/adresses-france.csv.gz"
POPULATION = "https://www.insee.fr/fr/statistiques/fichier/8680726/ensemble.zip"
TIMEZONE = "Europe/Paris"
STREET_SHARE = 0.1
# The overseas régions, by INSEE code, which keep their own time.
OVERSEAS_TIMEZONES = {"01": "America/Guadeloupe", "02": "America/Martinique", "03": "America/Cayenne", "04": "Indian/Reunion"}
CITY_NAMES = {"75056": "Paris", "69123": "Lyon", "13055": "Marseille"}
# Each arrondissement's INSEE code, mapped to its city's: Paris's 20, Lyon's 9 and Marseille's 16.
CITY_OF = {
	**{f"751{n:02}": "75056" for n in range(1, 21)},
	**{f"6938{n}": "69123" for n in range(1, 10)},
	**{f"132{n:02}": "13055" for n in range(1, 17)},
}


@dataclass
class Tally:
	"""What BAN's addresses add up to."""

	# Each commune's addresses under each of its codes postaux.
	codes: collections.defaultdict[str, collections.Counter[str]] = field(default_factory=lambda: collections.defaultdict(collections.Counter))
	numbers: collections.Counter[tuple[int, bool]] = field(default_factory=collections.Counter)
	# Each commune's addresses on each street under each code postal.
	streets: collections.Counter[tuple[str, str, str]] = field(default_factory=collections.Counter)
	# Each commune's latitudes summed, its longitudes summed, and how many points that is.
	points: collections.defaultdict[str, list[float]] = field(default_factory=lambda: collections.defaultdict(lambda: [0.0, 0.0, 0]))

	def centre(self, commune: str) -> tuple[str, str] | None:
		"""The mean of a commune's points as lat and lon, or None where no address of it has one."""
		lat, lon, n = self.points.get(commune, (0.0, 0.0, 0))
		return (f"{lat / n:.4f}", f"{lon / n:.4f}") if n else None


def city(commune: str) -> str:
	"""A commune's INSEE code, or its city's where the code is an arrondissement's."""
	return CITY_OF.get(commune, commune)


def is_house_number(number: str) -> bool:
	"""Whether number is a house number of 1 to 9999. BAN's 0 and its numbers above 9999 are rare and mark no house."""
	return number.isdigit() and 1 <= int(number) <= geo_address.NUMBER_RANGES[-1][1]


def number_key(number: str, suffix: str) -> tuple[int, bool] | None:
	"""The key geo_address.number_range counts a house number under, a number with bis counting as one with a letter; None for a
	number outside 1 to 9999 or with another suffix."""
	if not is_house_number(number) or suffix.lower() not in ("", "bis"):
		return None
	return geo_address.number_range(int(number), bool(suffix))


def tally(addresses: Iterable[Mapping[str, str]]) -> Tally:
	"""addresses are the rows of BAN's file, each column under its name. One without a code postal is left out. A street
	counts an address with a house number of 1 to 9999, with any suffix, and a name geo.cleanly_written accepts."""
	t = Tally()
	for a in addresses:
		if not a["code_postal"]:
			continue
		commune = city(a["code_insee"])
		t.codes[commune][a["code_postal"]] += 1
		if a["lat"] and a["lon"]:
			point = t.points[commune]
			point[0], point[1], point[2] = point[0] + float(a["lat"]), point[1] + float(a["lon"]), point[2] + 1
		key = number_key(a["numero"], a["rep"])
		if key:
			t.numbers[key] += 1
		if is_house_number(a["numero"]) and geo.cleanly_written(a["nom_voie"]):
			t.streets[(commune, a["nom_voie"], a["code_postal"])] += 1
	return t


def communes(rows: Iterable[Mapping[str, str]]) -> dict[str, geo.Row]:
	"""Each commune by its code, with its name, département, région and municipal population. rows are those of INSEE's
	donnees_communes.csv, which lists a city's arrondissements and not the city: their people count for the city."""
	out: dict[str, geo.Row] = {}
	for r in rows:
		code = city(r["COM"])
		commune = out.setdefault(code, {"code": code, "name": CITY_NAMES.get(code, r["Commune"]), "municipality": r["DEP"], "region": r["REG"], "population": 0})
		commune["population"] += int(r["PMUN"])
	return out


def places(t: Tally, communes: Mapping[str, geo.Row], departments: Mapping[str, str], regions: Mapping[str, str], streets: Mapping[str, list[geo.Row]]) -> tuple[list[geo.Row], list[geo.Row], list[geo.Row], list[geo.Row], list[geo.Row]]:
	"""The region, municipality, locality, postal-code and street rows, each sorted by key. communes is what the function
	of that name returns; departments and regions map a code to its name; streets maps a commune's code to the rows of
	the streets to ship in it, as geo.paired_streets returns them. A commune with no street ships no place."""
	localities, region_of = [], {}
	in_department: collections.Counter[str] = collections.Counter()
	in_region: collections.Counter[str] = collections.Counter()
	for code, c in sorted(communes.items()):
		centre = t.centre(code)
		if not c["population"] or not centre or not streets.get(code):
			continue
		localities.append({"code": code, "name": c["name"], "municipality": c["municipality"], "population": c["population"], "lat": centre[0], "lon": centre[1]})
		region_of[c["municipality"]] = c["region"]
		in_department[c["municipality"]] += c["population"]
		in_region[c["region"]] += c["population"]
	postal_codes = sorted(({"code": code, "locality": row["code"], "addresses": n} for row in localities for code, n in t.codes[row["code"]].items()), key=lambda r: (r["code"], r["locality"]))
	municipalities = [{"code": d, "name": departments[d], "region": region_of[d], "population": in_department[d]} for d in sorted(in_department)]
	region_rows = [{"code": r, "name": regions[r], "population": in_region[r], "timezone": OVERSEAS_TIMEZONES.get(r, TIMEZONE)} for r in sorted(in_region)]
	return region_rows, municipalities, localities, postal_codes, [row for locality in localities for row in streets[locality["code"]]]


def address_json(numbers: Mapping[tuple[int, bool], int]) -> str:
	"""France's address: a street of a commune beside the postal code of the street row drawn, and a house number whose
	length is weighted by numbers, which counts house numbers by number_key."""
	items = ",\n".join(
		f'    {{ "format": "{{int({low},{top})}}{" bis" if bis else ""}", "weight": {numbers[(i, bis)]} }}'
		for bis in (False, True) for i, (low, top) in enumerate(geo_address.NUMBER_RANGES) if numbers[(i, bis)]
	)
	return (
		'{\n  "format": "{street-number} {street}\\n{postal-code} {locality}",\n  "street": "{.locality as l}{l.street.name}",\n'
		f'  "street-number": [\n{items}\n  ],\n'
		'  "postal-code": "{l.street.postal-code}",\n  "locality": "{l.name}",\n'
		'  "municipality": "{l..municipality.name}",\n  "region": "{l..municipality..region.name}"\n}\n'
	)


def ban(cache: Path) -> Iterator[dict[str, str]]:
	"""Each row of BAN's address file. The file holds a few bytes that are not UTF-8, in columns the import does
	not read, so those are replaced."""
	body = source.fetch(BAN, cache, "ban-adresses-france.csv.gz", magic=b"\x1f\x8b")
	with gzip.open(io.BytesIO(body), "rt", encoding="utf-8", errors="replace", newline="") as text:
		yield from csv.DictReader(text, delimiter=";")


def insee(cache: Path, table: str) -> list[dict[str, str]]:
	"""The rows of one table of INSEE's file of legal populations."""
	z = zipfile.ZipFile(io.BytesIO(source.fetch(POPULATION, cache, "insee-populations-2023.zip", magic=b"PK")))
	return list(csv.DictReader(io.StringIO(z.read(f"donnees_{table}.csv").decode("utf-8-sig")), delimiter=";"))


def main() -> None:
	a = geo.parser(__doc__, "FR", STREET_SHARE).parse_args()
	cache, out = geo.directories(a)
	t = tally(ban(cache))
	populated = communes(insee(cache, "communes"))
	unplaced = sorted(set(t.codes) - set(populated))
	print(f"{len(unplaced)} communes of BAN are missing from INSEE's file, dropped: {', '.join(unplaced)}", file=sys.stderr)
	departments = {r["DEP"]: r["Département"] for r in insee(cache, "departements")}
	region_names = {r["REG"]: r["Région"] for r in insee(cache, "regions")}
	regions, municipalities, localities, postal_codes, streets = places(t, populated, departments, region_names, geo.paired_streets(t.streets, a.street_share, a.min_streets, "addresses"))
	print(f"{len(populated) - len(localities)} communes of INSEE's file have no people, no address or no street in BAN, dropped", file=sys.stderr)
	tsv.write(out / "region.tsv", geo.COLUMNS["region"], regions)
	tsv.write(out / "municipality.tsv", geo.COLUMNS["municipality"], municipalities)
	tsv.write(out / "locality.tsv", ["code", *geo.COLUMNS["locality"]], localities)
	tsv.write(out / "postal-code.tsv", geo.COLUMNS["postal_code"], postal_codes)
	tsv.write(out / "street.tsv", geo.COLUMNS["street"], streets)
	(out / "address.json").write_text(address_json(t.numbers), encoding="utf-8")


if __name__ == "__main__":
	main()
