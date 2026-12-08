import re
import tempfile
import unittest
from pathlib import Path
from unittest import mock

from geo_test import script

phone_lt = script("phone-lt")


def digits_of(template: str) -> int:
	template = re.sub(r"\{digits\((\d)\)\}", lambda m: "x" * int(m.group(1)), template)
	return len(re.sub(r"\{int\(\d,\d\)\}", "x", template).replace(" ", ""))


class Subscriber(unittest.TestCase):
	def test_a_three_digit_area_code_leaves_five_digits_in_one_group(self) -> None:
		self.assertEqual(phone_lt.subscriber(3), "{digits(5)}")

	def test_a_two_digit_area_code_leaves_two_and_four_digits(self) -> None:
		self.assertEqual(phone_lt.subscriber(2), "{digits(2)} {digits(4)}")

	def test_a_one_digit_area_code_leaves_three_and_four_digits(self) -> None:
		self.assertEqual(phone_lt.subscriber(1), "{digits(3)} {digits(4)}")

	def test_the_digits_the_plan_fixes_open_the_first_group_as_a_choice(self) -> None:
		self.assertEqual(phone_lt.subscriber(2, "{int(4,5)}", 1), "{int(4,5)}{digits(1)} {digits(4)}")
		self.assertEqual(
			phone_lt.subscriber(1, "2{int(0,7)}", 2), "2{int(0,7)}{digits(1)} {digits(4)}"
		)


class Rows(unittest.TestCase):
	def test_a_row_is_one_area_code_with_its_trunk_zero(self) -> None:
		rows = phone_lt.rows()
		self.assertEqual(len(rows), 47)
		for row in rows:
			self.assertEqual(row["area"], "0" + row["ndc"])

	def test_every_area_and_its_subscriber_number_make_eight_digits(self) -> None:
		for row in phone_lt.rows():
			self.assertEqual(digits_of(row["ndc"] + row["subscriber"]), 8, row["area"])

	def test_a_row_links_to_the_length_of_its_subscriber_numbers(self) -> None:
		for row in phone_lt.rows():
			self.assertEqual(int(row["phone-subscriber-length"]), digits_of(row["subscriber"]), row["area"])

	def test_a_row_starts_its_subscriber_numbers_with_the_digits_the_plan_fixes_or_any_digit(self) -> None:
		starts = {row["area"]: row["subscriber-start"] for row in phone_lt.rows()}
		self.assertEqual(starts["05"], "2{int(0,7)}")
		self.assertEqual(starts["045"], "{int(4,5)}")
		self.assertEqual(starts["037"], "{digits(1)}")
		self.assertEqual(starts["0310"], "{digits(1)}")
		for row in phone_lt.rows():
			self.assertTrue(row["subscriber"].startswith(row["subscriber-start"].replace("{digits(1)}", "{digits(")), row["area"])


class Main(unittest.TestCase):
	def test_the_table_holds_each_row_s_subscriber_start_and_length(self) -> None:
		with tempfile.TemporaryDirectory() as folder:
			out = Path(folder, "phone-fixed-prefix.tsv")
			with mock.patch("sys.argv", ["phone-lt.py", "--out", str(out)]):
				phone_lt.main()
			lines = out.read_text(encoding="utf-8").splitlines()
		self.assertEqual(lines[:2], [
			"area\tname\tndc\tsubscriber\tsubscriber-start\tphone-subscriber-length",
			"05\tVilnius\t5\t2{int(0,7)}{digits(1)} {digits(4)}\t2{int(0,7)}\t7",
		])


if __name__ == "__main__":
	unittest.main()
