import unittest

from geo_test import script

geo_us = script("geo-us")


class UsCountyRanges(unittest.TestCase):
	def test_a_street_counts_its_address_ranges_under_each_zcta_and_that_zctas_place(self) -> None:
		ranges = [{"TLID": "1", "ZIP": "11111"}, {"TLID": "1", "ZIP": "22222"}, {"TLID": "2", "ZIP": "11112"}, {"TLID": "3", "ZIP": "99999"}]
		names = [
			{"TLID": "1", "FULLNAME": "Main St", "PAFLAG": "P"},
			{"TLID": "2", "FULLNAME": "Main St", "PAFLAG": "P"},
			{"TLID": "2", "FULLNAME": "I- 95", "PAFLAG": "P"},
			{"TLID": "1", "FULLNAME": "Old Rd", "PAFLAG": "A"},
			{"TLID": "3", "FULLNAME": "Far St", "PAFLAG": "P"},
		]
		addresses, streets = geo_us.county_ranges(ranges, names, {"11111": "A", "11112": "A", "22222": "B"})
		self.assertEqual(addresses, {"11111": 1, "22222": 1, "11112": 1})
		self.assertEqual(streets, {("A", "Main St", "11111"): 1, ("A", "Main St", "11112"): 1, ("B", "Main St", "22222"): 1})


class UsStreetName(unittest.TestCase):
	def test_a_highway_and_a_name_geo_refuses_are_not_streets(self) -> None:
		for name in ["I- 95", "Route 9", "Addison Ln,", "Village Ridge Road(Private)", "Island Avenue (Glp)"]:
			with self.subTest(name=name):
				self.assertFalse(geo_us.street_name(name))

	def test_a_fraction_and_an_apostrophe_are_kept(self) -> None:
		for name in ["10 1/2 St NW", "O'Brien St", "Main Street"]:
			with self.subTest(name=name):
				self.assertTrue(geo_us.street_name(name))
