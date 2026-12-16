import unittest

from geo_test import script

edge_names = script("edge-names")


def entity(labels: dict[str, str], native: str | None = None) -> dict[str, object]:
	claims = {} if native is None else {"P1705": [{"mainsnak": {"datavalue": {"value": {"text": native, "language": "ru"}}}}]}
	return {"labels": {k: {"value": v} for k, v in labels.items()}, "claims": claims}


class Rows(unittest.TestCase):
	def rows(self, found: dict[str, object]) -> list[dict[str, str]]:
		result: list[dict[str, str]] = edge_names.rows([("Cyrillic", "ru", "Q1", "Мария")], found)
		return result

	def test_a_row_takes_the_english_label_as_its_romanized_spelling(self) -> None:
		for found in (entity({"en": "Mariya"}, "Мария"), entity({"en": "Mariya", "ru": "Мария"})):
			with self.subTest(found=found):
				self.assertEqual(self.rows({"Q1": found}), [{"name": "Мария", "script": "Cyrillic", "romanized": "Mariya"}])

	def test_an_item_that_does_not_name_it_so_exits(self) -> None:
		with self.assertRaises(SystemExit):
			self.rows({"Q1": entity({"en": "Mariya", "ru": "Марья"}, "Марья")})

	def test_an_item_with_no_english_label_exits(self) -> None:
		with self.assertRaises(SystemExit):
			self.rows({"Q1": entity({"ru": "Мария"}, "Мария")})

	def test_every_name_it_does_not_find_is_reported(self) -> None:
		with self.assertRaises(SystemExit) as raised:
			edge_names.rows([("Greek", "el", "Q2", "Μαρία"), ("Greek", "el", "Q3", "Ελένη")], {})
		self.assertIn("Q2", str(raised.exception))
		self.assertIn("Q3", str(raised.exception))


if __name__ == "__main__":
	unittest.main()
