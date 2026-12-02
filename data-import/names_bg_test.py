import unittest

from geo_test import script

names_bg = script("names-bg")


class Lasts(unittest.TestCase):
	def rows(self) -> dict[tuple[str, str], int]:
		return {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in names_bg.lasts()}

	def test_a_name_in_ov_or_ev_takes_an_a_for_a_woman(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("Иванов", "m")], 100000)
		self.assertEqual(rows[("Иванова", "f")], 100000)
		self.assertEqual(rows[("Георгиев", "m")], rows[("Георгиева", "f")])
		self.assertNotIn(("Иванов", "f"), rows)
		self.assertNotIn(("Иванова", "m"), rows)

	def test_a_name_in_ski_ends_in_ska_for_a_woman(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("Орешарски", "m")], rows[("Орешарска", "f")])
		self.assertNotIn(("Орешарски", "f"), rows)


class Feminine(unittest.TestCase):
	def test_a_name_of_another_ending_stays_as_it_is(self) -> None:
		self.assertEqual(names_bg.feminine("Кьосе"), "Кьосе")

	def test_the_endings_ov_ev_and_ski_change(self) -> None:
		self.assertEqual(
			[names_bg.feminine(n) for n in ("Петров", "Стоев", "Стамболийски")],
			["Петрова", "Стоева", "Стамболийска"],
		)


if __name__ == "__main__":
	unittest.main()
