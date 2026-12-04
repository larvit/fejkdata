"""Rebuild data/geo/FI/*.tsv and address.json from Posti's postal code files, Statistics Finland and GeoNames.

    data-import/geo-fi.py [--cache DIR] [--min-streets N] [--street-share F] [--out DIR]

Posti's postcode file (PCF) names each postinumero's postitoimipaikka, in Finnish and in Swedish, and its type, and its
basic address file (BAF) every street under its postinumero, in Finnish and, where Posti has one, in Swedish, with its
odd and its even house number range. A postitoimipaikka is a locality. Its postinumerot are the normal ones under which
BAF lists a street, each weighted by its residents in Statistics Finland's Paavo; one without residents is dropped. A
locality's population is its postinumerot's residents summed, and its kunta is the one BAF places most of its
ranges in. A locality's Swedish name is the one its postinumerot give most often, or its Finnish name where they give
none. A street is a row for each postinumero that holds residents and lists it, weighted by its ranges under that
postinumero, and the address record prints the postinumero of the street row it draws. A street's Swedish name is the
one Posti gives it most often in its locality, or its Finnish name where Posti gives none.

Statistics Finland's classification names each kunta, in Finnish and in Swedish, and places it in its maakunta, and its
table 11ra gives both their populations. A kunta's Swedish name is its Finnish one where the classification gives none.
Posti's files hold no street on Åland, so its maakunta ships no place. Posti writes a postitoimipaikka, in either
language, in capitals, and `recased` writes it as a place name. address.json weighs each length of house number, with a
delivery letter or without, by how many ends of BAF's ranges carry one.

The streets are Posti's and not Digiroad's: Digiroad names them as road links without a postinumero, so each link would
have to be placed in one. Both of Posti's files come under one set of terms, which let anyone download the files and
pass them on, provided the recipient knows the terms and the download date, so DATA-LICENSES.md links the terms and
names both days. A postinumero weighs its residents and a street its ranges, since neither source counts addresses.
Valid while Posti's files are free to download and hold no street on Åland.

A `swedish-name` holds the Finnish name where its source gives no Swedish one, since a TSV cell can't be empty and a
Swedish address writes the Finnish name of a street that has none. Where Posti gives a street several Swedish names in
its locality, the first in the alphabet wins a tie. Valid while a geo.FI table names one language per column.
"""
import collections
import io
import json
import re
import sys
import zipfile
from collections.abc import Collection, Iterable, Mapping
from pathlib import Path
from typing import Any

import geo
import geo_address
import geo_people
import source

POSTI = "https://www.posti.fi/webpcode/"
CLASSIFICATION = "https://data.stat.fi/api/classifications/v2/correspondenceTables/kunta_1_20260101%23maakunta_1_20260101/maps?content=data&format=json&lang={lang}&meta=max"
PAAVO = "https://pxdata.stat.fi/PxWeb/api/v1/fi/Postinumeroalueittainen_avoin_tieto/2026/12ey_ja2026.px"
PAAVO_QUERY = {"postinumeroalue_4_20260101": ["*"], "contentscode": ["he_vakiy"], "timeperiod_y": ["2024"]}
POPULATION = "https://pxdata.stat.fi/PxWeb/api/v1/fi/StatFin/vaerak/11ra.px"
POPULATION_QUERY = {"alue_23_20260101": ["KU*", "MK*"], "contentscode": ["vaerak-vaesto"], "timeperiod_y": ["2025"]}
TIMEZONE = "Europe/Helsinki"
NORMAL = "1"
ALAND = "21"
# Posti's abbreviations of asema and kirkonkylä, as in ALAVUS AS and HEINOLA KK, and their Swedish ST and KBY.
LOWER = {"as", "kk", "st", "kby"}
VOWELS = "aeiouyäö"
NOT_A_STREET = re.compile(r"[\d,()/]|^Poste restante$")

