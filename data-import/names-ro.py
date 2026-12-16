"""Rebuild data/ro_RO/first-name.tsv and last-name.tsv from a language model's recall.

    data-import/names-ro.py [--out DIR]

- Every name is a language model's recall of a name common in Romania, with the Romanian letters ă, â, î, ș and ț.
- Each list holds the commoner names from the most to the least common, then a line `=`, then the rarer ones. A
  commoner name has the count 100000 over the square root of its rank, and the rarer ones share the count of the last
  rank. These counts are estimates.
- A last name is the same for both sexes.
- The trade register on data.gov.ro holds the names of family businesses' members under CC BY 4.0, but the server cut
  every download of the file short, so no count is taken from it. Valid until it serves the file whole.
"""
from pathlib import Path

import recalled_names

OUT = Path(__file__).resolve().parent.parent / "data" / "ro_RO"
TOP = 100000

GIRLS_RECALLED = """
Maria Elena Ana Ioana Andreea Mihaela Alexandra Cristina Gabriela Daniela
Adriana Alina Georgiana Raluca Roxana Monica Diana Florentina Loredana Simona
Nicoleta Valentina Claudia Carmen Iuliana Laura Ramona Anca Oana Corina
Liliana Mariana Florica Viorica Floarea Ileana Vasilica Aurelia Rodica Domnica
Irina Larisa Bianca Teodora Antonia Denisa Sorina Camelia Lavinia Luminița
Marinela Magdalena Ecaterina Constantina Paraschiva Veronica Cornelia Felicia Silvia Sofia
Ștefania Georgeta Victoria Olga Lucia Otilia Niculina Aurica Angela Eugenia
Dorina Mirela Emilia Iulia Adina Anamaria Ana-Maria Maria-Magdalena Oana-Maria Ioana-Maria
=
Alexia Amalia Amelia Anastasia Andrada Anișoara Antoaneta Beatrice Brândușa Cătălina
Cecilia Clara Costinela Crina Daria Delia Doina Dumitra
Eliza Emanuela Evelina Flavia Florina Geanina Ionela Isabela Jana
Lăcrămioara Leontina Lidia Livia Luiza Mădălina Marcela Marioara Marina Marta
Melania Mioara Mirabela Narcisa Natalia Octavia Paula Petronela Petruța Rafaela
Rebeca Roberta Ruxandra Sabina Sanda Sânziana Smaranda Steliana Tatiana Teona
Timeea Valeria Vera Violeta Zamfira Zoe Ilinca Ariana Alisa
Casiana Sara Miruna Ilona Ingrid Iris Karina Medeea Mara Nadia
Adelina Agata Aida Albertina Alida Alma Ancuța Anica Anita Arabela
Aurora Axinia Bogdana Brîndușa Călina Carina Carla Catinca Celestina Chira
Cosmina Crenguța Dana Danela Denisia Despina Dochia Domnița Dorotea Ela
Eleonora Elisabeta Erika Estera Eudochia Eva Evdochia Filofteia Fira Georgeana
Ghizela Gina Gratiela Grațiela Ionuța Irene Isaura Iustina Ivona Jeana
Jeni Lenuța Liana Lili Lorena Lorelei Luana Lucreția Malvina Margareta
Marilena Marilia Matilda Maricica Mihaiela Milena Mina Mirabel Nela Nina
Noemi Ofelia Olivia Ortansa Ozana Pamela Patricia Penelopa Petra Profira
Reghina Renata Rita Romanița Rozalia Sanziana Săftica Serafima Silvana Simina
Sorana Stana Stela Susana Ștefana Tamara Tecla Teodosia Tincuța Ursula
Vasilisa Venera Vasilichia Vanesa Viviana Xenia Zenovia Zina
"""

BOYS_RECALLED = """
Ion Gheorghe Vasile Ioan Constantin Nicolae Mihai Alexandru Florin Andrei
Marian Marius Adrian Cristian Daniel Ionuț Gabriel Florian Dumitru George
Mircea Octavian Valentin Cătălin Bogdan Sorin Liviu Ștefan Petru Petre
Nicu Stelian Dragoș Radu Lucian Claudiu Viorel Cornel Aurel Victor
Ovidiu Robert Paul Laurențiu Răzvan Iulian Cosmin Sebastian Eugen Emil
Grigore Dorin Costel Romeo Silviu Marcel Iosif Traian Titus Dan
Anton Virgil Horia Sandu Sergiu Matei David Luca Tudor Rareș
=
Alin Alex Anghel Augustin Aurelian Barbu Beniamin Camil Cezar
Ciprian Codrin Costin Crin Darius Denis Dominic Doru Edward Eduard
Emanuel Felix Filip Flavius Gelu Ghiță Grațian Horațiu Ilie Ionel
Iacob Iacov Ignat Iustin Laurian Leonard Leon Lorin Manuel Marcelin
Marin Mădălin Mihail Mihnea Nelu Neculai Nicușor Norbert Olimpiu Ovidiu-Ionuț
Pavel Petrică Raul Remus Samuel Serafim Simion Spiridon Teodor Teofil
Toader Toma Tiberiu Valeriu Vasilică Vlad Vladimir Zaharia Ionuț-Alexandru Andrei-Cristian
Ștefănel Florinel Costache Aurică Gică Fănel Sandel Săndel Iuliu Mugur
Adam Adi Albert Alexe Ambrozie Anatol Antim Antonie Arsenie Artur
Atanase Aurelius Avram Basarab Bartolomeu Beni Benone Boris Bucur Călin
Cezarie Chiril Claudius Constantinel Cornelius Cosma Costi Costică Damian Daniil
Dănuț Decebal Dinu Dionisie Dorel Dorian Dragomir Ectorie Emanoil Emilian
Eremia Ermil Eusebiu Evghenie Fabian Faur Filimon Flaviu Florentin Francisc
Gavril Geo Ghenadie Grigoraș Haralambie Hristache Ilarie Ilarion Ioachim Ionică
Iorgu Irinel Isidor Iulius Ivan Laurean Lazăr Lenuș Lorenzo Luchian
Macarie Manole Marcu Mariean Mario Martin Matache Maxim Mihăiță Miron
Mitică Mitruț Moise Narcis Nectarie Nichifor Nicoară Nicodim Octavio Oliver
Onisim Orest Pahomie Pantelimon Paraschiv Patriciu Petrișor Pompiliu Porfirie Procopie
Rafael Remulus Renato Richard Rodion Roman Romulus Rudolf Sabin Savu
Sever Severin Sica Sigismund Silvestru Simon Sinel Sofronie Sorinel Stan
Stanciu Tancred Tănase Teofan Tiberius Timotei Tit Tobias Trifon Valentinian
Valerică Varlaam Vasi Veniamin Vicențiu Vintilă Visarion Vitalie Voicu Zamfir
Zeno
"""

