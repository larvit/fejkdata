"""Rebuild data/geo/DE/*.tsv from GeoNames' postal codes of Germany, Destatis' Gemeinden and OpenStreetMap's streets.

    data-import/geo-de.py [--cache DIR] [--out DIR] [--street-share SHARE] [--min-streets N]

- The regions, municipalities, localities and postal codes are GeoNames' DE.txt (CC BY 4.0). A region is a Land, named
  as ISO 3166-2:DE names it, a municipality a Kreis, and a locality a place name within a Kreis, keyed by the Kreis's
  code and the place name in ASCII. All of Hamburg and of Berlin is one place each, as a letter addresses it. A row
  that names no Land, 87491 Jungholz, which is Austrian, is dropped. So is a row with no accuracy, GeoNames' measure of
  how exactly it knows the point, as it is mostly a firm's or an office's own postal code, such as "Agentur für Arbeit
  Cottbus". GeoNames publishes no population, so the people come from Destatis.
- A Kreis takes its name from Destatis' Gemeindeverzeichnis (GV100AD, dl-de/by-2-0), matched by its code. What follows
  a comma in its name is dropped, and the kind its Textkennzeichen names goes before the name unless the name says it already:
  "Landkreis Traunstein", "Kreisfreie Stadt Salzgitter", but "Heidekreis" and "Städteregion Aachen".
- A Kreis weighs the people of its Gemeinden in GV100AD, which count them on 31 December 2025, and a Land the sum of its
  Kreise's. A locality weighs the people of the Gemeinde of its name in its Kreis, and Gemeinden of one name add up. A
  Gemeinde's name is what comes before its first comma or slash; a place whose name has the bracket too, as "Reinfeld
  (Holstein)" does, matches a Gemeinde of that name, and any other place matches it without the bracket, so "Naumburg
  (Saale), Stadt" is the Gemeinde of Naumburg. A place without a Gemeinde of its name shares what its Kreis has left once
  the people of the places that have one are taken away, by its postal codes. Every place weighs at least one.
- The streets are OpenStreetMap's, as OpenPLZ extracts them (streets.updated.csv, ODbL 1.0): a row for each postal
  code, Gemeinde, borough and suburb a street of one name crosses, the last two where OpenStreetMap maps one. OpenPLZ writes
  "Straße" as "Str.", so the import spells it out again. A name NOT_A_STREET matches or geo.cleanly_written refuses is dropped.
- A street lies in a place its postal code names in the Gemeinde's Kreis: the only such place, or else the one named as
  its suburb, its borough or its Gemeinde, the smallest first. A street that names none of several places is dropped.
- A street is one row for each postal code it runs under in its place, so an address prints a code its street runs under.
  OpenPLZ counts no addresses, so each row weighs the same, and a name under three codes draws three times as often as
  one under a single code, as a longer street has more addresses. A place ships --street-share of its street
  names, at least --min-streets or all it has, each with all its postal codes: first the names with the most rows in the
  place, since a long street has many, then the names held by the largest number of places in Germany, then by name. A
  place with no street ships no place, and no postal code.
- Germany has no open address register covering it whole, so its streets are OpenStreetMap's: a real street comes
  before an invented one, and the project takes the ODbL. The import reads OpenPLZ's extract, one CSV of 55 MB, since
  Germany's OpenStreetMap file is over 4 GB and needs a parser the import doesn't have. Valid while OpenPLZ publishes
  the extract; without it, the import would have to read the OpenStreetMap file itself, with a parser it lacks.
- A tenth of each place's names ships, as in geo.FR. The names with most rows come first because the extract counts no
  addresses and a long street is a known one: ranked by the number of places holding a name alone, Hamburg shipped no
  Reeperbahn.
- Each street row weighs the same (item 798), which needs no weight column. Giving each row one over the number of its
  name's codes would keep every name as likely as before the rows were paired, but a place's short streets would then
  weigh as much as its long ones.
- A place takes its Gemeinde's people because GeoNames' places are names within a Kreis and GeoNames counts no place.
  A place without a Gemeinde of its name, such as an Ortsteil, shares by its postal codes, since GeoNames has no
  addresses. A Kreis with no such place leaves its remaining people out of the localities, 0.4% of all. Valid while
  Destatis publishes the Gemeindeverzeichnis under an open licence and GeoNames counts no population.
"""
import collections
import csv
import io
import re
import statistics
import sys
import unicodedata
import zipfile
from collections.abc import Iterable
from pathlib import Path
from typing import NamedTuple

