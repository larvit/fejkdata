import struct
import unittest

import xls

END, FATSECT, DIFSECT, FREE = 0xFFFFFFFE, 0xFFFFFFFD, 0xFFFFFFFC, 0xFFFFFFFF


def record(kind: int, body: bytes) -> bytes:
	return struct.pack("<HH", kind, len(body)) + body


def text(s: str, wide: bool = False) -> bytes:
	return struct.pack("<HB", len(s), int(wide)) + s.encode("utf-16-le" if wide else "latin-1")


def bof(kind: int) -> bytes:
	return record(0x0809, struct.pack("<HH", 0x0600, kind) + bytes(12))


def sheet_name(name: str) -> bytes:
	wide = any(ord(c) > 0xFF for c in name)
	return struct.pack("<BB", len(name), wide) + name.encode("utf-16-le" if wide else "latin-1")


def book(sheets: dict[str, list[bytes]], sst: list[bytes]) -> bytes:
	"""A BIFF8 workbook stream of the shared string table's records and a sheet of cell records for each name."""
	bodies = [bof(0x0010) + b"".join(cells) + record(0x000A, b"") for cells in sheets.values()]

	def head(offsets: list[int]) -> bytes:
		listed = b"".join(record(0x0085, struct.pack("<IH", at, 0) + sheet_name(name)) for at, name in zip(offsets, sheets))
		return bof(0x0005) + listed + b"".join(sst) + record(0x000A, b"")

	at, offsets = len(head([0] * len(sheets))), []
	for body in bodies:
		offsets.append(at)
		at += len(body)
	return head(offsets) + b"".join(bodies)


def entry(name: str, kind: int, start: int, size: int) -> bytes:
	coded = (name + "\0").encode("utf-16-le")
	return coded.ljust(64, b"\0") + struct.pack("<HBB", len(coded), kind, 1) + struct.pack("<III", FREE, FREE, FREE) + bytes(36) + struct.pack("<IQ", start, size)


