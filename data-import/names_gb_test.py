import tempfile
import unittest
from pathlib import Path

from geo_test import script
from xlsx_test import sheets

names_gb = script("names-gb")

PREAMBLE = [{"A": "Table 2: Names for baby boys England and Wales, 1996 to 2025"}, {}, {"A": "[note1][note2]"}]
BABY_HEADER = {"A": "Name", "B": "2025 Rank", "C": "2025 Count", "D": "2024 Rank", "E": "2024 Count"}
SURNAME_HEADER = {"A": "Year", "B": "Rank", "C": "Surname", "D": "Number"}


def baby(name: str, *counts: str) -> dict[str, str]:
	"""A row of the ONS's table: the name, then a rank and a count for each year, `[x]` where fewer than 3 babies bore it."""
	row = {"A": name}
	for i, count in enumerate(counts):
		row["BCDE"[2 * i]] = "[x]" if count == "[x]" else "17"
		row["BCDE"[2 * i + 1]] = count
	return row


def firsts(boys: list[dict[str, str]], girls: list[dict[str, str]], header: dict[str, str] = BABY_HEADER) -> list[tuple[str, str, int]]:
	with tempfile.TemporaryDirectory() as cache:
		book = sheets({"Notes": [{"A": "Notes"}], "Table_1": [*PREAMBLE, header, *girls], "Table_2": [*PREAMBLE, header, *boys]})
		Path(cache, "ons-babynames-1996to2025.xlsx").write_bytes(book)
		return [(str(r["name"]), str(r["sex"]), int(str(r["count"]))) for r in names_gb.firsts(cache)]


def lasts(rows: list[dict[str, str]], header: dict[str, str] = SURNAME_HEADER) -> list[tuple[str, int]]:
	with tempfile.TemporaryDirectory() as cache:
		book = sheets({"Notes": [{"A": "Notes"}], "All Surnames for 2025": [{"A": "All Surnames for 2025 [Note 1]"}, header, *rows]})
		Path(cache, "nrs-surnames-2025.xlsx").write_bytes(book)
		return [(str(r["name"]), int(str(r["count"]))) for r in names_gb.lasts(cache)]


def surname(name: str, count: str) -> dict[str, str]:
	return {"A": "2025", "B": "1=", "C": name, "D": count}


class Firsts(unittest.TestCase):
	def test_a_name_weighs_the_sum_of_its_years_under_the_sex_of_its_table(self) -> None:
		self.assertEqual(firsts([baby("Oliver", "4", "5"), baby("Jack", "6", "7")], [baby("Olivia", "8", "9")]), [("Jack", "m", 13), ("Oliver", "m", 9), ("Olivia", "f", 17)])

	def test_a_name_in_both_tables_has_a_row_under_each_sex(self) -> None:
		self.assertEqual(firsts([baby("Alex", "10", "20")], [baby("Alex", "3", "4")]), [("Alex", "f", 7), ("Alex", "m", 30)])

	def test_a_year_the_ons_redacts_adds_nothing(self) -> None:
		self.assertEqual(firsts([baby("Aaban", "[x]", "3")], [baby("Aabidah", "4", "[x]")]), [("Aaban", "m", 3), ("Aabidah", "f", 4)])

	def test_a_blank_year_or_one_after_the_row_ends_adds_nothing(self) -> None:
		self.assertEqual(firsts([{"A": "Ivy", "D": "17", "E": "3"}, {"A": "Ava", "B": "17", "C": "5", "D": "[x]"}], [baby("Mary", "1", "1")]), [("Ava", "m", 5), ("Ivy", "m", 3), ("Mary", "f", 2)])

	def test_a_name_written_twice_weighs_the_sum_of_both_rows(self) -> None:
		self.assertEqual(firsts([baby("D’Arcy", "1", "2"), baby("D'Arcy", "3", "4")], [baby("Mary", "1", "1")]), [("D'Arcy", "m", 10), ("Mary", "f", 2)])

	def test_a_name_the_name_pattern_refuses_is_dropped_and_a_hyphenated_or_spaced_one_stays(self) -> None:
		boys = [baby("A.J.", "3", "3"), baby("J.", "3", "3"), baby("John-Paul", "4", "4"), baby("Mohammed Ali", "3", "4"), baby("A", "5", "5")]
		self.assertEqual(firsts(boys, [baby("Mary", "1", "1")]), [("John-Paul", "m", 8), ("Mary", "f", 2), ("Mohammed Ali", "m", 7)])

	def test_a_name_loses_the_spaces_around_it_and_writes_a_curly_apostrophe_straight(self) -> None:
		self.assertEqual(firsts([baby(" Rhys ", "1", "2"), baby("D’Arcy", "3", "4")], [baby("Mary", "1", "1")]), [("D'Arcy", "m", 7), ("Mary", "f", 2), ("Rhys", "m", 3)])

	def test_a_row_with_no_name_is_skipped(self) -> None:
		self.assertEqual(firsts([baby("Jack", "1", "2"), {}, {"B": "Source: ONS"}], [baby("Mary", "1", "1")]), [("Jack", "m", 3), ("Mary", "f", 2)])

	def test_a_header_with_no_count_column_stops_the_script(self) -> None:
		with self.assertRaises(SystemExit):
			firsts([baby("Jack", "1", "2")], [baby("Mary", "1", "1")], {"A": "Name", "B": "2025 Rank", "D": "2024 Rank"})

	def test_a_sheet_with_no_header_stops_the_script(self) -> None:
		with self.assertRaises(SystemExit):
			firsts([baby("Jack", "1", "2")], [baby("Mary", "1", "1")], {"A": "Forename", "C": "2025 Count", "E": "2024 Count"})


class Lasts(unittest.TestCase):
	def test_a_last_name_weighs_its_number_and_an_apostrophe_stays(self) -> None:
		self.assertEqual(lasts([surname("Smith", "1827"), surname("O'Neill", "120")]), [("O'Neill", 120), ("Smith", 1827)])

	def test_a_name_not_in_letters_is_dropped_and_a_name_with_a_space_stays(self) -> None:
		self.assertEqual(lasts([surname("Smith", "3"), surname("X1", "50"), surname("Mac Donald", "11")]), [("Mac Donald", 11), ("Smith", 3)])

	def test_a_name_takes_a_capital_after_a_leading_mc_or_o_and_a_mac_name_stays(self) -> None:
		rows = [surname("Mcdonald", "496"), surname("Mackenzie", "372"), surname("Mccall", "20"), surname("O'brien", "123")]
		self.assertEqual(lasts(rows), [("Mackenzie", 372), ("McCall", 20), ("McDonald", 496), ("O'Brien", 123)])

	def test_other_columns_stop_the_script(self) -> None:
		with self.assertRaises(SystemExit):
			lasts([surname("Smith", "3")], {"A": "Year", "B": "Rank", "C": "Name", "D": "Number"})