type Tally = tuple[collections.Counter[tuple[str, str, str]], dict[tuple[str, str], collections.Counter[str]], collections.Counter[tuple[str, str]], dict[str, set[str]], collections.Counter[tuple[int, bool]]]


def posti(cache: Path, kind: str) -> list[str]:
	"""The lines of Posti's latest file of a kind, PCF or BAF, as text."""
	listing = source.download(POSTI).decode("utf-8")
	link = re.search(rf'href="{re.escape(POSTI)}({kind}_\d{{8}}\.zip)"', listing)
	if not link:
		sys.exit(f"{POSTI}: links no {kind} file")
	name = link[1]
	print(f"Posti {name}", file=sys.stderr)
	z = zipfile.ZipFile(io.BytesIO(source.fetch(POSTI + name, cache, "posti-" + name, magic=b"PK")))
	return z.read(name.replace(".zip", ".dat")).decode("latin-1").splitlines()


def field(line: str, start: int, length: int) -> str:
	"""A field of a Posti record, by the 1-based position and the length Posti's record description gives."""
	return line[start - 1 : start - 1 + length].strip()


def recased(name: str, kunnat: Collection[str]) -> str:
	"""A postitoimipaikka written as a place name, each word and hyphenated part capitalised, with three exceptions.
	An abbreviation stays lower case: HEINOLA KK is Heinola kk. A word after a genitive does too: INHAN TEHTAAT is
	Inhan tehtaat. So does a part opening with the vowel the part before it ends in, KUOPPA-AHO is Kuoppa-aho, unless
	the part is a kunta: YLI-II is Yli-Ii. kunnat holds the kunnat's names in capitals."""
	words: list[str] = []
	for word in name.lower().split(" "):
		parts: list[str] = []
		for part in word.split("-"):
			joined = parts and parts[-1][-1] == part[0] and part[0] in VOWELS and part.upper() not in kunnat
			parts.append(part if joined else part[:1].upper() + part[1:])
		after_genitive = words and words[-1].endswith("n")
		words.append(word if word in LOWER or after_genitive else "-".join(parts))
	return " ".join(words)


def stat_fi(url: str, query: Mapping[str, list[str]], cache: Path, name: str) -> dict[str, int]:
	"""A PxWeb table's values by the code of its first dimension, from a query mapping each dimension to its
	values, where a value ending in * selects every code it opens."""
	body = {"query": [{"code": d, "selection": {"filter": "all" if v[0].endswith("*") else "item", "values": v}} for d, v in query.items()], "response": {"format": "json-stat2"}}
	table = json.loads(source.fetch(url, cache, name, data=json.dumps(body).encode(), headers={"Content-Type": "application/json"}))
	index = table["dimension"][table["id"][0]]["category"]["index"]
	return {code: table["value"][i] for code, i in index.items() if table["value"][i] is not None}


def classification(cache: Path, lang: str) -> Any:
	"""Statistics Finland's table of each kunta and its maakunta, with the names in a language."""
	return json.loads(source.fetch(CLASSIFICATION.format(lang=lang), cache, f"statfi-kunta-maakunta-{lang}.json"))


def divisions(cache: Path) -> tuple[dict[str, dict[str, str]], dict[str, str]]:
	"""Each kunta's name, Swedish name and maakunta, and each maakunta's name, by code."""
	swedish = {m["sourceItem"]["code"]: m["sourceItem"]["classificationItemNames"][0]["name"] for m in classification(cache, "sv")}
	municipalities: dict[str, dict[str, str]] = {}
	regions: dict[str, str] = {}
	for m in classification(cache, "fi"):
		s, r = m["sourceItem"], m["targetItem"]
		name = s["classificationItemNames"][0]["name"]
		municipalities[s["code"]] = {"name": name, "swedish-name": swedish.get(s["code"], name), "region": r["code"]}
		regions[r["code"]] = r["classificationItemNames"][0]["name"]
	return municipalities, regions


def normal_lines(pcf: Iterable[str]) -> list[str]:
	"""The lines of PCF that hold a normal postinumero."""
	return [line for line in pcf if field(line, 111, 1) == NORMAL]


