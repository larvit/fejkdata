"""Rebuild data/hu_HU/first-name.tsv and last-name.tsv: the first names from the Hungarian Central Statistical Office's top 50 and a language model's recall, the last names from the recall.

    data-import/names-hu.py [--out DIR]

- The 50 commonest boys' names and girls' names of the children born in 2025 keep the counts of the infographic "Az 50
  leggyakrabban választott fiú utónév" and "… lány utónév" of the Hungarian Central Statistical Office (CC BY 4.0,
  credit "Source: HCSO / ksh.hu", https://www.ksh.hu/infografika/2026/nevek_2015-2025.pdf), which takes them from the
  Ministry of the Interior's register. The counts are in `BOYS_PUBLISHED` and `GIRLS_PUBLISHED`, read from the PDF's text.
- Every other first name is a language model's recall of a name common in Hungary, and so is every last name: the
  infographic counts no name below its top 50 and no last name, and the register's own top-100 files state no licence. A
  list holds the commoner names from the most to the least common, then a line `=`, then the rarer ones. A commoner first
  name, ranked on from 51, has the smallest published count times 50 over its rank, and the rarer ones share the count
  of the last rank. A commoner last name has the count 100000 over the square root of its rank, and the rarer ones share
  the count of the last rank. These counts are estimates.
- A last name is the same under both sexes, so its table has no sex column.
- The infographic lists each year from 2015 to 2025, and the script keeps 2025. Its counts are the newborns' of one
  year, not the living's. A name the PDF writes with a ligature, such as the `ﬁ` of `Szoﬁa`, is stored as its letters.
- Valid while no open register of Hungarian last names, or of first names below the top 50, exists; one replaces the
  recall.
"""
import argparse
import itertools
import sys
import unicodedata
from pathlib import Path

import recalled_names
import tsv

OUT = Path(__file__).resolve().parent.parent / "data" / "hu_HU"
TOP = 100000

BOYS_PUBLISHED = """
Dominik 1267 Olivér 984 Milán 853 Levente 820 Noel 813 Marcell 806 Bence 796 Benett 757 Máté 751 Botond 713
Zalán 669 Ádám 642 Zsombor 642 Dániel 625 Áron 581 Nolen 502 Dávid 498 Benedek 462 Zente 441 Barnabás 436
Ábel 434 Hunor 427 Márk 410 Nimród 376 Tamás 366 Kornél 364 Balázs 355 László 351 Zétény 333 Márton 317
Péter 312 Kristóf 312 Vince 311 Martin 308 Bendegúz 302 Soma 299 Alex 297 Gergő 294 András 267 Attila 265
Bálint 264 Eliot 258 Ármin 258 Zoltán 251 Benjámin 238 Gábor 234 Patrik 224 István 223 Ákos 221 Kevin 215
"""

GIRLS_PUBLISHED = """
Hanna 743 Luca 730 Zoé 722 Emma 672 Léna 662 Anna 647 Olívia 607 Kamilla 495 Lili 483 Szoﬁa 453
Lara 432 Alíz 428 Mira 385 Boglárka 385 Flóra 383 Sára 355 Izabella 352 Laura 345 Zsóﬁa 337 Jázmin 336
Lilien 324 Blanka 322 Abigél 321 Adél 321 Lilla 319 Emília 308 Janka 299 Linett 295 Bella 291 Maja 289
Panna 288 Liza 288 Nóra 287 Zselyke 286 Gréta 279 Dorka 279 Nazira 271 Elizabet 267 Milla 263 Róza 257
Csenge 255 Elena 255 Liliána 254 Eliza 240 Rebeka 235 Szóﬁa 224 Júlia 218 Bianka 212 Nara 211 Zora 207
"""