import geo
import geo_people
import source

TIMEZONE = "Europe/Berlin"
# Each Land's code in GeoNames and ISO 3166-2:DE, and its name in German.
LANDS = {
	"BB": "Brandenburg", "BE": "Berlin", "BW": "Baden-Württemberg", "BY": "Bayern", "HB": "Bremen", "HE": "Hessen",
	"HH": "Hamburg", "MV": "Mecklenburg-Vorpommern", "NI": "Niedersachsen", "NW": "Nordrhein-Westfalen",
	"RP": "Rheinland-Pfalz", "SH": "Schleswig-Holstein", "SL": "Saarland", "SN": "Sachsen", "ST": "Sachsen-Anhalt",
	"TH": "Thüringen",
}
TRANSLITERATION = str.maketrans({"ä": "ae", "ö": "oe", "ü": "ue", "Ä": "Ae", "Ö": "Oe", "Ü": "Ue", "ß": "ss"})
# The Kreis of each city state, whose places GeoNames names after the city and a district, "Hamburg Altona-Altstadt".
CITY_STATES = {"02000": "Hamburg", "11000": "Berlin"}
# Destatis' GV100AD, as of the end of 2025.
GV100AD = "https://www.destatis.de/DE/Themen/Laender-Regionen/Regionales/Gemeindeverzeichnis/Administrativ/Archiv/GV100ADJ/GV100AD_31122025.zip?__blob=publicationFile&v=2"
# The kind of a Kreis by its Textkennzeichen in GV100AD.
KREIS_KINDS = {"41": "Kreisfreie Stadt", "42": "Stadtkreis", "43": "Kreis", "44": "Landkreis", "45": "Regionalverband"}

# OpenPLZ's extract of OpenStreetMap's German streets, less the rows its maintainers list as no street.
OPENPLZ = "https://raw.githubusercontent.com/openpotato/openplzapi.data/main/src/de/osm/streets.updated.csv"
# The share of a place's street names the default embed holds.
STREET_SHARE = 0.1
# What OpenStreetMap's mappers write in a name that is no street's: a quotation mark, a colon or a mark that joins two names,
# a note such as "ohne Namen", a cycle route, an access road, a numbered section of a road or what something once was.
NOT_A_STREET = re.compile(r'["/,+&;:]| [-–—] |[–—]|^weg\d|^(name|ohne Namen|Baustelle)$|^leider |^\S*[Rr]adweg\b|^(?!Am |Zum ).* Radweg$|^Veloroute |\bAbschnitt \d|^Zufahrt |\bServiceweg\b|^ehemalige ')


class Entry(NamedTuple):
	"""A GeoNames row that places a postal code in a Land."""
	postal_code: str
	place: str
	land: str
	kreis_code: str
	lat: float
	lon: float


def lines(cache: Path) -> list[str]:
	"""The lines of GeoNames' DE.txt."""
	z = zipfile.ZipFile(io.BytesIO(source.fetch(geo.GEONAMES.format("DE"), cache, "DE.zip", magic=b"PK")))
	return z.read("DE.txt").decode("utf-8").splitlines()


def entries(raw: Iterable[str]) -> list[Entry]:
	"""The rows of GeoNames' lines that place a postal code in a Land. A line's fields are GeoNames' postal code file:
	the postal code is the second, the place the third, the Land's code the fifth, the Kreis's code its ninth, the
	point its tenth and eleventh, and the accuracy the twelfth."""
	out: list[Entry] = []
	for line in raw:
		f = line.split("\t")
		land, accuracy = f[4], f[11]
		if not land or not accuracy:
			continue
		if land not in LANDS:
			sys.exit(f"{f[1]} {f[2]}: the Land {land!r} is none of {', '.join(sorted(LANDS))}")
		if not f[8]:
			sys.exit(f"{f[1]} {f[2]}: names no Kreis")
		out.append(Entry(f[1], CITY_STATES.get(f[8], f[2]), land, f[8], float(f[9]), float(f[10])))
	return out


