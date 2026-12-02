"""The rows of an xlsx sheet."""
import io
import xml.etree.ElementTree as ET
import zipfile
from collections.abc import Iterator

NS = {"m": "http://schemas.openxmlformats.org/spreadsheetml/2006/main", "r": "http://schemas.openxmlformats.org/officeDocument/2006/relationships"}


def column(ref: str) -> int:
	"""The index of the column a cell reference such as `AB12` names, 0 for `A`."""
	n = 0
	for ch in ref:
		if not ch.isalpha():
			break
		n = n * 26 + ord(ch) - 64
	return n - 1


def rows(data: bytes, sheet: str | None = None, aligned: bool = False) -> Iterator[list[str]]:
	"""The rows of an xlsx sheet named sheet, the first sheet by default, each a list of cell texts. A sheet leaves out a cell with no content: its row lists only the others, unless aligned, which puts an empty text for each column left out before a cell."""
	z = zipfile.ZipFile(io.BytesIO(data))
	strings = ["".join(t.text or "" for t in si.iter("{" + NS["m"] + "}t")) for si in ET.fromstring(z.read("xl/sharedStrings.xml")).findall("m:si", NS)]
	rels = {r.attrib["Id"]: r.attrib["Target"] for r in ET.fromstring(z.read("xl/_rels/workbook.xml.rels"))}
	sheets = {s.get("name"): rels[s.attrib["{" + NS["r"] + "}id"]] for s in ET.fromstring(z.read("xl/workbook.xml")).iter("{" + NS["m"] + "}sheet")}
	target = sheets[sheet] if sheet else next(iter(sheets.values()))
	for row in ET.fromstring(z.read("xl/" + target)).findall(".//m:row", NS):
		cells: list[str] = []
		for c in row.findall("m:c", NS):
			v = c.find("m:v", NS)
			if aligned:
				cells += [""] * (column(c.attrib["r"]) - len(cells))
			cells.append("" if v is None or v.text is None else strings[int(v.text)] if c.get("t") == "s" else v.text)
		yield cells