BOYS_RECALLED = """
János József Sándor Ferenc Csaba Lajos Imre Mihály Gyula Róbert
Miklós Tibor Béla Richárd Norbert Roland Krisztián Szabolcs Zsolt Viktor
Gergely Károly Pál Dénes Endre Árpád Géza Jenő Mátyás Ottó
Szilárd Henrik Erik Ernő Vilmos Rudolf Elemér Antal Albert Csongor
=
Ambrus Bertalan Bertold Dezső Ede Fábián Gáspár Gellért Győző Hugó
Iván Kálmán Kende Kolos Lóránt Mór Rezső Simon Szilveszter Teodor
Vendel Zsigmond Benő Domonkos Dorián Előd Emil Félix Frigyes Gusztáv
Hubert Izsák Jakab Leó Lukács Menyhért Mózes Nándor Pongrác Rajmund
Sebestyén Szervác Tihamér Timót Tivadar Valér Vazul Vid Vencel Kázmér
Oszkár Aurél Bódog
Adorján Alajos Alfréd Andor Armand Arnold Artúr Barna Bazil Bertram
Csanád Ciprián Domokos Elek Emánuel Ervin Ferdinánd Flórián Gedeon Gerzson
Gyárfás György Herbert Ignác Ivó Jónás Kelemen Kilián Kristián Lázár
Lehel Lénárd Lőrinc Manó Marcel Márió Miksa Nátán Nikolasz Orbán
Ödön Pelbárt Rafael Ruben Salamon Sámuel Tádé Tódor Urbán Aladár
Albin Bernát Bonifác Brúnó Cirill Edmund Egon Ernest Eugén Hilár
Hermann Jeromos Konrád Kozma Leander Leonárd Lipót Ottokár Rókus Szaniszló
Vitális Zénó
"""

GIRLS_RECALLED = """
Katalin Éva Mária Erzsébet Ilona Zsuzsanna Judit Ágnes Andrea Anikó
Margit Edit Gabriella Mónika Eszter Krisztina Tímea Beáta Nikolett Viktória
Réka Fanni Dóra Petra Barbara Bernadett Orsolya Veronika Henrietta Vivien
Klaudia Csilla Erika Hajnalka Ildikó Julianna Klára Magdolna Noémi Melinda
=
Piroska Rozália Aranka Borbála Irén Jolán Terézia Ágota Adrienn Alexandra
Annamária Angéla Anita Bettina Cecília Cintia Dalma Diána Dorottya Emese
Enikő Etelka Franciska Gizella Gyöngyi Hedvig Ibolya Jusztina Kinga Lenke
Lídia Lujza Marianna Marietta Márta Mercédesz Nelli Nikoletta Olga Paula
Rita Rózsa Sarolta Szilvia Tamara Teréz Vera Vanda Zita Zsanett
Zsuzsa Ilka Ottilia Renáta Roxána Szabina Dorina Lívia Hella Gitta
Alexa Amália Anasztázia Angelika Antónia Arabella Aurélia Auróra Beatrix Berta
Betti Brigitta Celesztina Edina Elvira Emőke Fruzsina Georgina Gerda Gertrúd
Helga Helén Hermina Ida Imola Irma Iringó Izolda Johanna Karolina
Kata Katinka Kitti Kornélia Kriszta Lea Leonóra Magda Margaréta Mariann
Martina Matild Melitta Mirella Mirjam Nina Pálma Patrícia Regina Stefánia
Stella Szandra Tünde Valéria Viola Violetta Virág Amanda
"""

