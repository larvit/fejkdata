import io
import unittest
import zipfile
from xml.sax.saxutils import escape

import xlsx


def book(rows: list[dict[str, str]], sheet: str = "Sheet1") -> bytes:
	"""A workbook of one sheet; each row maps a column letter to the cell's text, and a column it leaves out is no cell."""
	return sheets({sheet: rows})


def sheets(by_name: dict[str, list[dict[str, str]]]) -> bytes:
	"""A workbook of a sheet for each name, in order, each holding its rows as book takes them."""
	strings: list[str] = []
	main = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
	rel = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	out = io.BytesIO()
	with zipfile.ZipFile(out, "w") as z:
		listed, targets = "", ""
		for i, (sheet, rows) in enumerate(by_name.items(), 1):
			xml_rows = []
			for n, row in enumerate(rows, 1):
				cells = ""
				for col, text in row.items():
					if text not in strings:
						strings.append(text)
					cells += f'<c r="{col}{n}" t="s"><v>{strings.index(text)}</v></c>'
				xml_rows.append(f'<row r="{n}">{cells}</row>')
			z.writestr(f"xl/worksheets/sheet{i}.xml", f'<worksheet xmlns="{main}"><sheetData>' + "".join(xml_rows) + "</sheetData></worksheet>")
			listed += f'<sheet name="{escape(sheet)}" sheetId="{i}" r:id="rId{i}"/>'
			targets += f'<Relationship Id="rId{i}" Target="worksheets/sheet{i}.xml"/>'
		z.writestr("xl/workbook.xml", f'<workbook xmlns="{main}" xmlns:r="{rel}"><sheets>{listed}</sheets></workbook>')
		z.writestr("xl/_rels/workbook.xml.rels", f'<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">{targets}</Relationships>')
		z.writestr("xl/sharedStrings.xml", f'<sst xmlns="{main}">' + "".join(f"<si><t>{escape(s)}</t></si>" for s in strings) + "</sst>")
	return out.getvalue()


class Rows(unittest.TestCase):
	def test_a_row_lists_its_cells_in_order_and_skips_a_column_it_leaves_out(self) -> None:
		data = book([{"A": "a", "C": "c"}, {"B": "b"}])
		self.assertEqual(list(xlsx.rows(data)), [["a", "c"], ["b"]])

	def test_an_aligned_row_holds_an_empty_text_for_each_column_it_leaves_out(self) -> None:
		data = book([{"A": "a", "C": "c"}, {"C": "d"}, {"B": "b"}])
		self.assertEqual(list(xlsx.rows(data, aligned=True)), [["a", "", "c"], ["", "", "d"], ["", "b"]])

	def test_a_column_past_z_takes_its_place_in_base_26(self) -> None:
		self.assertEqual([xlsx.column(ref) for ref in ("A1", "Z9", "AA1", "AB12", "BA3")], [0, 25, 26, 27, 52])
		data = book([{"AB": "x"}])
		self.assertEqual(list(xlsx.rows(data, aligned=True)), [[""] * 27 + ["x"]])

	def test_a_sheet_is_found_by_its_name(self) -> None:
		self.assertEqual(list(xlsx.rows(book([{"A": "x"}], "top"), "top")), [["x"]])


if __name__ == "__main__":
	unittest.main()
