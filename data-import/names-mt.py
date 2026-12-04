"""Rebuild data/mt_MT/first-name.tsv and last-name.tsv from a language model's recall.

    data-import/names-mt.py [--out DIR]

- Every name is a language model's recall of a name common in Malta, written in the Latin alphabet with the Maltese
  letters `ċ`, `ġ`, `ħ` and `ż`.
- Each list holds the commoner names from the most to the least common, then a line `=`, then the rarer ones. A
  commoner name has the count 100000 over the square root of its rank, and the rarer ones share the count of the last
  rank. These counts are estimates.
- A last name is the same under both sexes, so its table has no sex column.
- No open bulk file of Maltese name counts was found under a licence the project takes. Identità, the registry, named
  the three commonest girls' and boys' names among the births of 2024 in a statement, with no counts and no last names,
  so no count is kept. Valid until such a file exists.
"""
import argparse
from pathlib import Path

import recalled_names
import tsv

OUT = Path(__file__).resolve().parent.parent / "data" / "mt_MT"
TOP = 100000

GIRLS_RECALLED = """
Maria Josephine Mary Carmen Anna Rita Doris Marthese Catherine Charlene
Joanne Rose Doreen Emma Sarah Rachel Claire Christine Miriam Lorraine
Angela Antoinette Bernadette Carol Charmaine Cynthia Daniela Denise Elaine Elena
Francesca Frances Gabriella Georgina Graziella Jessica Josette Karen Katrina Laura
Lara Lisa Louise Lucia Marisa Marlene Martha Michela Monica Natasha
Nicole Pauline Ramona Romina Sandra Silvana Simone Stephanie Tania Therese
Valerie Vanessa Victoria Yvonne Amy Ella Emily Mia Leah Sophia
Emilia Valentina Chloe Olivia Isabella Ava Hannah Julia Luċija Marija
=
Ġorġina Ġiovanna Ġużeppa Karmena Rozina Tereża Ċensina Antonja Ġemma Ċetta
Fortunata Assunta Concetta Carmelina Rosaria Grazia Lina Pia Annunziata Immaculata
Agnes Alexandra Alison Amanda Andrea Annabelle Antonella Audrey Beatrice
Bianca Brenda Camilla Carla Carolina Cassandra Cecilia Charlotte Clarissa
Colette Dorothy Edith Eleanor Elizabeth Ellen Elisa Erika Eve
Fiona Gloria Gina Giulia Helen Ingrid Irene Isabel Jacqueline Janet
Jasmine Jennifer Jenny Joan Judith Julie Justine Kathleen
Kayleigh Kimberley Larissa Lauren Lena Leanne Lilian Linda Lourdes Lynn
Magdalena Margaret Marianne Marilyn Marion Nadia Nancy Naomi
Natalie Nina Noelle Nora Paola Patricia Petra Philippa Renee Roberta
Roseanne Ruth Sabrina Samantha Sharon Sheila Shirley Sonia Susan Suzanne
Teresa Tiziana Ursula Veronica Viviana Wendy Yasmin Zoe Zara
Clara Daphne Deborah Diane Dolores Esther Gabriela Kristina Louisa Maureen
Melanie Mireille Rosanne Rosina Sylvia Tanya Vicky Bridget Christabel Cherise
"""

BOYS_RECALLED = """
Joseph Mario John Paul Anthony Charles Michael Carmel Emanuel Victor
Francis George Raymond Alfred Peter Frank Mark David Albert Anton
Edward Kevin Matthew Daniel Christian Jonathan Kenneth Stephen Noel Gabriel
Luke Luca Matteo Noah Liam Ethan Jake Nathan Julian Dylan
Ryan Jeremy Justin Keith Clive Brian Andrew Adrian Alan Glenn
Ian Jason Jurgen Clifford Godfrey Reuben Robert Roderick Nicholas Patrick
Philip Richard Simon Thomas Vincent Walter William Zachary Lawrence Maurice
Norman Oliver Elijah Gabriele Leon Jacob James Jean Joshua Duncan
=
Ġwann Ġorġ Ġanni Pawlu Karmenu Wistin Anġlu Ċensu Manwel Salv
Toni Lawrenz Mikiel Rokku Wenzu Ġużeppi Ġlormu Duminku Pietru Frangisk
Abraham Adam Adrien Aaron Alexander Alex Alexei Aldo Ambrose Angelo
Antoine Arnold Arthur Augustine Aurelio Benjamin Bernard Bertrand Brendan Bryan
Carlo Carmelo Cedric Christopher Claude Colin Conrad Cyril Damian Dario
Darren Dean Dennis Dominic Donald Douglas Edgar Edmond Edwin Emmanuel
Eric Ernest Eugene Fabian Felix Fernando Ferdinand Fortunato Fred Gareth
Gerald Gilbert Giovanni Graham Gregory Guy Harold Henry Herbert Hubert
Hugh Ignatius Isaac Isaiah Jeffrey Jerome Joel Julius Karl Kristian
Laurence Leonard Leopold Lewis Louis Lucas Marcel Marco Martin Matthias
Mathew Maxim Melvin Miguel Nigel Orlando Oscar Owen Pasquale Rodney
Ronald Roy Rudolph Salvatore Samuel Sean Sebastian Sergio Silvio Stefan
Stuart Terence Theodore Timothy Tristan Valentino Vernon Xavier Yuri
"""

