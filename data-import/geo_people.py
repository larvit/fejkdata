"""How a country's people are counted: a municipality's people shared out over the localities in it."""
import collections
from collections.abc import Iterable, Mapping

import geo


def sum_people(regions: Mapping[str, geo.Row], municipalities: Mapping[str, geo.Row], people: Mapping[str, int]) -> None:
	"""Sets each municipality's population to its code's count in people, and each region's to the sum over its municipalities."""
	for row in regions.values():
		row["population"] = 0
	for code, municipality in municipalities.items():
		municipality["population"] = people[code]
		regions[municipality["region"]]["population"] += people[code]



def most_addresses_first[K](in_municipality: Mapping[tuple[K, str], int]) -> list[tuple[tuple[K, str], int]]:
	"""in_municipality's items, the most addresses first, the lower municipality code first in a tie."""
	return sorted(in_municipality.items(), key=lambda kv: (-kv[1], kv[0][1]))


def home_municipalities[K](in_municipality: Mapping[tuple[K, str], int]) -> dict[K, str]:
	"""Each locality's municipality: the one holding most of its addresses, the lower code winning a tie.
	in_municipality maps (locality, municipality) to the addresses they share."""
	home: dict[K, str] = {}
	for (place, municipality), _ in most_addresses_first(in_municipality):
		home.setdefault(place, municipality)
	return home


def homes[K](in_municipality: Mapping[tuple[K, str], int], people: Mapping[str, int]) -> dict[K, tuple[str, int]]:
	"""Each locality's municipality and population. in_municipality maps (locality, municipality) to the addresses they
	share, and people maps a municipality to its population. A locality's municipality is home_municipalities'. Its
	population is each municipality's, shared out over that municipality's localities by their addresses there."""
	of_municipality: collections.Counter[str] = collections.Counter()
	share: dict[K, float] = collections.defaultdict(float)
	for (_, municipality), n in in_municipality.items():
		of_municipality[municipality] += n
	for (place, municipality), n in most_addresses_first(in_municipality):
		share[place] += people.get(municipality, 0) * n / of_municipality[municipality]
	return {place: (municipality, max(1, round(share[place]))) for place, municipality in home_municipalities(in_municipality).items()}


def every_counted(municipalities: Iterable[str], counts: Mapping[str, int]) -> None:
	"""Raises ValueError naming each municipality counts holds no count for."""
	missing = sorted(set(municipalities) - counts.keys())
	if missing:
		raise ValueError(f"the source gives no count for municipality {', '.join(missing)}")


def populations[K](addresses: Mapping[K, int], municipality_of: Mapping[K, str], counted: Mapping[K, int], people: Mapping[str, int], outside: Mapping[str, int] | None = None) -> dict[K, int]:
	"""The population of each locality in addresses, which maps it to its addresses: its count in counted, or else its
	share of the rest. The rest is what a municipality's people leave once its counted localities are taken away, shared
	out by addresses over its other localities and its addresses outside every locality. A locality holds at least one
	person."""
	rest = collections.Counter(people)
	for place, n in counted.items():
		if place in municipality_of:
			rest[municipality_of[place]] -= n
	uncounted = collections.Counter(outside or {})
	for place, n in addresses.items():
		if place not in counted:
			uncounted[municipality_of[place]] += n
	shares = {place: rest[municipality_of[place]] * n / uncounted[municipality_of[place]] for place, n in addresses.items() if place not in counted}
	return {place: max(1, counted[place] if place in counted else round(shares[place])) for place in addresses}
