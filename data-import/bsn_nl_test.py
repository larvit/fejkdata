import io
import unittest
import zipfile

from geo_test import script

bsn_nl = script("bsn-nl")

TABLE = "urn:oasis:names:tc:opendocument:xmlns:table:1.0"
TEXT = "urn:oasis:names:tc:opendocument:xmlns:text:1.0"


def ods(sheet: str, rows: list[list[str]]) -> bytes:
	cells = "".join("<table:table-row>" + "".join(f"<table:table-cell><text:p>{c}</text:p></table:table-cell>" for c in r) + "</table:table-row>" for r in rows)
	content = f'<o xmlns:table="{TABLE}" xmlns:text="{TEXT}"><table:table table:name="{sheet}">{cells}</table:table></o>'
	out = io.BytesIO()
	with zipfile.ZipFile(out, "w") as z:
		z.writestr("content.xml", content)
	return out.getvalue()


class Numbers(unittest.TestCase):
	def test_it_keeps_the_general_test_numbers_that_pass_the_elfproef(self) -> None:
		body = ods("Test-BSN's", [
			["Beschrijving", "Waarde Test-BSN"],
			["Test-BSN 1", "000000012"],
			["Test-BSN 910", "999990019"],
			["Test-BSN 911", "999990020"],
			["Test-BSN 1692", "999998620"],
		])
		self.assertEqual(bsn_nl.numbers(body), ["999990019", "999990020"])

	def test_a_sheet_that_is_gone_stops_the_import(self) -> None:
		with self.assertRaises(SystemExit):
			bsn_nl.numbers(ods("Toelichting", [["Test-BSN 910", "999990019"]]))


if __name__ == "__main__":
	unittest.main()
