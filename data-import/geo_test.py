import argparse
import collections
import importlib.util
import tempfile
import types
import unittest
from pathlib import Path
from typing import Any, ClassVar

import geo


def script(name: str) -> types.ModuleType:
	"""The import script `name`.py as a module. A script's hyphen keeps `import` from naming it; a module here takes an underscore."""
	spec = importlib.util.spec_from_file_location(name.replace("-", "_"), Path(__file__).with_name(name + ".py"))
	assert spec and spec.loader
	module = importlib.util.module_from_spec(spec)
	spec.loader.exec_module(module)
	return module


geo_de = script("geo-de")
geo_dk = script("geo-dk")
geo_fi = script("geo-fi")
geo_no = script("geo-no")
geo_se = script("geo-se")
geo_us = script("geo-us")


def baf(code: str = "", street: str = "", swedish: str = "", low: str = "", low_letter: str = "", high: str = "", high_letter: str = "", kunta: str = "091") -> str:
	"""A line of Posti's BAF, each field at the position Posti's record description gives."""
	return " " * 13 + f"{code:5}" + " " * 84 + f"{street:30}{swedish:30}" + " " * 25 + f"{low:>5}{low_letter:1}" + " " * 7 + f"{high:>5}{high_letter:1}" + " " * 7 + kunta


def pcf(code: str, town: str, kind: str, swedish: str = "") -> str:
	"""A line of Posti's PCF, each field at the position Posti's record description gives."""
	return " " * 13 + f"{code:5}{town:30}{swedish:30}" + " " * 32 + kind


class Homes(unittest.TestCase):
	def test_a_locality_lives_where_most_of_its_addresses_are_and_shares_each_municipalitys_people(self) -> None:
		in_municipality = {("Alby", "0101"): 30, ("Alby", "0147"): 10, ("Borg", "0147"): 10}
		self.assertEqual(geo.homes(in_municipality, {"0101": 300, "0147": 200}), {"Alby": ("0101", 400), "Borg": ("0147", 100)})

	def test_the_lower_code_wins_a_tie(self) -> None:
		self.assertEqual(geo.homes({("Alby", "0200"): 5, ("Alby", "0100"): 5}, {"0100": 10, "0200": 10}), {"Alby": ("0100", 20)})

	def test_a_locality_holds_at_least_one_person(self) -> None:
		self.assertEqual(geo.homes({("Alby", "0100"): 1, ("Borg", "0100"): 999}, {"0100": 100})["Alby"], ("0100", 1))


class HomeMunicipalities(unittest.TestCase):
	def test_a_locality_lives_where_most_of_its_addresses_are(self) -> None:
		self.assertEqual(geo.home_municipalities({("Alby", "0101"): 30, ("Alby", "0147"): 10, ("Borg", "0147"): 10}), {"Alby": "0101", "Borg": "0147"})

	def test_the_lower_code_wins_a_tie(self) -> None:
		self.assertEqual(geo.home_municipalities({("Alby", "0200"): 5, ("Alby", "0100"): 5}), {"Alby": "0100"})


class AddressJson(unittest.TestCase):
	def test_a_lettered_number_draws_its_letter_with_the_template_given(self) -> None:
		self.assertIn('{ "format": "{int(1,9)}{lower(1)}", "weight": 3 }', geo.address_json(collections.Counter({(0, True): 3}), "{lower(1)}"))

	def test_a_lettered_number_draws_an_upper_case_letter_where_no_template_is_given(self) -> None:
		self.assertIn('{ "format": "{int(1,9)}{upper(1)}", "weight": 3 }', geo.address_json(collections.Counter({(0, True): 3})))

	def test_the_address_ends_with_its_municipality_and_region(self) -> None:
		self.assertTrue(geo.address_json(collections.Counter({(0, False): 3})).endswith(
			'  "locality": "{l.name}",\n'
			'  "municipality": "{l..municipality.name}",\n  "region": "{l..municipality..region.name}"\n}\n'
		))

	def test_an_address_prints_the_postal_code_of_the_street_it_draws(self) -> None:
		got = geo.address_json(collections.Counter({(0, False): 3}))
		self.assertIn('  "street": "{.locality as l}{l.street.name}",\n', got)
		self.assertIn('  "postal-code": "{l.street.postal-code}",\n', got)


class PairedStreets(unittest.TestCase):
	COUNT: ClassVar[dict[tuple[str, str, str], int]] = {("A", "Storgata", "0002"): 1, ("A", "Storgata", "0001"): 2, ("A", "Lillegata", "0001"): 2, ("B", "Storgata", "0003"): 1}

	def test_a_street_is_a_row_for_each_of_its_postal_codes_in_the_locality_weighing_the_addresses_under_it(self) -> None:
		self.assertEqual(geo.paired_streets(self.COUNT, 1.0, 1, "addresses"), {
			"A": [
				{"name": "Storgata", "locality": "A", "postal-code": "0001", "addresses": 2},
				{"name": "Storgata", "locality": "A", "postal-code": "0002", "addresses": 1},
				{"name": "Lillegata", "locality": "A", "postal-code": "0001", "addresses": 2},
			],
			"B": [{"name": "Storgata", "locality": "B", "postal-code": "0003", "addresses": 1}],
		})

	def test_the_share_keeps_the_names_with_most_addresses_over_all_their_postal_codes(self) -> None:
		self.assertEqual([row["name"] for row in geo.paired_streets(self.COUNT, 0.5, 1, "addresses")["A"]], ["Storgata", "Storgata"])


class NoTally(unittest.TestCase):
	def test_a_street_counts_its_addresses_under_each_postnummer(self) -> None:
		t = geo_no.tally([("0150", "Oslo", "0301", "OSLO", "Storgata", 1, "", 59.9, 10.7), ("0184", "Oslo", "0301", "OSLO", "Storgata", 30, "", 59.9, 10.7), ("0184", "Oslo", "0301", "OSLO", "Storgata", 32, "B", 59.9, 10.7)])
		self.assertEqual(t.streets, {("Oslo", "Storgata", "0150"): 1, ("Oslo", "Storgata", "0184"): 2})


class NumberRange(unittest.TestCase):
	def test_a_number_counts_under_the_range_it_falls_in(self) -> None:
		for number, lettered, want in [(9, False, (0, False)), (10, True, (1, True)), (999, False, (2, False)), (1000, True, (3, True))]:
			with self.subTest(number=number):
				self.assertEqual(geo.number_range(number, lettered), want)


class WriteTables(unittest.TestCase):
	def test_each_table_is_sorted_and_a_keyword_replaces_a_tables_columns(self) -> None:
		kept = {
			"region": {"2": {"code": "2", "name": "Syd", "population": 5, "timezone": "Europe/Copenhagen"}, "1": {"code": "1", "name": "Nord", "population": 7, "timezone": "Europe/Copenhagen"}},
			"municipality": {"0101": {"code": "0101", "name": "By", "region": "1", "population": 12}},
			"locality": {"Borg": {"name": "Borg", "municipality": "0101", "population": 4, "lat": "1", "lon": "2"}, "Alby": {"name": "Alby", "municipality": "0101", "population": 8, "lat": "3", "lon": "4"}},
		}
		postal_codes = [{"code": "2000", "locality": "Borg"}, {"code": "1000", "locality": "Alby"}]
		streets = {"Borg": [{"name": "Torvet", "locality": "Borg", "postal-code": "2000", "addresses": 3}], "Alby": [{"name": "Gade", "locality": "Alby", "postal-code": "1000", "addresses": 9}]}
		with tempfile.TemporaryDirectory() as d:
			out = Path(d)
			geo.write_tables(out, kept, postal_codes, streets, postal_code=["code", "locality"])
			tables = {t: (out / f"{t}.tsv").read_text(encoding="utf-8") for t in ("region", "municipality", "locality", "postal-code", "street")}
		self.assertEqual(tables, {
			"region": "code\tname\tpopulation\ttimezone\n1\tNord\t7\tEurope/Copenhagen\n2\tSyd\t5\tEurope/Copenhagen\n",
			"municipality": "code\tname\tregion\tpopulation\n0101\tBy\t1\t12\n",
			"locality": "name\tmunicipality\tpopulation\tlat\tlon\nAlby\t0101\t8\t3\t4\nBorg\t0101\t4\t1\t2\n",
			"postal-code": "code\tlocality\n1000\tAlby\n2000\tBorg\n",
			"street": "name\tlocality\tpostal-code\taddresses\nGade\tAlby\t1000\t9\nTorvet\tBorg\t2000\t3\n",
		})


