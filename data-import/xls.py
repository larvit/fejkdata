"""The rows of an xls sheet: the cells of a BIFF8 workbook in an OLE2 compound file, as Excel 97 to 2003 wrote it."""
import struct
from collections.abc import Iterator

SIGNATURE = bytes.fromhex("D0CF11E0A1B11AE1")
BOF, EOF, CONTINUE, BOUNDSHEET, SST = 0x0809, 0x000A, 0x003C, 0x0085, 0x00FC
LABELSST, NUMBER, RK, MULRK = 0x00FD, 0x0203, 0x027E, 0x00BD
LAST_SECTOR = 0xFFFFFFFA


def workbook(data: bytes) -> bytes:
	"""The stream `Workbook` of a compound file. A stream under the mini stream's cutoff is not read."""
	if data[:8] != SIGNATURE:
		raise ValueError("not an xls file: no compound file signature")
	size = 1 << struct.unpack_from("<H", data, 30)[0]

	def sector(i: int) -> bytes:
		return data[(i + 1) * size : (i + 2) * size]

	fats, start = struct.unpack_from("<II", data, 44)
	difat = list(struct.unpack_from("<109I", data, 76))
	more = struct.unpack_from("<I", data, 68)[0]
	while more < LAST_SECTOR and len(difat) < fats:
		listed = struct.unpack(f"<{size // 4}I", sector(more))
		difat, more = difat + list(listed[:-1]), listed[-1]
	fat = [n for i in difat[:fats] for n in struct.unpack(f"<{size // 4}I", sector(i))]

	def chain(i: int) -> bytes:
		parts = []
		while i < LAST_SECTOR:
			parts.append(sector(i))
			i = fat[i]
		return b"".join(parts)

	directory = chain(start)
	for at in range(0, len(directory), 128):
		entry = directory[at : at + 128]
		if entry[: struct.unpack_from("<H", entry, 64)[0]] == "Workbook\0".encode("utf-16-le"):
			first, length = struct.unpack_from("<II", entry, 116)
			return chain(first)[:length]
	raise ValueError("not an xls file: no stream Workbook")


def records(stream: bytes, at: int = 0) -> Iterator[tuple[int, bytes]]:
	while at + 4 <= len(stream):
		kind, length = struct.unpack_from("<HH", stream, at)
		yield kind, stream[at + 4 : at + 4 + length]
		at += 4 + length


def shared_strings(parts: list[bytes]) -> list[str]:
	"""The strings of a shared string table, from its record and the CONTINUE records after it. A string's characters
	split between two records open the second with a flag byte, since each half may be one or two bytes a character."""
	part, at = 0, 8

	def take(n: int) -> bytes:
		nonlocal part, at
		got = b""
		while len(got) < n:
			if at == len(parts[part]):
				part, at = part + 1, 0
			piece = parts[part][at : at + n - len(got)]
			got, at = got + piece, at + len(piece)
		return got

	def characters(n: int, wide: int) -> str:
		nonlocal part, at
		got = ""
		while n:
			if at == len(parts[part]):
				part, at = part + 1, 1
				wide = parts[part][0] & 1
			width = 2 if wide else 1
			piece = parts[part][at : at + n * width]
			got, at, n = got + piece.decode("utf-16-le" if wide else "latin-1"), at + len(piece), n - len(piece) // width
		return got

	strings = []
	for _ in range(struct.unpack_from("<I", parts[0], 4)[0]):
		length, flags = struct.unpack("<HB", take(3))
		runs = struct.unpack("<H", take(2))[0] if flags & 8 else 0
		extra = struct.unpack("<I", take(4))[0] if flags & 4 else 0
		strings.append(characters(length, flags & 1))
		take(4 * runs + extra)
	return strings


def number(value: float) -> str:
	return str(int(value)) if value.is_integer() else repr(value)


def rk(packed: int) -> str:
	"""An RK number: an integer or the top 30 bits of a double, in hundredths where its lowest bit is set."""
	value = float(struct.unpack("<i", struct.pack("<I", packed))[0] >> 2) if packed & 2 else struct.unpack("<d", struct.pack("<Q", (packed & ~3) << 32))[0]
	return number(value / 100 if packed & 1 else value)


def cells(stream: bytes, at: int, strings: list[str]) -> Iterator[tuple[int, int, str]]:
	for kind, body in records(stream, at):
		if kind == EOF:
			return
		if kind in (LABELSST, NUMBER, RK, MULRK):
			row, col = struct.unpack_from("<HH", body)
		if kind == LABELSST:
			yield row, col, strings[struct.unpack_from("<I", body, 6)[0]]
		elif kind == NUMBER:
			yield row, col, number(struct.unpack_from("<d", body, 6)[0])
		elif kind == RK:
			yield row, col, rk(struct.unpack_from("<I", body, 6)[0])
		elif kind == MULRK:
			for i in range((len(body) - 6) // 6):
				yield row, col + i, rk(struct.unpack_from("<I", body, 6 + 6 * i)[0])


def sheets(stream: bytes) -> dict[str, int]:
	"""Each sheet's name and where its records start in the workbook's stream, in order."""
	found = {}
	for kind, body in records(stream):
		if kind == BOUNDSHEET:
			wide = body[7] & 1
			found[body[8 : 8 + body[6] * (2 if wide else 1)].decode("utf-16-le" if wide else "latin-1")] = struct.unpack_from("<I", body)[0]
		if kind == EOF:
			break
	return found


def sheet_names(data: bytes) -> list[str]:
	return list(sheets(workbook(data)))


def rows(data: bytes, sheet: str | None = None) -> Iterator[list[str]]:
	"""The rows holding a cell of an xls sheet named sheet, the first sheet by default, each a list of cell texts with
	an empty text for each column left out before a cell. Only strings and numbers are read, not formulas."""
	stream = workbook(data)
	table: list[bytes] = []
	open_table = False
	for kind, body in records(stream):
		open_table = kind == SST or (open_table and kind == CONTINUE)
		if open_table:
			table.append(body)
		if kind == EOF:
			break
	starts = sheets(stream)
	row_cells: dict[int, list[str]] = {}
	for row, col, text in cells(stream, starts[sheet] if sheet else next(iter(starts.values())), shared_strings(table) if table else []):
		got = row_cells.setdefault(row, [])
		got += [""] * (col + 1 - len(got))
		got[col] = text
	yield from (row_cells[row] for row in sorted(row_cells))
