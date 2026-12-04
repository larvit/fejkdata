"""Rebuild data/cs_CZ/first-name.tsv and last-name.tsv from a language model's recall.

    data-import/names-cz.py [--out DIR]

- Every name is a language model's recall of a name common in Czechia, written in Czech letters.
- Each list holds the commoner names from the most to the least common, then a line `=`, then the rarer ones. A
  commoner name has the count 100000 over the square root of its rank, and the rarer ones share the count of the last
  rank. These counts are estimates.
- A last name has a row under each sex. The recalled name is the man's. A name in `ý` takes `á` for a woman, one in
  `í` is the same under both, one in `něk` takes `ňková`, one in `ek` takes `ková`, one in `a` takes `ová` in place of
  the `a`, and any other consonant takes `ová`; `IRREGULAR` holds the names that differ. The import stops at a name in
  `ec`, `el` or `ěk` (the forms vary), and at one in a vowel or `y` that no rule above covers.
- No open table of Czech name counts was found under a licence the project takes: the Ministry of the Interior's 2017
  counts of its population register state no licence, and its page now says the Ministry may not publish statistics.
  Valid until such a table exists.
- A feminine name has its masculine one's count. One last name for both sexes was rejected: a woman named `Novák` reads
  wrong to a Czech reader.
"""
import argparse
import sys
from pathlib import Path

import recalled_names
import tsv

OUT = Path(__file__).resolve().parent.parent / "data" / "cs_CZ"
TOP = 100000

GIRLS_RECALLED = """
Marie Jana Eva Hana Anna Lenka Kateřina Lucie Věra Alena
Petra Veronika Jaroslava Martina Jitka Tereza Ludmila Helena Michaela Zuzana
Markéta Jarmila Monika Zdeňka Barbora Ivana Pavla Eliška Dagmar Vlasta
Božena Miroslava Libuše Olga Marcela Andrea Iveta Renata Natálie Klára
Kristýna Adéla Karolína Nikola Simona Denisa Šárka Irena Milada Drahomíra
Blanka Květoslava Stanislava Růžena Gabriela Radka Romana Dana Naděžda Vladimíra
Soňa Kamila Dominika Nela Magdalena Aneta Daniela Emilie Sabina Lada
Alžběta Vendula Silvie Jindřiška Iva Ilona Nikol Viktorie Linda Julie
=
Adriana Agáta Albína Alexandra Alice Amálie Antonie Beáta Bohdana Bohumila
Bohuslava Brigita Cecílie Dita Doubravka Ema Erika Ester Františka Gertruda
Hedvika Hermína Ida Irma Isabela Jaromíra Jasmína Jolana Josefa Judita
Karla Klaudie Kristina Laura Lea Leona Leontýna Liliana Ludvika Lydie
Mahulena Marcelína Margita Marta Matylda Melanie Milena Miloslava Nina Nora
Oldřiška Otýlie Patricie Paulína Radmila Rebeka Regina Rozálie Sandra Sára
Sofie Svatava Štěpánka Taťána Teodora Terezie Valerie Vanda Viola Xenie
Zdena Zita Zlata Zora Žofie Květa Ladislava Ivona Vilma Gizela Eleonora Jiřina Karin
Anežka Apolena Bára Berta Blažena Bronislava Dobromila Dorota Edita Elena
Filoména Henrieta Johana Kornélie Lucia Marina Mariana Naďa Nataša Pavlína
Roberta Sylva Šarlota Tamara Táňa Teresa Ulrika Vanesa Vlastimila Zdislava
Zlatuše Žaneta Dobroslava Bohumíra Dáša Věnceslava Ofélie Elvíra Vilemína
"""