def openplz(name: str, postal_code: str, gemeinde: str, key: str, borough: str = "", suburb: str = "") -> str:
	"""A line of OpenPLZ's streets.updated.csv, under the header OPENPLZ_HEADER."""
	return f"{name},{postal_code},{gemeinde},{key},{borough},{suburb}"


OPENPLZ_HEADER = "Name,PostalCode,Locality,RegionalKey,Borough,Suburb"


class GermanStreets(unittest.TestCase):
	POSTAL_CODES: ClassVar[list[geo.Row]] = [
		{"code": "06618", "locality": "15084-naumburg"},
		{"code": "06618", "locality": "15084-wethau"},
		{"code": "06628", "locality": "15084-naumburg"},
		{"code": "06628", "locality": "15084-bad-koesen"},
		{"code": "06628", "locality": "15084-lanitz-hassel-tal"},
		{"code": "84347", "locality": "09277-pfarrkirchen"},
		{"code": "10115", "locality": "11000-berlin"},
		{"code": "23858", "locality": "01062-reinfeld-holstein"},
		{"code": "23858", "locality": "01062-barnitz"},
		{"code": "06246", "locality": "15088-bad-lauchstaedt"},
		{"code": "06246", "locality": "15088-klobikau"},
		{"code": "06246", "locality": "15088-bad-duerrenberg"},
		{"code": "06249", "locality": "15088-muecheln"},
		{"code": "06249", "locality": "15088-muecheln-geiseltal"},
		{"code": "06255", "locality": "15088-muecheln"},
		{"code": "06255", "locality": "15088-geiseltal"},
	]

	def entries(self, *lines: str) -> list[Any]:
		return geo_de.street_entries([OPENPLZ_HEADER, *lines])  # type: ignore[no-any-return]

	def test_a_street_is_spelled_out_where_openplz_shortens_it(self) -> None:
		got = self.entries(
			openplz("Hauptstr.", "84347", "Pfarrkirchen", "09277138"),
			openplz("Bonner Str.", "84347", "Pfarrkirchen", "09277138"),
			openplz("Alter Str.nberg", "84347", "Pfarrkirchen", "09277138"),
			openplz("Birkenweg", "84347", "Pfarrkirchen", "09277138"),
		)
		self.assertEqual([e.name for e in got], ["Hauptstraße", "Bonner Straße", "Alter Straßenberg", "Birkenweg"])

	def test_an_entry_holds_its_postal_code_its_kreis_and_the_places_it_names_smallest_first(self) -> None:
		(got,) = self.entries(openplz("Saalstr.", "06628", "Naumburg (Saale)", "15084355", "Bad Kösen", "Kukulau"))
		self.assertEqual((got.name, got.postal_code, got.kreis_code, got.places), ("Saalstraße", "06628", "15084", ("Kukulau", "Bad Kösen", "Naumburg (Saale)")))

	def test_a_quoted_field_may_hold_a_comma(self) -> None:
		(got,) = self.entries('Am Anger,84347,"Pfarrkirchen, Stadt",09277138,,')
		self.assertEqual(got.places, ("Pfarrkirchen, Stadt",))

	def test_a_name_no_person_would_write_as_a_street_is_dropped(self) -> None:
		for bad in ('"""Am Plan"""', "Bonner Str. / Ohligser Str.", '"Herrngiersdorf, Kindergarten"', "Kaninchen + Minischweine", "Petersplatz (Forum)", "Auf´m Brauke", "Anna & August"):
			with self.subTest(bad=bad):
				self.assertEqual(self.entries(openplz(bad, "84347", "Pfarrkirchen", "09277138")), [])

	def test_a_note_a_route_or_a_description_is_dropped(self) -> None:
		for bad in (
			"ohne Namen", "name", "Baustelle", "leider eine Sackgasse", "weg5", "Radweg Blumenfeld - Watterdingen", "Lahnradweg", "Havel-Radweg", "Glan-Blies Radweg",
			"Veloroute 10", "Mautstraße Wallgau - Vorderriß", "ehemalige Kleinbahn Kirchbarkau–Preetz–Lütjenburg", "Nordumgehung Abschnitt 2",
			"Zufahrt Parkplatz West", "nördlicher Serviceweg am Mittellandkanal", "Schlosspark: Hohenbrünzow",
		):
			with self.subTest(bad=bad):
				self.assertEqual(self.entries(openplz(bad, "84347", "Pfarrkirchen", "09277138")), [])

	def test_an_odd_name_a_street_really_bears_is_kept(self) -> None:
		names = ["Am Radweg", "An der B 5", "Brücke des 17. Juni", "von-Langen-Straße", "am Anger", "Karl-Marx-Allee", "Baustellenweg"]
		got = self.entries(*(openplz(name, "84347", "Pfarrkirchen", "09277138") for name in names))
		self.assertEqual([e.name for e in got], names)

	def test_a_name_that_starts_with_a_number_is_kept(self) -> None:
		got = self.entries(openplz("91er Str.", "84347", "Pfarrkirchen", "09277138"), openplz("Str. des 17. Juni", "10115", "Berlin", "11000000"))
		self.assertEqual([e.name for e in got], ["91er Straße", "Straße des 17. Juni"])

	def placed(self, *lines: str) -> dict[tuple[str, str, str], int]:
		return geo_de.placed_streets(self.entries(*lines), self.POSTAL_CODES)  # type: ignore[no-any-return]

	def test_a_street_lies_in_the_one_place_its_postal_code_names_in_its_kreis(self) -> None:
		self.assertEqual(set(self.placed(openplz("Birkenweg", "84347", "Postmünster", "09277142"))), {("09277-pfarrkirchen", "Birkenweg", "84347")})

	def test_among_several_places_a_street_lies_in_the_one_it_names_the_smallest_first(self) -> None:
		got = self.placed(
			openplz("Markt", "06618", "Naumburg (Saale)", "15084355"),
			openplz("Dorfstr.", "06618", "Wethau", "15084560"),
			openplz("Saalstr.", "06628", "Naumburg (Saale)", "15084355", "Bad Kösen"),
			openplz("Am Hang", "06628", "Lanitz-Hassel-Tal", "15084286", "", "Bad Kösen"),
		)
		self.assertEqual(set(got), {("15084-naumburg", "Markt", "06618"), ("15084-wethau", "Dorfstraße", "06618"), ("15084-bad-koesen", "Saalstraße", "06628"), ("15084-bad-koesen", "Am Hang", "06628")})

	def test_a_place_also_goes_by_the_words_its_name_starts_or_ends_with_where_one_place_fits(self) -> None:
		got = self.placed(
			openplz("Am Markt", "23858", "Reinfeld", "01062061"),
			openplz("Parkstr.", "06246", "Goethestadt Bad Lauchstädt", "15088025"),
		)
		self.assertEqual(set(got), {("01062-reinfeld-holstein", "Am Markt", "23858"), ("15088-bad-lauchstaedt", "Parkstraße", "06246")})

	def test_a_place_bearing_the_streets_whole_name_wins_over_one_that_starts_with_it(self) -> None:
		self.assertEqual(set(self.placed(openplz("Am Markt", "06249", "Mücheln", "15088235"))), {("15088-muecheln", "Am Markt", "06249")})

	def test_a_gemeinde_goes_by_its_name_without_the_bracket_before_any_place_goes_by_a_part_of_it(self) -> None:
		self.assertEqual(set(self.placed(openplz("Am Markt", "06255", "Mücheln (Geiseltal)", "15088235"))), {("15088-muecheln", "Am Markt", "06255")})

	def test_a_street_whose_place_starts_two_places_names_is_dropped(self) -> None:
		self.assertEqual(self.placed(openplz("Kurallee", "06246", "Bad", "15088025")), {})

	def test_a_street_that_names_none_of_its_postal_codes_places_is_dropped(self) -> None:
		self.assertEqual(self.placed(openplz("Lindenweg", "06618", "Schönburg", "15084445")), {})

	def test_a_street_whose_postal_code_names_no_place_in_its_kreis_is_dropped(self) -> None:
		self.assertEqual(self.placed(openplz("Lindenweg", "84347", "Pfarrkirchen", "09271138"), openplz("Lindenweg", "99999", "Berlin", "11000000")), {})

	def test_a_street_ranks_by_the_rows_naming_it_in_its_place_then_by_the_places_holding_its_name(self) -> None:
		got = self.placed(
			openplz("Reeperbahn", "10115", "Berlin", "11000000", "Mitte"),
			openplz("Reeperbahn", "10115", "Berlin", "11000000", "Pankow"),
			openplz("Invalidenstr.", "10115", "Berlin", "11000000"),
			openplz("Birkenweg", "10115", "Berlin", "11000000"),
			openplz("Birkenweg", "84347", "Pfarrkirchen", "09277138"),
			openplz("Birkenweg", "84347", "Pfarrkirchen", "09277138", "", "Altersham"),
			openplz("Birkenweg", "84347", "Pfarrkirchen", "09277138", "", "Gehring"),
			openplz("Hauptstr.", "10115", "Berlin", "11000000"),
			openplz("Hauptstr.", "84347", "Pfarrkirchen", "09277138"),
			openplz("Hauptstr.", "06618", "Wethau", "15084560"),
		)
		berlin = sorted((name for locality, name, _ in got if locality == "11000-berlin"), key=lambda name: -got["11000-berlin", name, "10115"])
		self.assertEqual(berlin, ["Reeperbahn", "Hauptstraße", "Birkenweg", "Invalidenstraße"])
		self.assertEqual(got["09277-pfarrkirchen", "Hauptstraße", "84347"], got["15084-wethau", "Hauptstraße", "06618"])

	def test_a_street_under_two_postal_codes_of_its_place_is_one_pair_each_and_ranks_as_if_under_one(self) -> None:
		got = self.placed(
			openplz("Markt", "06618", "Naumburg (Saale)", "15084355"),
			openplz("Markt", "06628", "Naumburg (Saale)", "15084355"),
			openplz("Hauptweg", "84347", "Pfarrkirchen", "09277138"),
			openplz("Hauptweg", "84347", "Pfarrkirchen", "09277138", "", "Altersham"),
		)
		self.assertEqual({key[1:] for key in got if key[0] == "15084-naumburg"}, {("Markt", "06618"), ("Markt", "06628")})
		self.assertEqual(got["15084-naumburg", "Markt", "06618"] + got["15084-naumburg", "Markt", "06628"], got["09277-pfarrkirchen", "Hauptweg", "84347"])


