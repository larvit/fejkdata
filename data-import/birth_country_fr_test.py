import unittest

from geo_test import script

birth_country_fr = script("birth-country-fr")

HEADER = "COG,ACTUAL,LIBCOG,CODEISO2\n"


class Countries(unittest.TestCase):
	def test_each_country_abroad_keeps_its_last_three_digits_and_name_in_code_order(self) -> None:
		rows = birth_country_fr.countries(HEADER + "99104,1,Suède,SE\n99101,1,Danemark,DK\n99430,1,Groenland,GL\n")
		self.assertEqual(rows, [{"code": "101", "name": "Danemark"}, {"code": "104", "name": "Suède"}, {"code": "430", "name": "Groenland"}])

	def test_france_is_left_out(self) -> None:
		self.assertEqual(birth_country_fr.countries(HEADER + "99100,1,France,FR\n99104,1,Suède,SE\n"), [{"code": "104", "name": "Suède"}])

	def test_a_code_not_five_digits_opening_99_stops_the_import(self) -> None:
		for code in ["98104", "9910", "991044", "99A04"]:
			with self.subTest(code=code), self.assertRaises(SystemExit):
				birth_country_fr.countries(HEADER + f"{code},1,Suède,SE\n")

	def test_a_code_listed_twice_stops_the_import_naming_it(self) -> None:
		with self.assertRaises(SystemExit) as stop:
			birth_country_fr.countries(HEADER + "99104,1,Suède,SE\n99104,2,Suède,SE\n")
		self.assertIn("99104", str(stop.exception.code))

	def test_a_file_without_the_code_or_name_column_stops_the_import_with_a_message(self) -> None:
		for text in ["<!DOCTYPE html>\n<html><body>Erreur</body></html>\n", "COG,ACTUAL\n99104,1\n", ""]:
			with self.subTest(text=text), self.assertRaises(SystemExit) as stop:
				birth_country_fr.countries(text)
			self.assertIsInstance(stop.exception.code, str)


if __name__ == "__main__":
	unittest.main()