LAST_RECALLED = """
Nagy Kovács Tóth Szabó Horváth Varga Kiss Molnár Németh Farkas
Balogh Papp Takács Juhász Mészáros Oláh Simon Rácz Fekete Szilágyi
Török Fehér Balázs Gál Kis Szűcs Kocsis Pintér Fodor Orbán
Szántó Magyar Hegedűs Sándor Katona Antal Budai Biró Jakab Bogdán
Sípos Vincze Lukács Gulyás Kelemen Bodnár Máté Boros Bálint Szalai
Hajdu Veres Deák Fülöp Illés Barta Csonka Virág Bakos Vass
Kozma Somogyi Pap Bán Szekeres Pásztor Mezei Lengyel Nemes Kerekes
Fazekas Sebők Gáspár Dudás Borbély Soós Vörös Kardos Tamás Pál
=
Lakatos Bognár Ács Orosz Szőke Fábián Balla Mátyás Halász Dobos
Bodó Lázár Mihály Nyári Kónya Szegedi Győri Újvári Rózsa Barna
Kaszás Bartha Tarr Szabados Gyenes Mátrai Szigeti Jankovics Madarász Kálmán
Csizmadia Nyíri Zsigmond Benkő Székely Szűts Vadász Szente Szakács Szőllősi
Csordás Andrási Vida Pataki Rigó Lantos Baranyi Bartos Hornyák Nyerges
Szarka Gombos Kádár Sebestyén Tőkés Mikó Kerti Ferenczi Dóczi Hunyadi
Bakó Csiszár Dobó Domokos Erdős Faragó Gémes Gergely Gyulai Hajdú
Hegyi Hidvégi Hoffmann Jónás Kurucz Laczkó Lukácsi Magyari Major Márton
Nádor Novák Palotás Pethő Sárközi Szél Szikszai Szőcs Tar Tihanyi
Tolnai Torma Vajda Váradi Vámos Vékony Almási Barabás Baráth Berki
Bertalan Bodor Boda Bors Czakó Csáki Csóka Dávid Fejes Fenyvesi
Gazdag Hajnal Halmai Hegedüs Holló Jenei Kalmár Kántor Lakos Lencsés
Mándi Mester Mohácsi Oravecz Patai Pék Rádai Sárosi Szalay Szendrei
Szilvási Tőke Tompa Zalai Zelei Kertész Sipos Csányi Péter
"""


def published(text: str, what: str) -> list[tuple[str, int]]:
	"""The rows (name, count) of a list of `name count` pairs, in the order of their ranks; a ligature of the PDF is its letters, and the script exits on a count above the one before it, a name listed twice or a name with no count."""
	words = unicodedata.normalize("NFKC", text).split()
	if len(words) % 2:
		sys.exit(f"{what}: the published names are not pairs of a name and a count")
	rows = [(name, int(count)) for name, count in zip(words[::2], words[1::2])]
	names = [name for name, _ in rows]
	if len(set(names)) != len(names):
		sys.exit(f"{what}: a published name is listed twice")
	if any(later > earlier for (_, earlier), (_, later) in itertools.pairwise(rows)):
		sys.exit(f"{what}: a count is above the one before it, so the names are not in the order of their ranks")
	return rows


def firsts() -> list[dict[str, object]]:
	"""The rows (name, sex, count) of the first names."""
	rows: list[dict[str, object]] = []
	for sex, what, top, recalled in (("f", "girls", GIRLS_PUBLISHED, GIRLS_RECALLED), ("m", "boys", BOYS_PUBLISHED, BOYS_RECALLED)):
		rows += [{"name": name, "sex": sex, "count": n} for name, n in recalled_names.ranked(published(top, what), recalled, what)]
	return rows


def lasts() -> list[dict[str, object]]:
	"""The rows (name, count) of the last names."""
	return [{"name": name, "count": n} for name, n in recalled_names.weighted("last names", LAST_RECALLED, TOP)]


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--out", default=str(OUT))
	out = Path(p.parse_args().out)
	out.mkdir(parents=True, exist_ok=True)
	tsv.write(out / "first-name.tsv", ["name", "sex", "count"], sorted(firsts(), key=lambda r: (str(r["name"]), str(r["sex"]))))
	tsv.write(out / "last-name.tsv", ["name", "count"], sorted(lasts(), key=lambda r: str(r["name"])))


if __name__ == "__main__":
	main()
