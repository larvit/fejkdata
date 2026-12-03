import unittest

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

