"""Wikidata's family and given names (CC0): the written forms of a name that a register spells in letters alone, and how many people of a country bear each.

names-us.py, names-fr.py and names-es.py replace a register's spelling through this module: the Census writes surnames in
letters alone, and INSEE and Spain's INE write names without accents, so `Obrien` and `Lefevre` would ship though most of
their bearers write `O'Brien` and `Lefèvre`. An import gives each name's candidate spellings, and `bearers` counts the
distinct people of the country's citizenship whose family-name item, or given-name item for `given_bearers`, carries each
as its label, in the language or `mul`. A name item of a narrower kind, such as a male given name, counts too.

- A spelling replaces the name where at least `MIN_BEARERS` people have it and they are more than half of the people
  counted under all the forms tried. Otherwise the name stays as its register writes it. A floor of 3 lets two or three
  people decide a spelling, so it is 5, and both imports share it.
- Wikidata counts people with an article or an item, not bearers. Only the order between the spellings of one name is
  used, so a table's weights stay the register's counts.
- A name with a period, such as `St. John`, ships, since the rule asks how bearers write the name. `tsv.NAME`, which
  filters a register's own names before this choice, still refuses a period.
- Valid while Wikidata's name items carry the spellings and the registers keep writing names without them.
"""
import functools
import hashlib
import json
import urllib.parse
from collections.abc import Callable, Iterable, Mapping, Sequence

import source

ENDPOINT = "https://query.wikidata.org/sparql"
BATCH = 4000
MIN_BEARERS = 5
# The class of a name item and the property naming it on a person.
FAMILY, GIVEN = ("Q101352", "P734"), ("Q202444", "P735")

Bearers = Callable[[Iterable[str], str, str, str], dict[str, int]]


def question(labels: Sequence[str], language: str, country: str, kind: tuple[str, str] = FAMILY) -> bytes:
	"""A SPARQL query, as a form body, counting for each label the people of the country whose name of the kind carries that label in the language or in `mul`.
	A label is also asked with `’` for `'`, and both count as the label with `'`.
	The query runs in the order written: Wikidata's optimizer would start from every kind of family or given name, and time out."""
	forms = (form for label in labels for form in dict.fromkeys([label, label.replace("'", "’")]))
	values = " ".join(json.dumps(form, ensure_ascii=False) + "@" + tag for form in forms for tag in (language, "mul"))
	cls, prop = kind
	return urllib.parse.urlencode({"query": f"""
SELECT ?s (COUNT(DISTINCT ?p) AS ?people) WHERE {{
  hint:Query hint:optimizer "None".
  VALUES ?label {{ {values} }}
  ?n rdfs:label ?label; wdt:P31/wdt:P279* wd:{cls}.
  BIND(REPLACE(STR(?label), "’", "'") AS ?s)
  OPTIONAL {{ ?p wdt:{prop} ?n; wdt:P27 wd:{country}. }}
}} GROUP BY ?s"""}).encode()


def bearers(
	labels: Iterable[str], language: str, country: str, cache: str, fetch: Callable[..., bytes] = source.fetch, batch: int = BATCH, kind: tuple[str, str] = FAMILY
) -> dict[str, int]:
	"""How many people of the country (a Wikidata item such as `Q142`) bear a name of the kind carrying each label; a label that no name of it carries is missing."""
	asked = sorted(set(labels))
	bodies = [question(asked[i : i + batch], language, country, kind) for i in range(0, len(asked), batch)]

	def answer(body: bytes) -> dict[str, int]:
		name = "wikidata-names-" + hashlib.sha1(body).hexdigest()[:16] + ".json"
		got = fetch(ENDPOINT, cache, name, magic=b"{", data=body, headers={"Accept": "application/sparql-results+json"})
		return {b["s"]["value"]: int(b["people"]["value"]) for b in json.loads(got)["results"]["bindings"]}

	return {label: people for body in bodies for label, people in answer(body).items()}


given_bearers = functools.partial(bearers, kind=GIVEN)


def spelled(default: str, people: Mapping[str, int], floor: int) -> str:
	"""The form of a name that more than half of the people counted bear, if at least floor people do; else the default."""
	best = max(people, key=lambda form: (people[form], form), default=default)
	if people.get(best, 0) >= floor and 2 * people[best] > sum(people.values()):
		return best
	return default


def written(forms: Mapping[str, Sequence[str]], language: str, country: str, cache: str, ask: Bearers) -> dict[str, str]:
	"""Each name offered another form, mapped to the form that at least MIN_BEARERS of Wikidata's people of the country, and more than half of those counted, bear; else to the name itself."""
	offered = {name: [name, *others] for name, others in forms.items() if others}
	found = ask({form for each in offered.values() for form in each}, language, country, cache)
	return {name: spelled(name, {form: found.get(form, 0) for form in each}, MIN_BEARERS) for name, each in offered.items()}
