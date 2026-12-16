import unittest

from geo_test import script

names_pl = script("names-pl")


class Cased(unittest.TestCase):
	def test_a_name_in_capitals_takes_a_capital_at_each_part_and_after_an_o_or_d_apostrophe(self) -> None:
		for register, want in {"NOWAK": "Nowak", "ŁĘCKA": "Łęcka", "ZMUDA TRZEBIATOWSKI": "Zmuda Trzebiatowski", "NOWAK-KOWALSKA": "Nowak-Kowalska", "O'NEILL": "O'Neill", "D’ANGELO": "D'Angelo", "MAR'YANA": "Mar'yana"}.items():
			with self.subTest(register):
				self.assertEqual(names_pl.cased(register), want)


class Counted(unittest.TestCase):
	def test_the_header_a_placeholder_a_non_name_and_a_name_below_the_floor_go(self) -> None:
		rows = [["IMIĘ_PIERWSZE", "PŁEĆ", "LICZBA_WYSTĄPIEŃ"], ["ANNA", "KOBIETA", "12"], ["BRAK DANYCH", "KOBIETA", "1001"], ["BRAK IMIENIA", "KOBIETA", "30"], ["BRAK", "KOBIETA", "13"], ["I KADEK", "MĘŻCZYZNA", "84"], ["DAN", "KOBIETA", "4"]]
		self.assertEqual(names_pl.counted(rows, 5, names_pl.NO_FIRST_NAME), [("Anna", 12)])

	def test_the_commonest_come_first_and_a_last_name_spelled_like_a_placeholder_stays(self) -> None:
		rows = [["Nazwisko aktualne", "Liczba"], ["BRAK", "243"], ["NOWAK", "98387"]]
		self.assertEqual(names_pl.counted(rows, 100), [("Nowak", 98387), ("Brak", 243)])
