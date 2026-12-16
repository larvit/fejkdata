import json
import unittest

from geo_test import script

names_fo = script("names-fo")


def table(matrix: str, names: list[str], counts: list[int]) -> str:
	data = [str(v) for rank, count in enumerate(counts, start=1) for v in (count, rank)] + [""]
	answer = {"metadata": {"MATRIX": {"TABLE": matrix}, "VALUES": {"name": names, "year": ["2023"], "measure": ["Number of persons", "Rank"]}}, "data": data}
	return "savedResultText: " + json.dumps(answer, indent=4) + ",\n"


PAGE = "pxDatas.push({\n" + table("IB05026_M12_NAVN50", ["Jákup", "Rúni"], [323, 127]) + table("IB05046_K12_NAVN50", ["Maria"], [268]) + table("IB05052_E1_NAVN50", ["Joensen"], [2272]) + "});"


class Tables(unittest.TestCase):
	def test_each_table_is_read_as_its_names_with_their_counts(self) -> None:
		self.assertEqual(names_fo.tables(PAGE), {"IB05026_M12_NAVN50": [("Jákup", 323), ("Rúni", 127)], "IB05046_K12_NAVN50": [("Maria", 268)], "IB05052_E1_NAVN50": [("Joensen", 2272)]})

	def test_a_page_without_a_table_stops_the_import(self) -> None:
		with self.assertRaises(SystemExit) as stop:
			names_fo.published(table("IB05026_M12_NAVN50", ["Jákup"], [323]))
		self.assertIn("IB05046_K12_NAVN50", str(stop.exception))


class Rows(unittest.TestCase):
	def test_a_published_name_keeps_its_count_and_its_sex(self) -> None:
		rows = {(str(r["name"]), str(r["sex"])): r["count"] for r in names_fo.firsts([("Jákup", 323), ("Rúni", 127)], [("Maria", 268)])}
		self.assertEqual(rows[("Jákup", "m")], 323)
		self.assertEqual(rows[("Maria", "f")], 268)

	def test_a_recalled_name_weighs_less_than_every_published_one(self) -> None:
		rows = names_fo.firsts([("Jákup", 323), ("Rúni", 127)], [("Maria", 268)])
		recalled = [int(str(r["count"])) for r in rows if r["name"] not in {"Jákup", "Rúni", "Maria"} and r["sex"] == "m"]
		self.assertLess(max(recalled), 127)
		self.assertGreater(min(recalled), 0)

	def test_a_last_name_has_one_row_with_no_sex(self) -> None:
		rows = names_fo.lasts([("Joensen", 2272)])
		self.assertEqual(rows[0], {"name": "Joensen", "count": 2272})


if __name__ == "__main__":
	unittest.main()
