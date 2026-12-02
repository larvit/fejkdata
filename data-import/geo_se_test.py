import unittest

from geo_test import script

geo_se = script("geo-se")


class SeStreetName(unittest.TestCase):
	def test_a_description_of_streets_is_not_a_street(self) -> None:
		self.assertFalse(geo_se.street_name("Kvartersvägar och parkeringsvägar på Lars Kaggsgatan"))

	def test_a_name_geo_refuses_is_refused(self) -> None:
		for name in ["All\u201avägen", "Syre\u00b4nvägen", "Rönnerums bygata Rönnerums bygata"]:
			with self.subTest(name=name):
				self.assertFalse(geo_se.street_name(name))

	def test_an_odd_name_is_kept(self) -> None:
		for name in ["S:t Eriks gata", "M/S Nadias väg", "Natt och Dags väg", "af Klints väg"]:
			with self.subTest(name=name):
				self.assertTrue(geo_se.street_name(name))
