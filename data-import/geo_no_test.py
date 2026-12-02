import unittest

from geo_test import script

geo_no = script("geo-no")


class NoTally(unittest.TestCase):
	def test_a_street_counts_its_addresses_under_each_postnummer(self) -> None:
		t = geo_no.tally([("0150", "Oslo", "0301", "OSLO", "Storgata", 1, "", 59.9, 10.7), ("0184", "Oslo", "0301", "OSLO", "Storgata", 30, "", 59.9, 10.7), ("0184", "Oslo", "0301", "OSLO", "Storgata", 32, "B", 59.9, 10.7)])
		self.assertEqual(t.streets, {("Oslo", "Storgata", "0150"): 1, ("Oslo", "Storgata", "0184"): 2})


class NoStreetName(unittest.TestCase):
	def test_a_name_geo_refuses_is_refused(self) -> None:
		for name in ["Torget (Nord)", "Storgata  1", "All\u201avegen", "Bakkegata Bakkegata"]:
			with self.subTest(name=name):
				self.assertFalse(geo_no.street_name(name))

	def test_a_street_is_kept(self) -> None:
		for name in ["Storgata", "Kirkeveien", "Ole Bulls plass"]:
			with self.subTest(name=name):
				self.assertTrue(geo_no.street_name(name))
