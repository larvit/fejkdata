import unittest

import recalled_names
from geo_test import script

names_hr = script("names-hr")


class Lasts(unittest.TestCase):
	def test_a_last_name_has_one_row_with_no_sex(self) -> None:
		rows = {str(r["name"]): r for r in names_hr.lasts()}
		self.assertEqual(rows["Horvat"], {"name": "Horvat", "count": 100000})
		self.assertEqual(rows["Kovačević"]["count"], 70711)
		self.assertNotIn("sex", rows["Horvat"])


class Firsts(unittest.TestCase):
	def test_a_first_name_has_the_sex_of_its_list(self) -> None:
		rows = {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in recalled_names.firsts(names_hr.GIRLS_RECALLED, names_hr.BOYS_RECALLED, names_hr.TOP)}
		self.assertEqual(rows[("Marija", "f")], 100000)
		self.assertEqual(rows[("Ivan", "m")], 100000)
		self.assertNotIn(("Ivan", "f"), rows)


if __name__ == "__main__":
	unittest.main()
