import unittest
from typing import Any

from geo_test import script

names_gl = script("names-gl")

SEXES = {"index": {"M": 0, "K": 1}, "label": {"M": "Men", "K": "Women"}}


def firsts_cube(names: list[str], value: list[int | None], sexes: dict[str, Any] = SEXES) -> dict[str, Any]:
	return {
		"id": ["first name", "unit", "sex", "time"],
		"size": [len(names), 1, 2, 1],
		"dimension": {"first name": {"category": {"index": {n: i for i, n in enumerate(names)}}}, "sex": {"category": sexes}},
		"value": value,
	}


def lasts_cube(names: list[str], value: list[int | None]) -> dict[str, Any]:
	return {
		"id": ["surname", "rank", "time"],
		"size": [len(names), 1, 1],
		"dimension": {"surname": {"category": {"index": {n: i for i, n in enumerate(names)}}}},
		"value": value,
	}


class Firsts(unittest.TestCase):
	def rows(self, cube: dict[str, Any]) -> list[tuple[str, str, int]]:
		return [(str(r["name"]), str(r["sex"]), int(str(r["count"]))) for r in names_gl.firsts(cube)]

	def test_each_published_cell_is_a_row_under_its_sex_and_a_name_of_both_sexes_has_a_row_under_each(self) -> None:
		cube = firsts_cube(["Inuk", "Abel", "Ivalu"], [None, 30, 81, None, 40, 27])
		self.assertEqual(self.rows(cube), [("Abel", "m", 81), ("Inuk", "f", 30), ("Ivalu", "f", 27), ("Ivalu", "m", 40)])

	def test_rows_sort_by_name_then_sex_with_f_before_m(self) -> None:
		cube = firsts_cube(["Ivalu", "Abel"], [40, 27, 81, 30])
		self.assertEqual(self.rows(cube), [("Abel", "f", 30), ("Abel", "m", 81), ("Ivalu", "f", 27), ("Ivalu", "m", 40)])

	def test_a_label_that_is_not_a_name_in_letters_is_dropped(self) -> None:
		cube = firsts_cube(["Abel", "Other 2", "Ø"], [81, None, 5, None, 6, None])
		self.assertEqual(self.rows(cube), [("Abel", "m", 81)])

	def test_the_registers_placeholder_for_a_person_not_yet_named_is_dropped(self) -> None:
		cube = firsts_cube(["Abel", "Ikke-navngivet"], [81, None, 163, 164])
		self.assertEqual(self.rows(cube), [("Abel", "m", 81)])

	def test_a_cube_that_labels_its_sexes_otherwise_exits(self) -> None:
		cube = firsts_cube(["Abel"], [81, None], {"index": {"M": 0, "K": 1}, "label": {"M": "Women", "K": "Men"}})
		with self.assertRaises(SystemExit):
			names_gl.firsts(cube)

	def test_a_cube_that_holds_no_published_count_exits(self) -> None:
		with self.assertRaises(SystemExit):
			names_gl.firsts(firsts_cube(["Abel"], [None, None]))


class Lasts(unittest.TestCase):
	def test_each_published_surname_is_a_row_sorted_by_name(self) -> None:
		rows = names_gl.lasts(lasts_cube(["Olsen", "Abelsen", "Rare"], [900, 255, None]))
		self.assertEqual([(r["name"], r["count"]) for r in rows], [("Abelsen", 255), ("Olsen", 900)])

	def test_a_label_that_is_not_a_name_in_letters_is_dropped(self) -> None:
		rows = names_gl.lasts(lasts_cube(["Olsen", "Other 2"], [900, 40]))
		self.assertEqual([r["name"] for r in rows], ["Olsen"])

	def test_the_registers_placeholder_for_a_person_not_yet_named_is_dropped(self) -> None:
		rows = names_gl.lasts(lasts_cube(["Olsen", "Ikke-navngivet"], [900, 327]))
		self.assertEqual([r["name"] for r in rows], ["Olsen"])

	def test_a_cube_that_holds_no_published_count_exits(self) -> None:
		with self.assertRaises(SystemExit):
			names_gl.lasts(lasts_cube(["Olsen"], [None]))


if __name__ == "__main__":
	unittest.main()
