import json
import shutil
import sys
import tempfile
import unittest
from pathlib import Path
from typing import Any
from unittest import mock

from geo_test import script
from xlsx_test import sheets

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

	def test_a_cell_marked_as_zero_people_counts_zero(self) -> None:
		self.assertEqual(self.read(cube([5, None, 9, 1, 2, 3], {"1": "-"})), (6, 14))

	def test_a_cell_left_out_without_that_mark_exits(self) -> None:
		with self.assertRaises(SystemExit):
			self.read(cube([5, None, 9, 1, 2, 3], {}))

	def test_sexes_labelled_the_other_way_exit(self) -> None:
		with self.assertRaises(SystemExit):
			self.read(cube([5, 7, 9, 1, 2, 3], {}, {"index": {"M": 0, "K": 1}, "label": {"M": "Women", "K": "Men"}}))

	def test_a_table_of_other_sizes_exits(self) -> None:
		answer = cube([5, 7, 9, 1, 2, 3], {})
		answer["size"] = [1, 2, 3, 2, 1]
		with self.assertRaises(SystemExit):
			self.read(answer)

	def test_a_table_of_other_dimensions_exits_before_it_reads_a_dimension(self) -> None:
		answer = cube([5, 7, 9, 1, 2, 3], {})
		answer["id"] = ["age"]
		answer["dimension"] = {}
		with self.assertRaises(SystemExit):
			self.read(answer)

	def test_the_request_asks_for_every_age_and_names_the_other_values(self) -> None:
		with mock.patch.object(sex_population, "post", return_value=cube([5, 7, 9, 1, 2, 3], {})) as post:
			sex_population.greenland("cache")
		url, _, _, query = post.call_args.args
		self.assertTrue(url.endswith("/BEXSTA.px"))
		self.assertEqual(query["query"], [
			{"code": "place of birth", "selection": {"filter": "item", "values": ["T"]}},
			{"code": "gender", "selection": {"filter": "item", "values": ["M", "K"]}},
			{"code": "age", "selection": {"filter": "all", "values": ["*"]}},
			{"code": "residence type", "selection": {"filter": "item", "values": ["T"]}},
			{"code": "time", "selection": {"filter": "item", "values": ["2026"]}},
		])


# The country code each locale reads from Eurostat's table demo_pjan.
EUROSTAT = {
	"bg_BG": "BG",
	"cs_CZ": "CZ",
	"de_AT": "AT",
	"de_DE": "DE",
	"el_CY": "CY",
	"el_GR": "EL",
	"en_IE": "IE",
	"et_EE": "EE",
	"fr_FR": "FR",
	"fr_LU": "LU",
	"hr_HR": "HR",
	"hu_HU": "HU",
	"is_IS": "IS",
	"it_IT": "IT",
	"lt_LT": "LT",
	"lv_LV": "LV",
	"mt_MT": "MT",
	"nl_BE": "BE",
	"nl_NL": "NL",
	"pl_PL": "PL",
	"pt_PT": "PT",
	"sk_SK": "SK",
}


def demo_pjan(women: int, men: int) -> bytes:
	"""Eurostat's answer from table demo_pjan for one country."""
	return json.dumps({
		"id": ["freq", "unit", "age", "sex", "geo", "time"],
		"size": [1, 1, 1, 2, 1, 1],
		"dimension": {"sex": {"category": {"index": {"M": 0, "F": 1}, "label": {"M": "Males", "F": "Females"}}}},
		"value": {"0": men, "1": women},
	}).encode()


class Aland(unittest.TestCase):
	def read(self, answer: dict[str, Any]) -> tuple[int, int]:
		with tempfile.TemporaryDirectory() as cache:
			(Path(cache) / "asub-BE001-2025.json").write_text(json.dumps(answer))
			result: tuple[int, int] = sex_population.aland(cache)
			return result

	def answer(self, texts: dict[str, str]) -> dict[str, Any]:
		return {"id": ["år", "kön"], "size": [1, 2], "dimension": {"kön": {"category": {"index": {"2": 0, "1": 1}, "label": texts}}}, "value": [15572, 15264]}

	def test_it_reads_the_women_and_men_of_aland(self) -> None:
		self.assertEqual(self.read(self.answer({"2": "Kvinnor", "1": "Män"})), (15572, 15264))

	def test_sexes_labelled_the_other_way_exit(self) -> None:
		with self.assertRaises(SystemExit):
			self.read(self.answer({"2": "Män", "1": "Kvinnor"}))


