import tempfile
import unittest
from pathlib import Path

from geo_test import script

names_at = script("names-at")

HEADER = "C-JAHR-0;C-WOHNBEZIRK-0;C-GESCHLECHT-0;F-VORNAME_NORMALISIERT;F-ANZAHL_LGEB\r\n"


def firsts(rows: str) -> list[tuple[str, str, int]]:
	with tempfile.TemporaryDirectory() as cache:
		Path(cache, "statistik-austria-vornamen.csv").write_text(HEADER + rows, encoding="utf-8")
		return [(str(r["name"]), str(r["sex"]), int(str(r["count"]))) for r in names_at.firsts(cache)]


class Firsts(unittest.TestCase):
	def test_a_name_and_sex_weigh_the_sum_of_their_districts_over_the_years_2010_to_2025(self) -> None:
		rows = firsts("2010;101;1;Lukas;4\r\n2010;102;1;Lukas;5\r\n2025;GEH;1;Lukas;2\r\n2011;101;2;Lukas;1\r\n2009;101;1;Lukas;70\r\n2009;101;2;Gertrude;3\r\n2026;101;1;Lukas;70\r\n")
		self.assertEqual(rows, [("Lukas", "f", 1), ("Lukas", "m", 11)])

	def test_a_name_not_in_letters_is_dropped_and_a_hyphenated_one_stays(self) -> None:
		rows = firsts("2012;101;1;Hans-Peter;3\r\n2012;101;1;B3rt;3\r\n2012;101;1;O’Brien;2\r\n")
		self.assertEqual(rows, [("Hans-Peter", "m", 3), ("O'Brien", "m", 2)])

	def test_the_label_for_a_girl_that_has_no_name_yet_is_dropped(self) -> None:
		rows = firsts("2012;101;2;Mädchen;3\r\n2012;101;2;Anna;3\r\n")
		self.assertEqual(rows, [("Anna", "f", 3)])

	def test_a_sex_code_but_1_and_2_stops_the_script(self) -> None:
		with self.assertRaises(SystemExit):
			firsts("2012;101;3;Alex;3\r\n")

	def test_other_columns_stop_the_script(self) -> None:
		with tempfile.TemporaryDirectory() as cache:
			Path(cache, "statistik-austria-vornamen.csv").write_text("a;b;c\r\n", encoding="utf-8")
			with self.assertRaises(SystemExit):
				names_at.firsts(cache)


class Lasts(unittest.TestCase):
	def test_the_ranked_names_weigh_a_hundred_thousand_over_the_root_of_their_rank_and_the_rarer_ones_share_the_last_weight(self) -> None:
		rows = {str(r["name"]): r["count"] for r in names_at.lasts("Aa Bb Cc Dd\n=\nEe Ff")}
		self.assertEqual(rows, {"Aa": 100000, "Bb": 70711, "Cc": 57735, "Dd": 50000, "Ee": 50000, "Ff": 50000})


if __name__ == "__main__":
	unittest.main()
