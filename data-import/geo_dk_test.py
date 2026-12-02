import unittest

from geo_test import script

geo_dk = script("geo-dk")


class Parsed(unittest.TestCase):
	def test_an_address_is_its_postnummer_postdistrikt_kommune_street_number_and_letter(self) -> None:
		self.assertEqual(geo_dk.parsed("Dalsgårdsvej 7B, Dalsgård, 8963 Auning", "7B", "0706-0287"), ("8963", "Auning", "0706", "Dalsgårdsvej", 7, "B"))

	def test_a_label_that_does_not_open_with_a_street_and_its_number_is_none(self) -> None:
		for label, number in [("74, 8660 Skanderborg", "74"), ("Vestergade 12, 8000 Aarhus C", "14"), ("Vestergade 12-14, 8000 Aarhus C", "12-14"), ("Vestergade 12", "12")]:
			with self.subTest(label=label):
				self.assertIsNone(geo_dk.parsed(label, number, "0751-0001"))


class DkTally(unittest.TestCase):
	def test_a_street_geo_refuses_counts_for_its_place_and_codes_and_for_no_street(self) -> None:
		addresses = [("8000", "Aarhus", "0751", street, 12, "") for street in ["Vestergade", "Kolonihaverne Ved Lykkesholmsvej (Nord)", "Vestergade  Syd"]]
		counted = geo_dk.tally(addresses)
		self.assertEqual(dict(counted.streets), {("Aarhus", "Vestergade", "8000"): 1})
		self.assertEqual(dict(counted.codes["Aarhus"]), {"8000": 3})
