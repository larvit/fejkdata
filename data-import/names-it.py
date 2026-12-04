"""Rebuild data/it_IT/first-name.tsv and last-name.tsv from a language model's recall.

    data-import/names-it.py [--out DIR]

- Every name is a language model's recall of a name common in Italy, written in Latin letters. A last name of two
  words, such as `De Luca`, is left out, since a list holds one word to a name.
- Each list holds the commoner names from the most to the least common, then a line `=`, then the rarer ones. A
  commoner name has the count 100000 over the square root of its rank, and the rarer ones share the count of the last
  rank. These counts are estimates.
- A last name is the same under both sexes, so its table has no sex column.
- No open file of Italian name counts was found. The Italian National Institute of Statistics (ISTAT) offers a counter
  that answers for one first name at a time, with no file to download and no surnames. Scraping it was rejected: a name
  table rebuilds from a published file or a recall. Valid until a file of Italian name counts exists under a licence the
  project takes.
- A last name with an apostrophe, such as `D'Angelo`, is kept.
"""
import argparse
from pathlib import Path

import recalled_names
import tsv

OUT = Path(__file__).resolve().parent.parent / "data" / "it_IT"
TOP = 100000

GIRLS_RECALLED = """
Maria Anna Giulia Francesca Sara Chiara Laura Martina Valentina Alessia
Elena Federica Silvia Paola Giovanna Elisa Roberta Claudia Simona Alessandra
Stefania Angela Rosa Lucia Giorgia Elisabetta Monica Cristina Daniela Barbara
Michela Serena Patrizia Antonella Teresa Carla Marta Ilaria Veronica Eleonora
Beatrice Aurora Emma Sofia Alice Greta Ginevra Giada Gaia Camilla
Arianna Noemi Vittoria Rita Carmela Concetta Annamaria Margherita Luisa Gabriella
Manuela Lorena Marina Sabrina Nicoletta Raffaella Tiziana Irene Giuseppina Antonia
Franca Loredana Emanuela Rossella Donatella Cinzia Katia Debora Cecilia Bianca
=
Adele Agnese Alba Alberta Alda Amalia Amelia Anastasia Angelica Antonietta
Assunta Benedetta Brigida Carolina Celeste Clara Clelia Clotilde Costanza Dalila
Diana Dina Dora Edvige Elda Elvira Emilia Enrica Ester Eugenia
Eva Fabiana Fabrizia Fiorella Flavia Gemma Gilda Gisella Grazia Ida
Iolanda Ivana Jessica Lara Lavinia Letizia Liliana Lidia Livia Lorenza
Luana Ludovica Luciana Maddalena Mara Marilena Marisa Matilde Melissa Mirella
Miriam Nadia Natalia Nicole Olga Ornella Palmira Pamela Pia Rachele
Rebecca Renata Rosalba Rosaria Rosanna Samantha Sandra Santina Sonia Susanna
Tamara Tania Vanessa Vera Viola Virginia Vincenza Wanda Zaira Zoe
Anita Annalisa Ambra Asia Azzurra Bruna Carmen Caterina Cristiana
Delia Doriana Enza Erica Filomena Giuliana Giusi Ines Isabella
Jolanda Lina Lisa Lucrezia Luna Marianna Marzia Mia Milena Nunzia
Orietta Paolina Pina Rina Romina Rosina Sabina Selene Stella Tina
"""

