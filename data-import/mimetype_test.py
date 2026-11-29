import unittest

from geo_test import script

mimetype = script("mimetype")


class Rows(unittest.TestCase):
	def test_an_iana_type_takes_its_first_extension(self) -> None:
		rows = list(mimetype.rows({"text/css": {"source": "iana", "extensions": ["css", "style"]}}))
		self.assertEqual(rows, [{"ext": ".css", "type": "text/css"}])

	def test_a_type_with_a_fixup_and_no_extensions_keeps_its_row(self) -> None:
		rows = list(mimetype.rows({"audio/mpeg": {"source": "iana"}}))
		self.assertEqual(rows, [{"ext": ".mp3", "type": "audio/mpeg"}])

	def test_a_type_with_no_extension_and_no_fixup_is_left_out(self) -> None:
		self.assertEqual(list(mimetype.rows({"text/x": {"source": "iana"}})), [])

	def test_a_type_iana_does_not_register_is_left_out(self) -> None:
		self.assertEqual(list(mimetype.rows({"text/x": {"source": "apache", "extensions": ["x"]}})), [])
