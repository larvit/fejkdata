import unittest

from geo_test import script

phone_no = script("phone-no")


class Row(unittest.TestCase):
	def test_a_prefix_is_written_in_two_pairs_and_again_as_digits_only(self) -> None:
		self.assertEqual(phone_no.row(4000), {"prefix": "40 00", "prefix-digits": "4000"})
		self.assertEqual(phone_no.row(905), {"prefix": "09 05", "prefix-digits": "0905"})


if __name__ == "__main__":
	unittest.main()