LAST_RECALLED = """
Borg Camilleri Vella Farrugia Zammit Galea Micallef Grech Attard Spiteri
Azzopardi Cassar Mifsud Muscat Pace Sciberras Fenech Agius Debono Bonnici
Schembri Calleja Caruana Portelli Xuereb Abela Busuttil Ellul Gauci Mizzi
Cutajar Buttigieg Saliba Falzon Bugeja Said Tabone Zahra Gatt Psaila
Delia Baldacchino Cachia Camenzuli Cini Desira Magri Pisani Sammut Scicluna
Theuma Vassallo Aquilina Bartolo Bezzina Bonello Briffa Cardona Cilia Darmanin
Degabriele Debattista Formosa Frendo Galdes Gialanze Grima Hili Lia Magro
Mallia Mercieca Montebello Mamo Meilak Pulis Refalo Rapa Sultana Tanti
=
Testa Zerafa Zarb Ciantar Abdilla Ambrosio Anastasi Arpa Axisa
Bajada Balzan Barbara Bartolotti Bellia Bondin Bonett Borda Brincat Bruno
Bugelli Buhagiar Busietta Callus Carabott Casha Cassola Catania Cauchi
Cefai Chetcuti Ciappara Cordina Coppini Cremona Curmi Dalli Debrincat Decelis
Dimech Dingli Duca Ebejer Fabri Fava Felice Ferrante Ferris Fiteni
Fleri Fontana Galdies Galizia Gambin Giglio Grixti Inguanez Laferla Licari
Mangion Meli Mintoff Naudi Parnis Pellegrini Pirotta Polidano Preca Pullicino
Rizzo Sacco Salerno Sant Sapiano Saydon Seychell Sidoti Stivala Tonna
Torpiano Wismayer Xerri
Axiak Bonavia Chircop Coleiro Cortis Cuschieri Deguara Demicoli Fiorini Gafa
Gerada Giordmaina Gouder Gusman Hyzler Lanfranco Lanzon Lautier Lupi Maempel
Manduca Montanaro Navarro Pellicano Pizzuto Quintano Sciortino Scerri Sciriha Sladden
Spagnol Stellini Tedesco Testaferrata Trapani Vincenti Vitale Bianco Apap Aloisio
Barbaro Bellizzi Gellel
"""


def lasts() -> list[dict[str, object]]:
	"""The rows (name, count) of the last names."""
	return [{"name": name, "count": n} for name, n in recalled_names.weighted("last names", LAST_RECALLED, TOP)]


def firsts() -> list[dict[str, object]]:
	"""The rows (name, sex, count) of the first names."""
	rows: list[dict[str, object]] = []
	for sex, what, text in (("f", "girls", GIRLS_RECALLED), ("m", "boys", BOYS_RECALLED)):
		rows += [{"name": name, "sex": sex, "count": n} for name, n in recalled_names.weighted(what, text, TOP)]
	return rows


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--out", default=str(OUT))
	out = Path(p.parse_args().out)
	out.mkdir(parents=True, exist_ok=True)
	tsv.write(out / "first-name.tsv", ["name", "sex", "count"], sorted(firsts(), key=lambda r: (str(r["name"]), str(r["sex"]))))
	tsv.write(out / "last-name.tsv", ["name", "count"], sorted(lasts(), key=lambda r: str(r["name"])))


if __name__ == "__main__":
	main()
