"""Rebuild data/sv_AX/first-name.tsv and last-name.tsv from ÅSUB's counts, filled out with a language model's recall.

    data-import/names-ax.py [--out DIR]

- The counts are those of Ålands statistik- och utredningsbyrå (ÅSUB) on 31 December 2025, under CC BY 4.0.
- The first names are the 124 that its statbank table BE060 lists, with their counts and no sex. A name's sex is that
  of the workbook's sheet of the 50 commonest women's or men's names that lists it, and SEX states it for the rest.
  The counts on the sheets are not read: those of the men's sheet are shifted by a row.
- The last names are the workbook's 50 commonest, with their counts. A name that only its sheet of the municipalities
  lists has its sum over those municipalities, which leaves out every bearer elsewhere, and never more than the
  smallest of the 50 counts.
- No open bulk file of every name exists, so the rest of each table is a language model's recall of names common on
  Åland, in order from the most to the least common, then a line `=`, then the rarer ones. A recalled name has the
  smallest published count of its list times the number of published names over its rank, and the rarer ones the last
  ranked name's. These counts are estimates. Valid until ÅSUB publishes every name.
"""
import collections
import csv
import io
import json
import sys
from pathlib import Path

import recalled_names
import source
import xlsx

OUT = Path(__file__).resolve().parent.parent / "data" / "sv_AX"
CACHE = Path(__file__).resolve().parent / "cache"
WORKBOOK = "https://www.asub.ax/sites/default/files/media/document/BE57%20F%C3%B6rnamn%20och%20efternamn%202025_1.xlsx"
STATBANK = "https://pxweb.asub.ax/PXWeb/api/v1/sv/Statistik/BE/Befolkningens%20storlek%20och%20struktur/BE060.px"
QUERY = {"query": [{"code": "år", "selection": {"filter": "item", "values": ["2025"]}}], "response": {"format": "csv"}}
NATIONAL, MUNICIPAL = "50 vanligaste efternamnen 2025", "Efternamn kommunsvis 2025"
WOMEN, MEN = " 50 vanligaste namnen (kvinnor)", "50 vanligaste namnen (män)"
SEX = {name: sex for sex, names in (
	("f", "Agneta Alice Astrid Carina Ellen Gerd Gunnel Kristina Linnea Mona Sonja"),
	("m", "Alf Conny Johannes Jonathan Linus Mathias Max Patrik Ralf Rasmus Rolf Tobias Tor"),
) for name in names.split()}

WOMEN_RECALLED = """
Margareta Elisabeth Marianne Kristin Lisa Ingrid Britt Gunvor Elisabet Marita
Carola Pernilla Malou Emilia Louise Jannike Mikaela Sanna Matilda Ebba
Alva Wilma Olivia Ester Maja Ronja Nora Lova Isabelle Ellinor
Josefin Rebecka Elvira Tuva Signe Ylva Anette Annette
Yvonne Gudrun Solveig Margit Margot Viola Vivan Gunvi Lillemor Britt-Marie
Ann-Christine Ann-Sofie Ann-Marie Cristina Catharina Charlotta Charlotte Caroline Carolina Cathrine
=
Viveca Viktoria Victoria Veronica Ulrika Tina Therese Tanja Susanna Stina
Sonia Siri Sigrid Sofie Sandy Rut Rose-Marie Regina Rakel Pernille
Paula Nathalie Moa Mirjam Mia Mathilda Marlene Margareth Madeleine Lovisa
Linn Lina Liv Lea Kristel Kerttu Kajsa Jonna Jenna Jannica
Irene Ingegerd Ines Iris Hedda Heli Greta Gunborg Gullan Gertrud
Frideborg Felicia Elvi Elna Ellinore Elise Elina Eivor Edit
Disa Doris Dagny Daniela Carin Britta Birgit Beatrice Barbara Aina
Alma Agda Adele Alicia Amalia Andrea Annica Anneli Annelie Astri
Ingeborg Ingela Inga Hillevi Helene Hilda Hedvig Johanne Kaisa Karolina
Lotta Lottie Magdalena Marika Marlena Martina Melina Melissa Meja Minna
"""

MEN_RECALLED = """
Christer Ove Sune Börje Göran Åke Ingmar Roger Dennis Tony
Jimmy Joakim Kenneth Mattias Sebastian Oscar Oskar Viktor Albin Arvid
Isak Liam Noah Wilmer Vincent Theo Melker Elliot Edvin Filip
Gustav Gustaf Olof Olle Ola Mårten Martin Markus Magnus Kristian
Christian Krister Kjell-Erik Lennart Ragnar Runar Folke Helge Holger Ivar
Evert Valter Walter Verner Tage Torsten Sten Stig-Göran Sixten Sigvard
=
Ted Teodor Tim Timo Thorvald Torbjörn Tore Ture Uno Urban
Valdemar Vidar Viking Wilhelm Yngve Åsmund Örjan Östen Adam Adrian
Agne Allan Alvar Anthon Aron Arne Arvo Aslak August Atte
Benjamin Bernt Bertil Birger Bjarne Bror-Erik Carl Casper Charles Christoffer
Claes Curt Dag Dan-Erik Edgar Edward Egil Einar Eino Elis
Emanuel Emrik Eric Ernst Eskil Evald Fabian Felix Frans Fritz
Gabriel Georg Gerhard Gösta Greger Gunnar Guy Harald Harry Henry
Herman Ingvar Isidor Jacob Jakob James Jarl Jens Jerker Jesper
Johnny Joel Jon Josef Julius Kalle Karl-Johan Kasper Keijo Kevin
Knut Konrad Kurt-Erik Lage Lasse Laurent Lennie Leon Lorenz Ludvig
Mats-Erik Melvin Mikko Milton Mauritz Nicklas Nikolai Noel Nore Olavi
"""

