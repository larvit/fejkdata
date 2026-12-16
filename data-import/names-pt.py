"""Rebuild data/pt_PT/first-name.tsv and last-name.tsv: the first names from the registry institute's counts and a language model's recall, the last names from the recall.

    data-import/names-pt.py [--cache DIR] [--out DIR] [--women URL_OR_FILE] [--men URL_OR_FILE]

- The Instituto dos Registos e do Notariado publishes under CC BY-SA, as "Registo de Nomes (Feminino)" and "Registo de
  Nomes (Masculino)", the 20 female and the 20 male first names registered most in Portugal each year, with their
  counts (https://dados.gov.pt/datasets/nomesfeminino-2 and https://dados.gov.pt/datasets/nomesmasculino-2). The files
  hold 2017 to 2023. A name's count is the sum of the years that list it, so it leaves out the years the name was not
  among the 20.
- These count the names registered in those years, not the names people living in Portugal bear. So Santiago weighs
  more than António.
- Every other first name is a language model's recall of a name common in Portugal. Each recalled list holds the
  commoner names from the most to the least common, then a line `=`, then the rarer ones. The commoner names
  take the ranks after the published names. With P published names, the smallest of whose counts is c, the name of rank
  r has the count c × P / r. The rarer names have the count of the last rank. These counts are estimates, not published
  figures.
- No open file of Portuguese last name counts was found. The counts found are a study of the Sociedade Portuguesa de
  Informação Económica, a private company, as
  https://pt.wikipedia.org/wiki/Lista_dos_cem_apelidos_mais_frequentes_em_Portugal reprints it, and no licence was
  found for it. So every last name is recalled: a commoner one weighs 100000 over the square root of its rank, and the
  rarer ones share the count of the last rank. These counts are estimates too. The recall puts the commonest in much
  the order that study does, and takes none of its counts. That order ships, since which last names are commonest is
  general knowledge. Valid while no rights holder claims the order; after a claim, weigh the commonest names so that
  they no longer follow it.
- The registry's portal, dados.justica.gov.pt, answered 502 on 16 December 2026. So --women and --men default to its
  files as Portugal's web archive, https://arquivo.pt, captured them in 2025. dados.gov.pt lists newer files, of January
  2026, which could not be read; they replace the captures once the portal serves them.
- Valid while no open file of Portuguese first names below the yearly 20, or of last names, exists; one replaces the
  recall.
"""
import argparse
import csv
import io
import sys
from collections import Counter
from pathlib import Path

import recalled_names
import source
import tsv

FILES = "https://arquivo.pt/noFrame/replay/{}id_/https://dados.justica.gov.pt/dataset/"
WOMEN = FILES.format("20251204152121") + "ef89faf2-c327-4e4b-bb33-fbfca8e4c8c0/resource/bebdfef6-24d6-4c73-9453-686bb074cc7b/download/nomesfeminino.csvcsv"
MEN = FILES.format("20250830100016") + "825b6dc1-2bcd-4ccb-a6d6-98bb8c8a4781/resource/02b02260-1489-4c97-bc67-02cb34c6cc59/download/nomesmasculino.csvcsv"
HEADER = ["ID", "Ano", "NOME", "TOTAL"]
CACHE = Path(__file__).resolve().parent / "cache"
OUT = Path(__file__).resolve().parent.parent / "data" / "pt_PT"
LAST_TOP = 100000

WOMEN_RECALLED = """
Fátima Isabel Conceição Paula Teresa Rosa Sandra Cristina Helena Carla Susana Anabela Manuela Patrícia Sónia Andreia
Cláudia Marta Catarina Lúcia Sílvia Vera Graça Sara Rita Elisabete Célia Carina Liliana Tânia Raquel Filipa Luísa
Daniela Lurdes Alexandra Natália Ângela Paulina Glória Emília Fernanda Irene Olga Júlia Cátia Vanessa Telma
=
Albertina Adelaide Amélia Aida Adriana Alda Alzira Amanda Amália Anabel Arminda Augusta Bárbara Belmira Bianca Branca
Brígida Bruna Cândida Carlota Carmen Carminda Cecília Celeste Celina Cidália Clarisse Cremilde Custódia
Dália Deolinda Diamantina Dina Dolores Dora Dulce Edite Elisa Elsa Elvira Ermelinda Ester Estela Eugénia Felisbela
Filomena Flávia Florbela Gabriela Georgina Gisela Giovana Guida Guilhermina Henriqueta Hermínia Hortense Ilda
Ilídia Iolanda Íris Isaura Isilda Ivone Jacinta Jéssica Joaquina Josefa Josefina Judite Juliana Laurinda
Leocádia Leopoldina Lídia Lígia Lisete Lívia Lorena Lourdes Luana Luciana Ludovina Luna Mara Márcia Marlene 
Mercedes Micaela Mónica Nádia Nadine Nair Nélia Neuza Nicole Noélia Noémia Núria Odete Ofélia Olinda
Palmira Pamela Pilar Piedade Priscila Purificação Regina Renata Rosália Rosana Rosário Roberta Rute Sabrina Salomé
Sandrina Sheila Simone Solange Soraia Stela Tatiana Telmira Tília Umbelina Valentina Valéria Verónica
Violeta Virgínia Viviana Yara Zélia Zita Zulmira
"""

