import struct
import unittest

import xls

END, FATSECT, FREE = 0xFFFFFFFE, 0xFFFFFFFD, 0xFFFFFFFF


def record(kind: int, body: bytes) -> bytes:
	return struct.pack("<HH", kind, len(body)) + body


def text(s: str, wide: bool = False) -> bytes:
	return struct.pack("<HB", len(s), int(wide)) + s.encode("utf-16-le" if wide else "latin-1")


def bof(kind: int) -> bytes:
	return record(0x0809, struct.pack("<HH", 0x0600, kind) + bytes(12))


def book(sheets: dict[str, list[bytes]], sst: list[bytes]) -> bytes:
	"""A BIFF8 workbook stream of the shared string table's records and a sheet of cell records for each name."""
	bodies = [bof(0x0010) + b"".join(cells) + record(0x000A, b"") for cells in sheets.values()]

	def head(offsets: list[int]) -> bytes:
		listed = b"".join(record(0x0085, struct.pack("<IHB", at, 0, len(name)) + b"\0" + name.encode("latin-1")) for at, name in zip(offsets, sheets))
		return bof(0x0005) + listed + b"".join(sst) + record(0x000A, b"")

	at, offsets = len(head([0] * len(sheets))), []
	for body in bodies:
		offsets.append(at)
		at += len(body)
	return head(offsets) + b"".join(bodies)


def entry(name: str, kind: int, start: int, size: int) -> bytes:
	coded = (name + "\0").encode("utf-16-le")
	return coded.ljust(64, b"\0") + struct.pack("<HBB", len(coded), kind, 1) + struct.pack("<III", FREE, FREE, FREE) + bytes(36) + struct.pack("<IQ", start, size)


def compound(stream: bytes) -> bytes:
	"""An OLE2 file of 512-byte sectors holding the stream `Workbook`: the FAT, the directory, then the stream."""
	stream = stream.ljust(4096, b"\0")
	count = -(-len(stream) // 512)
	fat = [FATSECT, END] + [3 + i for i in range(count - 1)] + [END]
	header = bytes.fromhex("D0CF11E0A1B11AE1") + bytes(16) + struct.pack("<HHHHH", 0x3E, 3, 0xFFFE, 9, 6) + bytes(10)
	header += struct.pack("<IIIIIIII", 1, 1, 0, 4096, END, 0, END, 0) + struct.pack("<109I", 0, *[FREE] * 108)
	directory = (entry("Root Entry", 5, END, 0) + entry("Workbook", 2, 2, len(stream))).ljust(512, b"\0")
	return header + struct.pack("<128I", *fat, *[FREE] * (128 - len(fat))) + directory + stream.ljust(count * 512, b"\0")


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

	def test_refuses_a_file_that_is_not_a_compound_file(self) -> None:
		with self.assertRaisesRegex(ValueError, "not an xls"):
			list(xls.rows(b"PK\x03\x04" + bytes(600)))


if __name__ == "__main__":
	unittest.main()
