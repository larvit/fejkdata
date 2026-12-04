"""Rebuild data/hr_HR/first-name.tsv and last-name.tsv from a language model's recall.

    data-import/names-hr.py [--out DIR]

- Every name is a language model's recall of a name common in Croatia, written in the Latin alphabet.
- Each list holds the commoner names from the most to the least common, then a line `=`, then the rarer ones. A
  commoner name has the count 100000 over the square root of its rank, and the rarer ones share the count of the last
  rank. These counts are estimates.
- A last name is the same under both sexes, so its table has no sex column.
- No open bulk file of Croatian name counts exists under a licence the project takes, so no count is kept. The Croatian
  Bureau of Statistics publishes the 2021 Census counts only through a lookup that answers for one name at a time, shows
  no count under 10 and states no licence. Its 2011 files on data.gov.hr, the commonest surnames by municipality and
  first names by county, state "Licence not specified". Valid until such a file exists.
"""
import argparse
from pathlib import Path

import recalled_names
import tsv

OUT = Path(__file__).resolve().parent.parent / "data" / "hr_HR"
TOP = 100000

GIRLS_RECALLED = """
Marija Ana Ivana Katarina Marina Mirjana Jelena Nada Ljiljana Snježana
Kristina Tatjana Nikolina Maja Branka Dragica Danijela Mihaela Marta Martina
Anita Sanja Vesna Josipa Ivanka Zdenka Božica Željka Barbara Dubravka
Slavica Tanja Nataša Mara Antonija Iva Petra Nives Lucija Matea
Sandra Dora Emma Mia Sara Ema Lana Lea Laura Anja
Karla Nina Paula Elena Ena Gabrijela Iris Magdalena Silvija Sonja
Renata Višnja Zorica Biljana Gordana Jasna Jasmina Dijana Vlasta Milena
Ružica Štefica Kata Ankica Draga Ljubica Vera Terezija Julija Dragana
=
Adrijana Alma Amelija Andrea Andreja Angela Anamarija Anica Antea Antonela
Biserka Blanka Borka Bojana Cecilija Davorka Dina Dolores Doroteja Draženka
Dunja Eva Franciska Frana Glorija Hana Helena Ines Irena Ivona Jadranka
Jagoda Jozefina Jozica Jurka Karolina Klara Klaudija Kornelija Lidija Lorena
Lovorka Ljerka Manda Margareta Marica Marijana Marinela Mirela Mirta Monika
Morana Nađa Nedjeljka Neda Nevenka Nikoleta Olga Olivera Patricija Pavica
Rajka Rebeka Rita Romana Rozalija Sabina Sofija Stana Stela Suzana Tea
Tena Tihana Valentina Vanja Vedrana Veronika Viktorija
Vinka Zlata Zora Zrinka
Alenka Alojzija Amalija Aurora Bernarda Bernardica Bosiljka Dalija Darija Davorina
Edita Ela Elizabeta Ester Fani Filomena Gita Grozdana Hrvojka Ilinka
Ivančica Jela Jelka Julijana Katica Krešimira Ksenija Larisa Lejla Leona
Mejra Melita Mila Mirjam Nadica Nela Nera Nika Olja Ozana
Pavla Radmila Ruža Slađana Smiljana Sunčica Tamara Tara Valerija Vida
"""

BOYS_RECALLED = """
Ivan Marko Josip Stjepan Tomislav Mario Ante Mladen Zoran Davor
Darko Željko Zvonimir Dario Matija Luka Filip Nikola Damir Goran
Dražen Branko Mihael Mate Petar Antun Vladimir Krunoslav Hrvoje Dino
Dalibor Igor Ivica Robert Tihomir Boris Domagoj Marijan Miroslav Zdravko
Dragan Slavko Danijel Dejan Božidar Duje Karlo Leon Jakov Fran
David Toni Nenad Siniša Ilija Pavao Ivo Jure Frane Marin
Mirko Andrija Anton Branimir Denis Eduard Vedran Milan Vlado Zlatko
Tin Roko Lovro Borna Bruno Patrik Kristijan Ivor Juraj Dominik
=
Adam Alen Aleksandar Alan Ambroz Andrej Anđelko Arijan Bartol Benjamin
Berislav Blaž Bogdan Bojan Bernard Borislav Čedomir Dani
Daniel Davorin Dinko Dobroslav Dubravko Dušan Emanuel Emil
Erik Fabijan Ferdinand Florijan Franjo Gabrijel Gordan Grgur Hrvatin
Janko Jelko Jerko Joso Jozo Julijan Kazimir Klement Kornel Kruno
Krešimir Lav Leopold Ljubo Marinko Marjan Matko Maksimilijan Mihovil
Milivoj Mislav Mijo Nedjeljko Neven Niko Oliver Orsat Pero Rade
Radovan Rajko Ratko Remi Sandi Saša Silvio Srećko Stipe Šime
Tadija Tvrtko Valent Veljko Viktor Vinko Vjekoslav Zdenko Zlatan Zvonko
Aco Bonifacije Cvjetko Damjan Darijo Davorko Dragutin Drago Ervin
Franko Gojko Ilko Jadran Jasmin Joza Julio
Kuzma Lazar Ljudevit Luciano Mato Matej Mile Mirsad Nedo Nino Olivijer Pavle
Perica Rudolf Slaven Slavomir Stanko Sven Teo Tonči Tomo Vice Vilim Vitomir Zdeslav Zrinko
"""

LAST_RECALLED = """
Horvat Kovačević Babić Marić Jurić Novak Kovač Knežević Vuković Marković
Petrović Matić Tomić Pavlović Kovačić Božić Blažević Grgić Pavić Perić
Radić Filipović Šarić Lovrić Vidović Perković Popović Bošnjak Jukić Barišić
Knez Lukić Šimunić Mikulić Jelić Marjanović Brkić Zorić Tadić Matković
Katić Vlahović Ivanović Jurković Bilić Galić Mihaljević Martinović Posavec Šimić
Vrdoljak Kralj Herceg Župan Mandić Pejić Rukavina Cvitković Orešković Krznarić
Bukovac Franjić Maksimović Lončar Ćosić Tomašević Horvatić Pranjić Sertić Štefanić
Jakovljević Rašić Šokčević Dujmović Despot Mrkonjić Periša Barić Bakić Delić
=
Abramović Anić Antunović Arbanas Balić Banić Bašić Begić Benić Bešlić Biondić
Bogdanović Bogović Borovac Bratić Bulić Buljan Burić Car Crnković Čačić
Čavar Čolak Ćurić Dragičević Dragun Đurić Đurđević Filipčić Fabijanić Gašparić
Glavaš Golubić Gospić Gudelj Hrvoj Ilić Ivančić Ivić Jakšić Jambrek
Jozić Jurišić Kalinić Kasumović Klarić Klasić Kolar Kolarić Komljenović Kos
Kosanović Krajina Kranjčić Kristić Kuzmanović Lazić Lešić Lisac Lukačić Majić
Marinović Matijević Medved Mesić Mijatović Mikić Milković Mišić Mlinarić Modrić
Mustapić Nikolić Novosel Obradović Odak Ostojić Pajić Palić Pavletić Pecotić
Pešić Pintarić Plevnik Prpić Radošević Rakić Relja Rogić Rožić Sabljak
Sekulić Skenderović Slavić Smoljan Stanić Stipić Šarac Šegota Šimunović Škrlec
Štimac Tolić Tkalčić Tuđman Turk Uremović Vidaković Višnjić Vlašić Vranješ Vukelić
Vulić Zeba Zelić Zovko Žagar Žigić Žilić Žubrinić Županić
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
