import tempfile
import unittest
from pathlib import Path
from unittest import mock

from geo_test import script

phone_dk = script("phone-dk")


class Row(unittest.TestCase):
	def test_a_prefix_is_written_as_two_digits_and_one_and_again_as_digits_only(self) -> None:
		self.assertEqual(phone_dk.row(342), {"prefix": "34 2", "prefix-digits": "342"})


class Main(unittest.TestCase):
	def test_each_table_holds_a_prefix_and_its_digits(self) -> None:
		with tempfile.TemporaryDirectory() as folder:
			mobile, fixed = Path(folder, "mobile.tsv"), Path(folder, "fixed.tsv")
			with mock.patch("sys.argv", ["phone-dk.py", "--out-mobile", str(mobile), "--out-fixed", str(fixed)]):
				phone_dk.main()
			mobile_lines = mobile.read_text(encoding="utf-8").splitlines()
			fixed_lines = fixed.read_text(encoding="utf-8").splitlines()
		self.assertEqual(mobile_lines[0], "prefix\tprefix-digits")
		self.assertIn("34 2\t342", mobile_lines)
		self.assertEqual(fixed_lines[:2], ["prefix\tprefix-digits", "32 1\t321"])


if __name__ == "__main__":
	unittest.main()