def gv100ad_lines(cache: Path) -> list[str]:
	z = zipfile.ZipFile(io.BytesIO(source.fetch(GV100AD, cache, "GV100AD.zip", magic=b"PK")))
	member = next(n for n in z.namelist() if n.startswith("GV100AD_") and n.endswith(".txt"))
	return z.read(member).decode("utf-8-sig").splitlines()


def kreis_names(raw: Iterable[str]) -> dict[str, str]:
	"""Each Kreis code's name from GV100AD's Kreis lines, which start with 40: the code is the 11th to 15th character, the
	name the 23rd to 72nd and the Textkennzeichen the 123rd and 124th. A name that says its kind, such as "Landkreis
	Rostock", "Main-Kinzig-Kreis" or "Städteregion Aachen", stays as it is. Any other gets its kind put first: "Kreis
	Dithmarschen". What follows a comma, as in "Flensburg, Stadt", is dropped."""
	out: dict[str, str] = {}
	for line in raw:
		if not line.startswith("40"):
			continue
		code, name, kind = line[10:15], line[22:72].strip().partition(", ")[0], line[122:124]
		if kind not in KREIS_KINDS:
			sys.exit(f"Kreis {code} {name}: the Textkennzeichen is {kind!r}, none of {', '.join(sorted(KREIS_KINDS))}")
		if code in out:
			sys.exit(f"Kreis {code} is listed twice")
		says_kind = "kreis" in name.lower() or "region" in name.lower()
		out[code] = name if says_kind else f"{KREIS_KINDS[kind]} {name}"
	return out


def slug(place: str) -> str:
	"""A place name in lower-case ASCII, the umlauts and ß written as German does without them, and each run of other
	characters a hyphen: "Müllrose" is "muellrose"."""
	ascii_name = unicodedata.normalize("NFKD", place.translate(TRANSLITERATION)).encode("ascii", "ignore").decode()
	return re.sub(r"[^a-z0-9]+", "-", ascii_name.lower()).strip("-")


def gemeinde_names(name: str) -> list[str]:
	"""The names a Gemeinde's full name in GV100AD may go by, the one a place most likely bears first: what comes before the
	first comma or slash, as "Naumburg (Saale)" from "Naumburg (Saale), Stadt" and "Bautzen" from "Bautzen / Budyšin, Stadt",
	then that without its bracket, "Naumburg"."""
	head = re.split(r"\s*/\s*|,\s*", name)[0]
	return list(dict.fromkeys([head, re.sub(r"\s*\([^)]*\)", "", head).strip()]))


def gemeinden(raw: Iterable[str], places: set[str]) -> tuple[dict[str, int], dict[str, int]]:
	"""The people of each locality that has a Gemeinde of its name and of each Kreis, from GV100AD's Gemeinde lines, which start with
	60: the Kreis's code is the 11th to 15th character, the name the 23rd to 72nd and the population the 140th to 150th.
	The first maps the code of a place in `places` that has a Gemeinde of its name, as localities_of makes it from the
	Kreis and the name, to its people, where Gemeinden of one name in a Kreis add up. The second maps a Kreis's code to the
	sum of its Gemeinden's people."""
	by_name: collections.Counter[str] = collections.Counter()
	by_kreis: collections.Counter[str] = collections.Counter()
	for line in raw:
		if not line.startswith("60"):
			continue
		kreis, name, people = line[10:15], line[22:72].strip(), int(line[139:150])
		by_kreis[kreis] += people
		for candidate in gemeinde_names(name):
			if (code := f"{kreis}-{slug(candidate)}") in places:
				by_name[code] += people
				break
	return dict(by_name), dict(by_kreis)


