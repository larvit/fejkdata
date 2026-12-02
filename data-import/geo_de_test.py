import unittest
from typing import Any, ClassVar

import geo
from geo_test import script

geo_de = script("geo-de")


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