def geonames_de(code: str, place: str, land: str, kreis_code: str, kreis: str, lat: str = "50.0", lon: str = "10.0", accuracy: str = "4") -> str:
	"""A line of GeoNames' DE.txt, each field at the position GeoNames' readme gives."""
	return f"DE\t{code}\t{place}\t\t{land}\t\t00\t{kreis}\t{kreis_code}\t{lat}\t{lon}\t{accuracy}"


def gv100ad(code: str, name: str, kind: str, satzart: str = "40") -> str:
	"""A line of Destatis' GV100AD, each field at the position its Datensatzbeschreibung gives: the Kreis's code from the 11th
	character, its name from the 23rd, its seat from the 73rd and its Textkennzeichen from the 123rd."""
	return f"{satzart}20251231{code}".ljust(22) + name.ljust(50) + "Sitz".ljust(50) + kind.ljust(78)


KREISE = [
	gv100ad("12066", "Oberspreewald-Lausitz", "44"),
	gv100ad("09189", "Traunstein", "44"),
	gv100ad("03102", "Salzgitter, Stadt", "41"),
	gv100ad("09564", "Nürnberg", "41"),
	gv100ad("02000", "Hamburg, Freie und Hansestadt", "41"),
	gv100ad("11000", "Berlin, Stadt", "41"),
]


def gemeinde(kreis: str, name: str, people: int) -> str:
	"""A Gemeinde line of Destatis' GV100AD, each field at the position its Datensatzbeschreibung gives: the Kreis's code from the
	11th character, the name from the 23rd and the population, in people, from the 140th."""
	return f"6020251231{kreis}".ljust(22) + name.ljust(117) + f"{people:011d}".ljust(50)


DESTATIS = [
	*KREISE,
	gemeinde("12066", "Tettau", 400),
	gemeinde("12066", "Guteborn", 100),
	gemeinde("09189", "Trostberg, Stadt", 11000),
	gemeinde("09189", "Surberg", 1500),
	gemeinde("03102", "Salzgitter, Stadt", 100000),
	gemeinde("09564", "Nürnberg, Stadt", 530000),
	gemeinde("02000", "Hamburg, Freie und Hansestadt", 1900000),
	gemeinde("11000", "Berlin, Stadt", 3700000),
]