def localities_of(rows: Iterable[Entry]) -> tuple[list[geo.Row], list[geo.Row]]:
	"""The locality and postal-code rows, a locality with no weight yet: a locality is a place name within a Kreis, at the
	mean of its rows' points, and holds every postal code any of those rows gives it, so two villages of one name in a
	Kreis are one place. A code that two places in a Kreis share exits."""
	held: dict[tuple[str, str], list[Entry]] = collections.defaultdict(list)
	for e in rows:
		held[(e.kreis_code, e.place)].append(e)
	localities: list[geo.Row] = []
	postal_codes: list[geo.Row] = []
	named: dict[str, str] = {}
	for kreis, place in sorted(held):
		code = f"{kreis}-{slug(place)}"
		if named.setdefault(code, place) != place:
			sys.exit(f"{code}: both {named[code]!r} and {place!r}")
		codes = {e.postal_code for e in held[(kreis, place)]}
		lat, lon = statistics.fmean(e.lat for e in held[(kreis, place)]), statistics.fmean(e.lon for e in held[(kreis, place)])
		localities.append({"code": code, "name": place, "municipality": kreis, "lat": f"{lat:.4f}", "lon": f"{lon:.4f}"})
		postal_codes += [{"code": c, "locality": code} for c in codes]
	return localities, sorted(postal_codes, key=lambda r: (r["code"], r["locality"]))


class Street(NamedTuple):
	"""A street of OpenPLZ's file: its name, its postal code, its Kreis's code, and the places it names, smallest first."""
	name: str
	postal_code: str
	kreis_code: str
	places: tuple[str, ...]


def street_lines(cache: Path) -> list[str]:
	"""The lines of OpenPLZ's streets.updated.csv."""
	return source.fetch(OPENPLZ, cache, "openplz-streets.csv", magic=b"Name,PostalCode").decode("utf-8").splitlines()


def street_entries(raw: Iterable[str]) -> list[Street]:
	"""The streets of OpenPLZ's lines, a CSV under its header. "Str." is spelled "Straße" again, in either case and
	inside a word too, as OpenPLZ shortens "Straßenberg" to "Str.nberg". A name that NOT_A_STREET matches or
	geo.cleanly_written refuses is dropped. The Kreis's code is the first five digits of the Gemeinde's key."""
	out: list[Street] = []
	for row in csv.DictReader(raw):
		name = row["Name"].replace("Str.", "Straße").replace("str.", "straße")
		if NOT_A_STREET.search(name) or not geo.cleanly_written(name):
			continue
		named = tuple(p for p in (row["Suburb"], row["Borough"], row["Locality"]) if p)
		out.append(Street(name, row["PostalCode"], row["RegionalKey"][:5], named))
	return out


def place_of(street: Street, candidates: set[str]) -> str | None:
	"""The code of the locality a street lies in, or None. candidates holds the codes of the localities its postal code
	names in its Kreis. A lone candidate wins. Otherwise the first candidate wins that bears the name of one of the
	street's places, as gemeinde_names reads a name. Where none does, a place also names the one candidate whose name starts or ends with the place's whole words, or the other
	way round: "Reinfeld" names "Reinfeld (Holstein)", and "Goethestadt Bad Lauchstädt" names "Bad Lauchstädt"."""
	if len(candidates) == 1:
		return next(iter(candidates))
	slugs = [f"{street.kreis_code}-{slug(name)}" for place in street.places for name in gemeinde_names(place)]
	for code in slugs:
		if code in candidates:
			return code
	for code in slugs:
		near = [c for c in candidates if any(long.startswith(short + "-") or long.endswith("-" + short[6:]) for long, short in ((c, code), (code, c)))]
		if len(near) == 1:
			return near[0]
	return None


