import unittest

from geo_test import script

names_nl = script("names-nl")

OLD = "GemeenteCode;Initialen;Roepnaam;Tussenvoegsel;Achternaam;Woonplaats;Geslacht\n"
NEW = '"GemeenteCode";"Initialen";"Roepnaam";"Tussenvoegsel";"Achternaam";"Woonplaats";"Geslacht"\n'


def old(first: str, between: str, last: str, sex: str, n: int, town: str = "Onnen") -> str:
	"""n persons as the 2022 list writes them, each with their own initials."""
	return "".join(f"1;{i}.;{first};{between};{last};{town};{sex}\n" for i in range(n))


def new(first: str, between: str, last: str, sex: str, n: int, town: str = "Onnen") -> str:
	return "".join(f'"1";"{i}.";"{first}";"{between}";"{last}";"{town}";"{sex}"\n' for i in range(n))


def lists(*rows: str) -> list[bytes]:
	return [("﻿" + r).encode() for r in rows]


def firsts(files: list[bytes]) -> dict[tuple[str, str], int]:
	return {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in names_nl.firsts(names_nl.people(files))}


def lasts(files: list[bytes]) -> dict[str, int]:
	return {str(r["name"]): int(str(r["count"])) for r in names_nl.lasts(names_nl.people(files))}


class People(unittest.TestCase):
	def test_a_candidate_on_both_lists_counts_once(self) -> None:
		files = lists(OLD + old("Jan", "de", "Vries", "m", 5), NEW + new("Jan", "de", "Vries", "male", 5))
		self.assertEqual(firsts(files), {("Jan", "m"): 5})
		self.assertEqual(lasts(files), {"de Vries": 5})

	def test_a_candidate_on_both_lists_counts_the_name_the_later_one_writes(self) -> None:
		files = lists(OLD + old("Willem", "", "Smit", "m", 5), NEW + new("Wim", "", "Smit", "male", 5))
		self.assertEqual(firsts(files), {("Wim", "m"): 5})

	def test_the_sex_one_list_leaves_out_comes_from_the_other(self) -> None:
		files = lists(OLD + old("Eva", "", "Smit", "", 5), NEW + new("Eva", "", "Smit", "female", 5))
		self.assertEqual(firsts(files), {("Eva", "f"): 5})

	def test_the_same_initials_and_name_in_two_towns_are_two_candidates(self) -> None:
		files = lists(OLD + old("Jan", "", "Smit", "m", 5, "Ee"), NEW + new("Jan", "", "Smit", "male", 5, "Ede"))
		self.assertEqual(firsts(files), {("Jan", "m"): 10})

	def test_a_tussenvoegsel_in_other_capitals_is_the_same_candidate(self) -> None:
		files = lists(OLD + old("Jan", "van", "Dam", "m", 5), NEW + new("Jan", "Van", "Dam", "male", 5))
		self.assertEqual(lasts(files), {"Van Dam": 5})


class Firsts(unittest.TestCase):
	def test_each_list_writes_a_sex_its_own_way(self) -> None:
		files = lists(OLD + old("Anne", "", "Bos", "v", 3, "Ede") + old("Anne", "", "Bos", "m", 6, "Epe"), NEW + new("Anne", "", "Bos", "female", 2, "Ee"))
		self.assertEqual(firsts(files), {("Anne", "f"): 5, ("Anne", "m"): 6})

	def test_a_candidate_with_no_sex_counts_no_first_name(self) -> None:
		files = lists(OLD + old("Kim", "", "Mulder", "", 9), NEW + new("Jan", "", "Mulder", "male", 5, "Ee"))
		self.assertEqual(firsts(files), {("Jan", "m"): 5})

	def test_a_name_that_four_candidates_bear_is_dropped(self) -> None:
		files = lists(OLD + old("Wim", "", "Dekker", "m", 4), NEW + new("Wim", "", "Dekker", "male", 4))
		self.assertEqual(firsts(files), {})
		self.assertEqual(lasts(files), {})


class Lasts(unittest.TestCase):
	def test_a_name_loses_its_padding_and_takes_a_straight_apostrophe(self) -> None:
		files = lists(NEW + new(" Jan ", "", "D’Angelo", "male", 5))
		self.assertEqual(firsts(files), {("Jan", "m"): 5})
		self.assertEqual(lasts(files), {"D'Angelo": 5})

	def test_two_spellings_that_as_many_write_settle_on_one(self) -> None:
		rows = [new("Jo", "", "McKay", "male", 3, "Ee"), new("Jo", "", "Mckay", "male", 3, "Ede")]
		self.assertEqual(lasts(lists(NEW + rows[0] + rows[1])), {"Mckay": 6})
		self.assertEqual(lasts(lists(NEW + rows[1] + rows[0])), {"Mckay": 6})

	def test_a_last_name_holds_its_tussenvoegsel_as_most_write_it(self) -> None:
		files = lists(OLD + old("Jan", "van 't", "Hof", "m", 5), NEW + new("Els", "Van 't", "Hof", "female", 2, "Ee"))
		self.assertEqual(lasts(files), {"van 't Hof": 7})

	def test_a_last_name_counts_candidates_of_either_sex_and_none(self) -> None:
		files = lists(OLD + old("Jan", "", "Visser", "", 3), NEW + new("Els", "", "Visser", "female", 2, "Ee"))
		self.assertEqual(lasts(files), {"Visser": 5})

	def test_a_name_that_is_not_one_is_dropped(self) -> None:
		files = lists(OLD + old("J.J.", "", "A.", "m", 6), NEW + new("Jan", "", "Meijer", "male", 5, "Ee"))
		self.assertEqual(firsts(files), {("Jan", "m"): 5})
		self.assertEqual(lasts(files), {"Meijer": 5})


if __name__ == "__main__":
	unittest.main()
