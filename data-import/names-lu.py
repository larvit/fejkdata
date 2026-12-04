"""Rebuild data/fr_LU/first-name.tsv and last-name.tsv: the first names from the national register's ranked list and a language model's recall, the last names from the recall.

    data-import/names-lu.py [--cache DIR] [--out DIR] [--source URL_OR_FILE]

- The register is the Registre national des personnes physiques' list of the most given first names in Luxembourg, in
  the open data portal under CC0 (data.public.lu, "Prénoms les plus donnés au Luxembourg"). It lists the names most
  given in 2020, in one order, 103 entries, 49 men's and 54 women's, and publishes no count. It is a CSV in Windows-1252 of the columns `PRENOM` and `SEXE`, `M` or `F`. A
  name that both sexes bear has a row under each, and a sex's names rank among that sex's, in the list's order.
- Every other first name is a language model's recall of a name common in Luxembourg, and so is every last name: no open
  file of Luxembourg's last names was found, and the register's list stops at 103. A recalled list holds the commoner names from the
  most to the least common, then a line `=`, then the rarer ones. A published name ranks first, in the register's order;
  the commoner recalled names rank on after them, and the rarer ones share the last rank. A name of rank `r` has the count
  100000 over the square root of `r`. These counts are estimates.
- The list is one year's names, so it leans young. The portal holds no other year. STATEC and the register publish no
  other first name and no last name as open data; STATEC's press releases list a handful of newborns' names a year, and
  no file.
- The project principle on name tables applies with ranks where it says counts: a recalled name never outweighs a
  published one.
- The recalled names are those of the people living in Luxembourg: Luxembourgish, German, Portuguese, French and Italian
  ones. A last name has no feminine form, since French has none.
- Valid while no open file of Luxembourg's names with counts exists under a licence the project takes.
"""
import argparse
import csv
import io
import sys
from pathlib import Path

import recalled_names
import source
import tsv

URL = "https://download.data.public.lu/resources/prenoms-les-plus-donnes-au-luxembourg/20201014-124908/rnrpp-prenoms-les-plus-utilises-2020.csv"
OUT = Path(__file__).resolve().parent.parent / "data" / "fr_LU"
CACHE = Path(__file__).resolve().parent / "cache"
TOP = 100000

MEN_RECALLED = """
Jean Marc Pierre Paul Patrick Michel Claude Jacques Romain Thomas
Antoine Tom Marco Guy Georges João Pedro Miguel Carlos Manuel
José André Francisco Rui Paulo Fernando Jeff Max Kevin Pol
Christian Alain Laurent Yves Marcel Roger René Serge Gilles Raphaël
Julien Mathieu Sébastien Vincent Olivier Philippe Frank Steve Jerry Michael
Stefan Peter Andrea Giuseppe Francesco Antonio Luigi Mario Roberto Alberto
Jean-Paul Jean-Marc Jean-Pierre Jérôme Loïc Gaël Joël Stéphane Frédéric Bruno
=
Albert Alfred Armand Aloyse Aurélien Baptiste Bernard Bob Camille Christophe Cyril
Damien Denis Dominique Edouard Eric Étienne Fabrice Fernand Flavio Florian
Gaston Gilbert Henri Hubert Jacky Joseph Josy Jos Justin Kim Léon
Léopold Lucien Marius Mathias Maurice Mike Nelson Norbert Pascal Pit
Raymond Remy Robert Ronny Rudy Sacha Sam Tristan Valentin Xavier Yann
Zacharie Alvaro Cristiano Duarte Gonçalo Hélder Nuno Ricardo
Aimé Alexis Anselme Bastien Benoît Cédric Clément Didier Emile Ernest Eugène
Fabien Gérard Ivan Jonathan Karl Ludovic Noël Patrice Sylvain Thierry Wilfried
Yannick Bertrand Alphonse Amaury Anatole Basile Clovis Corentin Dimitri Gustave Hervé Ignace
"""

WOMEN_RECALLED = """
Nathalie Isabelle Sandrine Sandra Sylvie Christine Monique Anne Catherine Martine
Carole Patricia Véronique Nicole Françoise Claudine Danielle Michèle Josée Ana
Joana Catarina Inès Carla Sónia Susana Paula Cristina Rita Teresa
Filipa Beatriz Daniela Sabrina Jessica Jennifer Vanessa Céline Aurélie Stéphanie
Émilie Camille Manon Océane Jade Lucie Juliette Margaux Elodie Nadine
Monika Petra Katrin Sabine Andrea Claudia Francesca Chiara Valentina Martina
Elisabeth Marianne Lydie Josiane Simone Liliane Yvonne Rosa Isabel Fernanda
=
Agathe Albertine Amélie Angèle Anita Annette Astrid Audrey Barbara Bénédicte Brigitte
Carine Cécile Chantal Charline Colette Corinne Delphine Denise Eliane Estelle Eugénie
Fabienne Fatima Florence Gabrielle Géraldine Ginette Gisèle Hélène Henriette Irène
Jacqueline Jeanne Josette Karine Laetitia Lilly Linda Madeleine Maryse Mélanie
Muriel Nadia Nelly Noémie Odile Pascale Paulette Pauline Raphaëlle Régine Renée
Rosalie Sabrine Solange Sonia Suzanne Thérèse Valérie Virginie Viviane Yolande
Adriana Alexandra Carolina Débora Elsa Joaquina Lúcia Marta Patrícia Raquel Vera
Bernadette Clarisse Claire Dorothée Evelyne Fanny Gertrude Inge
"""