BOYS_RECALLED = """
Giuseppe Giovanni Antonio Mario Luigi Francesco Marco Andrea Luca Alessandro
Paolo Roberto Stefano Angelo Salvatore Vincenzo Pietro Carlo Massimo Giorgio
Davide Michele Fabio Simone Daniele Matteo Lorenzo Riccardo Gabriele Federico
Alberto Claudio Maurizio Enrico Gianluca Giacomo Domenico Franco Sergio Bruno
Nicola Fabrizio Emanuele Antonino Giulio Diego Cristian Christian Mauro Renato
Aldo Vittorio Raffaele Pasquale Gaetano Ettore Leonardo Tommaso Edoardo Filippo
Samuele Nicolò Alessio Mattia Gianni Walter Rocco Ugo Guido Bernardo
Ivan Giancarlo Gianfranco Dario Eros Marcello Cesare Umberto Giovanbattista Lucio
=
Achille Adriano Alfredo Amedeo Armando Arturo Attilio Augusto Baldassarre Beniamino
Bartolomeo Biagio Carmelo Ciro Cosimo Costantino Damiano Donato Elia Emilio
Ennio Enzo Eugenio Fausto Felice Fernando Fiorenzo Flavio Fulvio Gerardo
Germano Gianmarco Gianpaolo Gilberto Gioacchino Gregorio Gustavo Italo Jacopo Lando
Lazzaro Leone Livio Manlio Marino Martino Mirko Moreno Natale Nello
Orazio Oreste Osvaldo Ottavio Pierluigi Pierpaolo Piero Primo Quirino Raimondo
Remo Rinaldo Romeo Romano Romolo Rosario Saverio Sebastiano Silvano Silvio
Tiziano Tullio Valerio Valentino Vito Zeno Ruggero Orlando Teodoro Tobia
Thomas Kevin Jonathan Yuri Gianmaria Lamberto Libero Lino Loris Luciano
Marzio Alvaro Amerigo Anselmo Antonello Aurelio Bruto Calogero Corrado
Dante Dionigi Edmondo Elio Ermanno Ernesto Fabiano Faustino Giacinto Gianpiero
Giordano Ignazio Innocenzo Isidoro Leopoldo Marcantonio Nazario Nunzio Oscar Aronne Bonifacio Cirillo Eligio
"""

LAST_RECALLED = """
Rossi Russo Ferrari Esposito Bianchi Romano Colombo Ricci Marino Greco
Bruno Gallo Conti Mancini Costa Giordano Rizzo Lombardi Moretti Barbieri
Fontana Santoro Mariani Rinaldi Caruso Ferraro Galli Martini Leone Longo
Gentile Martinelli Vitale Lombardo Serra Coppola Pellegrini Palumbo Sanna Farina
Rizzi Monti Cattaneo Morelli Amato Silvestri Mazza Testa Grassi Pellegrino
Carbone Giuliani Benedetti Barone Rossetti Caputo Montanari Guerra Palmieri Bernardi
Martino Fiore Ferri Bellini Basile Riva Donati Piras Vitali Battaglia
Sartori Neri Costantini Milani Pagano Ruggiero Sorrentino D'Angelo D'Amico Parisi
=
Adami Agostini Albanese Alberti Alessi Ammirati Angeli Anselmi Arena Baldi
Barbato Bassi Bellucci Bertolini Bonetti Bonomi Borghi Bosco Brambilla Brunetti
Capuano Carta Cirillo Cocco Coletta Cristiani Cuomo D'Ambrosio Dalla Dell'Orto
Fabbri Fadda Fabiani Fiorentino Floris Follo Fumagalli Furlan Gabrielli Gatti
Giannini Gori Guidi Iannone Lazzari Lai Landi Lorenzi Maggi Mele
Messina Miceli Molinari Morra Mura Nardi Negri Orlando Orsini Pace
Paoli Pedrotti Perrone Piccolo Pizzi Poli Porcu Pozzi Puglisi Quaranta
Ragusa Reale Ricciardi Righi Romeo Rota Ruggeri Sala Salvi Sandri
Santi Sartini Scalia Sechi Selva Sorbi Spada Spinelli Tedesco Tornabene
Tosi Trevisan Vacca Valentini Vella Venturi Verdi Villa Zanella Zanetti
Zanini Zappa Zito Zoppi Biondi Bonfanti Cavallo Cerutti Chiesa Cola
Colella Corsi Cossu Crespi Damiani Fabris Ferretti Gagliardi Galante
Gasparini Ghezzi Grasso Lupo Manfredi Marchetti Marchi Marras Meloni Mercurio
Moro Muraro Nobile Olivieri Pala Pasini Pastore Pavan Pellegri Piazza
Pini Rapisarda Rossini Rubino Salerno Salis Santini Sassi Silvani Soldati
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
