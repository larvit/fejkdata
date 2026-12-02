import tempfile
import unittest
from pathlib import Path

from geo_test import script
from xlsx_test import book

names_be = script("names-be")

FIRST_HEADER = {"A": "CD_REFNIS", "B": "tx_descr_nl", "C": "tx_descr_fr", "D": "TX_FST_NAME", "E": "MS_FREQUENCY"}
LAST_HEADER = {"A": "Belgium", "C": "#", "D": "Flemish Region", "F": "#", "G": "Walloon Region", "I": "#", "J": "Brussels-Capital Region", "L": "#"}


def first(code: str, name: str, count: int) -> dict[str, str]:
	return {"A": code, "B": "Town", "C": "Ville", "D": name, "E": str(count)}


def firsts(men: list[dict[str, str]], women: list[dict[str, str]]) -> list[tuple[str, str, int]]:
	with tempfile.TemporaryDirectory() as cache:
		Path(cache, "statbel-first-names-men.xlsx").write_bytes(book([FIRST_HEADER, *men]))
		Path(cache, "statbel-first-names-women.xlsx").write_bytes(book([FIRST_HEADER, *women]))
		return [(str(r["name"]), str(r["sex"]), int(str(r["count"]))) for r in names_be.firsts(cache)]


def lasts(rows: list[dict[str, str]], header: dict[str, str] = LAST_HEADER) -> list[tuple[str, int]]:
	with tempfile.TemporaryDirectory() as cache:
		Path(cache, "statbel-family-names.xlsx").write_bytes(book([header, *rows], "top10000_2026"))
		return [(str(r["name"]), int(str(r["count"]))) for r in names_be.lasts(cache)]


class Firsts(unittest.TestCase):
	def test_a_name_and_sex_weigh_the_sum_of_the_flemish_municipalities(self) -> None:
		men = [first("11001", "Marc", 110), first("24062", "Marc", 5), first("31005", "Marc", 7), first("44021", "Marc", 3), first("71022", "Marc", 11), first("23002", "Marc", 13)]
		women = [first("11001", "Marc", 9)]
		self.assertEqual(firsts(men, women), [("Marc", "f", 9), ("Marc", "m", 149)])

	def test_a_municipality_of_brussels_or_wallonia_adds_nothing(self) -> None:
		men = [first("21004", "Jouma", 40), first("25031", "Jouma", 40), first("51004", "Jouma", 40), first("62063", "Jouma", 40), first("83013", "Jouma", 40), first("92094", "Jouma", 40), first("11001", "Jan", 2)]
		self.assertEqual(firsts(men, [first("11001", "Anna", 1)]), [("Anna", "f", 1), ("Jan", "m", 2)])

	def test_a_name_that_the_name_pattern_refuses_is_dropped_and_a_hyphenated_one_stays(self) -> None:
		men = [first("11001", "Jan-Pieter", 3), first("11001", "B3rt", 3), first("11001", "Ax'l", 3)]
		self.assertEqual(firsts(men, [first("11001", "Anna", 1)]), [("Anna", "f", 1), ("Jan-Pieter", "m", 3)])

	def test_a_name_loses_the_spaces_around_it_and_writes_a_curly_apostrophe_straight(self) -> None:
		men = [first("11001", " Jan ", 3), first("11001", "D\u2019Haen", 2)]
		self.assertEqual(firsts(men, [first("11001", "Anna", 1)]), [("Anna", "f", 1), ("D'Haen", "m", 2), ("Jan", "m", 3)])

	def test_other_columns_stop_the_script(self) -> None:
		with tempfile.TemporaryDirectory() as cache:
			Path(cache, "statbel-first-names-men.xlsx").write_bytes(book([{"A": "a", "B": "b"}]))
			Path(cache, "statbel-first-names-women.xlsx").write_bytes(book([FIRST_HEADER]))
			with self.assertRaises(SystemExit):
				names_be.firsts(cache)


class Lasts(unittest.TestCase):
	def test_a_last_name_weighs_the_count_of_the_flemish_column_whatever_the_other_columns_hold(self) -> None:
		rows = [
			{"A": "1", "B": "Peeters", "C": "30169", "D": "1", "E": "Peeters", "F": "26979", "G": "1", "H": "Dubois", "I": "8940", "J": "1", "K": "Diallo", "L": "5607"},
			{"A": "2", "B": "Dubois", "C": "11265", "D": "2", "E": "Dubois", "F": "2325"},
			{"D": "3", "E": "Zahir", "F": "105"},
			{"G": "2", "H": "Lambert", "I": "8152"},
		]
		self.assertEqual(lasts(rows), [("Dubois", 2325), ("Peeters", 26979), ("Zahir", 105)])

	def test_a_name_not_in_letters_is_dropped_and_a_name_with_a_space_stays(self) -> None:
		rows = [{"D": "1", "E": "De Smet", "F": "11771"}, {"D": "2", "E": "X1", "F": "5"}]
		self.assertEqual(lasts(rows), [("De Smet", 11771)])

	def test_a_name_loses_the_spaces_around_it_and_writes_a_curly_apostrophe_straight(self) -> None:
		rows = [{"D": "1", "E": " De Smet ", "F": "5"}, {"D": "2", "E": "D\u2019Hondt", "F": "4"}]
		self.assertEqual(lasts(rows), [("D'Hondt", 4), ("De Smet", 5)])

	def test_other_columns_stop_the_script(self) -> None:
		with self.assertRaises(SystemExit):
			lasts([{"D": "1", "E": "Peeters", "F": "5"}], {"A": "Belgium", "D": "Walloon Region"})


if __name__ == "__main__":
	unittest.main()