LAST_RECALLED = """
Schmit Muller Weber Hoffmann Wagner Schmitz Thill Schroeder Reuter Becker
Klein Kremer Faber Meyer Welter Kieffer Majerus Scholtes Hansen Steichen
Wagener Kayser Bauer Heinen Back Braun Weis Schneider Thiel Wolff
Mersch Pauly Kirsch Molitor Lentz Gillen Jacoby Hengen Backes Klensch
Feltgen Schiltz Bintz Biver Arend Kohl Wirtz Flammang Goedert Hames
Silva Santos Ferreira Pereira Costa Rodrigues Martins Fernandes Gomes Lopes
Oliveira Carvalho Sousa Ribeiro Almeida Marques Alves Gonçalves Teixeira Correia
Martin Dubois Bernard Thomas Petit Robert Richard Durand Moreau Simon
Laurent Lefebvre Michel Garcia Dupont Leroy Fontaine Mathieu Collin Lambert
Rossi Russo Ferrari Esposito Bianchi Romano Colombo Ricci Marino Greco
Peters Fischer Schumacher Hilger Origer Lamesch Ney Poos Frisch Wilmes
=
Arendt Berchem Bertemes Boever Bodson Breuer Clemens Conter Dahm Diederich
Elsen Entringer Fox Gales Gengler Glesener Grethen Heck Hosch Junker
Kass Kneip Koch Kugener Lang Leick Lorang Loutsch Lutgen Marx
Mathay Mathes Medernach Meisch Moes Nilles Pütz Ries Schaack Schwartz
Thein Urbany Weydert Wiltgen Zeimes Zeimet Zimmer Zeyen Clement Hurt
Barros Cardoso Duarte Faria Machado Mendes Monteiro Moreira Nunes Pinto Rocha
Amato Barbieri Caruso Fabbri Gallo Giordano Lombardi Mancini Moretti Orlando Rizzo Vitale
Bastian Colling Hary Jost Lemmer Mangen Pir Rippinger Thommes Trausch
Bock Burg Decker Dostert Engel Feyder Gaasch Haas Hein Hentges Hippert
Jung Kaiser Krier Lanners Leesch Linden Maas Nickels Olinger Reiser Schaus Welfring Wies
"""


def published(body: bytes) -> dict[str, list[str]]:
	"""The names of the register's CSV under their sex, `m` or `f`, each sex's in the order of the ranking."""
	rows = list(csv.reader(io.StringIO(body.decode("cp1252"), newline="")))
	if rows[0] != ["PRENOM", "SEXE"]:
		sys.exit(f"the register's header is {rows[0]}, not PRENOM and SEXE")
	out: dict[str, list[str]] = {"m": [], "f": []}
	for name, sex in rows[1:]:
		if sex not in ("M", "F"):
			sys.exit(f"{name}: the sex is {sex!r}, not M or F")
		if name in out[sex.lower()]:
			sys.exit(f"{name}: listed twice under {sex}")
		out[sex.lower()].append(name)
	return out


def ranked(top: list[str], recalled: str, what: str, scale: int) -> list[tuple[str, int]]:
	"""The rows (name, count) of a list: the published names ranked in order, the commoner recalled names ranked on after them, and the rarer ones, which share the last rank's count."""
	ordered, rarer = recalled_names.split(what, recalled, top)
	names = [*top, *ordered]
	rows = [(name, round(scale / rank ** 0.5)) for rank, name in enumerate(names, start=1)]
	return rows + [(name, round(scale / len(names) ** 0.5)) for name in rarer]


def lasts() -> list[tuple[str, int]]:
	"""The rows (name, count) of the recalled last names."""
	return recalled_names.weighted("last names", LAST_RECALLED, TOP)


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--source", default=URL)
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	register = published(source.fetch(a.source, a.cache, "rnpp-prenoms-les-plus-utilises-2020.csv", magic=b"PRENOM"))
	first = [{"name": n, "sex": "m", "count": c} for n, c in ranked(register["m"], MEN_RECALLED, "men's names", TOP)]
	first += [{"name": n, "sex": "f", "count": c} for n, c in ranked(register["f"], WOMEN_RECALLED, "women's names", TOP)]
	out = Path(a.out)
	out.mkdir(parents=True, exist_ok=True)
	tsv.write(out / "first-name.tsv", ["name", "sex", "count"], sorted(first, key=lambda r: (str(r["name"]), str(r["sex"]))))
	tsv.write(out / "last-name.tsv", ["name", "count"], [{"name": n, "count": c} for n, c in sorted(lasts())])


if __name__ == "__main__":
	main()
