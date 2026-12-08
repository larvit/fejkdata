import tempfile
import unittest
from pathlib import Path

from geo_test import script

import tsv

phone_area_se = script("phone-area-se")


class PageLines(unittest.TestCase):
	def test_reads_the_top_line_first_and_each_line_s_runs_left_to_right(self) -> None:
		content = (
			b"BT 1 0 0 1 120 700 Tm [(Wor) -3 (ld)] TJ ET\n"
			b"BT 1 0 0 1 50 700 Tm [(Hello )] TJ ET\n"
			b"BT 1 0 0 1 50 800.2 Tm [(Top \\(1\\))] TJ ET\n"
		)
		self.assertEqual(phone_area_se.page_lines(content), ["Top (1)", "Hello World"])


class AreaRows(unittest.TestCase):
	def test_a_row_links_to_the_lengths_its_subscriber_numbers_take(self) -> None:
		plan = [(str(100 + i), 9, 8) for i in range(263)] + [("8", 9, 7)]
		text = "".join(f"{ndc} (NDC) {longest} {shortest} Geographic number - Area code for Place " for ndc, longest, shortest in plan)
		rows = {row["area"]: row for row in phone_area_se.area_rows(text + "2024-01-08 ")}
		self.assertEqual(rows["0100"]["subscriber"], "{.phone-subscriber.digits-5-6}")
		self.assertEqual(rows["0100"]["phone-subscriber-length"], "5-6")
		self.assertEqual(rows["08"]["phone-subscriber-length"], "6-8")

	def test_the_written_columns_hold_the_link_to_the_lengths(self) -> None:
		text = "".join(f"{100 + i} (NDC) 9 8 Geographic number - Area code for Place " for i in range(264))
		with tempfile.TemporaryDirectory() as folder:
			out = Path(folder, "phone-area.tsv")
			tsv.write(out, phone_area_se.COLUMNS, phone_area_se.area_rows(text + "2024-01-08 "), templates=("subscriber",))
			lines = out.read_text(encoding="utf-8").splitlines()
		self.assertEqual(lines[:2], [
			"area\tndc\tname\tsubscriber\tphone-subscriber-length",
			"0100\t100\tPlace\t{.phone-subscriber.digits-5-6}\t5-6",
		])


if __name__ == "__main__":
	unittest.main()