def placed_streets(streets: Iterable[Street], postal_codes: Iterable[geo.Row]) -> dict[tuple[str, str, str], int]:
	"""Maps each locality's code, street name and postal code to that code's share of the street's rank in the locality,
	the higher the better known. A street's rank counts the rows that name it in the locality, as OpenPLZ lists a street
	once for each postal code, borough and suburb it crosses, then the localities that hold a street of that name, which
	breaks a tie and is counted once, on the lowest postal code. The shares of one street add up to its rank.
	postal_codes holds the rows of the postal-code table. A street that place_of finds no locality for is dropped."""
	localities: collections.defaultdict[tuple[str, str], set[str]] = collections.defaultdict(set)
	for row in postal_codes:
		localities[row["code"], row["locality"].split("-")[0]].add(row["locality"])
	rows: dict[tuple[str, str], collections.Counter[str]] = collections.defaultdict(collections.Counter)
	holders: collections.Counter[str] = collections.Counter()
	for street in streets:
		locality = place_of(street, localities.get((street.postal_code, street.kreis_code), set()))
		if locality:
			if (locality, street.name) not in rows:
				holders[street.name] += 1
			rows[locality, street.name][street.postal_code] += 1
	return {
		(locality, name, code): n * (len(rows) + 1) + (holders[name] if code == min(codes) else 0)
		for (locality, name), codes in rows.items() for code, n in codes.items()
	}


def places(raw: Iterable[str], gv100ad: list[str]) -> tuple[list[geo.Row], list[geo.Row], list[geo.Row], list[geo.Row]]:
	"""The region, municipality, locality and postal-code rows of GeoNames' lines and Destatis' Kreise and Gemeinden, each
	sorted by key. The script exits on a Kreis that GeoNames places and Destatis does not list, or lists with no Gemeinde."""
	rows = entries(raw)
	kreise = kreis_names(gv100ad)
	unknown = sorted({e.kreis_code for e in rows} - kreise.keys())
	if unknown:
		sys.exit(f"GV100AD lists no Kreis {', '.join(unknown)}, where GeoNames places a postal code")
	land_of = {e.kreis_code: e.land for e in rows}
	localities, postal_codes = localities_of(rows)
	in_gemeinde, in_kreis = gemeinden(gv100ad, {r["code"] for r in localities})
	empty = sorted(land_of.keys() - in_kreis.keys())
	if empty:
		sys.exit(f"Kreis {', '.join(empty)}: GV100AD lists no Gemeinde, where GeoNames places a postal code")
	kreis_of = {r["code"]: r["municipality"] for r in localities}
	people = geo_people.populations(collections.Counter(r["locality"] for r in postal_codes), kreis_of, in_gemeinde, in_kreis)
	for row in localities:
		row["population"] = people[row["code"]]
	in_land: collections.Counter[str] = collections.Counter()
	for k, land in land_of.items():
		in_land[land] += in_kreis[k]
	municipalities = [{"code": k, "name": kreise[k], "region": land_of[k], "population": in_kreis[k]} for k in sorted(land_of)]
	regions = [{"code": c, "name": LANDS[c], "population": in_land[c], "timezone": TIMEZONE} for c in sorted(in_land)]
	return regions, municipalities, localities, postal_codes


def main() -> None:
	a = geo.parser(__doc__, "DE", STREET_SHARE).parse_args()
	cache, out = geo.directories(a)
	regions, municipalities, localities, postal_codes = places(lines(cache), gv100ad_lines(cache))
	streets = geo.paired_streets(placed_streets(street_entries(street_lines(cache)), postal_codes), a.street_share, a.min_streets, "rank")
	codes_of = collections.Counter(r["locality"] for r in postal_codes)
	by_code = [{r["code"]: r for r in rows} for rows in (regions, municipalities, localities)]
	kept, dropped = geo.fence(by_code[0], by_code[1], by_code[2], streets, codes_of)
	geo.log_dropped_localities(dropped["locality"])
	geo.exit_on_dropped_parents(dropped)
	shipped = [r for r in postal_codes if r["locality"] in kept["locality"]]
	geo.write_tables(out, kept, shipped, streets, locality=["code", "name", "municipality", "population", "lat", "lon"], postal_code=["code", "locality"], street=["name", "locality", "postal-code"])


if __name__ == "__main__":
	main()
