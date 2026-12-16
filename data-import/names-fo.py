"""Rebuild data/fo_FO/first-name.tsv and last-name.tsv from Hagstova's counts, filled out with a language model's recall.

    data-import/names-fo.py [--out DIR]

- The counts are those of Statistics Faroe Islands (Hagstova Føroya) for 2023, under CC BY 4.0: the tables that its
  page of names embeds, of the 72 commonest men's and the 70 commonest women's given names, first or second, and the
  55 commonest surnames. Its statbank's API refused the request.
- No open bulk file of every name exists, so the rest of each table is a language model's recall of names common in
  the Faroe Islands, in order from the most to the least common, then a line `=`, then the rarer ones. A recalled name
  has the smallest published count of its list times the number of published names over its rank, and the rarer ones
  the last ranked name's. These counts are estimates. Valid until Hagstova publishes every name.
- A surname that opens with a word of one letter, such as `á Neystabø` or `í Dali`, is left out, since a name of a
  table is words of two letters or more.
"""
import json
import re
import sys
from pathlib import Path

import recalled_names
import source

OUT = Path(__file__).resolve().parent.parent / "data" / "fo_FO"
CACHE = Path(__file__).resolve().parent / "cache"
NAMES = "https://hagstova.fo/en/population/population/names"
MEN, WOMEN, SURNAMES = "IB05026_M12_NAVN50", "IB05046_K12_NAVN50", "IB05052_E1_NAVN50"

WOMEN_RECALLED = """
Sunniva Turið Turid Ragnhild Ingrid Helga Karen Sanna Sissal Lena
Lisa Inga Jórunn Kristin Halla Arna Ásta Erla Unn Una
Ragna Marianna Marianne Katrina Tina Mette Nanna Mia Sara Sofía
Sofie Julia Emilia Olivia Lilja Nina Mona Solveig Sólveig Gunnhild
Hildur Brynja Bryndís Áslaug Steinvør Hallgerð Hallvør Eyðgerð Ólavía Poula
Margun Marna Malena Jógvanna Jónhild Signhild Símunn Katja Cecilia Charlotte
Camilla Julie Jenny Anne Kirsten Hanne Susan Christina Dorit Elsebeth
Ester Astrid Agnes Alma Dagny Dagmar Gudrun
=
Beata Bergljót Bertha Bettina Birna Bjarta Carina Dorthea Durid Elisa
Elsebet Fía Fríðrun Guðny Gyðja Henny Herborg Hervør Hilma Ingunn
Irena Isabella Jana Jancy Jette Jytte Kamilla Kristjana Lilian Lina
Linnea Lone Louisa Lovisa Lucia Magga Magnhild Margit Margretha Mariann
Marin Martha Mathilda May Mikkalina Mirja Oddný Orðrún Rakel Rigmor
Rita Siri Sigga Sigrið Silvia Stella Súnva Svanhild Tanja Tórunn
Ulla Vibeke Vigdis Vivian Ylva Yrsa Ásrið Ingrun Jóhanne Kristianna
Liljan Ólavina Vinnie Winnie Annelise Bodil Britta Edel Else Gerda
Gurli Helle Inge Ingeborg Kitty Lene Marlene Merete Nancy Pia
Rikke Tove Vera Josefina Aleksandra Anette Arndís Asta Berit Britt
Dóra Ellen Frida Hallbera Janne Jonna Karina Laila Lisbeth Liva
Maja Marja Marit Rannveig Ria Rós Sif Signý Tordis Tora
Turda Vilborg
"""

MEN_RECALLED = """
Atli Bartal Hjalti Steintór Trygvi Sverri Sámal Mortan Niclas Jóannis
Erik Thomas Christian Michael Daniel Dan Kim Lars Henrik Frank
Brian Mikkjal Mikael Jacob Joen Jóan Hákun Harald Ísak Ari
Áki Baldur Benni Bjarki Bjørn Bragi Brynjar Dagur Einar Eirikur
Elis Emil Finnur Flóvin Gísli Gunnleygur Hallbjørn Hergeir Ingvar Kjartan
Knút Klæmint Marius Meinhard Oddur Oliver Noah Liam William Lukas
Sakarias Sjúrði Sunnleif Suni Sunni Tóki Torfinn Tórður Tórstein Uni
Vagnur Virgar Øssur
=
Aksel Aleksandur Alex Anders Andri Annfinn Arnold Arnbjørn Ásbjørn Ásgeir
Asmund Beinir Bergtór Birgar Bjarti Dagfinn Dávur Eiler Eilif Eli
Erland Evald Eyðbjørn Eyðfinn Frants Fridi Frimann Gilli Gudni Gutti
Haraldur Helge Herálvur Ivan Jaspur Jensa Jóanis Jóhannes Jóhannus Jónhard
Jónsvein Jørgen Kaj Kristen Kristoffur Laurits Lenvur Lias Magnar Mads
Nicolai Óðin Olaf Ove Pálli Per Rasmus Ragnvald Reiði Ronni
Rubek Sigmund Sigert Signar Símin Steingrím Svein Sólbjartur Valdemar Vilhelm
Vitus Øystein Absalon Adrian Albert Alfred Arthur Bertil Bobby Carl
Dennis Edvard Egil Elmar Eric Felix Finn Gert Gormur Herluf
Herman Hilmar Holger Ingolf Johnny Jonathan Jonleif Kenneth Kent Kristoffer
Leon Mark Nils Oskar Rene Richard Rolant Rubin Steffan Svend
Theodor Torben Victor Arni Ásmundur Dánial
"""

