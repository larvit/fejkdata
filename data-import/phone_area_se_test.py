import unittest

from geo_test import script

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


if __name__ == "__main__":
	unittest.main()