def normal_codes(pcf: Iterable[str], municipality_of: Mapping[str, Mapping[str, str]]) -> dict[str, str]:
	"""Each normal postinumero among PCF's lines, mapped to its postitoimipaikka written as a place name."""
	towns = {field(line, 14, 5): field(line, 19, 30) for line in normal_lines(pcf)}
	kunnat = {m["name"].upper() for m in municipality_of.values()}
	return {code: recased(town, kunnat) for code, town in towns.items()}


def swedish_places(pcf: Iterable[str], codes: Mapping[str, str], municipality_of: Mapping[str, Mapping[str, str]]) -> dict[str, str]:
	"""Each postitoimipaikka among codes' values, as a place name, mapped to its Swedish name, also as a place name:
	the name its postinumerot give most often, or its Finnish name where they give none. codes is normal_codes' result."""
	kunnat = {m["name"].upper() for m in municipality_of.values()}
	names: dict[str, collections.Counter[str]] = collections.defaultdict(collections.Counter)
	for line in normal_lines(pcf):
		counts, swedish = names[codes[field(line, 14, 5)]], field(line, 49, 30)
		if swedish:
			counts[recased(swedish, kunnat)] += 1
	return {place: swedish_name(counts, place) for place, counts in names.items()}


def mainland(region_names: Mapping[str, str], municipality_of: Mapping[str, Mapping[str, str]], people: Mapping[str, int]) -> tuple[dict[str, geo.Row], dict[str, geo.Row]]:
	"""The region and the municipality rows of every maakunta but Åland, each with its population in people."""
	regions = {c: {"code": c, "name": n, "population": people["MK" + c], "timezone": TIMEZONE} for c, n in region_names.items() if c != ALAND}
	municipalities = {c: {"code": c, "name": m["name"], "swedish-name": m["swedish-name"], "region": m["region"], "population": people["KU" + c]} for c, m in municipality_of.items() if m["region"] != ALAND}
	return regions, municipalities


def street_name(name: str) -> bool:
	"""Whether a BAF name is a street's. It is geo.cleanly_written, and not a highway's such as `Valtatie 23`, a
	postinumero, an island's or a lake's such as `Mustalampi, Lammassaari` or `Makkarasaari/Lapinsaari`, or Posti's
	`Poste restante`, the name of a post office's service."""
	return geo.cleanly_written(name) and not NOT_A_STREET.search(name)


def capitalised(name: str) -> str:
	"""A BAF name with its first letter in upper case and the rest as Posti writes it. Posti itself writes a leading
	particle in upper case, as in Von Daehnin katu, so this changes only names Posti wrote wholly in lower case."""
	return name[:1].upper() + name[1:]


def swedish_name(names: Mapping[str, int], finnish: str) -> str:
	"""A Swedish name: the one names counts most often, the first in the alphabet winning a tie, or the Finnish name
	where names counts none."""
	return min(names, key=lambda name: (-names[name], name), default=finnish)


def house_numbers(line: str) -> list[tuple[int, str]]:
	"""The house numbers at the ends of a BAF range, each as (number, letter)."""
	ends = {(field(line, at, 5), field(line, at + 5, 1)) for at in (188, 201) if field(line, at, 5)}
	return [(int(n), letter) for n, letter in ends]


