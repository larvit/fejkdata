import unittest

import recalled_names
from geo_test import script

names_gr = script("names-gr")


class Lasts(unittest.TestCase):
	def rows(self) -> dict[tuple[str, str], int]:
		return {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in names_gr.lasts()}

	def test_a_name_in_the_genitive_is_the_same_under_both_sexes(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("Βασιλείου", "m")], 57735)
		self.assertEqual(rows[("Βασιλείου", "f")], 57735)

	def test_a_name_in_opoulos_takes_the_genitive_for_a_woman(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("Παπαδόπουλος", "m")], 100000)
		self.assertEqual(rows[("Παπαδοπούλου", "f")], 100000)
		self.assertNotIn(("Παπαδόπουλος", "f"), rows)
		self.assertNotIn(("Παπαδοπούλου", "m"), rows)

	def test_a_name_in_s_takes_the_form_of_its_ending_for_a_woman(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("Παππάς", "m")], rows[("Παππά", "f")])
		self.assertEqual(rows[("Βλάχος", "m")], rows[("Βλάχου", "f")])
		self.assertNotIn(("Παππάς", "f"), rows)


class Firsts(unittest.TestCase):
	def test_a_first_name_has_the_sex_of_its_list(self) -> None:
		rows = {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in recalled_names.firsts(names_gr.GIRLS_RECALLED, names_gr.BOYS_RECALLED, names_gr.TOP)}
		self.assertEqual(rows[("Μαρία", "f")], 100000)
		self.assertEqual(rows[("Γεώργιος", "m")], 100000)
		self.assertNotIn(("Γεώργιος", "f"), rows)


if __name__ == "__main__":
	unittest.main()
