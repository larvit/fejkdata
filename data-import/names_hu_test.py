import unittest

from geo_test import script

names_hu = script("names-hu")


class Published(unittest.TestCase):
	def test_a_name_keeps_the_count_the_infographic_gives_it_in_the_order_of_its_rank(self) -> None:
		self.assertEqual(names_hu.published("Dominik 1267\nOlivér 984\n", "boys"), [("Dominik", 1267), ("Olivér", 984)])

	def test_a_ligature_of_the_pdf_is_written_as_its_letters(self) -> None:
		self.assertEqual(names_hu.published("Szoﬁa 453\n", "girls"), [("Szofia", 453)])

	def test_a_count_above_the_one_before_it_exits(self) -> None:
		with self.assertRaises(SystemExit):
			names_hu.published("Dominik 1267\nOlivér 1268\n", "boys")

	def test_a_name_with_no_count_exits(self) -> None:
		with self.assertRaises(SystemExit):
			names_hu.published("Dominik 1267\nOlivér\n", "boys")

	def test_a_name_listed_twice_exits(self) -> None:
		with self.assertRaises(SystemExit):
			names_hu.published("Dominik 1267\nDominik 984\n", "boys")


class Firsts(unittest.TestCase):
	def rows(self) -> dict[tuple[str, str], int]:
		return {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in names_hu.firsts()}

	def test_a_published_name_keeps_its_count_under_the_sex_of_its_list(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("Dominik", "m")], 1267)
		self.assertEqual(rows[("Kevin", "m")], 215)
		self.assertEqual(rows[("Hanna", "f")], 743)
		self.assertEqual(rows[("Zora", "f")], 207)
		self.assertNotIn(("Dominik", "f"), rows)
		self.assertNotIn(("Hanna", "m"), rows)

	def test_the_commonest_recalled_name_follows_the_last_published_one(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("János", "m")], 210)
		self.assertEqual(rows[("Katalin", "f")], 202)

	def test_each_list_publishes_fifty_names(self) -> None:
		self.assertEqual(len(names_hu.published(names_hu.BOYS_PUBLISHED, "boys")), 50)
		self.assertEqual(len(names_hu.published(names_hu.GIRLS_PUBLISHED, "girls")), 50)


class Lasts(unittest.TestCase):
	def test_a_last_name_has_no_sex_and_weighs_by_its_rank(self) -> None:
		rows = {str(r["name"]): int(str(r["count"])) for r in names_hu.lasts()}
		self.assertEqual(rows["Nagy"], 100000)
		self.assertEqual(rows["Kovács"], 70711)
		self.assertTrue(all(set(r) == {"name", "count"} for r in names_hu.lasts()))


if __name__ == "__main__":
	unittest.main()