BOYS_RECALLED = """
Jiří Jan Petr Josef Pavel Martin Tomáš Jaroslav Miroslav Zdeněk
František Václav Michal Karel Milan Vladimír Lukáš David Jakub Ladislav
Ondřej Roman Marek Stanislav Radek Antonín Vojtěch Daniel Filip Adam
Ivan Aleš Libor Oldřich Rudolf Luděk Jindřich Bohumil Patrik Dominik
Matyáš Matěj Vít Štěpán Dušan Robert Richard Lubomír Viktor Zbyněk
Rostislav Ivo Radim Přemysl Vlastimil Otakar Alois Bedřich Kamil Lubor
Jozef Eduard Miloslav Dalibor Jonáš Gustav Emil Erik Ctibor Tadeáš
Šimon Samuel Kryštof Denis Sebastián Mikuláš Oskar Hugo Maxmilián Benjamin
=
Albín Alexandr Alfréd Ambrož Arnošt Artur Bartoloměj Blahoslav Bohdan Bohuslav
Boleslav Bořivoj Bronislav Břetislav Cyril Čeněk Dobromil Drahomír Erich Evžen
Ferdinand Fridrich Gabriel Hynek Igor Ignác Ilja Jáchym Jeroným Julius
Kajetán Klement Konrád Kristián Leopold Leoš Linhart Ludvík Marian Matouš
Maxim Metoděj Mojmír Norbert Oliver Ota Pankrác Radomír Radovan Rastislav
Roland Servác Sigmund Slavomír Svatopluk Šebestián Teodor Tibor Timotej Tobiáš
Valentýn Valtr Vavřinec Vilém Vincenc Vítězslav Vladislav Vratislav Zbyslav Zikmund
Adolf Alan Albert Alexej Amadeus Augustin Bernard Bohumír Bruno Cyprián
Dalimil Dionýz Dobroslav Drahoslav Edvard Emanuel Eugen Felix Florian Ctirad
Hanuš Herbert Hubert Izák Jarolím Jaromír Jonatán Karol Kazimír Klaudius
Kornel Květoslav Lambert Lazar Leonard Lucián Marcel Marius Max Melichar
Michael Nikolas Otmar Prokop Quido Rafael Renát René Robin Silvestr
Štefan Tristan Urban Valdemar Vendelín Věroslav Vlastislav Kevin Noel
"""

LAST_RECALLED = """
Novák Svoboda Novotný Dvořák Černý Procházka Kučera Veselý Horák Němec
Marek Pospíšil Pokorný Hájek Král Jelínek Růžička Beneš Fiala Sedláček
Doležal Zeman Kolář Navrátil Čermák Urban Vaněk Blažek Kříž Kovář
Bartoš Vlček Polák Konečný Musil Kopecký Šimek Malý Holub Čech
Štěpánek Staněk Dostál Soukup Šťastný Mareš Sýkora Valenta Vojtěch Hruška
Matoušek Bláha Ševčík Říha Havlíček Kratochvíl Bureš Mach Tichý Sládek
Pešek Krejčí Beran Jirásek Kubíček Hrubý Šíma Janda Zelenka Kalina
Jelen Brož Králík Bednář Kos Vacek Tůma Mašek Michálek Burian
=
Adámek Bahník Bartoň Bílek Boháč Bouček Cibulka Coufal Čapek Černoch
Dohnal Dolejš Drábek Dušek Dvořáček Dubský Faltus Filip Flégl Formánek
Fořt Gregor Hanák Hanzl Hlaváček Holý Horký Hošek Hovorka Hrabal
Hrdina Husák Chaloupka Chládek Jandák Janíček Jarolím Jedlička Jirák Kafka
Kalous Kaňka Klíma Kohout Kolman Kopřiva Kozák Krátký Krčmář Křivánek
Kubát Kuchař Kudrna Lang Lukáš Macek Matějka Mrázek Mužík Nedvěd
Nejedlý Neumann Nosek Ondráček Pavlík Pecha Pelikán Peterka Pilař Prokop
Radil Rejman Řezáč Sadílek Skála Slavík Smetana Souček Straka Strnad
Šebesta Šafránek Štefek Šindelář Škoda Tesař Trnka Uhlíř Urbánek Vágner
Vítek Vlach Vrána Zahradník Zámečník Zedník Žák Žižka
"""

IRREGULAR = {"Němec": "Němcová"}


def feminine(name: str) -> str:
	if name in IRREGULAR:
		return IRREGULAR[name]
	if name.endswith("ý"):
		return name[:-1] + "á"
	if name.endswith("í"):
		return name
	if name.endswith("něk"):
		return name[:-3] + "ňková"
	if name.endswith("ek"):
		return name[:-2] + "ková"
	if name.endswith("a"):
		return name[:-1] + "ová"
	if name.endswith(("ec", "el", "ěk")) or name[-1] in "áeéěioóuúůy":
		sys.exit(f"last names: no feminine form is known for {name}")
	return name + "ová"


def lasts() -> list[dict[str, object]]:
	"""The rows (name, sex, count) of the last names: each recalled name under m, and its feminine form under f."""
	rows = recalled_names.weighted("last names", LAST_RECALLED, TOP)
	return [{"name": form(name), "sex": sex, "count": n} for name, n in rows for sex, form in (("f", feminine), ("m", str))]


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
	tsv.write(out / "last-name.tsv", ["name", "sex", "count"], sorted(lasts(), key=lambda r: (str(r["name"]), str(r["sex"]))))


if __name__ == "__main__":
	main()
