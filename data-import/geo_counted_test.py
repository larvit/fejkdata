import argparse
import tempfile
import unittest
from pathlib import Path
from typing import ClassVar

import geo
import geo_counted
import geo_people


class WriteByCode(unittest.TestCase):
	def test_each_table_but_a_postal_code_and_a_street_weighs_by_population_and_a_locality_with_no_street_is_dropped_with_its_parents(self) -> None:
		regions = {"1": {"code": "1", "name": "Nord", "population": 9, "timezone": "Europe/Riga"}, "2": {"code": "2", "name": "Syd", "population": 4, "timezone": "Europe/Riga"}}
		municipalities = {"01": {"code": "01", "name": "By", "region": "1", "population": 9}, "02": {"code": "02", "name": "Land", "region": "2", "population": 4}}
		localities = {
			"A": {"code": "A", "name": "Alby", "municipality": "01", "population": 9, "lat": "3", "lon": "4"},
			"B": {"code": "B", "name": "Borg", "municipality": "02", "population": 4, "lat": "1", "lon": "2"},
		}
		streets = {"A": [{"name": "Gade", "locality": "A", "postal-code": "1000", "addresses": 6}]}
		with tempfile.TemporaryDirectory() as d:
			out = Path(d)
			geo_counted.write_by_code(out, regions, municipalities, localities, {("A", "2000"): 2, ("A", "1000"): 7, ("B", "3000"): 4}, streets)
			tables = {t: (out / f"{t}.tsv").read_text(encoding="utf-8") for t in ("region", "municipality", "locality", "postal-code", "street")}
		self.assertEqual(tables, {
			"region": "code\tname\tpopulation\ttimezone\n1\tNord\t9\tEurope/Riga\n",
			"municipality": "code\tname\tregion\tpopulation\n01\tBy\t1\t9\n",
			"locality": "code\tname\tmunicipality\tpopulation\tlat\tlon\nA\tAlby\t01\t9\t3\t4\n",
			"postal-code": "code\tlocality\taddresses\n1000\tA\t7\n2000\tA\t2\n",
			"street": "name\tlocality\tpostal-code\taddresses\nGade\tA\t1000\t6\n",
		})

	def test_a_postal_code_two_localities_share_lists_them_in_their_codes_order(self) -> None:
		regions = {"1": {"code": "1", "name": "Nord", "population": 9, "timezone": "Europe/Riga"}}
		municipalities = {"01": {"code": "01", "name": "By", "region": "1", "population": 9}}
		localities = {c: {"code": c, "name": c, "municipality": "01", "population": n, "lat": "1", "lon": "2"} for c, n in (("C", 4), ("A", 5))}
		streets = {c: [{"name": "Gade", "locality": c, "postal-code": "1000", "addresses": 1}] for c in ("A", "C")}
		with tempfile.TemporaryDirectory() as d:
			geo_counted.write_by_code(Path(d), regions, municipalities, localities, {("C", "1000"): 4, ("A", "1000"): 5}, streets)
			self.assertEqual((Path(d) / "postal-code.tsv").read_text(encoding="utf-8"), "code\tlocality\taddresses\n1000\tA\t5\n1000\tC\t4\n")

	def test_the_locality_table_has_no_point_where_no_locality_has_one(self) -> None:
		regions = {"1": {"code": "1", "name": "Nord", "population": 9, "timezone": "Europe/Vilnius"}}
		municipalities = {"01": {"code": "01", "name": "By", "region": "1", "population": 9}}
		localities = {"A": {"code": "A", "name": "Alby", "municipality": "01", "population": 9}}
		with tempfile.TemporaryDirectory() as d:
			geo_counted.write_by_code(Path(d), regions, municipalities, localities, {("A", "1000"): 9}, {"A": [{"name": "Gade", "locality": "A", "postal-code": "1000", "addresses": 6}]})
			got = (Path(d) / "locality.tsv").read_text(encoding="utf-8")
		self.assertEqual(got, "code\tname\tmunicipality\tpopulation\nA\tAlby\t01\t9\n")


class Counts(unittest.TestCase):
	def test_an_address_counts_n_for_its_locality_and_postal_code_and_a_street_with_a_number_counts_n_for_the_street(self) -> None:
		counts = geo_counted.Counts()
		counts.count("A", "1000", 3, "Gade", (12, False))
		self.assertEqual((counts.addresses, counts.postal_codes, counts.streets, counts.numbers), ({"A": 3}, {("A", "1000"): 3}, {("A", "Gade", "1000"): 3}, {(1, False): 1}))

	def test_an_address_with_no_street_or_no_number_counts_for_no_street_and_no_house_number(self) -> None:
		counts = geo_counted.Counts()
		counts.count("A", "1000", 1, None, (12, False))
		counts.count("A", "1000", 1, "Gade", None)
		self.assertEqual((counts.addresses["A"], dict(counts.streets), dict(counts.numbers)), (2, {}, {}))


class WriteCounted(unittest.TestCase):
	def written(self, args: argparse.Namespace, **address: str) -> dict[str, str]:
		regions = {"1": {"code": "1", "name": "Nord", "population": 9, "timezone": "Europe/Riga"}}
		municipalities = {"01": {"code": "01", "name": "By", "region": "1", "population": 9}}
		localities: dict[str, geo.Row] = {"A": {"code": "A", "name": "Alby", "municipality": "01", "population": 9}, "B": {"code": "B", "name": "Borg", "municipality": "01"}}
		counts = geo_counted.Counts()
		for street, code, n in (("Gade", "1001", 1), ("Gade", "1000", 2), ("Vej", "1000", 1), ("Allé", "1000", 1)):
			counts.count("A", code, n, street, (12, True))
		counts.count("B", "2000", 1, "Vej", (3, False))
		with tempfile.TemporaryDirectory() as d:
			geo_counted.write_counted(Path(d), args, regions, municipalities, localities, counts, **address)
			return {t: (Path(d) / t).read_text(encoding="utf-8") for t in ("locality.tsv", "street.tsv", "address.json")}

	def test_it_writes_the_localities_with_a_population_and_the_streets_street_share_keeps(self) -> None:
		written = self.written(argparse.Namespace(street_share=0.5, min_streets=1))
		self.assertEqual(written["locality.tsv"], "code\tname\tmunicipality\tpopulation\nA\tAlby\t01\t9\n")
		self.assertEqual(written["street.tsv"], "name\tlocality\tpostal-code\taddresses\nGade\tA\t1000\t2\nGade\tA\t1001\t1\nAllé\tA\t1000\t1\n")

	def test_it_keeps_at_least_min_streets_streets(self) -> None:
		written = self.written(argparse.Namespace(street_share=0.1, min_streets=3))
		self.assertEqual(written["street.tsv"].count("\n"), 5)

	def test_the_address_weighs_its_house_numbers_by_the_counted_ones_and_prints_the_layout_and_letter_given(self) -> None:
		address = self.written(argparse.Namespace(street_share=1.0, min_streets=1), letter="{lower(1)}", layout="{street}")["address.json"]
		self.assertIn('"format": "{street}"', address)
		self.assertIn('{ "format": "{int(10,99)}{lower(1)}", "weight": 4 }', address)
		self.assertIn('"postal-code": "{l.street.postal-code}"', address)
		self.assertIn('{ "format": "{int(1,9)}", "weight": 1 }', address)

if __name__ == "__main__":
	unittest.main()
