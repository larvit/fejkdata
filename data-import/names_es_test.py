import tempfile
import unittest
from collections.abc import Callable, Iterable

from geo_test import script

names_es = script("names-es")


def wikidata(counts: dict[str, int], asked: list[str] | None = None) -> Callable[[Iterable[str], str, str, str], dict[str, int]]:
	def ask(labels: Iterable[str], language: str, country: str, cache: str) -> dict[str, int]:
		assert (language, country) == ("es", "Q29")
		if asked is not None:
			asked.extend(labels)
		return {label: counts[label] for label in labels if label in counts}

	return ask


class Capitalised(unittest.TestCase):
	def test_each_word_of_a_name_starts_with_a_capital_and_so_does_the_word_after_an_apostrophe(self) -> None:
		self.assertEqual(names_es.capitalised("MARIA CARMEN"), "Maria Carmen")
		self.assertEqual(names_es.capitalised("D'ANGELO"), "D'Angelo")
		self.assertEqual(names_es.capitalised("MUÑOZ"), "Muñoz")

	def test_a_particle_before_another_word_stays_in_lower_case(self) -> None:
		self.assertEqual(names_es.capitalised("DE LA FUENTE"), "de la Fuente")
		self.assertEqual(names_es.capitalised("DEL VALLE"), "del Valle")
		self.assertEqual(names_es.capitalised("PUIG I SOLER"), "Puig i Soler")


class Names(unittest.TestCase):
	def test_a_name_under_the_floor_or_not_in_letters_goes(self) -> None:
		with tempfile.TemporaryDirectory() as cache:
			self.assertEqual(
				names_es.lasts([("GARCIA", 1000), ("NEL·LO", 400), ("RARO", 33)], 34, cache, wikidata({})),
				[{"name": "Garcia", "count": 1000}],
			)

	def test_a_word_takes_the_accent_most_spanish_bearers_on_wikidata_write(self) -> None:
		found = {"García": 90, "Garcia": 10, "Lopez": 9, "López": 3, "Fernández": 4, "Argüelles": 6}
		with tempfile.TemporaryDirectory() as cache:
			self.assertEqual(
				names_es.lasts([("GARCIA", 1000), ("LOPEZ", 900), ("FERNANDEZ", 800), ("ARGUELLES", 700)], 34, cache, wikidata(found)),
				[{"name": "Argüelles", "count": 700}, {"name": "Fernandez", "count": 800}, {"name": "García", "count": 1000}, {"name": "Lopez", "count": 900}],
			)

	def test_a_word_of_a_longer_name_takes_its_accent_too(self) -> None:
		found = {"María": 100, "Jesús": 50, "José": 50}
		rows = {"f": [("MARIA JESUS", 5000)], "m": [("JOSE MARIA", 4000), ("JOSE", 6000)]}
		with tempfile.TemporaryDirectory() as cache:
			self.assertEqual(
				names_es.firsts(rows, 22, cache, wikidata(found)),
				[{"name": "José", "sex": "m", "count": 6000}, {"name": "José María", "sex": "m", "count": 4000}, {"name": "María Jesús", "sex": "f", "count": 5000}],
			)

	def test_only_a_word_200_people_or_more_bear_is_asked(self) -> None:
		asked: list[str] = []
		with tempfile.TemporaryDirectory() as cache:
			self.assertEqual(
				names_es.lasts([("BAEZ", 199), ("SAEZ", 100), ("DE SAEZ", 100)], 34, cache, wikidata({"Báez": 50, "Sáez": 50}, asked)),
				[{"name": "Baez", "count": 199}, {"name": "Sáez", "count": 100}, {"name": "de Sáez", "count": 100}],
			)
		self.assertNotIn("Báez", asked)
		self.assertIn("Sáez", asked)


if __name__ == "__main__":
	unittest.main()
