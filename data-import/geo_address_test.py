import collections
import unittest

import geo_address


class AddressJson(unittest.TestCase):
	def test_a_lettered_number_draws_its_letter_with_the_template_given(self) -> None:
		self.assertIn('{ "format": "{int(1,9)}{lower(1)}", "weight": 3 }', geo_address.address_json(collections.Counter({(0, True): 3}), "{lower(1)}"))

	def test_a_lettered_number_draws_an_upper_case_letter_where_no_template_is_given(self) -> None:
		self.assertIn('{ "format": "{int(1,9)}{upper(1)}", "weight": 3 }', geo_address.address_json(collections.Counter({(0, True): 3})))

	def test_the_address_ends_with_its_municipality_and_region(self) -> None:
		self.assertTrue(geo_address.address_json(collections.Counter({(0, False): 3})).endswith(
			'  "locality": "{l.name}",\n'
			'  "municipality": "{l..municipality.name}",\n  "region": "{l..municipality..region.name}"\n}\n'
		))

	def test_an_address_prints_the_postal_code_of_the_street_it_draws(self) -> None:
		got = geo_address.address_json(collections.Counter({(0, False): 3}))
		self.assertIn('  "street": "{.locality as l}{l.street.name}",\n', got)
		self.assertIn('  "postal-code": "{l.street.postal-code}",\n', got)


class NumberRange(unittest.TestCase):
	def test_a_number_counts_under_the_range_it_falls_in(self) -> None:
		for number, lettered, want in [(9, False, (0, False)), (10, True, (1, True)), (999, False, (2, False)), (1000, True, (3, True))]:
			with self.subTest(number=number):
				self.assertEqual(geo_address.number_range(number, lettered), want)