MEN_RECALLED = """
António Manuel Carlos Luís Paulo Joaquim Rui Jorge Fernando Nuno Ricardo Bruno André Sérgio Vítor Mário Hugo Alberto
Henrique Filipe Eduardo Marco Daniel Diogo David Armando Américo Domingos Augusto Alexandre Artur Vasco Fábio Hélder
Márcio Rúben Nélson Marcelo Alfredo Adriano Arlindo Abílio Álvaro Orlando Victor Ivo Leonel Raúl Renato Telmo César
=
Abel Acácio Adão Adelino Ademar Adolfo Afrânio Agostinho Albano Albino Alcino Aldo Amadeu Amândio Amílcar Anacleto
Aníbal Anselmo Antero Apolinário Aquiles Ariel Aristides Arnaldo Aureliano Avelino Baltazar Bartolomeu Basílio
Belmiro Benjamim Bento Benedito Boaventura Brás Brandão Caetano Camilo Cândido Casimiro Celestino Celso Cipriano
Cláudio Clemente Constantino Cristiano Cristóvão Custódio Damião Dário Delfim Dénis Diamantino Dionísio Diniz Domício
Edgar Edmundo Egas Elias Eliseu Emanuel Emídio Ernesto Estêvão Eugénio Evaristo Ezequiel Fabrício Faustino Feliciano
Felisberto Fausto Félix Firmino Flávio Florentino Fortunato Fradique Francelino Gaspar Geraldo Germano Gil Gilberto
Gilson Gregório Heitor Hélio Herculano Hermínio Horácio Humberto Iago Igor Ilídio Inácio Ismael Israel Ivan Jacinto
Jaime Januário Jerónimo Jesualdo Joel Jonas Josué Juliano Júlio Justino Lázaro Leandro Leonardo Leopoldo Lino Lourival
Lúcio Luciano Ludgero Marcos Mariano Martinho Matias Maurício Máximo Mauro Micael Moisés Narciso Natanael Nicolau
Noel Norberto Octávio Olavo Osvaldo Patrício Paulino Plácido Quintino Raimundo Ramiro Reinaldo 
Roberto Rogério Romeu Ronaldo Rosendo Rufino Sabino Salomão Samuel Sandro Sebastião Serafim Severino Silvano Silvério
Silvestre Simão Sílvio Tadeu Teodoro Teófilo Tibério Timóteo Tobias Torcato Ulisses Valdemar Valentim Valter Venâncio
Vergílio Virgílio Vicêncio Vivaldo Wilson Xavier Zacarias Zeferino
"""

