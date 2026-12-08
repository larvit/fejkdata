import unittest

import recalled_names
from geo_test import script

names_cz = script("names-cz")


class Lasts(unittest.TestCase):
	def rows(self) -> dict[tuple[str, str], int]:
		return {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in names_cz.lasts()}

	def test_a_woman_bears_the_feminine_form_at_the_weight_of_the_masculine_one(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("Novák", "m")], 100000)
		self.assertEqual(rows[("Nováková", "f")], 100000)
		self.assertEqual(rows[("Svoboda", "m")], rows[("Svobodová", "f")])
		self.assertEqual(rows[("Novotný", "m")], rows[("Novotná", "f")])
		self.assertNotIn(("Novák", "f"), rows)
		self.assertNotIn(("Nováková", "m"), rows)

	def test_a_name_in_i_is_the_same_under_both_sexes(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("Krejčí", "m")], rows[("Krejčí", "f")])


class Feminine(unittest.TestCase):
	def test_the_endings_change_as_czech_writes_them(self) -> None:
		self.assertEqual(
			[names_cz.feminine(n) for n in ("Novák", "Svoboda", "Novotný", "Krejčí", "Marek", "Procházka", "Němec")],
			["Nováková", "Svobodová", "Novotná", "Krejčí", "Marková", "Procházková", "Němcová"],
		)

	def test_a_name_in_nek_softens_its_n_for_a_woman(self) -> None:
		self.assertEqual([names_cz.feminine(n) for n in ("Vaněk", "Staněk")], ["Vaňková", "Staňková"])

	def test_a_name_whose_feminine_form_is_not_known_stops_the_import(self) -> None:
		for name in ("Havel", "Kolec", "Hugo", "Benne", "Měděk", "Janů", "Lány"):
			with self.subTest(name), self.assertRaises(SystemExit):
				names_cz.feminine(name)


class Firsts(unittest.TestCase):
	def test_a_first_name_has_the_sex_of_its_list(self) -> None:
		rows = {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in recalled_names.firsts(names_cz.GIRLS_RECALLED, names_cz.BOYS_RECALLED, names_cz.TOP)}
		self.assertEqual(rows[("Marie", "f")], 100000)
		self.assertEqual(rows[("Jiří", "m")], 100000)
		self.assertNotIn(("Jiří", "f"), rows)


if __name__ == "__main__":
	unittest.main()
