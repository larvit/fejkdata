"""Rebuild data/is_IS/first-name.tsv and last-name.tsv: the first names from Statistics Iceland's tables of the commonest names and a language model's recall, the last names from the recall.

    data-import/names-is.py [--cache DIR] [--out DIR] [--men URL_OR_FILE] [--women URL_OR_FILE]

- The tables MAN11101 and MAN11111 of Statistics Iceland (CC BY 4.0, "Statistics Iceland") count the people living in
  Iceland on 1 January 2023 by each first name, for the commonest 100 men's names and 101 women's. A name spelt in
  several ways is counted as one, under the spelling of its first; the script keeps that spelling and the whole count.
- Every other first name is a language model's recall of a name common in Iceland: the tables publish nothing below
  their commonest. A list holds the commoner names from the most to the least common, then a line `=`, then the rarer
  ones. A commoner name, ranked on from the first rank after the published ones, has the smallest published count times
  the number of published names over its rank, and the rarer ones share the count of the last rank. These counts are
  estimates, not published figures. A name given to both sexes, such as `Blær`, is in both lists.
- Icelanders bear their father's name, not a family's, so no open file counts last names. A last name is a recalled
  father's name with `son` under `m` and its daughters' form under `f`, and the two share one count: 100000 over the
  square root of the rank of the father's name, and the rarer ones share the count of the last rank. These counts are
  estimates too.
"""
import argparse
import json
import re
import sys
from collections.abc import Sequence
from pathlib import Path
from typing import Any

import recalled_names
import source
import tsv

PXWEB = "https://px.hagstofa.is/pxen/api/v1/en/Ibuar/Faeddirdanir/Nofn/"
OUT = Path(__file__).resolve().parent.parent / "data" / "is_IS"
CACHE = Path(__file__).resolve().parent / "cache"
JSON = {"Content-Type": "application/json"}
TOP = 100000
LABEL = re.compile(r"^\d+(-\d+)? ([^ /]+)(/[^ /]+)* \([^)]*\)$")

MEN_RECALLED = """
Hjalti Sigfús Þorgeir Guðlaugur Gunnlaugur Eggert Finnur Geir Gestur Hannes
Heiðar Hreinn Ingi Júlíus Lárus Njáll Sigurbjörn Skúli Valur Vignir
Víðir Þór Ægir Aðalsteinn Agnar Alfreð Elías Erlingur Eiður Guðbjörn
Gústaf Hrafn Hallgrímur Hjörtur Kolbeinn Markús Oddur Rögnvaldur Sæmundur Sigþór
Smári Sölvi Torfi Trausti Vilhjálmur Þráinn Þröstur Viðar Hermann Gylfi
=
Leifur Blær Bergur Böðvar Arngrímur Ottó Pálmi Rafn Sigmar Svavar
Sveinbjörn Þórhallur Hjörleifur Hilmir Ævar Freyr Bjartur Orri Logi Máni
Nökkvi Tristan Óðinn Víkingur Breki Hlöðver Hallur Jóel Benjamín Samúel
Ríkharður Grímur Þorvaldur Ásmundur Hrólfur Magni Dýri Ármann Bragi Gunnþór
Hallgeir Hallbjörn Hjálmar Hólmar Hávarður Ketill Kormákur Kristleifur Lúðvík Oddgeir
Rúrik Sigtryggur Steingrímur Tumi Valgeir Þorbergur Þorleifur
"""

WOMEN_RECALLED = """
Gunnhildur Þuríður Svanhildur Sigurlaug Jakobína Guðfinna Hallgerður Ingveldur Ólafía Kristbjörg
Sigurveig Þorbjörg Oddný Sesselja Sif Svava Vilborg Brynhildur Hallfríður Jórunn
Lovísa Arndís Bergþóra Dóra Eyrún Fríða Gréta Guðmunda Guðríður Hallbera
Hjálmfríður Jenný Kamilla Lísa Magnea Nanna Ólína Rut Salóme Snæfríður
Valdís Þorgerður Ylfa Þyrí Ingigerður Petrína Gyða Hlín Sólrún Sigga
=
Álfheiður Blær Droplaug Eir Heiðrún Iðunn Védís Ugla Kolfinna Ragna
Árdís Bára Ósk Salvör Álfrún Ágústína Bjarney Bergljót Dís Dagbjört
Eyja Fjóla Freydís Guðbjartey Hafrún Hrund Hanney Hugrún Una Júlíana
Kristveig Líf Lind Nína Rán Sigrid Silja Sóllilja Steina Sunneva
Svala Tara Hlíf Vala Vera Þórhildur Þórey Þrúður Yrsa Ösp
"""