def compound(stream: bytes, backwards: bool = False) -> bytes:
	"""An OLE2 file of 512-byte sectors holding the stream `Workbook`: the FAT, any DIFAT sectors listing FAT sectors
	past the header's 109, the directory, then the stream, whose sectors lie last to first in the file where backwards
	is set."""
	stream = stream.ljust(4096, b"\0")
	count = -(-len(stream) // 512)
	fats, difats = 1, 0
	while fats * 128 < fats + difats + 1 + count:
		fats += 1
		difats = -(-max(0, fats - 109) // 127)
	directory_at = fats + difats
	sectors = [stream[512 * i : 512 * (i + 1)].ljust(512, b"\0") for i in range(count)]
	chained = [directory_at + 2 + i for i in range(count - 1)] + [END]
	first = directory_at + 1
	if backwards:
		sectors.reverse()
		chained = [END] + [directory_at + 1 + i for i in range(count - 1)]
		first = directory_at + count
	fat = [FATSECT] * fats + [DIFSECT] * difats + [END] + chained
	listed = list(range(fats))
	difat = b""
	for i in range(difats):
		more = listed[109 + 127 * i : 109 + 127 * (i + 1)]
		difat += struct.pack("<128I", *more, *[FREE] * (127 - len(more)), fats + i + 1 if i + 1 < difats else END)
	header = bytes.fromhex("D0CF11E0A1B11AE1") + bytes(16) + struct.pack("<HHHHH", 0x3E, 3, 0xFFFE, 9, 6) + bytes(10)
	header += struct.pack("<IIIIIIII", fats, directory_at, 0, 4096, END, 0, fats if difats else END, difats)
	header += struct.pack("<109I", *listed[:109], *[FREE] * (109 - min(fats, 109)))
	directory = (entry("Root Entry", 5, END, 0) + entry("Workbook", 2, first, len(stream))).ljust(512, b"\0")
	return header + struct.pack(f"<{128 * fats}I", *fat, *[FREE] * (128 * fats - len(fat))) + difat + directory + b"".join(sectors)


def shared(*strings: bytes) -> bytes:
	return record(0x00FC, struct.pack("<II", len(strings), len(strings)) + b"".join(strings))


def label(row: int, col: int, index: int) -> bytes:
	return record(0x00FD, struct.pack("<HHHI", row, col, 0, index))


class Rows(unittest.TestCase):
	def test_reads_shared_strings_and_leaves_a_missing_cell_empty(self) -> None:
		data = compound(book({"A": [label(0, 0, 0), label(0, 2, 1), label(1, 1, 0)]}, [shared(text("Garcia"), text("Łódź", wide=True))]))
		self.assertEqual(list(xls.rows(data)), [["Garcia", "", "Łódź"], ["", "Garcia"]])

	def test_reads_a_string_split_across_a_continue_record(self) -> None:
		first = struct.pack("<II", 2, 2) + struct.pack("<HB", 6, 0) + b"Lop"
		rest = b"\x01" + "ez".encode("utf-16-le") + "é".encode("utf-16-le") + text("Sanz")
		data = compound(book({"A": [label(0, 0, 0), label(0, 1, 1)]}, [record(0x00FC, first), record(0x003C, rest)]))
		self.assertEqual(list(xls.rows(data)), [["Lopezé", "Sanz"]])

	def test_reads_numbers_as_written(self) -> None:
		number = record(0x0203, struct.pack("<HHHd", 0, 0, 0, 590938.0))
		whole = record(0x027E, struct.pack("<HHHI", 0, 1, 0, (20 << 2) | 2))
		hundredth = record(0x027E, struct.pack("<HHHI", 0, 2, 0, (4570 << 2) | 3))
		several = record(0x00BD, struct.pack("<HHHIHIH", 1, 0, 0, (7 << 2) | 2, 0, (8 << 2) | 2, 1))
		data = compound(book({"A": [number, whole, hundredth, several]}, [shared()]))
		self.assertEqual(list(xls.rows(data)), [["590938", "20", "45.7"], ["7", "8"]])

	def test_reads_the_sheet_named(self) -> None:
		data = compound(book({"A": [label(0, 0, 0)], "B": [label(0, 0, 1)]}, [shared(text("Ana"), text("Luis"))]))
		self.assertEqual(list(xls.rows(data, "B")), [["Luis"]])
		self.assertEqual(list(xls.rows(data)), [["Ana"]])

	def test_reads_a_stream_of_many_sectors_in_the_order_the_fat_chains_them(self) -> None:
		cells = [label(row, 0, row) for row in range(300)]
		data = compound(book({"A": cells}, [shared(*[text(f"name {row}") for row in range(300)])]), backwards=True)
		self.assertEqual(list(xls.rows(data)), [[f"name {row}"] for row in range(300)])

	def test_reads_a_file_whose_fat_sectors_are_listed_past_the_header(self) -> None:
		stream = book({"A": [label(0, 0, 0)]}, [shared(text("Ana"))]).ljust(7_200_000, b"\0")
		self.assertEqual(list(xls.rows(compound(stream, backwards=True))), [["Ana"]])

	def test_reads_a_table_as_excel_writes_it(self) -> None:
		"""More cells that use a shared string than there are strings, formatting runs and phonetic data after a string, a header split between two records,
		and characters split twice, the second time narrow after wide."""
		formatted = struct.pack("<HBHI", 3, 0x0C, 2, 6) + b"Ana" + bytes(2 * 4) + bytes(6)
		head = struct.pack("<II", 9, 3) + formatted + struct.pack("<H", 6)
		middle = struct.pack("<B", 1) + "Łódz".encode("utf-16-le")
		last = b"\x00ki" + text("Sanz")
		table = record(0x00FC, head) + record(0x003C, middle) + record(0x003C, last)
		data = compound(book({"A": [label(0, 0, 0), label(0, 1, 1), label(0, 2, 2)]}, [table]))
		self.assertEqual(list(xls.rows(data)), [["Ana", "Łódzki", "Sanz"]])

	def test_reads_an_rk_that_holds_a_double(self) -> None:
		def rk(col: int, value: float, hundredths: int) -> bytes:
			packed = struct.unpack("<Q", struct.pack("<d", value))[0] >> 32 | hundredths
			return record(0x027E, struct.pack("<HHHI", 0, col, 0, packed))

		data = compound(book({"A": [rk(0, 1.5, 0), rk(1, 250.0, 1)]}, [shared()]))
		self.assertEqual(list(xls.rows(data)), [["1.5", "2.5"]])

	def test_reads_a_sheet_named_outside_latin_1(self) -> None:
		data = compound(book({"A": [label(0, 0, 0)], "Łódź": [label(0, 0, 1)]}, [shared(text("Ana"), text("Luis"))]))
		self.assertEqual(xls.sheet_names(data), ["A", "Łódź"])
		self.assertEqual(list(xls.rows(data, "Łódź")), [["Luis"]])

	def test_reads_a_workbook_with_no_shared_strings_and_a_continued_record_of_another_kind(self) -> None:
		number = record(0x0203, struct.pack("<HHHd", 0, 0, 0, 7.0))
		data = compound(book({"A": [number]}, [record(0x00EB, b"ab"), record(0x003C, b"cd")]))
		self.assertEqual(list(xls.rows(data)), [["7"]])

	def test_refuses_a_file_that_is_not_a_compound_file(self) -> None:
		with self.assertRaisesRegex(ValueError, "not an xls"):
			list(xls.rows(b"PK\x03\x04" + bytes(600)))


if __name__ == "__main__":
	unittest.main()