LASTS_RECALLED = """
Holm Sandberg Lindeman Lundqvist Nylander Mattsén Söderberg Nordström Österberg Björkman
Sjöholm Lindgren Forsberg Forsman Fagerlund Ahlström Ahlgren Bergqvist Bergström Björk
Björklöf Blom Blomberg Boström Carlsson Dahl Dahlberg Dahlström Ekblom Ekholm
Ekman Ekström Engman Erlandsson Fagerholm Falk Forsblom Fors Friberg Friman
Granlund Gräsbeck Gustavsson Hagberg Hagman Hansson Hedberg Hellman Helsing Hermansson
Hjorth Holmqvist Häggman Högberg Isberg Jakobsson Jonsson Kihlman Kjellberg Kullman
Lagerström Landberg Lehtonen Liljeqvist Lindell Lindman Lundell Lundin Mansén Mattlar
=
Mörtberg Norrgård Nordman Nordqvist Norrback Nyberg Nygård Nyholm Nyström Olsson
Palmqvist Persson Rask Rosenberg Rosén Rundberg Saarinen Salminen Sandell Sandström
Selén Sjödahl Sjöqvist Skogberg Stenberg Stenlund Strand Strandberg Ström Strömberg
Sund Sundqvist Svahn Svensson Söderholm Söderman Törnroos Wahlsten Wallin Westerberg
Westerholm Westerlund Westman Wickström Wilhelmsson Winé Zetterman Åberg Åkerblom Åkerlund
Österholm Österman Östling Björkqvist Björkas Stenroos Holmlund Kullberg Hägglund Lönnqvist
Lönnroth Löfman Lundström Nordin Norrgran Nylén Rönnberg Rönnlund Sandholm Sjökvist
"""


def statbank(body: bytes) -> list[tuple[str, int]]:
	return [(name, int(count)) for name, count in list(csv.reader(io.StringIO(body.decode("cp1252"))))[1:]]


def ranked_sheet(data: bytes, sheet: str) -> list[tuple[str, int]]:
	return [(row[1], int(row[2])) for row in xlsx.rows(data, sheet, aligned=True) if len(row) > 2 and row[0].isdigit()]


def municipal(data: bytes) -> dict[str, int]:
	sums: collections.Counter[str] = collections.Counter()
	for row in xlsx.rows(data, MUNICIPAL, aligned=True):
		for name, count in zip(row[::3], row[1::3]):
			if name and count.isdigit():
				sums[name] += int(count)
	return dict(sums)


def filled(published: list[tuple[str, int]], recalled: str, what: str) -> list[tuple[str, int]]:
	return recalled_names.ranked(sorted(published, key=lambda r: -r[1]), recalled, what)


def firsts(counts: list[tuple[str, int]], women: set[str], men: set[str]) -> list[dict[str, object]]:
	sexes = {**SEX, **dict.fromkeys(women, "f"), **dict.fromkeys(men, "m")}
	unknown = sorted(name for name, _ in counts if name not in sexes)
	if unknown:
		sys.exit(f"ÅSUB's first names: SEX states no sex for {', '.join(unknown)}")
	rows: list[dict[str, object]] = []
	for sex, what, recalled in (("f", "women", WOMEN_RECALLED), ("m", "men", MEN_RECALLED)):
		published = [(name, n) for name, n in counts if sexes[name] == sex]
		rows += [{"name": name, "sex": sex, "count": n} for name, n in filled(published, recalled, what)]
	return rows


def lasts(national: list[tuple[str, int]], in_municipalities: dict[str, int]) -> list[dict[str, object]]:
	listed = {name for name, _ in national}
	smallest = min(n for _, n in national)
	published = national + [(name, min(n, smallest)) for name, n in in_municipalities.items() if name not in listed]
	return [{"name": name, "count": n} for name, n in filled(published, LASTS_RECALLED, "last names")]


def main() -> None:
	book = source.fetch(WORKBOOK, CACHE, "asub-namn-2025.xlsx", magic=b"PK")
	counts = statbank(source.fetch(STATBANK, CACHE, "asub-fornamn-2025.csv", magic=b'"', data=json.dumps(QUERY).encode(), headers={"Content-Type": "application/json"}))
	women, men = ({name for name, _ in ranked_sheet(book, sheet)} for sheet in (WOMEN, MEN))
	recalled_names.write(__doc__, OUT, firsts(counts, women, men), lasts(ranked_sheet(book, NATIONAL), municipal(book)))


if __name__ == "__main__":
	main()