class Faroes(unittest.TestCase):
	def read(self, sexes: list[str]) -> tuple[int, int]:
		answer = {"metadata": {"TITLE": {"TABLE": "Changes in population, Population primo by sex and month"}, "VALUES": {"sex": sexes, "month": ["2024M12", "2025M01"]}}, "data": ["3", "4", "1", "2", "5", "6", ""]}
		with tempfile.TemporaryDirectory() as cache:
			(Path(cache) / "hagstova-population.html").write_text("savedResultText: " + json.dumps(answer) + ",")
			result: tuple[int, int] = sex_population.faroes(cache)
			return result

	def test_it_reads_the_females_and_males_of_january_2025(self) -> None:
		self.assertEqual(self.read(["Total (sex)", "Females", "Males"]), (2, 6))

	def test_sexes_listed_another_way_exit(self) -> None:
		with self.assertRaises(SystemExit):
			self.read(["Total (sex)", "Males", "Females"])


class Eurostat(unittest.TestCase):
	def test_it_reads_the_women_and_men_of_a_country(self) -> None:
		with mock.patch.object(sex_population.source, "fetch", return_value=demo_pjan(6012626, 5870869)):
			result: tuple[int, int] = sex_population.eurostat("BE")("cache")
		self.assertEqual(result, (6012626, 5870869))

	def test_each_locale_reads_its_countrys_code(self) -> None:
		for locale, geo in EUROSTAT.items():
			with self.subTest(locale), mock.patch.object(sex_population.source, "fetch", return_value=demo_pjan(2, 1)) as fetch:
				read, _, _ = sex_population.LOCALES[locale]
				self.assertEqual(read("cache"), (2, 1))
				self.assertIn(f"geo={geo}&", fetch.call_args.args[0])


class Main(unittest.TestCase):
	def test_it_writes_the_women_on_the_f_row_and_the_men_on_the_m_row_under_the_locales_names(self) -> None:
		with tempfile.TemporaryDirectory() as folder, mock.patch.object(sex_population, "LOCALES", {"xx_XX": (lambda cache: (2, 1), "woman", "man")}), mock.patch.object(sys, "argv", ["sex-population.py", "--out-dir", folder]):
			Path(folder, "xx_XX").mkdir()
			sex_population.main()
			self.assertEqual(Path(folder, "xx_XX", "sex.tsv").read_text(encoding="utf-8"), "code\tname\tcount\nf\twoman\t2\nm\tman\t1\n")


def mye1(women: str, men: str, persons: str, code: str = "K02000001", great_britain: bool = True) -> str:
	"""A cache holding the ONS's table MYE1, the UK's population by sex, in its column for the UK and, where great_britain, Great Britain's."""
	rows = [
		{"A": "MYE1: Population estimates: Summary for United Kingdom, mid-2025"},
		{"A": "Groups/Codes", "B": "United Kingdom ", "C": "Great Britain "},
		{"A": "Country Code", "B": code, "C": "K03000001"},
		{"A": "All Persons", "B": persons, "C": "1"},
		{"A": "Females", "B": women, "C": "1"},
		{"A": "Males", "B": men, "C": "1"},
	]
	if not great_britain:
		rows = [{k: v for k, v in row.items() if k != "C"} for row in rows]
	path = tempfile.mkdtemp()
	unittest.addModuleCleanup(shutil.rmtree, path)
	Path(path, "ons-mye25tablesuk.xlsx").write_bytes(sheets({"Notes": [{"A": "Notes"}], "MYE1": rows}))
	return path


class Britain(unittest.TestCase):
	def test_it_reads_the_females_and_males_of_the_united_kingdom(self) -> None:
		self.assertEqual(sex_population.britain(mye1("35446062", "34037877", "69483939")), (35446062, 34037877))

	def test_a_table_with_only_the_united_kingdom_column_reads_it(self) -> None:
		self.assertEqual(sex_population.britain(mye1("35446062", "34037877", "69483939", great_britain=False)), (35446062, 34037877))

	def test_a_total_that_is_not_women_and_men_stops_the_script(self) -> None:
		with self.assertRaises(SystemExit):
			sex_population.britain(mye1("35446062", "34037877", "69483940"))

	def test_a_first_column_that_is_not_the_united_kingdom_stops_the_script(self) -> None:
		with self.assertRaises(SystemExit):
			sex_population.britain(mye1("35446062", "34037877", "69483939", code="K03000001"))


if __name__ == "__main__":
	unittest.main()