# Father's names that end in `son` in the genitive's own form, from the commonest to the rarest; the rarer follow the line `=`.
LAST_RECALLED = """
Jónsson Sigurðsson Guðmundsson Gunnarsson Ólafsson Einarsson Magnússon Stefánsson Kristjánsson Björnsson
Jóhannsson Árnason Þorsteinsson Bjarnason Eiríksson Pétursson Helgason Haraldsson Jónasson Ragnarsson
Karlsson Kristinsson Hallgrímsson Sveinsson Guðjónsson Davíðsson Þórðarson Benediktsson Ingason Valdimarsson
Friðriksson Georgsson Þórarinsson Baldursson Gíslason Hjartarson Halldórsson Rúnarsson Vilhjálmsson Steinarsson
Kjartansson Hermannsson Axelsson Birgisson Hilmarsson Garðarsson Hauksson Sverrisson Tómasson Egilsson
Finnsson Geirsson Gestsson Grétarsson Guðlaugsson Gunnlaugsson Harðarson Ingólfsson Ingvarsson Tryggvason
Pálsson Reynisson Sigfússon Skúlason Snorrason Steinsson Þorvaldsson Viðarsson Þorgeirsson Jakobsson
=
Aðalsteinsson Agnarsson Alfreðsson Andrason Arason Arnarsson Atlason Böðvarsson Brynjarsson Danielsson
Eiðsson Elíasson Elvarsson Emilsson Erlingsson Guðbjörnsson Gústafsson Hannesson Heiðarsson Hjaltason
Hjörleifsson Hrafnsson Hreinsson Ívarsson Júlíusson Kárason Lárusson Leifsson Matthíasson Njálsson
Óskarsson Sigurbjörnsson Valsson Vignisson Víðisson Ægisson Ólason Þráinsson Sæmundsson Rögnvaldsson
Oddsson Torfason Eggertsson Bergsson Kolbeinsson Jónatansson Ásgeirsson Ársælsson Hafsteinsson Guðnason
"""


def published(cube: dict[str, Any]) -> list[tuple[str, int]]:
	"""The rows (name, count) of a table of the commonest names, in the order of its ranks; a name the table lists twice with one count is kept once, and one with two counts exits."""
	if cube["id"] != ["Rank", "Unit"] or list(cube["dimension"]["Unit"]["category"]["label"].values()) != ["Number"]:
		sys.exit(f"the table answers {cube['id']} with the units {cube['dimension']['Unit']['category']['label']}, not its Rank and the Number of bearers")
	category = cube["dimension"]["Rank"]["category"]
	rows: dict[str, int] = {}
	for code, count in zip(sorted(category["index"], key=category["index"].get), cube["value"]):
		match = LABEL.match(category["label"][code])
		if not match:
			sys.exit(f"the rank {category['label'][code]!r} is not a rank, a name and its place a year before")
		name = category["label"][code].split(" ")[1].split("/")[0]
		if rows.setdefault(name, count) != count:
			sys.exit(f"the table counts {name} as {rows[name]} and as {count}")
	if not rows:
		sys.exit("the table gives no name")
	return list(rows.items())


def ranked(top: Sequence[tuple[str, int]], recalled: str, what: str) -> list[tuple[str, int]]:
	"""The rows (name, count) of a list: the published names as published, the commoner recalled names in order, then the rarer recalled ones, which share a count."""
	ordered, rarer = recalled_names.split(what, recalled, [name for name, _ in top])
	smallest = min(n for _, n in top)
	rows = list(top)
	for rank, name in enumerate(ordered, start=len(top) + 1):
		rows.append((name, smallest * len(top) // rank))
	last = smallest * len(top) // (len(top) + len(ordered))
	return rows + [(name, last) for name in rarer]


DAUGHTERS = {"Sigurðsson": "Sigurðardóttir", "Magnússon": "Magnúsdóttir", "Sigfússon": "Sigfúsdóttir"}


def daughter(son: str) -> str:
	"""The daughters' form of a father's name ending in `son`: `dóttir` for its `son`, save the three names of DAUGHTERS, which drop a letter or spell the father's genitive in full."""
	if son in DAUGHTERS:
		return DAUGHTERS[son]
	if not son.endswith("son"):
		sys.exit(f"the last name {son} does not end in son")
	return son[:-3] + "dóttir"


def lasts() -> list[dict[str, object]]:
	"""The rows (name, sex, count) of the last names: each recalled father's name under m, and its daughters' form under f with the same count."""
	rows = recalled_names.weighted("last names", LAST_RECALLED, TOP)
	return [{"name": name, "sex": sex, "count": n} for son, n in rows for sex, name in (("m", son), ("f", daughter(son)))]


def query(unit: str) -> bytes:
	"""The request for every rank of a table and its unit `unit`, as json-stat2."""
	body = [{"code": "Unit", "selection": {"filter": "item", "values": [unit]}}]
	return json.dumps({"query": body, "response": {"format": "json-stat2"}}).encode()


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--men", default=PXWEB + "Nofnkk/MAN11101.px")
	p.add_argument("--women", default=PXWEB + "Nofnkvk/MAN11111.px")
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	men = published(json.loads(source.fetch(a.men, a.cache, "hagstofa-MAN11101.json", magic=b"{", data=query("Fjoldi"), headers=JSON)))
	women = published(json.loads(source.fetch(a.women, a.cache, "hagstofa-MAN11111.json", magic=b"{", data=query("0"), headers=JSON)))
	first = [{"name": n, "sex": "m", "count": c} for n, c in ranked(men, MEN_RECALLED, "men's names")]
	first += [{"name": n, "sex": "f", "count": c} for n, c in ranked(women, WOMEN_RECALLED, "women's names")]
	out = Path(a.out)
	out.mkdir(parents=True, exist_ok=True)
	tsv.write(out / "first-name.tsv", ["name", "sex", "count"], sorted(first, key=lambda r: (str(r["name"]), str(r["sex"]))))
	tsv.write(out / "last-name.tsv", ["name", "sex", "count"], sorted(lasts(), key=lambda r: (str(r["name"]), str(r["sex"]))))


if __name__ == "__main__":
	main()
