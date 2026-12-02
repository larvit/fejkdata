import collections
import unittest
from typing import ClassVar

from geo_test import script

geo_fi = script("geo-fi")


def baf(code: str = "", street: str = "", swedish: str = "", low: str = "", low_letter: str = "", high: str = "", high_letter: str = "", kunta: str = "091") -> str:
	"""A line of Posti's BAF, each field at the position Posti's record description gives."""
	return " " * 13 + f"{code:5}" + " " * 84 + f"{street:30}{swedish:30}" + " " * 25 + f"{low:>5}{low_letter:1}" + " " * 7 + f"{high:>5}{high_letter:1}" + " " * 7 + kunta


def pcf(code: str, town: str, kind: str, swedish: str = "") -> str:
	"""A line of Posti's PCF, each field at the position Posti's record description gives."""
	return " " * 13 + f"{code:5}{town:30}{swedish:30}" + " " * 32 + kind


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
