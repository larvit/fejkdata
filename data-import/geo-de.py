"""Rebuild data/geo/DE/*.tsv from GeoNames' postal codes of Germany, Destatis' Gemeinden and a language model's recall of street names.

    data-import/geo-de.py [--cache DIR] [--out DIR]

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
- The streets are a language model's recall of street names common in Germany, as no open register is known to cover the
  country whole. geo.invented_streets checks them. A street belongs to no place, and each name weighs the same.
"""
import argparse
import collections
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
import source
import tsv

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

STREETS_RECALLED = """
Hauptstraße
Bahnhofstraße
Dorfstraße
Schulstraße
Gartenstraße
Bergstraße
Kirchstraße
Poststraße
Waldstraße
Ringstraße
Lindenstraße
Feldstraße
Rosenstraße
Friedhofstraße
Industriestraße
Gewerbestraße
Fabrikstraße
Hafenstraße
Neue Straße
Alte Straße
Lange Straße
Kurze Straße
Breite Straße
Obere Straße
Untere Straße
Mittelstraße
Querstraße
Oststraße
Weststraße
Nordstraße
Südstraße
Sonnenstraße
Mondstraße
Sternstraße
Quellenstraße
Teichstraße
Seestraße
Uferstraße
Brückenstraße
Burgstraße
Schlossstraße
Klosterstraße
Mauerstraße
Turmstraße
Torstraße
Marktstraße
Rathausstraße
Kaiserstraße
Königstraße
Jägerstraße
Gärtnerstraße
Bäckerstraße
Fleischerstraße
Schmiedestraße
Müllerstraße
Schneiderstraße
Schusterstraße
Weberstraße
Töpferstraße
Zimmerstraße
Färberstraße
Mühlenstraße

Goethestraße
Schillerstraße
Lessingstraße
Mozartstraße
Beethovenstraße
Bismarckstraße
Kantstraße
Uhlandstraße
Hebelstraße
Eichendorffstraße
Heinestraße
Brahmsstraße
Schubertstraße
Haydnstraße
Wagnerstraße
Bachstraße
Humboldtstraße
Gutenbergstraße
Röntgenstraße
Kopernikusstraße
Keplerstraße
Einsteinstraße
Daimlerstraße
Benzstraße
Dieselstraße
Siemensstraße
Zeppelinstraße
Lilienthalstraße
Kleiststraße
Fontanestraße
Mörikestraße
Hölderlinstraße
Rilkestraße
Brechtstraße
Ludwigstraße
Wilhelmstraße
Friedrichstraße
Karlstraße
Marienstraße
Josefstraße
Annastraße
Luisenstraße
Charlottenstraße
Elisabethstraße
Paulstraße
Peterstraße
Martinstraße
Michaelstraße
Georgstraße
Johannisstraße
Katharinenstraße
Margaretenstraße
Barbarastraße
Albrechtstraße
Heinrichstraße
Hermannstraße
Ernststraße
Gustavstraße
Rudolfstraße
Viktoriastraße

Otto-Hahn-Straße
Max-Planck-Straße
Albert-Schweitzer-Straße
Konrad-Adenauer-Straße
Willy-Brandt-Straße
Theodor-Heuss-Straße
Friedrich-Ebert-Straße
Karl-Marx-Straße
Rosa-Luxemburg-Straße
Thomas-Mann-Straße
Gerhart-Hauptmann-Straße
Hermann-Löns-Straße
Wilhelm-Busch-Straße
Käthe-Kollwitz-Straße
Clara-Schumann-Straße
Robert-Koch-Straße
Paul-Ehrlich-Straße
Sebastian-Kneipp-Straße
Marie-Curie-Straße
Carl-Benz-Straße
Robert-Bosch-Straße
Ernst-Reuter-Straße
Kurt-Schumacher-Straße
Erich-Kästner-Straße
Bertolt-Brecht-Straße
Heinrich-Heine-Straße
Johann-Sebastian-Bach-Straße
Georg-Büchner-Straße
Friedrich-Schiller-Straße
Johann-Wolfgang-von-Goethe-Straße

Berliner Straße
Münchner Straße
Hamburger Straße
Kölner Straße
Frankfurter Straße
Leipziger Straße
Dresdner Straße
Stuttgarter Straße
Bremer Straße
Hannoversche Straße
Nürnberger Straße
Bonner Straße
Mainzer Straße
Wiesbadener Straße
Lübecker Straße
Magdeburger Straße
Potsdamer Straße
Rostocker Straße
Kasseler Straße
Würzburger Straße

Am Markt
Am Bahnhof
Am Berg
Am Bach
Am Teich
Am See
Am Wald
Am Park
Am Sportplatz
Am Rathaus
Am Schloss
Am Hang
Am Graben
Am Hügel
Am Anger
Am Brunnen
Am Kamp
Am Ring
Am Mühlenbach
Am Waldrand
Am Feldrain
Am Sonnenhang
Am Rosengarten

An der Kirche
An der Mühle
An der Linde
An der Eiche
An der Schule
An der Weide
An der Bahn
An der Au
An der Heide
An der Burg
An der Stadtmauer
An der Promenade
An den Teichen
An den Wiesen
An den Linden

Auf dem Berg
Auf der Höhe
Auf der Heide
Auf dem Anger
Auf der Wiese
Auf dem Hügel
Auf der Platte
Auf der Au
Auf dem Kamp
Auf der Schanze
Auf dem Rücken
Auf der Hardt

In der Aue
In den Gärten
In der Wanne
Im Winkel
Im Grund
Im Tal
Im Hagen
Im Feld
Im Brühl
Im Dorf
Im Moos
Im Sande
Im Busch
Im Rosengarten
Im Wiesengrund
Im Eichenhain
Im Birkenwäldchen
Im Neubruch
Im Lehmkamp

Zur Mühle
Zum Sportplatz
Zur Heide
Zum Bahnhof
Zum Wald
Zur Sonne
Zum Stausee
Zur Quelle
Zum Hafen
Zur Schule
Zum Anger
Zur Ziegelei
Zum Steinbruch
Zum Weiher
Zum Hohenstein

Eichenweg
Buchenweg
Tannenweg
Fichtenweg
Kiefernweg
Ahornweg
Lindenweg
Ulmenweg
Erlenweg
Weidenweg
Birkenweg
Rosenweg
Tulpenweg
Nelkenweg
Veilchenweg
Lilienweg
Fliederweg
Jasminweg
Primelweg
Akazienweg
Heckenweg
Sandweg
Lehmweg
Steinweg
Kiesweg
Waldweg
Feldweg
Wiesenweg
Heideweg
Moorweg
Dammweg
Schulweg
Kirchweg
Postweg
Bahnweg
Parkweg
Gartenweg
Hohlweg
Fußweg
Radweg
Bergweg
Talweg
Höhenweg
Hangweg
Rainweg
Sonnenweg
Panoramaweg
Herrenweg
Mühlenweg
Lerchenweg
Finkenweg
Amselweg
Drosselweg
Meisenweg
Starenweg
Schwalbenweg
Storchenweg
Adlerweg
Falkenweg
Fuchsweg
Hasenweg
Rehweg
Hirschweg
Wolfsweg
Bärenweg
Igelweg
Dachsweg

Kastanienallee
Lindenallee
Birkenallee
Eichenallee
Buchenallee
Platanenallee
Ahornallee
Kirschenallee
Apfelallee
Pappelallee
Parkallee
Schlossallee
Gartenallee
Bahnhofsallee
Hindenburgallee
Stadtallee

Marktplatz
Bahnhofsplatz
Kirchplatz
Schlossplatz
Rathausplatz
Marienplatz
Dorfplatz
Festplatz
Messeplatz
Europaplatz
Friedensplatz
Freiheitsplatz
Lindenplatz
Brunnenplatz
Theaterplatz
Neumarkt
Altmarkt
Holzmarkt
Kornmarkt
Fischmarkt

Ahrstraße
Moselstraße
Saarstraße
Neckarstraße
Mainstraße
Donaustraße
Elbstraße
Weserstraße
Emsstraße
Rheinstraße
Harzstraße
Rhönstraße
Eifelstraße
Taunusstraße
Spessartstraße
Odenwaldstraße
Allgäustraße
Alpenstraße
Schwarzwaldstraße
Frankenstraße
Ostseestraße
Nordseestraße
Lahnstraße
Isarstraße
Lechstraße
Innstraße
Spreestraße
Havelstraße
Oderstraße
Werrastraße
Fuldastraße
Leinestraße
Ruhrstraße
Lippestraße
Wuppertalstraße
Sauerlandstraße
Westerwaldstraße
Hunsrückstraße
Vogelsbergstraße
Thüringer Straße
Sächsische Straße
Bayerische Straße
Schlesische Straße
Pommersche Straße
Holsteiner Straße
Mecklenburger Straße
Friesenstraße
Hessenstraße
Rheinlandstraße
"""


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
	people = geo.populations(collections.Counter(r["locality"] for r in postal_codes), kreis_of, in_gemeinde, in_kreis)
	for row in localities:
		row["population"] = people[row["code"]]
	in_land: collections.Counter[str] = collections.Counter()
	for k, land in land_of.items():
		in_land[land] += in_kreis[k]
	municipalities = [{"code": k, "name": kreise[k], "region": land_of[k], "population": in_kreis[k]} for k in sorted(land_of)]
	regions = [{"code": c, "name": LANDS[c], "population": in_land[c], "timezone": TIMEZONE} for c in sorted(in_land)]
	return regions, municipalities, localities, postal_codes


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(geo.CACHE))
	p.add_argument("--out", default=str(geo.DATA / "DE"))
	a = p.parse_args()
	cache, out = geo.directories(a)
	regions, municipalities, localities, postal_codes = places(lines(cache), gv100ad_lines(cache))
	tsv.write(out / "region.tsv", ["code", "name", "population", "timezone"], regions)
	tsv.write(out / "municipality.tsv", ["code", "name", "region", "population"], municipalities)
	tsv.write(out / "locality.tsv", ["code", "name", "municipality", "population", "lat", "lon"], localities)
	tsv.write(out / "postal-code.tsv", ["code", "locality"], postal_codes)
	tsv.write(out / "street.tsv", ["name"], geo.invented_streets(STREETS_RECALLED))


if __name__ == "__main__":
	main()
