import io
import unittest
import zipfile

from geo_test import script

bsn_nl = script("bsn-nl")

TABLE = "urn:oasis:names:tc:opendocument:xmlns:table:1.0"
TEXT = "urn:oasis:names:tc:opendocument:xmlns:text:1.0"


def table(sheet: str, rows: list[list[str]]) -> str:
	cells = "".join("<table:table-row>" + "".join(f"<table:table-cell><text:p>{c}</text:p></table:table-cell>" for c in r) + "</table:table-row>" for r in rows)
	return f'<table:table table:name="{sheet}">{cells}</table:table>'


def ods(*tables: str) -> bytes:
	content = f'<o xmlns:table="{TABLE}" xmlns:text="{TEXT}">{"".join(tables)}</o>'
	out = io.BytesIO()
	with zipfile.ZipFile(out, "w") as z:
		z.writestr("content.xml", content)
	return out.getvalue()


class Numbers(unittest.TestCase):
	def test_it_keeps_the_general_test_numbers_that_pass_the_elfproef(self) -> None:
		body = ods(table("Test-BSN's", [
			["Beschrijving", "Waarde Test-BSN"],
			["Test-BSN 1", "000000012"],
			["Test-BSN 910", "999990019"],
			["Test-BSN 911", "999990020"],
			["Test-BSN 1692", "999998620"],
		]))
		self.assertEqual(bsn_nl.numbers(body), ["999990019", "999990020"])

	def test_a_number_on_another_sheet_is_left_out(self) -> None:
		body = ods(table("Test-BSN's", [["999990019"]]), table("Test-A-nummers", [["999990032"]]))
		self.assertEqual(bsn_nl.numbers(body), ["999990019"])

	def test_a_cell_holds_a_number_alone_bar_its_padding(self) -> None:
		body = ods(table("Test-BSN's", [[" 999990032 ", "999990044 vervallen"]]))
		self.assertEqual(bsn_nl.numbers(body), ["999990032"])

	def test_a_sheet_that_is_gone_stops_the_import(self) -> None:
		with self.assertRaises(SystemExit):
			bsn_nl.numbers(ods(table("Toelichting", [["Test-BSN 910", "999990019"]])))

	def test_a_sheet_with_no_test_number_stops_the_import(self) -> None:
		with self.assertRaises(SystemExit):
			bsn_nl.numbers(ods(table("Test-BSN's", [["Test-BSN 1", "000000012"]])))


if __name__ == "__main__":
	unittest.main()
