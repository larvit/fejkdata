import importlib.util
import tempfile
import types
import unittest
from pathlib import Path
from typing import ClassVar

import geo


def script(name: str) -> types.ModuleType:
	"""The import script `name`.py as a module. A script's hyphen keeps `import` from naming it; a module here takes an underscore."""
	spec = importlib.util.spec_from_file_location(name.replace("-", "_"), Path(__file__).with_name(name + ".py"))
	assert spec and spec.loader
	module = importlib.util.module_from_spec(spec)
	spec.loader.exec_module(module)
	return module


class PairedStreets(unittest.TestCase):
	COUNT: ClassVar[dict[tuple[str, str, str], int]] = {("A", "Storgata", "0002"): 1, ("A", "Storgata", "0001"): 2, ("A", "Lillegata", "0001"): 2, ("B", "Storgata", "0003"): 1}

	def test_a_street_is_a_row_for_each_of_its_postal_codes_in_the_locality_weighing_the_addresses_under_it(self) -> None:
		self.assertEqual(geo.paired_streets(self.COUNT, 1.0, 1, "addresses"), {
			"A": [
				{"name": "Storgata", "locality": "A", "postal-code": "0001", "addresses": 2},
				{"name": "Storgata", "locality": "A", "postal-code": "0002", "addresses": 1},
				{"name": "Lillegata", "locality": "A", "postal-code": "0001", "addresses": 2},
			],
			"B": [{"name": "Storgata", "locality": "B", "postal-code": "0003", "addresses": 1}],
		})

	def test_the_share_keeps_the_names_with_most_addresses_over_all_their_postal_codes(self) -> None:
		self.assertEqual([row["name"] for row in geo.paired_streets(self.COUNT, 0.5, 1, "addresses")["A"]], ["Storgata", "Storgata"])


class WriteTables(unittest.TestCase):
	def test_each_table_is_sorted_and_a_keyword_replaces_a_tables_columns(self) -> None:
		kept = {
			"region": {"2": {"code": "2", "name": "Syd", "population": 5, "timezone": "Europe/Copenhagen"}, "1": {"code": "1", "name": "Nord", "population": 7, "timezone": "Europe/Copenhagen"}},
			"municipality": {"0101": {"code": "0101", "name": "By", "region": "1", "population": 12}},
			"locality": {"Borg": {"name": "Borg", "municipality": "0101", "population": 4, "lat": "1", "lon": "2"}, "Alby": {"name": "Alby", "municipality": "0101", "population": 8, "lat": "3", "lon": "4"}},
		}
		postal_codes = [{"code": "2000", "locality": "Borg"}, {"code": "1000", "locality": "Alby"}]
		streets = {"Borg": [{"name": "Torvet", "locality": "Borg", "postal-code": "2000", "addresses": 3}], "Alby": [{"name": "Gade", "locality": "Alby", "postal-code": "1000", "addresses": 9}]}
		with tempfile.TemporaryDirectory() as d:
			out = Path(d)
			geo.write_tables(out, kept, postal_codes, streets, postal_code=["code", "locality"])
			tables = {t: (out / f"{t}.tsv").read_text(encoding="utf-8") for t in ("region", "municipality", "locality", "postal-code", "street")}
		self.assertEqual(tables, {
			"region": "code\tname\tpopulation\ttimezone\n1\tNord\t7\tEurope/Copenhagen\n2\tSyd\t5\tEurope/Copenhagen\n",
			"municipality": "code\tname\tregion\tpopulation\n0101\tBy\t1\t12\n",
			"locality": "name\tmunicipality\tpopulation\tlat\tlon\nAlby\t0101\t8\t3\t4\nBorg\t0101\t4\t1\t2\n",
			"postal-code": "code\tlocality\n1000\tAlby\n2000\tBorg\n",
			"street": "name\tlocality\tpostal-code\taddresses\nGade\tAlby\t1000\t9\nTorvet\tBorg\t2000\t3\n",
		})


class CleanlyWritten(unittest.TestCase):
	def test_a_badly_written_name_is_refused(self) -> None:
		for name in ["All\u201avägen", "Syre\u00b4nvägen", "Ã¤ngsvägen", "Bad\ufffdName", "All\u201evägen", "Â\u00a0Road", "Ã\u00bfRoad", "ô\u00bfRoad", "Addison Ln,", "Addison Ln;", "Village Ridge Road(Private)", "Island Avenue (Glp)", "Main St)", "(Main St", "Rönnerums bygata Rönnerums bygata", "Vägen Vägen", "", " Main St", "Main St ", "Main  St", "Main\tSt", "Main\x00St"]:
			with self.subTest(name=name):
				self.assertFalse(geo.cleanly_written(name))

	def test_an_odd_name_a_register_really_holds_is_kept(self) -> None:
		for name in ["S:t Olofsgatan", "M/S Nadias väg", "10 1/2 St NW", 'Lidosta "Rīga"', "Allévägen", "O'Brien St", "St. Mary's Rd", "Rue Saint-Honoré", "Åkerbärsvägen", "Rue de l'Église", "Bo Bo gatan", "Gamla Bo Bo", "Risvær, Årsteinøyan", "Main St, East"]:
			with self.subTest(name=name):
				self.assertTrue(geo.cleanly_written(name))