class GermanPlaces(unittest.TestCase):
	LINES: ClassVar[list[str]] = [
		geonames_de("01945", "Tettau", "BB", "12066", "Landkreis Oberspreewald-Lausitz", "51.0", "13.0"),
		geonames_de("01945", "Guteborn", "BB", "12066", "Landkreis Oberspreewald-Lausitz", "51.4167", "13.9333"),
		geonames_de("01946", "Tettau", "BB", "12066", "Landkreis Oberspreewald-Lausitz", "52.0", "15.0"),
		geonames_de("83362", "Surberg", "BY", "09189", "Landkreis Traunstein"),
		geonames_de("83308", "Trostberg", "BY", "09189", "Landkreis Traunstein"),
		geonames_de("83309", "Trostberg", "BY", "09189", "Landkreis Traunstein"),
		geonames_de("87491", "Jungholz", "", "", ""),
	]

	def test_a_land_is_named_in_german_and_weighs_the_people_of_its_kreise(self) -> None:
		regions, _, _, _ = geo_de.places(self.LINES, DESTATIS)
		self.assertEqual(regions, [
			{"code": "BB", "name": "Brandenburg", "population": 500, "timezone": "Europe/Berlin"},
			{"code": "BY", "name": "Bayern", "population": 12500, "timezone": "Europe/Berlin"},
		])

	def test_a_kreis_weighs_the_people_of_its_gemeinden(self) -> None:
		_, municipalities, _, _ = geo_de.places(self.LINES, DESTATIS)
		self.assertEqual(municipalities, [
			{"code": "09189", "name": "Landkreis Traunstein", "region": "BY", "population": 12500},
			{"code": "12066", "name": "Landkreis Oberspreewald-Lausitz", "region": "BB", "population": 500},
		])

	def test_a_kreis_keeps_the_people_of_a_gemeinde_that_no_place_is_named_after(self) -> None:
		lines = [geonames_de("01945", "Tettau", "BB", "12066", "Landkreis")]
		_, municipalities, localities, _ = geo_de.places(lines, [*KREISE, gemeinde("12066", "Tettau", 400), gemeinde("12066", "Hauptort, Stadt", 3000)])
		self.assertEqual(municipalities[0]["population"], 3400)
		self.assertEqual([r["population"] for r in localities], [400])

	def test_a_kreis_without_a_gemeinde_exits_naming_it(self) -> None:
		with self.assertRaisesRegex(SystemExit, "09189.*no Gemeinde"):
			geo_de.places([geonames_de("83362", "Surberg", "BY", "09189", "Landkreis Traunstein")], KREISE)

	def test_a_locality_weighs_the_people_of_the_gemeinde_of_its_name(self) -> None:
		_, _, localities, _ = geo_de.places(self.LINES, DESTATIS)
		self.assertEqual([(r["code"], r["population"]) for r in localities], [
			("09189-surberg", 1500), ("09189-trostberg", 11000), ("12066-guteborn", 100), ("12066-tettau", 400),
		])

	def test_a_gemeinde_matches_a_place_of_its_name_without_what_follows_a_comma_and_in_ascii(self) -> None:
		lines = [geonames_de("15299", "Müllrose", "BB", "12066", "Landkreis")]
		_, _, localities, _ = geo_de.places(lines, [*KREISE, gemeinde("12066", "Müllrose, Stadt", 4500), gemeinde("12066", "Rest", 7)])
		self.assertEqual([r["population"] for r in localities], [4500])

	def test_a_land_sums_the_people_of_all_its_kreise(self) -> None:
		lines = [geonames_de("83362", "Surberg", "BY", "09189", "Landkreis Traunstein"), geonames_de("90402", "Nürnberg", "BY", "09564", "Stadt")]
		regions, _, _, _ = geo_de.places(lines, DESTATIS)
		self.assertEqual([r["population"] for r in regions], [12500 + 530000])

	def test_a_gemeinde_matches_a_place_named_without_its_bracket_or_its_second_language(self) -> None:
		lines = [
			geonames_de("06618", "Naumburg", "ST", "15084", "Burgenlandkreis"),
			geonames_de("06619", "Ortsteil", "ST", "15084", "Burgenlandkreis"),
			geonames_de("02625", "Bautzen", "SN", "14625", "Landkreis Bautzen"),
			geonames_de("02626", "Ortsteil", "SN", "14625", "Landkreis Bautzen"),
		]
		destatis = [
			gv100ad("15084", "Burgenlandkreis", "44"),
			gv100ad("14625", "Bautzen", "44"),
			gemeinde("15084", "Naumburg (Saale), Stadt", 31617),
			gemeinde("15084", "Dorf", 100),
			gemeinde("14625", "Bautzen / Budyšin, Stadt, Hochschulstadt / Wysokoš", 37306),
			gemeinde("14625", "Dorf", 200),
		]
		_, _, localities, _ = geo_de.places(lines, destatis)
		self.assertEqual([(r["code"], r["population"]) for r in localities], [
			("14625-bautzen", 37306), ("14625-ortsteil", 200), ("15084-naumburg", 31617), ("15084-ortsteil", 100),
		])

	def test_a_place_that_bears_the_bracket_takes_the_gemeinde_of_that_spelling_before_the_one_without(self) -> None:
		lines = [
			geonames_de("23858", "Reinfeld (Holstein)", "SH", "01062", "Kreis Stormarn"),
			geonames_de("23859", "Reinfeld", "SH", "01062", "Kreis Stormarn"),
			geonames_de("23860", "Ortsteil", "SH", "01062", "Kreis Stormarn"),
		]
		gemeinden = [gemeinde("01062", "Reinfeld (Holstein), Stadt", 8000), gemeinde("01062", "Reinfeld", 90), gemeinde("01062", "Dorf", 30)]
		_, _, localities, _ = geo_de.places(lines, [gv100ad("01062", "Stormarn", "44"), *gemeinden])
		self.assertEqual([(r["name"], r["population"]) for r in localities], [("Ortsteil", 30), ("Reinfeld", 90), ("Reinfeld (Holstein)", 8000)])

	def test_gemeinden_of_one_name_in_a_kreis_add_up(self) -> None:
		lines = [geonames_de("01945", "Tettau", "BB", "12066", "Landkreis")]
		_, _, localities, _ = geo_de.places(lines, [*KREISE, gemeinde("12066", "Tettau", 400), gemeinde("12066", "Tettau", 50)])
		self.assertEqual([r["population"] for r in localities], [450])

	def test_places_no_gemeinde_is_named_after_share_the_people_left_by_their_postal_codes(self) -> None:
		lines = [
			geonames_de("01945", "Tettau", "BB", "12066", "Landkreis"),
			geonames_de("01946", "Nordteil", "BB", "12066", "Landkreis"),
			geonames_de("01947", "Südteil", "BB", "12066", "Landkreis"),
			geonames_de("01948", "Südteil", "BB", "12066", "Landkreis"),
		]
		_, municipalities, localities, _ = geo_de.places(lines, [*KREISE, gemeinde("12066", "Tettau", 400), gemeinde("12066", "Hauptort", 3000)])
		self.assertEqual([(r["name"], r["population"]) for r in localities], [("Nordteil", 1000), ("Südteil", 2000), ("Tettau", 400)])
		self.assertEqual(municipalities[0]["population"], 3400)

	def test_a_place_in_no_gemeinde_with_people_weighs_one(self) -> None:
		lines = [geonames_de("01945", "Sachsenwald", "BB", "12066", "Landkreis")]
		_, _, localities, _ = geo_de.places(lines, [*KREISE, gemeinde("12066", "Sachsenwald", 0), gemeinde("12066", "Hauptort", 80)])
		self.assertEqual([r["population"] for r in localities], [1])

	def test_a_kreis_is_named_as_destatis_names_it_with_its_kind(self) -> None:
		kreise = [
			gv100ad("01001", "Flensburg, Stadt", "41"),
			gv100ad("01051", "Dithmarschen", "43"),
			gv100ad("03358", "Heidekreis", "44"),
			gv100ad("03241", "Region Hannover", "44"),
			gv100ad("05162", "Rhein-Kreis Neuss", "43"),
			gv100ad("05334", "Städteregion Aachen", "44"),
			gv100ad("08111", "Stuttgart, Stadtkreis", "42"),
			gv100ad("09184", "München", "44"),
			gv100ad("09162", "München, Landeshauptstadt", "41"),
			gv100ad("09763", "Kempten (Allgäu)", "41"),
			gv100ad("10041", "Regionalverband Saarbrücken", "45"),
			gv100ad("13072", "Landkreis Rostock", "44"),
			gv100ad("10099", "Beispiel", "45"),
			gv100ad("10098", "A" * 50, "43"),
		]
		self.assertEqual(geo_de.kreis_names(kreise), {
			"01001": "Kreisfreie Stadt Flensburg", "01051": "Kreis Dithmarschen", "03358": "Heidekreis", "03241": "Region Hannover",
			"05162": "Rhein-Kreis Neuss", "05334": "Städteregion Aachen", "08111": "Stadtkreis Stuttgart", "09184": "Landkreis München", "09162": "Kreisfreie Stadt München",
			"09763": "Kreisfreie Stadt Kempten (Allgäu)", "10041": "Regionalverband Saarbrücken", "13072": "Landkreis Rostock",
			"10099": "Regionalverband Beispiel", "10098": "Kreis " + "A" * 50,
		})

	def test_a_kreis_takes_its_name_from_destatis_whatever_geonames_spells(self) -> None:
		lines = [
			geonames_de("38226", "Salzgitter", "NI", "03102", "Salzgitter, Stadt"),
			geonames_de("90402", "Nürnberg", "BY", "09564", "Nuremberg"),
			geonames_de("90403", "Nürnberg", "BY", "09564", "Kreisfreie Stadt Nürnberg"),
		]
		_, municipalities, _, _ = geo_de.places(lines, DESTATIS)
		self.assertEqual([r["name"] for r in municipalities], ["Kreisfreie Stadt Salzgitter", "Kreisfreie Stadt Nürnberg"])

	def test_an_unlisted_kreis_exits_naming_it(self) -> None:
		with self.assertRaisesRegex(SystemExit, "99999"):
			geo_de.places([geonames_de("01945", "Tettau", "BB", "99999", "Landkreis")], DESTATIS)

	def test_a_kreis_with_an_unknown_kind_exits_naming_it(self) -> None:
		with self.assertRaisesRegex(SystemExit, "12066.*'46'"):
			geo_de.kreis_names([gv100ad("12066", "Oberspreewald-Lausitz", "46")])

	def test_a_kreis_listed_twice_exits_naming_it(self) -> None:
		with self.assertRaisesRegex(SystemExit, "12066"):
			geo_de.kreis_names([gv100ad("12066", "Oberspreewald-Lausitz", "44"), gv100ad("12066", "Oberspreewald-Lausitz", "44")])

	def test_a_line_of_another_record_type_is_no_kreis(self) -> None:
		self.assertEqual(geo_de.kreis_names([gv100ad("12066", "Oberspreewald-Lausitz", "44", satzart="60"), gv100ad("09189", "Traunstein", "44")]), {"09189": "Landkreis Traunstein"})

	def test_a_locality_is_a_place_name_in_a_kreis_at_the_mean_of_its_rows_points(self) -> None:
		_, _, localities, _ = geo_de.places(self.LINES, DESTATIS)
		self.assertEqual([(r["code"], r["name"], r["municipality"]) for r in localities], [
			("09189-surberg", "Surberg", "09189"), ("09189-trostberg", "Trostberg", "09189"),
			("12066-guteborn", "Guteborn", "12066"), ("12066-tettau", "Tettau", "12066"),
		])
		self.assertEqual({k: localities[3][k] for k in ("lat", "lon")}, {"lat": "51.5000", "lon": "14.0000"})

	def test_a_locality_is_keyed_by_its_name_in_ascii(self) -> None:
		for place, code in (("Müllrose", "muellrose"), ("Groß Köris", "gross-koeris"), ("Jessen (Elster)", "jessen-elster")):
			with self.subTest(place=place):
				self.assertEqual(geo_de.slug(place), code)

	def test_two_places_of_a_kreis_with_one_code_exit_naming_both(self) -> None:
		lines = [geonames_de("01945", "Müller", "BB", "12066", "Landkreis"), geonames_de("01946", "Mueller", "BB", "12066", "Landkreis")]
		with self.assertRaises(SystemExit) as raised:
			geo_de.places(lines, DESTATIS)
		self.assertIn("'Mueller' and 'Müller'", str(raised.exception))

	def test_every_place_of_a_city_state_is_the_city(self) -> None:
		lines = [
			geonames_de("22767", "Hamburg Altona-Altstadt", "HH", "02000", "Hamburg, Freie und Hansestadt"),
			geonames_de("20095", "Hamburg", "HH", "02000", "Hamburg, Freie und Hansestadt"),
			geonames_de("13403", "Reinickendorf", "BE", "11000", "Berlin"),
		]
		_, _, localities, postal_codes = geo_de.places(lines, DESTATIS)
		self.assertEqual([(r["code"], r["name"], r["population"]) for r in localities], [("02000-hamburg", "Hamburg", 1900000), ("11000-berlin", "Berlin", 3700000)])
		self.assertEqual(len(postal_codes), 3)

	def test_a_postal_code_lists_every_locality_it_holds_once(self) -> None:
		_, _, _, postal_codes = geo_de.places(self.LINES, DESTATIS)
		self.assertEqual(postal_codes, [
			{"code": "01945", "locality": "12066-guteborn"}, {"code": "01945", "locality": "12066-tettau"}, {"code": "01946", "locality": "12066-tettau"},
			{"code": "83308", "locality": "09189-trostberg"}, {"code": "83309", "locality": "09189-trostberg"}, {"code": "83362", "locality": "09189-surberg"},
		])

	def test_a_row_with_no_land_is_dropped(self) -> None:
		regions, municipalities, localities, postal_codes = geo_de.places(self.LINES, DESTATIS)
		self.assertNotIn("Jungholz", [r["name"] for r in localities])
		self.assertNotIn("87491", [r["code"] for r in postal_codes])
		self.assertEqual((len(regions), len(municipalities)), (2, 2))

	def test_a_row_with_no_accuracy_is_a_postal_code_of_a_firm_or_an_office_and_is_dropped(self) -> None:
		lines = [*self.LINES, geonames_de("01968", "Agentur für Arbeit Senftenberg", "BB", "12066", "Landkreis Oberspreewald-Lausitz", accuracy="")]
		regions, _, localities, postal_codes = geo_de.places(lines, DESTATIS)
		self.assertNotIn("Agentur für Arbeit Senftenberg", [r["name"] for r in localities])
		self.assertNotIn("01968", [r["code"] for r in postal_codes])
		self.assertEqual(regions[0]["population"], 500)

	def test_an_unknown_land_code_exits_naming_it(self) -> None:
		with self.assertRaisesRegex(SystemExit, "XX"):
			geo_de.places([geonames_de("01945", "Tettau", "XX", "12066", "Landkreis")], DESTATIS)

	def test_a_row_in_a_land_with_no_kreis_exits_naming_its_postal_code(self) -> None:
		with self.assertRaisesRegex(SystemExit, "01945 Tettau: names no Kreis"):
			geo_de.places([geonames_de("01945", "Tettau", "BB", "", "")], DESTATIS)


