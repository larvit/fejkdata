import unittest

from geo_test import script

names_mt = script("names-mt")


class Lasts(unittest.TestCase):
	def test_a_last_name_has_one_row_with_no_sex(self) -> None:
		rows = {str(r["name"]): r for r in names_mt.lasts()}
		self.assertEqual(rows["Borg"], {"name": "Borg", "count": 100000})
		self.assertEqual(rows["Camilleri"]["count"], 70711)
		self.assertNotIn("sex", rows["Borg"])


class Firsts(unittest.TestCase):
	def test_a_first_name_has_the_sex_of_its_list(self) -> None:
		rows = {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in names_mt.firsts()}
		self.assertEqual(rows[("Maria", "f")], 100000)
		self.assertEqual(rows[("Joseph", "m")], 100000)
		self.assertNotIn(("Joseph", "f"), rows)

	def test_a_name_with_a_maltese_letter_is_kept(self) -> None:
		rows = {(str(r["name"]), str(r["sex"])) for r in names_mt.firsts()}
		self.assertIn(("Ġorġina", "f"), rows)
		self.assertIn(("Ġwann", "m"), rows)


if __name__ == "__main__":
	unittest.main()
