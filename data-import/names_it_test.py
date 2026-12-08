import unittest

import recalled_names
from geo_test import script

names_it = script("names-it")


class Lasts(unittest.TestCase):
	def test_a_last_name_has_one_row_with_no_sex(self) -> None:
		rows = {str(r["name"]): r for r in names_it.lasts()}
		self.assertEqual(rows["Rossi"], {"name": "Rossi", "count": 100000})
		self.assertEqual(rows["Russo"]["count"], 70711)
		self.assertNotIn("sex", rows["Rossi"])


class Firsts(unittest.TestCase):
	def test_a_first_name_has_the_sex_of_its_list(self) -> None:
		rows = {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in recalled_names.firsts(names_it.GIRLS_RECALLED, names_it.BOYS_RECALLED, names_it.TOP)}
		self.assertEqual(rows[("Maria", "f")], 100000)
		self.assertEqual(rows[("Giuseppe", "m")], 100000)
		self.assertNotIn(("Giuseppe", "f"), rows)
		self.assertNotIn(("Andrea", "f"), rows)


if __name__ == "__main__":
	unittest.main()