class Parsed(unittest.TestCase):
	def test_an_address_is_its_postnummer_postdistrikt_kommune_street_number_and_letter(self) -> None:
		self.assertEqual(geo_dk.parsed("Dalsgårdsvej 7B, Dalsgård, 8963 Auning", "7B", "0706-0287"), ("8963", "Auning", "0706", "Dalsgårdsvej", 7, "B"))

	def test_a_label_that_does_not_open_with_a_street_and_its_number_is_none(self) -> None:
		for label, number in [("74, 8660 Skanderborg", "74"), ("Vestergade 12, 8000 Aarhus C", "14"), ("Vestergade 12-14, 8000 Aarhus C", "12-14"), ("Vestergade 12", "12")]:
			with self.subTest(label=label):
				self.assertIsNone(geo_dk.parsed(label, number, "0751-0001"))



class DkTally(unittest.TestCase):
	def test_a_street_geo_refuses_counts_for_its_place_and_codes_and_for_no_street(self) -> None:
		addresses = [("8000", "Aarhus", "0751", street, 12, "") for street in ["Vestergade", "Kolonihaverne Ved Lykkesholmsvej (Nord)", "Vestergade  Syd"]]
		counted = geo_dk.tally(addresses)
		self.assertEqual(dict(counted.streets), {("Aarhus", "Vestergade", "8000"): 1})
		self.assertEqual(dict(counted.codes["Aarhus"]), {"8000": 3})


class Recased(unittest.TestCase):
	def test_a_postitoimipaikka_is_written_as_a_place_name(self) -> None:
		for posti, want in [("HELSINKI", "Helsinki"), ("HEINOLA KK", "Heinola kk"), ("ALAVUS AS", "Alavus as"), ("KOSKI TL", "Koski Tl"), ("INHAN TEHTAAT", "Inhan tehtaat"), ("ALA-HONKAJOKI", "Ala-Honkajoki"), ("KUOPPA-AHO", "Kuoppa-aho"), ("YLI-II", "Yli-Ii"), ("SAARIN-NIEMI", "Saarin-Niemi")]:
			with self.subTest(posti=posti):
				self.assertEqual(geo_fi.recased(posti, {"II"}), want)

	def test_a_swedish_abbreviation_stays_lower_case(self) -> None:
		for posti, want in [("INGÅ ST", "Ingå st"), ("SJUNDEÅ KBY", "Sjundeå kby"), ("HANGÖ NORRA", "Hangö Norra")]:
			with self.subTest(posti=posti):
				self.assertEqual(geo_fi.recased(posti, set()), want)


