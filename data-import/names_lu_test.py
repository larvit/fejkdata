import tempfile
import unittest
import unittest.mock
from pathlib import Path

from geo_test import script

names_lu = script("names-lu")

REGISTER = b"PRENOM,SEXE\r\nGabriel,M\r\nEmma,F\r\nChlo\xe9,F\r\nLou,M\r\nLou,F\r\nL\xe9a,F\r\n"


class Published(unittest.TestCase):
	def test_a_name_is_listed_under_its_sex_in_the_order_of_the_registers_ranking_and_read_as_windows_1252(self) -> None:
		self.assertEqual(names_lu.published(REGISTER), {"m": ["Gabriel", "Lou"], "f": ["Emma", "Chloé", "Lou", "Léa"]})

	def test_another_header_stops_the_script(self) -> None:
		with self.assertRaises(SystemExit):
			names_lu.published(b"NOM,SEXE\r\nGabriel,M\r\n")

	def test_a_sex_that_is_neither_m_nor_f_stops_the_script(self) -> None:
		with self.assertRaises(SystemExit):
			names_lu.published(b"PRENOM,SEXE\r\nGabriel,X\r\n")

	def test_a_name_listed_twice_under_one_sex_stops_the_script(self) -> None:
		with self.assertRaises(SystemExit):
			names_lu.published(b"PRENOM,SEXE\r\nGabriel,M\r\nGabriel,M\r\n")


class Ranked(unittest.TestCase):
	def test_a_name_weighs_the_top_over_the_square_root_of_its_rank_and_a_recalled_one_ranks_on_after_the_published(self) -> None:
		rows = names_lu.ranked(["Aa", "Bb"], "Cc Dd\n=\nXx Yy", "names", 100)
		self.assertEqual(rows, [("Aa", 100), ("Bb", 71), ("Cc", 58), ("Dd", 50), ("Xx", 50), ("Yy", 50)])

	def test_a_recalled_name_that_is_published_too_is_refused(self) -> None:
		with self.assertRaises(SystemExit):
			names_lu.ranked(["Aa"], "Aa", "names", 100)


class Lasts(unittest.TestCase):
	def test_the_commoner_last_names_weigh_by_rank_and_the_rarer_ones_the_last_ranks_weight(self) -> None:
		rows = dict(names_lu.lasts())
		self.assertEqual((rows["Schmit"], rows["Muller"], rows["Weber"]), (100000, 70711, 57735))
		self.assertGreater(list(rows.values()).count(min(rows.values())), 10)


class Main(unittest.TestCase):
	def test_it_writes_the_first_names_by_sex_and_the_last_names(self) -> None:
		work = Path(tempfile.mkdtemp())
		(work / "prenoms.csv").write_bytes(REGISTER)
		with unittest.mock.patch("sys.argv", ["names-lu.py", "--source", str(work / "prenoms.csv"), "--out", str(work / "out")]):
			names_lu.main()
		first = (work / "out" / "first-name.tsv").read_text(encoding="utf-8").splitlines()
		self.assertEqual(first[0], "name\tsex\tcount")
		self.assertIn("Chloé\tf\t70711", first)
		self.assertIn("Emma\tf\t100000", first)
		self.assertIn("Gabriel\tm\t100000", first)
		self.assertEqual((work / "out" / "last-name.tsv").read_text(encoding="utf-8").splitlines()[0], "name\tcount")
		keys = [tuple(line.split("\t")[:2]) for line in first[1:]]
		self.assertEqual(keys, sorted(keys))
		last = [line.split("\t")[0] for line in (work / "out" / "last-name.tsv").read_text(encoding="utf-8").splitlines()[1:]]
		self.assertEqual(last, sorted(last))


if __name__ == "__main__":
	unittest.main()
