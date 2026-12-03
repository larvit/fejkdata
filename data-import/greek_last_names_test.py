import unittest

import greek_last_names


class FeminineTest(unittest.TestCase):
	def test_a_greek_last_name_takes_the_form_a_woman_bears(self) -> None:
		for man, woman in {
			"Παπαδόπουλος": "Παπαδοπούλου",
			"Χριστοδουλίδης": "Χριστοδουλίδου",
			"Γεωργιάδης": "Γεωργιάδου",
			"Νικολαΐδης": "Νικολαΐδου",
			"Παπαδάκης": "Παπαδάκη",
			"Πιττάκης": "Πιττάκη",
			"Ιωαννιδης": "Ιωαννιδου",
			"Γεωργιαδης": "Γεωργιαδου",
			"Μακρής": "Μακρή",
			"Καραγιάννης": "Καραγιάννη",
			"Παππάς": "Παππά",
			"Τσιμάρας": "Τσιμάρα",
			"Βλάχος": "Βλάχου",
			"Κατσαρός": "Κατσαρού",
		}.items():
			with self.subTest(man=man):
				self.assertEqual(greek_last_names.feminine(man), woman)

	def test_a_name_in_the_genitive_is_the_same_for_a_woman(self) -> None:
		for name in ("Γεωργίου", "Σάββα", "Χαραλάμπους", "Μιχαήλ"):
			with self.subTest(name=name):
				self.assertEqual(greek_last_names.feminine(name), name)

	def test_a_name_in_s_with_no_known_form_stops_the_import(self) -> None:
		with self.assertRaises(SystemExit):
			greek_last_names.feminine("Σπάρτις")


if __name__ == "__main__":
	unittest.main()