class HouseNumbers(unittest.TestCase):
	def baf(self, low: str, low_letter: str, high: str, high_letter: str) -> str:
		return baf(low=low, low_letter=low_letter, high=high, high_letter=high_letter)

	def test_a_range_counts_its_two_ends_with_their_letters(self) -> None:
		self.assertEqual(sorted(geo_fi.house_numbers(self.baf("2", "a", "40", ""))), [(2, "a"), (40, "")])

	def test_a_range_of_one_building_counts_it_once(self) -> None:
		self.assertEqual(geo_fi.house_numbers(self.baf("7", "", "7", "")), [(7, "")])

	def test_a_street_without_numbers_counts_none(self) -> None:
		self.assertEqual(geo_fi.house_numbers(self.baf("", "", "", "")), [])


class CleanlyWritten(unittest.TestCase):
	def test_a_badly_written_name_is_refused(self) -> None:
		for name in ["All\u201avägen", "Syre\u00b4nvägen", "Ã¤ngsvägen", "Bad\ufffdName", "All\u201evägen", "Â\u00a0Road", "Ã\u00bfRoad", "ô\u00bfRoad", "Addison Ln,", "Addison Ln;", "Village Ridge Road(Private)", "Island Avenue (Glp)", "Main St)", "(Main St", "Rönnerums bygata Rönnerums bygata", "Vägen Vägen", "", " Main St", "Main St ", "Main  St", "Main\tSt", "Main\x00St"]:
			with self.subTest(name=name):
				self.assertFalse(geo.cleanly_written(name))

	def test_an_odd_name_a_register_really_holds_is_kept(self) -> None:
		for name in ["S:t Olofsgatan", "M/S Nadias väg", "10 1/2 St NW", 'Lidosta "Rīga"', "Allévägen", "O'Brien St", "St. Mary's Rd", "Rue Saint-Honoré", "Åkerbärsvägen", "Rue de l'Église", "Bo Bo gatan", "Gamla Bo Bo", "Risvær, Årsteinøyan", "Main St, East"]:
			with self.subTest(name=name):
				self.assertTrue(geo.cleanly_written(name))


class SeStreetName(unittest.TestCase):
	def test_a_description_of_streets_is_not_a_street(self) -> None:
		self.assertFalse(geo_se.street_name("Kvartersvägar och parkeringsvägar på Lars Kaggsgatan"))

	def test_a_name_geo_refuses_is_refused(self) -> None:
		for name in ["All\u201avägen", "Syre\u00b4nvägen", "Rönnerums bygata Rönnerums bygata"]:
			with self.subTest(name=name):
				self.assertFalse(geo_se.street_name(name))

	def test_an_odd_name_is_kept(self) -> None:
		for name in ["S:t Eriks gata", "M/S Nadias väg", "Natt och Dags väg", "af Klints väg"]:
			with self.subTest(name=name):
				self.assertTrue(geo_se.street_name(name))


class NoStreetName(unittest.TestCase):
	def test_a_name_geo_refuses_is_refused(self) -> None:
		for name in ["Torget (Nord)", "Storgata  1", "All\u201avegen", "Bakkegata Bakkegata"]:
			with self.subTest(name=name):
				self.assertFalse(geo_no.street_name(name))

	def test_a_street_is_kept(self) -> None:
		for name in ["Storgata", "Kirkeveien", "Ole Bulls plass"]:
			with self.subTest(name=name):
				self.assertTrue(geo_no.street_name(name))


class UsCountyRanges(unittest.TestCase):
	def test_a_street_counts_its_address_ranges_under_each_zcta_and_that_zctas_place(self) -> None:
		ranges = [{"TLID": "1", "ZIP": "11111"}, {"TLID": "1", "ZIP": "22222"}, {"TLID": "2", "ZIP": "11112"}, {"TLID": "3", "ZIP": "99999"}]
		names = [
			{"TLID": "1", "FULLNAME": "Main St", "PAFLAG": "P"},
			{"TLID": "2", "FULLNAME": "Main St", "PAFLAG": "P"},
			{"TLID": "2", "FULLNAME": "I- 95", "PAFLAG": "P"},
			{"TLID": "1", "FULLNAME": "Old Rd", "PAFLAG": "A"},
			{"TLID": "3", "FULLNAME": "Far St", "PAFLAG": "P"},
		]
		addresses, streets = geo_us.county_ranges(ranges, names, {"11111": "A", "11112": "A", "22222": "B"})
		self.assertEqual(addresses, {"11111": 1, "22222": 1, "11112": 1})
		self.assertEqual(streets, {("A", "Main St", "11111"): 1, ("A", "Main St", "11112"): 1, ("B", "Main St", "22222"): 1})


class UsStreetName(unittest.TestCase):
	def test_a_highway_and_a_name_geo_refuses_are_not_streets(self) -> None:
		for name in ["I- 95", "Route 9", "Addison Ln,", "Village Ridge Road(Private)", "Island Avenue (Glp)"]:
			with self.subTest(name=name):
				self.assertFalse(geo_us.street_name(name))

	def test_a_fraction_and_an_apostrophe_are_kept(self) -> None:
		for name in ["10 1/2 St NW", "O'Brien St", "Main Street"]:
			with self.subTest(name=name):
				self.assertTrue(geo_us.street_name(name))


class FiStreetName(unittest.TestCase):
	def test_a_name_that_is_not_a_street_is_refused(self) -> None:
		for name in ["Valtatie 23", "41520", "Mustalampi, Lammassaari", "Haapasaari (Vuosaari)", "Makkarasaari/Lapinsaari", "Poste restante", "Busö Busö", ""]:
			with self.subTest(name=name):
				self.assertFalse(geo_fi.street_name(name))

	def test_a_street_may_hold_a_dot_a_colon_and_an_apostrophe(self) -> None:
		for name in ["J.A. Palménin tie", "VPK:n kuja", "Uudenmaantie"]:
			with self.subTest(name=name):
				self.assertTrue(geo_fi.street_name(name))


class Capitalised(unittest.TestCase):
	def test_a_name_opens_in_upper_case_and_keeps_the_rest_as_posti_writes_it(self) -> None:
		for posti, want in [("kuivalahdentie", "Kuivalahdentie"), ("asema-aukio", "Asema-aukio"), ("grevinnans väg", "Grevinnans väg"), ("äkäslompolontie", "Äkäslompolontie"), ("VPK:n kuja", "VPK:n kuja"), ("", "")]:
			with self.subTest(posti=posti):
				self.assertEqual(geo_fi.capitalised(posti), want)


class NormalCodes(unittest.TestCase):
	def test_only_a_normal_postinumero_is_kept_under_its_postitoimipaikka_as_a_place_name(self) -> None:
		lines = [pcf("04400", "JÄRVENPÄÄ", "1"), pcf("04401", "JÄRVENPÄÄ", "2"), pcf("91101", "YLI-II", "1")]
		self.assertEqual(geo_fi.normal_codes(lines, {"139": {"name": "Ii", "region": "17"}}), {"04400": "Järvenpää", "91101": "Yli-Ii"})


class SwedishPlaces(unittest.TestCase):
	KUNNAT: ClassVar[dict[str, dict[str, str]]] = {"139": {"name": "Ii", "swedish-name": "Ijo", "region": "17"}}

	def places(self, lines: list[str]) -> dict[str, str]:
		return dict(geo_fi.swedish_places(lines, geo_fi.normal_codes(lines, self.KUNNAT), self.KUNNAT))

	def test_a_postitoimipaikka_takes_the_swedish_name_posti_gives_it_written_as_a_place_name(self) -> None:
		lines = [pcf("00100", "HELSINKI", "1", "HELSINGFORS"), pcf("91101", "YLI-II", "1", "YLI-II"), pcf("10600", "INKOO AS", "1", "INGÅ ST")]
		self.assertEqual(self.places(lines), {"Helsinki": "Helsingfors", "Yli-Ii": "Yli-Ii", "Inkoo as": "Ingå st"})

	def test_a_postitoimipaikka_without_a_swedish_name_keeps_its_finnish_one(self) -> None:
		self.assertEqual(self.places([pcf("04400", "JÄRVENPÄÄ", "1")]), {"Järvenpää": "Järvenpää"})

	def test_a_postinumero_that_is_not_normal_names_nothing(self) -> None:
		self.assertEqual(self.places([pcf("00101", "HELSINKI", "2", "HELSINGFORS")]), {})

	def test_the_swedish_name_most_postinumerot_give_wins(self) -> None:
		lines = [pcf("00100", "HELSINKI", "1", "HELSINGFORS"), pcf("00101", "HELSINKI", "1", "HELSINGFORS"), pcf("00102", "HELSINKI", "1", "HELSINKI")]
		self.assertEqual(self.places(lines), {"Helsinki": "Helsingfors"})