LAST_RECALLED = """
Popa Popescu Pop Radu Ionescu Stoica Stan Dumitru Gheorghe Rusu
Munteanu Matei Constantin Șerban Moldovan Mihai Ciobanu Lazăr Andrei Diaconu
Marin Ilie Toma Nistor Ștefan Florea Oprea Tudor Barbu Cristea
Dinu Dumitrescu Coman Vasile Suciu Iordache Ionița Mocanu Georgescu Manole
Rotaru Marinescu Anghel Sandu Nicolae Voicu Neagu Cojocaru Zamfir Preda
Tănase Lungu Dobre Grigore Enache Bălan Chiriac Olteanu Lupu Ungureanu
Stanciu Baciu Bratu Iancu Nedelcu Petre Ursu Vlad Simion
Gavrilă Iacob Toader Nica Muntean Mureșan Croitoru Pană Bucur Dobrescu
Mărginean Manea Crăciun Dragomir Avram Zaharia Costache Gheorghiu Apostol Păun
Filip Pavel Călin Mazilu Neacșu Niță Sava Oancea Bogdan
=
Achim Aldea Alexandru Anton Ardeleanu Argintaru Axinte Bădescu Bădiță Bănică
Bărbulescu Bejan Belciug Bîrsan Boboc Bodea Bogoslov Boldea Borcea Bordea
Botezatu Brânză Bucșa Bucurescu Buda Bulgaru Burlacu Busuioc Butnaru Buzatu
Caraman Catană Căpraru Cazacu Ceaușu Cernat Chelaru Chirilă Chiț Chivu
Ciocan Ciobotaru Ciocoiu Ciolacu Ciubotaru Cocoș Codreanu Cojoc Coroian Costea
Cotoi Crețu Croitor Cucu Cîrstea Cîrlan Dăscălescu Decu Deaconu Dediu
Despa Dinescu Dobrin Dogaru Dorneanu Drăgan Drăghici Drăgoi Drăgulescu Duca
Dumbravă Epure Ene Ermurache Făcăeanu Fieraru Filimon Florescu Fodor Frățilă
Frunză Gaiță Gălățeanu Ganea Gavriliu Gherasim Gherman Ghiță Gîrbea Goga
Grama Grecu Groza Grosu Gruia Iamandi Iftimie Ignat Ilieș Iorga
Irimia Isac Ispas Istrate Ivan Ivănescu Jitaru Lăcătuș Lăzărescu Lăutaru
Leonte Lică Luca Lupaș Macovei Maftei Manolache Marcu Marcoci Mardare
Măcelaru Mândruță Mihăilă Mihăescu Militaru Mincu Miron Mitrea Mitroi Moraru
Mocanescu Morariu Motoc Nagy Negoiță Negru Nechifor Negrea Nemeș Neculai
Nițu Obreja Olaru Onofrei Oniga Orban Palade Panait Pantea Paraschiv
Pârvu Pârvulescu Pascu Păduraru Pârcălab Perianu Petcu Petrescu Pîrvu Pintilie
Plămădeală Podaru Pohoață Poenaru Popovici Porumb Prisăcaru Pruteanu Puiu Rădulescu
Rafailă Răducanu Rogojanu Roman Roșca Roșu Rotar Rus Sârbu Săndulescu
Scarlat Scurtu Sîrbu Soare Solomon Sorescu Stănciulescu Stănescu Stoenescu Stoian
Suru Surdu Szabo Tănăsescu Tătaru Teodorescu Tihan Timofte Tîrlea Trandafir
Trifan Trif Tudorache Turcu Ursache Vâlcu Văduva Vasilescu Velicu Vieru
Vintilă Voinea Vrabie Zaharescu Zamfirescu Zlate Zugravu Zăvoianu Hanganu Hîncu
"""


if __name__ == "__main__":
	firsts = recalled_names.firsts(GIRLS_RECALLED, BOYS_RECALLED, TOP)
	lasts = [{"name": name, "count": n} for name, n in recalled_names.weighted("lasts", LAST_RECALLED, TOP)]
	recalled_names.write(__doc__, OUT, firsts, lasts)