LASTS_RECALLED = """
Restorff Reinert Matras Patursson Debes Hoydal Winther Arge Bærentsen Lydersen
Mouritsen Kallsberg Nattestad Eysturoy Ellefsen Gregersen Guttesen Hammershaimb Henriksen Kristiansen
Kruse Lassen Lisberg Lindenskov Niclassen Nicodemussen Skaale Skaalum Skorini Thorsteinsson
Vestergaard Waagstein Weyhe Ziska Øster Absalonsen Andersen Antoniussen Benjaminsen Christophersen
Clementsen Frandsen Fredriksen Gudmundsen Hermansen Kjærbæk Klein Knudsen Martinsen Michelsen
Jóannesarson Jónsson Steintórsson Petersson Hansson Jógvansson Olavsson Mortansson Gislason Garðarsson
Kass Kragh Skov Strøm Tausen Wang
=
Adolfsen Albertsen Arnoldsen Arnskov Bertholdsen Biskopstø Bláberg Brimnes Dalsgarð Dimon
Djurholm Durhuus Elttør Fjallstein Foldbo Franksen Gaard Gaardbo Garðalíð Glerfoss
Gullklett Hansdóttir Hedinsson Hellisá Herup Højsted Isfeld Justesen Laksáfoss Leo
Lervig Luklaksen Matthiesen Næs Rein Rouch Rubeksen Ryggi Sandberg Skarðhamar
Skálagarð Stórá Tórshamar Tórgarð Tróndheim Tvørfoss Vágsheyg Vilhelmsen Wardum Ziskason
Østerø Ingibertsen Emilsen Evensen Thorleifsen Øregaard Ósá Dalbø Hovgaard Ryberg
Kjeld Lamberg Skipagøtu Bjarnason Hentzar Thorkelsson Rasmusen Iversen Hendriksen Kjærgaard
Lützen Mikladal Nygaard Róin Samson Sandoy Stakksund Suðuroy Tindskarð Vilhelm
Borg Berghamar Lognberg Mørkøre Tórolvsson Berthelsen Carlsson Christensen Kristoffersen Laursen
Madsen Møller Lund Friis Bruun Schrøter Effersøe Evensson Heinason Johansson
Klettheyg Eliassen Jensson
"""


def tables(page: str) -> dict[str, list[tuple[str, int]]]:
	"""The (name, count) rows of each table the page embeds that lists names with their number of persons and rank."""
	found = {}
	for at in re.finditer(r"savedResultText:\s*", page):
		answer, _ = json.JSONDecoder().raw_decode(page, at.end())
		meta = answer["metadata"]
		values = meta["VALUES"]
		if values.get("measure") == ["Number of persons", "Rank"]:
			found[meta["MATRIX"]["TABLE"]] = [(name, int(count)) for name, count in zip(values["name"], answer["data"][::2])]
	return found


def published(page: str) -> tuple[list[tuple[str, int]], list[tuple[str, int]], list[tuple[str, int]]]:
	"""The men's names, the women's names and the surnames of the page; exits where it lacks one."""
	found = tables(page)
	missing = [t for t in (MEN, WOMEN, SURNAMES) if t not in found]
	if missing:
		sys.exit(f"{NAMES} embeds no {', '.join(missing)}")
	return found[MEN], found[WOMEN], found[SURNAMES]


def firsts(men: list[tuple[str, int]], women: list[tuple[str, int]]) -> list[dict[str, object]]:
	rows: list[dict[str, object]] = []
	for sex, what, top, recalled in (("m", "men", men, MEN_RECALLED), ("f", "women", women, WOMEN_RECALLED)):
		rows += [{"name": name, "sex": sex, "count": n} for name, n in recalled_names.ranked(top, recalled, what)]
	return rows


def lasts(surnames: list[tuple[str, int]]) -> list[dict[str, object]]:
	return [{"name": name, "count": n} for name, n in recalled_names.ranked(surnames, LASTS_RECALLED, "last names")]


def main() -> None:
	men, women, surnames = published(source.fetch(NAMES, CACHE, "hagstova-names.html").decode())
	recalled_names.write(__doc__, OUT, firsts(men, women), lasts(surnames))


if __name__ == "__main__":
	main()
