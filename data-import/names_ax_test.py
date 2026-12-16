import unittest

from geo_test import script

names_ax = script("names-ax")


class Statbank(unittest.TestCase):
	def test_the_csv_is_read_as_windows_1252(self) -> None:
		body = '"förnamn","2025"\r\n"Åsa",120\r\n"Karl",592\r\n'.encode("cp1252")
		self.assertEqual(names_ax.statbank(body), [("Åsa", 120), ("Karl", 592)])


class Firsts(unittest.TestCase):
	def rows(self, counts: list[tuple[str, int]]) -> dict[tuple[str, str], int]:
		return {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in names_ax.firsts(counts, {"Anna"}, {"Karl"})}

	def test_a_published_name_keeps_its_count_under_the_sex_of_its_sheet(self) -> None:
		rows = self.rows([("Karl", 592), ("Anna", 298)])
		self.assertEqual(rows[("Karl", "m")], 592)
		self.assertEqual(rows[("Anna", "f")], 298)

	def test_a_name_on_neither_sheet_has_the_sex_the_script_states(self) -> None:
		rows = self.rows([("Karl", 592), ("Anna", 298), ("Ellen", 56), ("Alf", 61)])
		self.assertEqual(rows[("Ellen", "f")], 56)
		self.assertEqual(rows[("Alf", "m")], 61)

	def test_a_name_of_unstated_sex_stops_the_import(self) -> None:
		with self.assertRaises(SystemExit) as stop:
			self.rows([("Karl", 592), ("Anna", 298), ("Robin Zed", 50)])
		self.assertIn("Robin Zed", str(stop.exception))

	def test_a_recalled_name_weighs_less_than_every_published_one(self) -> None:
		rows = self.rows([("Karl", 592), ("Anna", 298)])
		recalled = [n for key, n in rows.items() if key not in {("Karl", "m"), ("Anna", "f")}]
		self.assertLess(max(recalled), 298)
		self.assertGreater(min(recalled), 0)


class Lasts(unittest.TestCase):
	def rows(self) -> dict[str, int]:
		rows = names_ax.lasts([("Karlsson", 1080), ("Nyman", 73)], {"Karlsson": 300, "Häger": 30, "Sundman": 90})
		self.assertNotIn("sex", rows[0])
		return {str(r["name"]): int(str(r["count"])) for r in rows}

	def test_a_name_of_the_national_list_keeps_that_count(self) -> None:
		self.assertEqual(self.rows()["Karlsson"], 1080)

	def test_a_name_only_the_municipalities_list_weighs_its_sum_there(self) -> None:
		self.assertEqual(self.rows()["Häger"], 30)

	def test_a_municipal_sum_never_passes_the_smallest_national_count(self) -> None:
		self.assertEqual(self.rows()["Sundman"], 73)


if __name__ == "__main__":
	unittest.main()