class Mainland(unittest.TestCase):
	def test_aland_and_its_kunnat_are_left_out(self) -> None:
		regions, municipalities = geo_fi.mainland({"01": "Uusimaa", "21": "Ahvenanmaa"}, {"186": {"name": "Järvenpää", "swedish-name": "Träskända", "region": "01"}, "478": {"name": "Maarianhamina", "swedish-name": "Mariehamn", "region": "21"}}, {"MK01": 1700, "MK21": 30, "KU186": 46, "KU478": 11})
		self.assertEqual(regions, {"01": {"code": "01", "name": "Uusimaa", "population": 1700, "timezone": "Europe/Helsinki"}})
		self.assertEqual(municipalities, {"186": {"code": "186", "name": "Järvenpää", "swedish-name": "Träskända", "region": "01", "population": 46}})


class Tally(unittest.TestCase):
	CODES: ClassVar[dict[str, str]] = {"04400": "Järvenpää", "99800": "Inari"}

	def test_a_range_without_a_swedish_name_counts_none(self) -> None:
		lines = [baf("04400", "Laurilantie"), baf("04400", "Laurilantie"), baf("04400", "Laurilantie", "Laurilavägen")]
		streets, swedish, *_ = geo_fi.tally(lines, self.CODES)
		self.assertEqual(streets, {("Järvenpää", "Laurilantie", "04400"): 3})
		self.assertEqual(swedish[("Järvenpää", "Laurilantie")], {"Laurilavägen": 1})

	def test_a_highway_an_island_and_a_range_under_no_normal_postinumero_count_nowhere(self) -> None:
		lines = [baf("04400", "Valtatie 23"), baf("04400", "Makkarasaari/Lapinsaari"), baf("04401", "Laurilantie", "Laurilavägen", "1", "", "9", "")]
		self.assertEqual(geo_fi.tally(lines, self.CODES), ({}, {}, {}, {}, {}))

	def test_a_swedish_name_that_is_badly_written_counts_none(self) -> None:
		streets, swedish, *_ = geo_fi.tally([baf("04400", "Hietalahden puistokuja", "Sandviksalle\u00b4n")], self.CODES)
		self.assertEqual(streets, {("Järvenpää", "Hietalahden puistokuja", "04400"): 1})
		self.assertEqual(swedish[("Järvenpää", "Hietalahden puistokuja")], {})

	def test_a_street_opens_in_upper_case_in_finnish_and_in_swedish(self) -> None:
		lines = [baf("99800", "kuivalahdentie"), baf("99800", "Kuivalahdentie"), baf("04400", "Kreivittären tie", "grevinnans väg")]
		streets, swedish, *_ = geo_fi.tally(lines, self.CODES)
		self.assertEqual(streets, {("Inari", "Kuivalahdentie", "99800"): 2, ("Järvenpää", "Kreivittären tie", "04400"): 1})
		self.assertEqual(swedish[("Järvenpää", "Kreivittären tie")], {"Grevinnans väg": 1})

	def test_a_range_counts_its_kunta_its_postinumero_and_the_house_numbers_at_its_ends(self) -> None:
		lines = [baf("04400", "Laurilantie", "", "2", "a", "40", "", "186"), baf("04400", "Sibeliuksenkatu", "", "12000", "", "", "", "186")]
		_, _, in_municipality, postal_codes, numbers = geo_fi.tally(lines, self.CODES)
		self.assertEqual(in_municipality, {("Järvenpää", "186"): 2})
		self.assertEqual(postal_codes, {"Järvenpää": {"04400"}})
		self.assertEqual(numbers, {(0, True): 1, (1, False): 1})


class SwedishName(unittest.TestCase):
	def test_it_is_the_swedish_name_posti_gives_most_often(self) -> None:
		self.assertEqual(geo_fi.swedish_name(collections.Counter({"Storängsväg": 1, "Storängsvägen": 2}), "Isonniityntie"), "Storängsvägen")

	def test_the_first_in_the_alphabet_wins_a_tie(self) -> None:
		self.assertEqual(geo_fi.swedish_name(collections.Counter({"Storängsvägen": 1, "Storängsväg": 1}), "Isonniityntie"), "Storängsväg")

	def test_it_is_the_finnish_name_where_no_range_gives_a_swedish_one(self) -> None:
		self.assertEqual(geo_fi.swedish_name(collections.Counter(), "Laurilantie"), "Laurilantie")


class Localities(unittest.TestCase):
	def test_a_locality_holds_its_postinumerot_with_residents_and_sums_them(self) -> None:
		points = {"00100": {"lat": 60.0, "lon": 25.0}, "00101": {"lat": 62.0, "lon": 27.0}, "00102": {"lat": 61.0, "lon": 26.0}}
		codes_of = {"Helsinki": {"00100", "00101", "00102"}, "Tyhjälä": {"99990"}, "Pisteetön": {"99991"}}
		places, postal_codes = geo_fi.localities(codes_of, {"00100": 10, "00102": 5, "99991": 7}, {"Helsinki": "091", "Tyhjälä": "148", "Pisteetön": "148"}, points, {"Helsinki": "Helsingfors"})
		self.assertEqual(places, {"Helsinki": {"name": "Helsinki", "swedish-name": "Helsingfors", "municipality": "091", "population": 15, "lat": "60.5000", "lon": "25.5000"}})
		self.assertEqual(postal_codes, {"Helsinki": {"00100": 10, "00102": 5}})


class Populations(unittest.TestCase):
	def test_a_counted_locality_keeps_its_count(self) -> None:
		self.assertEqual(geo.populations({"A": 10}, {"A": "01"}, {"A": 70}, {"01": 500}), {"A": 70})

	def test_the_rest_of_a_municipalitys_people_is_shared_out_by_addresses_over_its_other_localities(self) -> None:
		addresses, municipality_of = {"A": 10, "B": 30, "C": 10, "D": 5}, {"A": "01", "B": "01", "C": "01", "D": "02"}
		self.assertEqual(geo.populations(addresses, municipality_of, {"A": 100, "D": 9}, {"01": 500, "02": 9}), {"A": 100, "B": 300, "C": 100, "D": 9})

	def test_a_counted_locality_with_no_address_still_takes_its_people_from_the_rest(self) -> None:
		self.assertEqual(geo.populations({"B": 4}, {"A": "01", "B": "01"}, {"A": 100}, {"01": 150}), {"B": 50})

	def test_addresses_outside_every_locality_take_their_share(self) -> None:
		self.assertEqual(geo.populations({"B": 10}, {"B": "01"}, {}, {"01": 400}, {"01": 30}), {"B": 100})

	def test_a_locality_holds_at_least_one_person(self) -> None:
		self.assertEqual(geo.populations({"A": 3, "B": 3}, {"A": "01", "B": "01"}, {"A": 0}, {"01": 0}), {"A": 1, "B": 1})

	def test_counted_localities_that_outnumber_their_municipality_leave_no_one_to_share(self) -> None:
		self.assertEqual(geo.populations({"B": 3}, {"A": "01", "B": "01"}, {"A": 90}, {"01": 80}), {"B": 1})


