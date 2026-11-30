import tempfile
import unittest
from pathlib import Path
from unittest import mock

from geo_test import script

phone_us = script("phone-us")

HEADER = "NPA_ID,type_of_code,ASSIGNABLE,EXPLANATION,RESERVED,ASSIGNED,ASSIGNMENT_DT,USE,LOCATION,COUNTRY,IN_SERVICE,IN_SERVICE_DT\n"


def listing(*rows: str) -> bytes:
	"""A report of NANPA's NPA database: its date line, its header, and each row as `NPA,USE,LOCATION,COUNTRY,IN_SERVICE`."""
	lines = []
	for row in rows:
		npa, use, location, country, in_service = row.split(",")
		lines.append(f"{npa},General Purpose Code,Yes,,No,Yes,,{use},{location},{country},{in_service},")
	return ("File Date,11/30/2026\n" + HEADER + "\n".join(lines) + "\n").encode()


class AreaRows(unittest.TestCase):
	def test_a_row_is_each_geographic_us_code_in_service_in_order(self) -> None:
		rows = phone_us.area_rows(listing("212,G,NY,US,Y", "201,G,NJ,US,Y"))
		self.assertEqual(rows, [{"area": "201"}, {"area": "212"}])

	def test_a_code_of_another_country_is_no_row(self) -> None:
		self.assertEqual(phone_us.area_rows(listing("416,G,ON,CANADA,Y", "876,G,,JAMAICA,Y", "212,G,NY,US,Y")), [{"area": "212"}])

	def test_a_non_geographic_code_is_no_row(self) -> None:
		self.assertEqual(phone_us.area_rows(listing("500,N,NANP AREA,US,Y", "800,N,,,Y", "212,G,NY,US,Y")), [{"area": "212"}])

	def test_a_code_not_in_service_is_no_row(self) -> None:
		self.assertEqual(phone_us.area_rows(listing("451,G,,US,N", "212,G,NY,US,Y")), [{"area": "212"}])

	def test_a_territory_is_a_row_since_the_report_gives_its_country_as_the_us(self) -> None:
		self.assertEqual(phone_us.area_rows(listing("787,G,PR,US,Y")), [{"area": "787"}])


class Main(unittest.TestCase):
	def run_main(self, report: bytes) -> None:
		with tempfile.TemporaryDirectory() as folder:
			source, out = Path(folder, "report.csv"), Path(folder, "phone-area.tsv")
			source.write_bytes(report)
			with mock.patch("sys.argv", ["phone-us.py", "--source", str(source), "--out", str(out)]):
				phone_us.main()

	def test_a_report_with_another_count_of_codes_is_refused(self) -> None:
		with self.assertRaises(SystemExit):
			self.run_main(listing("212,G,NY,US,Y"))


if __name__ == "__main__":
	unittest.main()
