import tempfile
import unittest
from pathlib import Path
from unittest import mock

from geo_test import script

phone_no = script("phone-no")


class Row(unittest.TestCase):
	def test_a_prefix_is_written_in_two_pairs_and_again_as_digits_only(self) -> None:
		self.assertEqual(phone_no.row(4000), {"prefix": "40 00", "prefix-digits": "4000"})
		self.assertEqual(phone_no.row(905), {"prefix": "09 05", "prefix-digits": "0905"})


class Main(unittest.TestCase):
	def test_each_table_holds_a_prefix_and_its_digits(self) -> None:
		register = (
			'"Fra","Til","Status","Kategori"\n'
			'"40 00 00 00","40 00 99 99","Tildelt","Mobilnummer"\n'
			'"21 00 00 00","21 00 99 99","Tildelt","Fastnettnummer"\n'
		)
		with tempfile.TemporaryDirectory() as folder:
			source, mobile, fixed = Path(folder, "E164.csv"), Path(folder, "mobile.tsv"), Path(folder, "fixed.tsv")
			source.write_text(register, encoding="utf-8-sig")
			argv = ["phone-no.py", "--source", str(source), "--out-mobile", str(mobile), "--out-fixed", str(fixed)]
			with mock.patch("sys.argv", argv):
				phone_no.main()
			written = [path.read_text(encoding="utf-8") for path in (mobile, fixed)]
		self.assertEqual(written, ["prefix\tprefix-digits\n40 00\t4000\n", "prefix\tprefix-digits\n21 00\t2100\n"])


if __name__ == "__main__":
	unittest.main()