LAST_RECALLED = """
Silva Santos Ferreira Pereira Oliveira Costa Rodrigues Martins Jesus Sousa Fernandes Gonçalves Gomes Lopes Marques Alves
Almeida Ribeiro Pinto Carvalho Teixeira Moreira Correia Mendes Nunes Soares Vieira Monteiro Cardoso Rocha Neves Coelho
Cruz Cunha Pires Ramos Reis Simões Antunes Matos Fonseca Machado Araújo Barbosa Tavares Lourenço Castro Figueiredo
Azevedo Freitas Magalhães Henriques Lima Guerreiro Baptista Pinheiro Faria Miranda Barros Morais Nogueira Esteves Anjos
Brito Campos Moura Leite Abreu Amaral Andrade Assunção Melo Guimarães Borges Valente Domingues Paiva Branco Pacheco
Torres Vaz Macedo Sá Serra Amorim Couto Sequeira Maia Leal Amaro Vicente
=
Aguiar Albuquerque Aleixo Alegria Alexandre Alho Alpoim Amado Amador Ambrósio Ângelo Aragão Arruda
Assis Ataíde Augusto Ávila Bacelar Bairrada Baião Balsemão Bandeira Barata Barbedo Barreira Barreiro Barreto Barroso
Basto Beirão Belchior Belo Bento Bernardes Bessa Bettencourt Bicho Boaventura Bonifácio Bordalo Borralho Botelho Braga
Bragança Brandão Bravo Brazão Bulhões Cabral Cabrita Cachapuz Caetano Caldeira Calado Câmara Caminha Canas Cândido
Canelas Capela Carapinha Cardim Carmo Carneiro Carrasco Carreira Carriço Casimiro Castanheira Catarino Cavaco Ceia
Cerqueira Chagas Chaves Cid Cipriano Coimbra Colaço Conceição Condeço Cordeiro Corte-Real Coutinho Craveiro Crespo
Custódio Dâmaso Damas Dantas Delgado Dias Dinis Diogo Duarte Durão Encarnação Escobar Espírito-Santo Estrela Evangelista
Falcão Farinha Feio Feliciano Félix Ferrão Ferraz Fidalgo Filipe Flores Fontes Fontoura Fortes Fragoso Franco Frazão
Frias Frois Furtado Gago Galvão Gama Gameiro Garcia Gaspar Geraldes Gil Godinho Góis Gouveia Graça Grilo Guedes Guerra
Jardim Jorge Lacerda Ladeira Lage Lameiras Lamy Laranjeira Leão Leitão Lemos Lobato Lobo Loureiro Louro Lucas Luz
Macieira Madeira Madureira Maduro Magro Malheiro Mansilha Marinho Marreiros Marta Mascarenhas Mata Mateus Matias Medeiros
Meireles Menezes Mesquita Mira Modesto Moniz Monte Montenegro Morgado Mota Mourão Moutinho Murta Nascimento Natário
Neto Nobre Nóbrega Norte Novais Novo Ourique Paixão Palma Palmeira Parente Passos Patrício Peixoto Pena
Penedo Penha Peralta Perdigão Peres Pessoa Pestana Pimenta Pimentel Pina Pinho Pissarra Poças Pombo Pontes
Porto Portela Prates Prazeres Proença Quaresma Queirós Quental Quintas Quintela Raposo Rato Real Rebelo Rego Reino
Resende Ribas Rios Rodovalho Rolo Romão Rosa Rosado Rosário Roque Rufino Ruivo Sabino Sacramento Sales Salgado
Salvador Sampaio Sanches Santana Santiago Saraiva Sardinha Seabra Seixas Semedo Sena Serpa Serrano Serrão Severino
Simas Sobral Sobreira Soeiro Sottomayor Taborda Távora Teles Temudo Tenreiro Tinoco Toledo Tomé Trindade Valadas Valadão
Valério Vargas Varela Vasconcelos Veiga Velez Veloso Ventura Verde Vergueiro Viana Vidal Vidigal Vilela Vilhena Vinagre
Vinhas Vital Xavier Zagalo Zambujo
"""


def published(body: bytes) -> list[tuple[str, int]]:
	"""The rows (name, count) of one register file, each name's count the sum of its years, the commonest first."""
	rows = csv.DictReader(io.StringIO(body.decode("utf-8-sig"), newline=""))
	if rows.fieldnames != HEADER:
		sys.exit(f"the register's columns are {rows.fieldnames}, want {HEADER}")
	counts: Counter[str] = Counter()
	seen: set[tuple[str, str]] = set()
	for row in rows:
		name, year = tsv.straight(row["NOME"]), row["Ano"]
		if (name, year) in seen:
			sys.exit(f"{name!r} is listed twice for {year}")
		if not tsv.NAME.fullmatch(name):
			sys.exit(f"{name!r} is not a name in letters")
		seen.add((name, year))
		counts[name] += int(row["TOTAL"])
	return counts.most_common()


def main() -> None:
	p = argparse.ArgumentParser(description=(__doc__ or "").splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out", default=str(OUT))
	p.add_argument("--women", default=WOMEN)
	p.add_argument("--men", default=MEN)
	a = p.parse_args()
	firsts: list[dict[str, object]] = []
	for sex, what, url, recalled in (("f", "women", a.women, WOMEN_RECALLED), ("m", "men", a.men, MEN_RECALLED)):
		top = published(source.fetch(url, a.cache, f"irn-nomes-{what}.csv"))
		firsts += [{"name": name, "sex": sex, "count": n} for name, n in recalled_names.ranked(top, recalled, what)]
	lasts: list[dict[str, object]] = [{"name": name, "count": n} for name, n in recalled_names.weighted("last names", LAST_RECALLED, LAST_TOP)]
	folder = Path(a.out)
	tsv.write(folder / "first-name.tsv", ["name", "sex", "count"], sorted(firsts, key=lambda r: (str(r["name"]), str(r["sex"]))))
	tsv.write(folder / "last-name.tsv", ["name", "count"], sorted(lasts, key=lambda r: str(r["name"])))


if __name__ == "__main__":
	main()