def tally(baf: Iterable[str], codes: Mapping[str, str]) -> Tally:
	"""From BAF's ranges under a normal postinumero: per locality, the ranges of each street under each postinumero
	and of each kunta, each street's Swedish names and the postinumerot; and over them all, the house numbers at the
	ranges' ends."""
	streets: collections.Counter[tuple[str, str, str]] = collections.Counter()
	swedish: dict[tuple[str, str], collections.Counter[str]] = collections.defaultdict(collections.Counter)
	in_municipality: collections.Counter[tuple[str, str]] = collections.Counter()
	postal_codes: dict[str, set[str]] = collections.defaultdict(set)
	numbers: collections.Counter[tuple[int, bool]] = collections.Counter()
	for line in baf:
		code, street, swedish_street = field(line, 14, 5), capitalised(field(line, 103, 30)), capitalised(field(line, 133, 30))
		if code not in codes or not street_name(street):
			continue
		place = codes[code]
		streets[(place, street, code)] += 1
		if geo.cleanly_written(swedish_street):
			swedish[(place, street)][swedish_street] += 1
		in_municipality[(place, field(line, 214, 3))] += 1
		postal_codes[place].add(code)
		for n, letter in house_numbers(line):
			if 0 < n < 10000:
				numbers[geo_address.number_range(n, bool(letter))] += 1
	return streets, swedish, in_municipality, postal_codes, numbers


def localities(codes_of: Mapping[str, Iterable[str]], residents: Mapping[str, int], home: Mapping[str, str], points: Mapping[str, geo.Row], swedish: Mapping[str, str]) -> tuple[dict[str, geo.Row], dict[str, dict[str, int]]]:
	"""Each locality with a postinumero holding residents and a point, and those postinumerot with their residents.
	swedish maps each locality's name to its Swedish name."""
	out: dict[str, geo.Row] = {}
	postal_codes: dict[str, dict[str, int]] = {}
	for place, codes in codes_of.items():
		kept = {c: residents[c] for c in sorted(codes) if c in residents}
		centre = geo.centroid([points[c] for c in kept if c in points])
		if not kept or not centre:
			print(f"{place}: no postinumero with residents and a point, dropped", file=sys.stderr)
			continue
		postal_codes[place] = kept
		out[place] = {"name": place, "swedish-name": swedish[place], "municipality": home[place], "population": sum(kept.values()), "lat": f"{centre[0]:.4f}", "lon": f"{centre[1]:.4f}"}
	return out, postal_codes


def main() -> None:
	a = geo.parser(__doc__, "FI", 1.0).parse_args()
	cache, out = geo.directories(a)
	municipality_of, region_names = divisions(cache)
	people = stat_fi(POPULATION, POPULATION_QUERY, cache, "statfi-11ra.json")
	residents = {code: n for code, n in stat_fi(PAAVO, PAAVO_QUERY, cache, "statfi-paavo.json").items() if n}
	pcf = posti(cache, "PCF")
	codes = normal_codes(pcf, municipality_of)
	streets, swedish, in_municipality, codes_of, numbers = tally(posti(cache, "BAF"), codes)
	points = {r["code"]: r for r in geo.geonames(cache, "FI") if r["lat"] is not None}
	places, postal_codes = localities(codes_of, residents, geo_people.home_municipalities(in_municipality), points, swedish_places(pcf, codes, municipality_of))
	shipped = {pair: n for pair, n in streets.items() if pair[2] in postal_codes.get(pair[0], ())}
	named = geo.paired_streets(shipped, a.street_share, a.min_streets, "addresses")
	for place, rows in named.items():
		for row in rows:
			row["swedish-name"] = swedish_name(swedish[(place, row["name"])], row["name"])
	regions, municipalities = mainland(region_names, municipality_of, people)
	kept, dropped = geo.fence(regions, municipalities, places, named, postal_codes)
	geo.log_dropped_localities(dropped["locality"])
	geo.exit_on_dropped_parents(dropped)
	rows = [{"code": c, "locality": loc, "population": n} for loc in kept["locality"] for c, n in postal_codes[loc].items()]
	geo.write_tables(out, kept, rows, named, municipality=["code", "name", "swedish-name", "region", "population"], locality=["name", "swedish-name", "municipality", "population", "lat", "lon"], postal_code=["code", "locality", "population"], street=["name", "locality", "postal-code", "swedish-name", "addresses"])
	(out / "address.json").write_text(geo_address.address_json(numbers, "{lower(1)}"), encoding="utf-8")


if __name__ == "__main__":
	main()
