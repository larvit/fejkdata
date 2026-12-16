import unittest

from geo_test import script

names_pt = script("names-pt")

HEADER = '﻿"ID","Ano","NOME","TOTAL"\n'


def register(*rows: tuple[int, str, int]) -> bytes:
	return (HEADER + "".join(f'"{i}","{year}","{name}","{n}"\n' for i, (year, name, n) in enumerate(rows, start=1))).encode()


class Published(unittest.TestCase):
	def test_a_names_count_is_the_sum_of_its_years(self) -> None:
		body = register((2017, "Maria", 5), (2018, "Maria", 7), (2017, "Leonor", 3))
		self.assertEqual(names_pt.published(body), [("Maria", 12), ("Leonor", 3)])

	def test_a_name_of_two_words_is_one_name(self) -> None:
		self.assertEqual(names_pt.published(register((2017, "Maria João", 5))), [("Maria João", 5)])

	def test_a_name_listed_twice_for_one_year_stops_the_import(self) -> None:
		with self.assertRaises(SystemExit) as stop:
			names_pt.published(register((2017, "Maria", 5), (2017, "Maria", 7)))
		self.assertIn("Maria", str(stop.exception))

	def test_a_name_that_is_not_letters_stops_the_import(self) -> None:
		with self.assertRaises(SystemExit) as stop:
			names_pt.published(register((2017, "M4ria", 5)))
		self.assertIn("M4ria", str(stop.exception))

	def test_other_columns_stop_the_import(self) -> None:
		with self.assertRaises(SystemExit) as stop:
			names_pt.published(b'"Ano","NOME"\n"2017","Maria"\n')
		self.assertIn("TOTAL", str(stop.exception))


if __name__ == "__main__":
	unittest.main()
