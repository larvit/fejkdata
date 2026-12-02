"""A country's address template, weighing its house numbers by range."""
from collections.abc import Mapping

# The address a country prints unless its importer passes another.
LAYOUT = "{street} {street-number}\\n{postal-code} {locality}"
# The template that draws a house number's delivery letter unless an importer passes another.
UPPER = "{upper(1)}"
NUMBER_RANGES = ((1, 9), (10, 99), (100, 999), (1000, 9999))


def number_range(number: int, lettered: bool) -> tuple[int, bool]:
	"""The key address_json counts a house number under: its range's index in NUMBER_RANGES, and whether a letter follows."""
	return next(i for i, (_, top) in enumerate(NUMBER_RANGES) if number <= top), lettered


def address_json(numbers: Mapping[tuple[int, bool], int], letter: str = UPPER, layout: str = LAYOUT) -> str:
	"""A country's address, its street-number choice weighted by numbers, which counts house numbers by number_range.
	letter is the template that draws a number's delivery letter, and layout the format that prints the address.
	The postal code is the one in the drawn street's row, as geo.paired_streets writes it."""
	items = ",\n".join(
		f'    {{ "format": "{{int({low},{top})}}{letter if lettered else ""}", "weight": {numbers[(i, lettered)]} }}'
		for lettered in (False, True) for i, (low, top) in enumerate(NUMBER_RANGES) if numbers[(i, lettered)]
	)
	return (
		f'{{\n  "format": "{layout}",\n'
		'  "street": "{.locality as l}{l.street.name}",\n'
		f'  "street-number": [\n{items}\n  ],\n'
		f'  "postal-code": "{{l.street.postal-code}}",\n  "locality": "{{l.name}}",\n'
		'  "municipality": "{l..municipality.name}",\n  "region": "{l..municipality..region.name}"\n}\n'
	)
