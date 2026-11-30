import unittest

from geo_test import script


class DefaultOutputs(unittest.TestCase):
	def assert_shipped(self, name: str) -> None:
		outputs = script(name).OUTPUTS
		self.assertTrue(outputs)
		self.assertEqual([str(out) for out in outputs.values() if not out.is_file()], [])

	def test_phone_de_writes_tables_de_DE_ships(self) -> None:
		self.assert_shipped("phone-de")

	def test_phone_dk_writes_tables_da_DK_ships(self) -> None:
		self.assert_shipped("phone-dk")

	def test_phone_lt_writes_a_table_lt_LT_ships(self) -> None:
		self.assert_shipped("phone-lt")

	def test_phone_us_writes_the_table_en_US_ships(self) -> None:
		self.assert_shipped("phone-us")

	def test_phone_no_writes_tables_nb_NO_ships(self) -> None:
		self.assert_shipped("phone-no")
