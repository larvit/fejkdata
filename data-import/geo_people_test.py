import unittest

import geo_people


class Homes(unittest.TestCase):
	def test_a_locality_lives_where_most_of_its_addresses_are_and_shares_each_municipalitys_people(self) -> None:
		in_municipality = {("Alby", "0101"): 30, ("Alby", "0147"): 10, ("Borg", "0147"): 10}
		self.assertEqual(geo_people.homes(in_municipality, {"0101": 300, "0147": 200}), {"Alby": ("0101", 400), "Borg": ("0147", 100)})

	def test_the_lower_code_wins_a_tie(self) -> None:
		self.assertEqual(geo_people.homes({("Alby", "0200"): 5, ("Alby", "0100"): 5}, {"0100": 10, "0200": 10}), {"Alby": ("0100", 20)})

	def test_a_locality_holds_at_least_one_person(self) -> None:
		self.assertEqual(geo_people.homes({("Alby", "0100"): 1, ("Borg", "0100"): 999}, {"0100": 100})["Alby"], ("0100", 1))


class HomeMunicipalities(unittest.TestCase):
	def test_a_locality_lives_where_most_of_its_addresses_are(self) -> None:
		self.assertEqual(geo_people.home_municipalities({("Alby", "0101"): 30, ("Alby", "0147"): 10, ("Borg", "0147"): 10}), {"Alby": "0101", "Borg": "0147"})

	def test_the_lower_code_wins_a_tie(self) -> None:
		self.assertEqual(geo_people.home_municipalities({("Alby", "0200"): 5, ("Alby", "0100"): 5}), {"Alby": "0100"})


class Populations(unittest.TestCase):
	def test_a_counted_locality_keeps_its_count(self) -> None:
		self.assertEqual(geo_people.populations({"A": 10}, {"A": "01"}, {"A": 70}, {"01": 500}), {"A": 70})

	def test_the_rest_of_a_municipalitys_people_is_shared_out_by_addresses_over_its_other_localities(self) -> None:
		addresses, municipality_of = {"A": 10, "B": 30, "C": 10, "D": 5}, {"A": "01", "B": "01", "C": "01", "D": "02"}
		self.assertEqual(geo_people.populations(addresses, municipality_of, {"A": 100, "D": 9}, {"01": 500, "02": 9}), {"A": 100, "B": 300, "C": 100, "D": 9})

	def test_a_counted_locality_with_no_address_still_takes_its_people_from_the_rest(self) -> None:
		self.assertEqual(geo_people.populations({"B": 4}, {"A": "01", "B": "01"}, {"A": 100}, {"01": 150}), {"B": 50})

	def test_addresses_outside_every_locality_take_their_share(self) -> None:
		self.assertEqual(geo_people.populations({"B": 10}, {"B": "01"}, {}, {"01": 400}, {"01": 30}), {"B": 100})

	def test_a_locality_holds_at_least_one_person(self) -> None:
		self.assertEqual(geo_people.populations({"A": 3, "B": 3}, {"A": "01", "B": "01"}, {"A": 0}, {"01": 0}), {"A": 1, "B": 1})

	def test_counted_localities_that_outnumber_their_municipality_leave_no_one_to_share(self) -> None:
		self.assertEqual(geo_people.populations({"B": 3}, {"A": "01", "B": "01"}, {"A": 90}, {"01": 80}), {"B": 1})


class SumPeople(unittest.TestCase):
	def test_a_municipality_takes_its_people_and_a_region_sums_its_municipalities(self) -> None:
		regions = {"1": {"code": "1"}, "2": {"code": "2"}}
		municipalities = {"01": {"region": "1"}, "02": {"region": "1"}, "03": {"region": "2"}}
		geo_people.sum_people(regions, municipalities, {"01": 5, "02": 7, "03": 2})
		self.assertEqual(([m["population"] for m in municipalities.values()], [r["population"] for r in regions.values()]), ([5, 7, 2], [12, 2]))

	def test_a_region_with_no_municipality_has_no_people(self) -> None:
		regions = {"1": {"code": "1"}}
		geo_people.sum_people(regions, {}, {})
		self.assertEqual(regions["1"]["population"], 0)
