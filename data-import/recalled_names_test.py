import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import recalled_names


class Split(unittest.TestCase):
	def test_a_one_letter_part_before_an_apostrophe_is_a_name_written_with_the_ascii_apostrophe(self) -> None:
		self.assertEqual(recalled_names.split("names", "O’Brien D'Angelo\n=\nNg"), (["O'Brien", "D'Angelo"], ["Ng"]))

	def test_a_lone_initial_is_refused(self) -> None:
		with self.assertRaises(SystemExit):
			recalled_names.split("names", "Aa O")


class Ranked(unittest.TestCase):
	def test_a_recalled_name_weighs_the_smallest_published_count_times_the_published_names_over_its_rank_and_the_rarer_ones_share_the_last_rank(self) -> None:
		rows = recalled_names.ranked([("Aa", 100), ("Bb", 50)], "Cc Dd\n=\nXx Yy", "names")
		self.assertEqual(rows, [("Aa", 100), ("Bb", 50), ("Cc", 33), ("Dd", 25), ("Xx", 25), ("Yy", 25)])

	def test_a_recalled_name_that_is_published_too_is_refused(self) -> None:
		with self.assertRaises(SystemExit):
			recalled_names.ranked([("Aa", 100)], "Aa", "names")


class Write(unittest.TestCase):
	def test_it_writes_both_tables_sorted_into_out_with_a_sex_column_only_where_the_rows_have_one(self) -> None:
		with tempfile.TemporaryDirectory() as folder, mock.patch.object(sys, "argv", ["names-xx.py", "--out", folder]):
			firsts = [{"name": "Bb", "sex": "m", "count": 2}, {"name": "Aa", "sex": "m", "count": 1}, {"name": "Aa", "sex": "f", "count": 3}]
			recalled_names.write("Rebuild the names.\n", Path("unused"), firsts, [{"name": "Zz", "count": 4}, {"name": "Yy", "count": 5}])
			self.assertEqual((Path(folder) / "first-name.tsv").read_text(encoding="utf-8"), "name\tsex\tcount\nAa\tf\t3\nAa\tm\t1\nBb\tm\t2\n")
			self.assertEqual((Path(folder) / "last-name.tsv").read_text(encoding="utf-8"), "name\tcount\nYy\t5\nZz\t4\n")

