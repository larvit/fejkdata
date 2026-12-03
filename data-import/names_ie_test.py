import json
import tempfile
import unittest
from pathlib import Path

from geo_test import script

names_ie = script("names-ie")

YEARS = ["2024", "2025"]


def table(title: str, rows: dict[str, list[int | None]], counted: str = "last", years: list[str] = YEARS) -> bytes:
	"""A JSON-stat 2.0 cube as the CSO's PxStat writes it: statistics by years by names, a name's labels by its codes."""
	codes = {f"{1000 + i}": name for i, name in enumerate(rows)}
	stats = [f"{title} Rank", title] if counted == "last" else [title, f"{title} Rank"]
	values: list[int | None] = []
	for stat in stats:
		for y in range(len(years)):
			for counts in rows.values():
				values.append(counts[y] if stat == title else 1)
	return json.dumps({
		"id": ["STATISTIC", "TLIST(A1)", "C0001V0001"],
		"size": [2, len(years), len(rows)],
		"dimension": {
			"STATISTIC": {"label": "Statistic", "category": {"index": ["S2", "S1"], "label": {"S2": stats[0], "S1": stats[1]}}},
			"TLIST(A1)": {"label": "Year", "category": {"index": years, "label": {y: y for y in years}}},
			"C0001V0001": {"label": "Names", "category": {"index": list(codes), "label": codes}},
		},
		"role": {"metric": ["STATISTIC"], "time": ["TLIST(A1)"]},
		"value": values,
	}).encode()


def cache(boys: bytes, girls: bytes, surnames: bytes = b"{}") -> str:
	path = tempfile.mkdtemp()
	for name, body in (("cso-boys-names.json", boys), ("cso-girls-names.json", girls), ("cso-surnames.json", surnames)):
		Path(path, name).write_bytes(body)
	return path


def firsts(boys: dict[str, list[int | None]], girls: dict[str, list[int | None]], counted: str = "last") -> list[tuple[str, str, int]]:
	where = cache(table("Boys", boys, counted), table("Girls", girls, counted))
	return [(str(r["name"]), str(r["sex"]), int(str(r["count"]))) for r in names_ie.firsts(where)]


def lasts(rows: dict[str, list[int | None]], counted: str = "last") -> list[tuple[str, int]]:
	where = cache(b"{}", b"{}", table("Surnames", rows, counted))
	return [(str(r["name"]), int(str(r["count"]))) for r in names_ie.lasts(where)]


class Firsts(unittest.TestCase):
	def test_a_name_weighs_the_sum_of_its_years_under_the_sex_of_its_table(self) -> None:
		self.assertEqual(firsts({"John": [3, 4], "Jack": [5, 6]}, {"Mary": [7, 8]}), [("Jack", "m", 11), ("John", "m", 7), ("Mary", "f", 15)])

	def test_a_name_in_both_tables_has_a_row_under_each_sex(self) -> None:
		self.assertEqual(firsts({"Alex": [10, 20]}, {"Alex": [3, 4]}), [("Alex", "f", 7), ("Alex", "m", 30)])

	def test_a_year_with_no_count_adds_nothing(self) -> None:
		self.assertEqual(firsts({"Aahan": [None, 3]}, {"Mary": [4, None]}), [("Aahan", "m", 3), ("Mary", "f", 4)])

	def test_the_rank_is_never_a_count_whichever_statistic_comes_first(self) -> None:
		for counted in ("first", "last"):
			with self.subTest(counted=counted):
				self.assertEqual(firsts({"John": [3, 4]}, {"Mary": [5, 6]}, counted=counted), [("John", "m", 7), ("Mary", "f", 11)])

	def test_a_name_the_name_pattern_refuses_is_dropped_and_a_hyphenated_or_spaced_one_stays(self) -> None:
		boys: dict[str, list[int | None]] = {"A J": [3, 3], "T.J.": [3, 3], "Seán": [4, 4], "John Paul": [3, 4], "Anne-Marie": [5, 5], "B3n": [3, 3]}
		self.assertEqual(firsts(boys, {"Mary": [1, 1]}), [("Anne-Marie", "m", 10), ("John Paul", "m", 7), ("Mary", "f", 2), ("Seán", "m", 8)])

	def test_a_name_loses_the_spaces_around_it_and_writes_a_curly_apostrophe_straight(self) -> None:
		self.assertEqual(firsts({" Seán ": [1, 2], "D’Arcy": [3, 4]}, {"Mary": [1, 1]}), [("D'Arcy", "m", 7), ("Mary", "f", 2), ("Seán", "m", 3)])

	def test_two_labels_of_one_name_add_up(self) -> None:
		self.assertEqual(firsts({"Seán": [1, 2], " Seán": [3, 4]}, {"Mary": [1, 1]}), [("Mary", "f", 2), ("Seán", "m", 10)])

	def test_another_shape_stops_the_script(self) -> None:
		bad = json.loads(table("Boys", {"John": [1, 2]}))
		bad["id"] = ["STATISTIC", "TLIST(A1)", "SEX", "C0001V0001"]
		with self.assertRaises(SystemExit):
			names_ie.firsts(cache(json.dumps(bad).encode(), table("Girls", {"Mary": [1, 2]})))

	def test_another_order_of_three_dimensions_stops_the_script(self) -> None:
		bad = json.loads(table("Boys", {"John": [1, 2]}))
		bad["id"] = ["TLIST(A1)", "STATISTIC", "C0001V0001"]
		with self.assertRaises(SystemExit):
			names_ie.firsts(cache(json.dumps(bad).encode(), table("Girls", {"Mary": [1, 2]})))

	def test_no_counting_statistic_stops_the_script(self) -> None:
		bad = json.loads(table("Boys", {"John": [1, 2]}))
		bad["dimension"]["STATISTIC"]["category"]["label"] = {"S2": "Boys Rank", "S1": "Boys Rank"}
		with self.assertRaises(SystemExit):
			names_ie.firsts(cache(json.dumps(bad).encode(), table("Girls", {"Mary": [1, 2]})))

	def test_two_counting_statistics_stop_the_script(self) -> None:
		bad = json.loads(table("Boys", {"John": [1, 2]}))
		bad["dimension"]["STATISTIC"]["category"]["label"] = {"S2": "Boys", "S1": "Boys again"}
		with self.assertRaises(SystemExit):
			names_ie.firsts(cache(json.dumps(bad).encode(), table("Girls", {"Mary": [1, 2]})))


class Lasts(unittest.TestCase):
	def test_a_last_name_weighs_the_sum_of_its_years(self) -> None:
		self.assertEqual(lasts({"Murphy": [578, 582], "Kelly": [511, 443]}), [("Kelly", 954), ("Murphy", 1160)])

	def test_the_rank_is_never_a_count_whichever_statistic_comes_first(self) -> None:
		for counted in ("first", "last"):
			with self.subTest(counted=counted):
				self.assertEqual(lasts({"Murphy": [578, 582]}, counted=counted), [("Murphy", 1160)])

	def test_a_year_with_no_count_adds_nothing_and_an_apostrophe_stays(self) -> None:
		self.assertEqual(lasts({"O'Brien": [392, None], "Byrne": [None, 337]}), [("Byrne", 337), ("O'Brien", 392)])

	def test_a_name_not_in_letters_is_dropped(self) -> None:
		self.assertEqual(lasts({"Murphy": [1, 2], "X1": [5, 5]}), [("Murphy", 3)])
