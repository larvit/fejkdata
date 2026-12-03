import unittest

from geo_test import script

names_cy = script("names-cy")


class Lasts(unittest.TestCase):
	def rows(self) -> dict[tuple[str, str], int]:
		return {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in names_cy.lasts()}

	def test_a_name_in_the_genitive_is_the_same_under_both_sexes(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("Γεωργίου", "m")], 100000)
		self.assertEqual(rows[("Γεωργίου", "f")], 100000)
		self.assertEqual(rows[("Χαραλάμπους", "f")], 57735)

	def test_a_name_in_opoulos_takes_the_genitive_for_a_woman(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("Παπαδόπουλος", "m")], 37796)
		self.assertEqual(rows[("Παπαδοπούλου", "f")], 37796)
		self.assertNotIn(("Παπαδόπουλος", "f"), rows)
		self.assertNotIn(("Παπαδοπούλου", "m"), rows)

	def test_a_name_in_ides_takes_ou_for_a_woman(self) -> None:
		rows = self.rows()
		self.assertEqual(rows[("Χριστοδουλίδης", "m")], rows[("Χριστοδουλίδου", "f")])
		self.assertNotIn(("Χριστοδουλίδης", "f"), rows)


class Feminine(unittest.TestCase):
	def test_a_name_that_is_no_nominative_stays_as_it_is(self) -> None:
		self.assertEqual([names_cy.feminine(n) for n in ("Γεωργίου", "Σάββα", "Χαραλάμπους", "Μιχαήλ")], ["Γεωργίου", "Σάββα", "Χαραλάμπους", "Μιχαήλ"])

	def test_the_endings_opoulos_ides_adis_and_akis_change(self) -> None:
		self.assertEqual(
			[names_cy.feminine(n) for n in ("Παπαδόπουλος", "Παυλίδης", "Γεωργιάδης", "Νικολαΐδης", "Πιττάκης")],
			["Παπαδοπούλου", "Παυλίδου", "Γεωργιάδου", "Νικολαΐδου", "Πιττάκη"],
		)

	def test_a_nominative_of_another_ending_stops_the_import(self) -> None:
		with self.assertRaises(SystemExit):
			names_cy.feminine("Σιακόλας")


class Firsts(unittest.TestCase):
	def test_a_first_name_has_the_sex_of_its_list(self) -> None:
		rows = {(str(r["name"]), str(r["sex"])): int(str(r["count"])) for r in names_cy.firsts()}
		self.assertEqual(rows[("Μαρία", "f")], 100000)
		self.assertEqual(rows[("Ανδρέας", "m")], 100000)
		self.assertNotIn(("Ανδρέας", "f"), rows)


if __name__ == "__main__":
	unittest.main()
