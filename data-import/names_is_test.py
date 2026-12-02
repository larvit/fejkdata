import unittest
from typing import Any

from geo_test import script

names_is = script("names-is")

UNITS = {"index": {"Fjoldi": 0}, "label": {"Fjoldi": "Number"}}


def cube(rows: list[tuple[str, int]], units: dict[str, Any] = UNITS) -> dict[str, Any]:
	"""A json-stat2 cube of Statistics Iceland's name table: a label and a count per rank."""
	return {
		"id": ["Rank", "Unit"],
		"size": [len(rows), 1],
		"dimension": {
			"Rank": {"category": {"index": {str(i): i for i in range(len(rows))}, "label": {str(i): label for i, (label, _) in enumerate(rows)}}},
			"Unit": {"category": units},
		},
		"value": [count for _, count in rows],
	}


class Published(unittest.TestCase):
	def test_a_name_keeps_the_count_the_table_gives_it_in_the_order_of_its_rank(self) -> None:
		self.assertEqual(names_is.published(cube([("1 Jón (1)", 5052), ("2 Sigurður (2)", 4073)])), [("Jón", 5052), ("Sigurður", 4073)])

	def test_a_group_of_spellings_keeps_its_first_and_the_groups_count(self) -> None:
		rows = [("5 Ólafur/Olav (5)", 2743), ("6 Kristján/Kristian/Christian (7)", 2451), ("100-101 Pawel (119)", 486)]
		self.assertEqual(names_is.published(cube(rows)), [("Ólafur", 2743), ("Kristján", 2451), ("Pawel", 486)])

	def test_a_name_listed_again_with_the_same_count_is_kept_once(self) -> None:
		rows = [("100-101 Pawel (119)", 486), ("100-101 Pawel (2990-7707)", 486)]
		self.assertEqual(names_is.published(cube(rows)), [("Pawel", 486)])

	def test_a_name_listed_again_with_another_count_exits(self) -> None:
		with self.assertRaises(SystemExit):
			names_is.published(cube([("1 Jón (1)", 5052), ("2 Jón (2)", 4073)]))

	def test_a_label_that_is_not_a_rank_and_a_name_exits(self) -> None:
		with self.assertRaises(SystemExit):
			names_is.published(cube([("Jón", 5052)]))

	def test_a_table_with_no_number_unit_exits(self) -> None:
		with self.assertRaises(SystemExit):
			names_is.published(cube([("1 Jón (1)", 5052)], {"index": {"A": 0}, "label": {"A": "Share"}}))

	def test_a_table_of_other_dimensions_exits(self) -> None:
		answer = cube([("1 Jón (1)", 5052)])
		answer["id"] = ["Age", "Unit"]
		with self.assertRaises(SystemExit):
			names_is.published(answer)

	def test_a_table_with_no_name_exits(self) -> None:
		with self.assertRaises(SystemExit):
			names_is.published(cube([]))


class Ranked(unittest.TestCase):
	def test_a_recalled_name_weighs_the_smallest_published_count_times_the_published_names_over_its_rank_and_the_rarer_ones_share_the_last_rank(self) -> None:
		rows = names_is.ranked([("Aa", 100), ("Bb", 50)], "Cc Dd\n=\nXx Yy", "names")
		self.assertEqual(rows, [("Aa", 100), ("Bb", 50), ("Cc", 33), ("Dd", 25), ("Xx", 25), ("Yy", 25)])

	def test_a_recalled_name_that_is_published_too_is_refused(self) -> None:
		with self.assertRaises(SystemExit):
			names_is.ranked([("Aa", 100)], "Aa", "names")


class Daughter(unittest.TestCase):
	def test_a_son_name_takes_dottir_where_it_ends_in_son(self) -> None:
		for son, daughter in [("Jónsson", "Jónsdóttir"), ("Árnason", "Árnadóttir"), ("Þórðarson", "Þórðardóttir"), ("Hjartarson", "Hjartardóttir"), ("Karlsson", "Karlsdóttir")]:
			with self.subTest(son=son):
				self.assertEqual(names_is.daughter(son), daughter)

	def test_a_name_that_spells_its_daughters_differently_takes_its_own_form(self) -> None:
		for son, daughter in [("Sigurðsson", "Sigurðardóttir"), ("Magnússon", "Magnúsdóttir"), ("Sigfússon", "Sigfúsdóttir")]:
			with self.subTest(son=son):
				self.assertEqual(names_is.daughter(son), daughter)

	def test_a_name_that_does_not_end_in_son_exits(self) -> None:
		with self.assertRaises(SystemExit):
			names_is.daughter("Blöndal")


class Lasts(unittest.TestCase):
	def test_a_recalled_son_name_has_a_row_under_m_and_its_daughter_name_a_row_of_the_same_count_under_f(self) -> None:
		rows = {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in names_is.lasts()}
		self.assertEqual(rows[("Jónsson", "m")], 100000)
		self.assertEqual(rows[("Jónsdóttir", "f")], 100000)
		self.assertEqual(rows[("Sigurðsson", "m")], 70711)
		self.assertEqual(rows[("Sigurðardóttir", "f")], 70711)
		self.assertEqual(rows[("Tryggvason", "m")], 12910)
		self.assertEqual(rows[("Tryggvadóttir", "f")], 12910)
		self.assertNotIn(("Jónsson", "f"), rows)


if __name__ == "__main__":
	unittest.main()
