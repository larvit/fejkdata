import unittest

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

	def test_the_count_the_report_gave_on_2026_11_30_is_pinned(self) -> None:
		self.assertEqual(phone_us.AREA_CODES, 378)


if __name__ == "__main__":
	unittest.main()
