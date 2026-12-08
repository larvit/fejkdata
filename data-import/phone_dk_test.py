import unittest

from geo_test import script

phone_dk = script("phone-dk")


class Row(unittest.TestCase):
	def test_a_prefix_is_written_as_two_digits_and_one_and_again_as_digits_only(self) -> None:
		self.assertEqual(phone_dk.row(342), {"prefix": "34 2", "prefix-digits": "342"})


if __name__ == "__main__":
	unittest.main()
