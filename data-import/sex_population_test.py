import json
import tempfile
import unittest
from pathlib import Path
from typing import Any

from geo_test import script

sex_population = script("sex-population")

SEXES = {"index": {"M": 0, "K": 1}, "label": {"M": "Men", "K": "Women"}}


def cube(value: list[int | None], status: dict[str, str], sexes: dict[str, Any] = SEXES) -> dict[str, Any]:
	ages = len(value) // 2
	return {
		"id": ["place of birth", "gender", "age", "residence type", "time"],
		"size": [1, 2, ages, 1, 1],
		"dimension": {"gender": {"category": sexes}},
		"value": value,
		"status": status,
	}


class Greenland(unittest.TestCase):
	def read(self, answer: dict[str, Any]) -> tuple[int, int]:
		with tempfile.TemporaryDirectory() as cache:
			Path(cache, "stat-gl-BEXSTA-2026.json").write_text(json.dumps(answer))
			result: tuple[int, int] = sex_population.greenland(cache)
			return result

	def test_each_sex_sums_its_ages_and_women_come_first(self) -> None:
		self.assertEqual(self.read(cube([5, 7, 9, 1, 2, 3], {})), (6, 21))

	def test_a_cell_marked_as_no_one_counts_zero(self) -> None:
		self.assertEqual(self.read(cube([5, None, 9, 1, 2, 3], {"1": "-"})), (6, 14))

	def test_a_cell_left_out_without_that_mark_exits(self) -> None:
		with self.assertRaises(SystemExit):
			self.read(cube([5, None, 9, 1, 2, 3], {}))

	def test_sexes_labelled_the_other_way_exit(self) -> None:
		with self.assertRaises(SystemExit):
			self.read(cube([5, 7, 9, 1, 2, 3], {}, {"index": {"M": 0, "K": 1}, "label": {"M": "Women", "K": "Men"}}))

	def test_a_table_of_other_dimensions_exits(self) -> None:
		answer = cube([5, 7, 9, 1, 2, 3], {})
		answer["id"] = ["gender", "age"]
		with self.assertRaises(SystemExit):
			self.read(answer)


if __name__ == "__main__":
	unittest.main()
