import json
import shutil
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


class Belgium(unittest.TestCase):
	def test_it_reads_the_eurostat_table_of_belgium(self) -> None:
		table = {
			"id": ["freq", "unit", "age", "sex", "geo", "time"],
			"size": [1, 1, 1, 2, 1, 1],
			"dimension": {"sex": {"category": {"index": {"M": 0, "F": 1}, "label": {"M": "Males", "F": "Females"}}}},
			"value": {"0": 5870869, "1": 6012626},
		}
		with mock.patch.object(sex_population.source, "fetch", return_value=json.dumps(table).encode()) as fetch:
			result: tuple[int, int] = sex_population.belgium("cache")
		self.assertEqual(result, (6012626, 5870869))
		self.assertIn("geo=BE&", fetch.call_args.args[0])


class Bulgaria(unittest.TestCase):
	def test_it_reads_the_eurostat_table_of_bulgaria(self) -> None:
		with mock.patch.object(sex_population, "eurostat", return_value=(3342220, 3095140)) as eurostat:
			result: tuple[int, int] = sex_population.bulgaria("cache")
		self.assertEqual(result, (3342220, 3095140))
		eurostat.assert_called_once_with("cache", "BG")


class Croatia(unittest.TestCase):
	def test_it_reads_the_eurostat_table_of_croatia(self) -> None:
		with mock.patch.object(sex_population, "eurostat", return_value=(1982195, 1892155)) as eurostat:
			result: tuple[int, int] = sex_population.croatia("cache")
		self.assertEqual(result, (1982195, 1892155))
		eurostat.assert_called_once_with("cache", "HR")


class Cyprus(unittest.TestCase):
	def test_it_reads_the_eurostat_table_of_cyprus(self) -> None:
		with mock.patch.object(sex_population, "eurostat", return_value=(498765, 484201)) as eurostat:
			result: tuple[int, int] = sex_population.cyprus("cache")
		self.assertEqual(result, (498765, 484201))
		eurostat.assert_called_once_with("cache", "CY")

class Czechia(unittest.TestCase):
	def test_it_reads_the_eurostat_table_of_czechia(self) -> None:
		with mock.patch.object(sex_population, "eurostat", return_value=(5554921, 5354579)) as eurostat:
			result: tuple[int, int] = sex_population.czechia("cache")
		self.assertEqual(result, (5554921, 5354579))
		eurostat.assert_called_once_with("cache", "CZ")


class Italy(unittest.TestCase):
	def test_it_reads_the_eurostat_table_of_italy(self) -> None:
		with mock.patch.object(sex_population, "eurostat", return_value=(30071747, 28871717)) as eurostat:
			result: tuple[int, int] = sex_population.italy("cache")
		self.assertEqual(result, (30071747, 28871717))
		eurostat.assert_called_once_with("cache", "IT")


class Greece(unittest.TestCase):
	def test_it_reads_the_eurostat_table_of_greece_under_its_own_code(self) -> None:
		with mock.patch.object(sex_population, "eurostat", return_value=(5278241, 5094094)) as eurostat:
			result: tuple[int, int] = sex_population.greece("cache")
		self.assertEqual(result, (5278241, 5094094))
		eurostat.assert_called_once_with("cache", "EL")
class Ireland(unittest.TestCase):
	def test_it_reads_the_eurostat_table_of_ireland(self) -> None:
		with mock.patch.object(sex_population, "eurostat", return_value=(2749740, 2690538)) as eurostat:
			result: tuple[int, int] = sex_population.ireland("cache")
		self.assertEqual(result, (2749740, 2690538))
		eurostat.assert_called_once_with("cache", "IE")


class Hungary(unittest.TestCase):
	def test_it_reads_the_eurostat_table_of_hungary(self) -> None:
		with mock.patch.object(sex_population, "eurostat", return_value=(4933836, 4605666)) as eurostat:
			result: tuple[int, int] = sex_population.hungary("cache")
		self.assertEqual(result, (4933836, 4605666))
		eurostat.assert_called_once_with("cache", "HU")


class Luxembourg(unittest.TestCase):
	def test_it_reads_the_eurostat_table_of_luxembourg(self) -> None:
		with mock.patch.object(sex_population, "eurostat", return_value=(339161, 342812)) as eurostat:
			result: tuple[int, int] = sex_population.luxembourg("cache")
		self.assertEqual(result, (339161, 342812))
		eurostat.assert_called_once_with("cache", "LU")


class Malta(unittest.TestCase):
	def test_it_reads_the_eurostat_table_of_malta(self) -> None:
		with mock.patch.object(sex_population, "eurostat", return_value=(269303, 304947)) as eurostat:
			result: tuple[int, int] = sex_population.malta("cache")
		self.assertEqual(result, (269303, 304947))
		eurostat.assert_called_once_with("cache", "MT")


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