class WriteByCode(unittest.TestCase):
	def test_each_table_but_a_postal_code_and_a_street_weighs_by_population_and_a_locality_with_no_street_is_dropped_with_its_parents(self) -> None:
		regions = {"1": {"code": "1", "name": "Nord", "population": 9, "timezone": "Europe/Riga"}, "2": {"code": "2", "name": "Syd", "population": 4, "timezone": "Europe/Riga"}}
		municipalities = {"01": {"code": "01", "name": "By", "region": "1", "population": 9}, "02": {"code": "02", "name": "Land", "region": "2", "population": 4}}
		localities = {
			"A": {"code": "A", "name": "Alby", "municipality": "01", "population": 9, "lat": "3", "lon": "4"},
			"B": {"code": "B", "name": "Borg", "municipality": "02", "population": 4, "lat": "1", "lon": "2"},
		}
		streets = {"A": [{"name": "Gade", "locality": "A", "postal-code": "1000", "addresses": 6}]}
		with tempfile.TemporaryDirectory() as d:
			out = Path(d)
			geo.write_by_code(out, regions, municipalities, localities, {("A", "2000"): 2, ("A", "1000"): 7, ("B", "3000"): 4}, streets)
			tables = {t: (out / f"{t}.tsv").read_text(encoding="utf-8") for t in ("region", "municipality", "locality", "postal-code", "street")}
		self.assertEqual(tables, {
			"region": "code\tname\tpopulation\ttimezone\n1\tNord\t9\tEurope/Riga\n",
			"municipality": "code\tname\tregion\tpopulation\n01\tBy\t1\t9\n",
			"locality": "code\tname\tmunicipality\tpopulation\tlat\tlon\nA\tAlby\t01\t9\t3\t4\n",
			"postal-code": "code\tlocality\taddresses\n1000\tA\t7\n2000\tA\t2\n",
			"street": "name\tlocality\tpostal-code\taddresses\nGade\tA\t1000\t6\n",
		})

	def test_a_postal_code_two_localities_share_lists_them_in_their_codes_order(self) -> None:
		regions = {"1": {"code": "1", "name": "Nord", "population": 9, "timezone": "Europe/Riga"}}
		municipalities = {"01": {"code": "01", "name": "By", "region": "1", "population": 9}}
		localities = {c: {"code": c, "name": c, "municipality": "01", "population": n, "lat": "1", "lon": "2"} for c, n in (("C", 4), ("A", 5))}
		streets = {c: [{"name": "Gade", "locality": c, "postal-code": "1000", "addresses": 1}] for c in ("A", "C")}
		with tempfile.TemporaryDirectory() as d:
			geo.write_by_code(Path(d), regions, municipalities, localities, {("C", "1000"): 4, ("A", "1000"): 5}, streets)
			self.assertEqual((Path(d) / "postal-code.tsv").read_text(encoding="utf-8"), "code\tlocality\taddresses\n1000\tA\t5\n1000\tC\t4\n")

	def test_the_locality_table_has_no_point_where_no_locality_has_one(self) -> None:
		regions = {"1": {"code": "1", "name": "Nord", "population": 9, "timezone": "Europe/Vilnius"}}
		municipalities = {"01": {"code": "01", "name": "By", "region": "1", "population": 9}}
		localities = {"A": {"code": "A", "name": "Alby", "municipality": "01", "population": 9}}
		with tempfile.TemporaryDirectory() as d:
			geo.write_by_code(Path(d), regions, municipalities, localities, {("A", "1000"): 9}, {"A": [{"name": "Gade", "locality": "A", "postal-code": "1000", "addresses": 6}]})
			got = (Path(d) / "locality.tsv").read_text(encoding="utf-8")
		self.assertEqual(got, "code\tname\tmunicipality\tpopulation\nA\tAlby\t01\t9\n")


class Counts(unittest.TestCase):
	def test_an_address_counts_n_for_its_locality_and_postal_code_and_a_street_with_a_number_counts_n_for_the_street(self) -> None:
		counts = geo.Counts()
		counts.count("A", "1000", 3, "Gade", (12, False))
		self.assertEqual((counts.addresses, counts.postal_codes, counts.streets, counts.numbers), ({"A": 3}, {("A", "1000"): 3}, {("A", "Gade", "1000"): 3}, {(1, False): 1}))

	def test_an_address_with_no_street_or_no_number_counts_for_no_street_and_no_house_number(self) -> None:
		counts = geo.Counts()
		counts.count("A", "1000", 1, None, (12, False))
		counts.count("A", "1000", 1, "Gade", None)
		self.assertEqual((counts.addresses["A"], dict(counts.streets), dict(counts.numbers)), (2, {}, {}))


class SumPeople(unittest.TestCase):
	def test_a_municipality_takes_its_people_and_a_region_sums_its_municipalities(self) -> None:
		regions = {"1": {"code": "1"}, "2": {"code": "2"}}
		municipalities = {"01": {"region": "1"}, "02": {"region": "1"}, "03": {"region": "2"}}
		geo.sum_people(regions, municipalities, {"01": 5, "02": 7, "03": 2})
		self.assertEqual(([m["population"] for m in municipalities.values()], [r["population"] for r in regions.values()]), ([5, 7, 2], [12, 2]))

	def test_a_region_with_no_municipality_has_no_people(self) -> None:
		regions = {"1": {"code": "1"}}
		geo.sum_people(regions, {}, {})
		self.assertEqual(regions["1"]["population"], 0)


class WriteCounted(unittest.TestCase):
	def written(self, args: argparse.Namespace, **address: str) -> dict[str, str]:
		regions = {"1": {"code": "1", "name": "Nord", "population": 9, "timezone": "Europe/Riga"}}
		municipalities = {"01": {"code": "01", "name": "By", "region": "1", "population": 9}}
		localities: dict[str, geo.Row] = {"A": {"code": "A", "name": "Alby", "municipality": "01", "population": 9}, "B": {"code": "B", "name": "Borg", "municipality": "01"}}
		counts = geo.Counts()
		for street, code, n in (("Gade", "1001", 1), ("Gade", "1000", 2), ("Vej", "1000", 1), ("Allé", "1000", 1)):
			counts.count("A", code, n, street, (12, True))
		counts.count("B", "2000", 1, "Vej", (3, False))
		with tempfile.TemporaryDirectory() as d:
			geo.write_counted(Path(d), args, regions, municipalities, localities, counts, **address)
			return {t: (Path(d) / t).read_text(encoding="utf-8") for t in ("locality.tsv", "street.tsv", "address.json")}

	def test_it_writes_the_localities_with_a_population_and_the_streets_street_share_keeps(self) -> None:
		written = self.written(argparse.Namespace(street_share=0.5, min_streets=1))
		self.assertEqual(written["locality.tsv"], "code\tname\tmunicipality\tpopulation\nA\tAlby\t01\t9\n")
		self.assertEqual(written["street.tsv"], "name\tlocality\tpostal-code\taddresses\nGade\tA\t1000\t2\nGade\tA\t1001\t1\nAllé\tA\t1000\t1\n")

	def test_it_keeps_at_least_min_streets_streets(self) -> None:
		written = self.written(argparse.Namespace(street_share=0.1, min_streets=3))
		self.assertEqual(written["street.tsv"].count("\n"), 5)

	def test_the_address_weighs_its_house_numbers_by_the_counted_ones_and_prints_the_layout_and_letter_given(self) -> None:
		address = self.written(argparse.Namespace(street_share=1.0, min_streets=1), letter="{lower(1)}", layout="{street}")["address.json"]
		self.assertIn('"format": "{street}"', address)
		self.assertIn('{ "format": "{int(10,99)}{lower(1)}", "weight": 4 }', address)
		self.assertIn('"postal-code": "{l.street.postal-code}"', address)
		self.assertIn('{ "format": "{int(1,9)}", "weight": 1 }', address)


if __name__ == "__main__":
	unittest.main()
