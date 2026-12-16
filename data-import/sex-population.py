"""Rebuild data/<locale>/sex.tsv for each locale this script lists: the people of each sex.

    data-import/sex-population.py [--cache DIR] [--out-dir DIR]

DATA-LICENSES.md names each locale's source, licence and credit. Each count is the whole population,
all ages summed. nl_BE counts the people of Belgium as a whole, not of Flanders alone: Belgium's split of
women and men stands in for Flanders', which no reader here fetches yet. A cell Statistics Greenland leaves out and marks "-" counts zero. The names of
the sexes are ours.
"""
import argparse
import csv
import io
import json
import re
import sys
from collections.abc import Callable
from pathlib import Path
from typing import Any

import source
import tsv
import xlsx

SCB = "https://api.scb.se/OV0104/v1/doris/en/ssd/BE/BE0101/BE0101A/BefolkningR1860N"
SSB = "https://data.ssb.no/api/v0/en/table/07459"
DST = "https://api.statbank.dk/v1/data"
EUROSTAT = "https://ec.europa.eu/eurostat/api/dissemination/statistics/1.0/data/demo_pjan?format=JSON&lang=EN&geo={geo}&age=TOTAL&sex=M&sex=F&time=2025"
STATFIN = "https://pxdata.stat.fi/PxWeb/api/v1/en/StatFin/vaerak/11rb.px"
GREENLAND = "https://bank.stat.gl/api/v1/en/Greenland/BE/BE01/BE0120/BEXSTA.px"
ONS = "https://www.ons.gov.uk/file?uri=/peoplepopulationandcommunity/populationandmigration/populationestimates/datasets/populationestimatesforukenglandandwalesscotlandandnorthernireland/mid2025/mye25tablesuk.xlsx"
ASUB = "https://pxweb.asub.ax/PXWeb/api/v1/sv/Statistik/BE/Befolkningens%20storlek%20och%20struktur/BE001.px"
HAGSTOVA = "https://hagstova.fo/en/population/population/population"
CENSUS = "https://www2.census.gov/programs-surveys/popest/datasets/2020-2024/national/asrh/nc-est2024-agesex-res.csv"
ROOT = Path(__file__).resolve().parent.parent / "data"
CACHE = Path(__file__).resolve().parent / "cache"
JSON = {"Content-Type": "application/json"}


def post(url: str, cache: str, name: str, query: object) -> Any:
	return json.loads(source.fetch(url, cache, name, magic=b"{", data=json.dumps(query).encode(), headers=JSON))


def sweden(cache: str) -> tuple[int, int]:
	"""(women, men) at the end of 2024."""
	query = {"query": [{"code": "Alder", "selection": {"filter": "item", "values": ["tot"]}}, {"code": "Kon", "selection": {"filter": "item", "values": ["1", "2"]}}, {"code": "Tid", "selection": {"filter": "item", "values": ["2024"]}}], "response": {"format": "json"}}
	meta = json.loads(source.fetch(SCB, cache, "scb-BefolkningR1860N-meta.json", magic=b"{"))
	kon = next(v for v in meta["variables"] if v["code"] == "Kon")
	if dict(zip(kon["values"], kon["valueTexts"])) != {"1": "men", "2": "women"}:
		sys.exit(f"SCB codes sex {dict(zip(kon['values'], kon['valueTexts']))}, not 1 for men and 2 for women")
	counts = {row["key"][1]: int(row["values"][0]) for row in post(SCB, cache, "scb-BefolkningR1860N-2024.json", query)["data"]}
	return counts["2"], counts["1"]


def norway(cache: str) -> tuple[int, int]:
	"""(women, men) on 1 January 2026."""
	query = {"query": [{"code": "Region", "selection": {"filter": "item", "values": ["0"]}}, {"code": "Kjonn", "selection": {"filter": "item", "values": ["1", "2"]}}, {"code": "Alder", "selection": {"filter": "all", "values": ["*"]}}, {"code": "ContentsCode", "selection": {"filter": "item", "values": ["Personer1"]}}, {"code": "Tid", "selection": {"filter": "item", "values": ["2026"]}}], "response": {"format": "json-stat2"}}
	cube = post(SSB, cache, "ssb-07459-2026.json", query)
	if cube["id"] != ["Region", "Kjonn", "Alder", "ContentsCode", "Tid"] or cube["size"][0] != 1 or cube["size"][3:] != [1, 1]:
		sys.exit(f"table 07459 has dimensions {cube['id']} of sizes {cube['size']}, not one region, sex, age, one count, one year")
	sexes = cube["dimension"]["Kjonn"]["category"]
	codes = sexes["index"] if isinstance(sexes["index"], list) else sorted(sexes["index"], key=sexes["index"].get)
	ages = cube["size"][2]
	if len(cube["value"]) != len(codes) * ages or None in cube["value"]:
		sys.exit("table 07459 holds a missing count or not one count for each sex and age")
	by = {code: sum(cube["value"][i * ages:(i + 1) * ages]) for i, code in enumerate(codes)}
	if {code: sexes["label"][code] for code in codes} != {"1": "Males", "2": "Females"}:
		sys.exit(f"table 07459 labels its sexes {sexes['label']}, not 1 for Males and 2 for Females")
	return by["2"], by["1"]


def denmark(cache: str) -> tuple[int, int]:
	"""(women, men) on 1 January 2026."""
	query = {"table": "FOLK1A", "format": "CSV", "delimiter": "Semicolon", "variables": [{"code": "KØN", "values": ["1", "2"]}, {"code": "TID", "values": ["2026K1"]}]}
	text = source.fetch(DST, cache, "dst-FOLK1A-2026K1.csv", magic=b"\xef\xbb\xbfK", data=json.dumps(query).encode(), headers=JSON).decode("utf-8-sig")
	rows = list(csv.reader(io.StringIO(text), delimiter=";"))
	if rows[0] != ["KØN", "TID", "INDHOLD"] or sorted(r[0] for r in rows[1:]) != ["Kvinder", "Mænd"] or {r[1] for r in rows[1:]} != {"2026K1"}:
		sys.exit(f"table FOLK1A answers {rows}, not the counts of Mænd and Kvinder in 2026K1")
	counts = {r[0]: int(r[2]) for r in rows[1:]}
	return counts["Kvinder"], counts["Mænd"]


def aland(cache: str) -> tuple[int, int]:
	"""(women, men) on 31 December 2025."""
	query = {"query": [{"code": "år", "selection": {"filter": "item", "values": ["2025"]}}, {"code": "kön", "selection": {"filter": "item", "values": ["2", "1"]}}], "response": {"format": "json-stat2"}}
	cube = post(ASUB, cache, "asub-BE001-2025.json", query)
	sexes = cube["dimension"]["kön"]["category"]
	if cube["id"] != ["år", "kön"] or cube["size"] != [1, 2] or sexes["label"] != {"2": "Kvinnor", "1": "Män"} or list(sexes["index"]) != ["2", "1"]:
		sys.exit(f"table BE001 answers {cube['id']} of sizes {cube['size']} with sexes {sexes['label']}, not the Kvinnor and Män of 2025")
	women, men = cube["value"]
	return women, men


def faroes(cache: str) -> tuple[int, int]:
	"""(women, men) on 1 January 2025, from the table Hagstova's page of population embeds."""
	page = source.fetch(HAGSTOVA, cache, "hagstova-population.html").decode()
	title = "Changes in population, Population primo by sex and month"
	for at in re.finditer(r"savedResultText:\s*", page):
		answer, _ = json.JSONDecoder().raw_decode(page, at.end())
		if answer["metadata"]["TITLE"]["TABLE"] == title:
			values = answer["metadata"]["VALUES"]
			if values["sex"] != ["Total (sex)", "Females", "Males"]:
				sys.exit(f"{HAGSTOVA} lists the sexes {values['sex']}, not the total, Females and Males")
			months = values["month"]
			women, men = (int(answer["data"][sex * len(months) + months.index("2025M01")]) for sex in (1, 2))
			return women, men
	sys.exit(f"{HAGSTOVA} embeds no table {title!r}")


def eurostat(geo: str) -> Callable[[str], tuple[int, int]]:
	"""A reader of (women, men) of a country on 1 January 2025, from Eurostat's table demo_pjan."""
	def read(cache: str) -> tuple[int, int]:
		cube = json.loads(source.fetch(EUROSTAT.format(geo=geo), cache, f"eurostat-demo_pjan-{geo}-2025.json", magic=b"{"))
		sexes = cube["dimension"]["sex"]["category"]
		if cube["id"] != ["freq", "unit", "age", "sex", "geo", "time"] or cube["size"] != [1, 1, 1, 2, 1, 1] or sexes["label"] != {"M": "Males", "F": "Females"}:
			sys.exit(f"table demo_pjan answers {cube['id']} of sizes {cube['size']} with sexes {sexes['label']}, not the Males and Females of {geo} in 2025")
		counts = {code: cube["value"][str(i)] for code, i in sexes["index"].items()}
		return counts["F"], counts["M"]
	return read


def finland(cache: str) -> tuple[int, int]:
	"""(women, men) on 31 December 2025."""
	query = {"query": [{"code": "timeperiod_y", "selection": {"filter": "item", "values": ["2025"]}}, {"code": "sukupuoli_9_20180101", "selection": {"filter": "item", "values": ["1", "2"]}}, {"code": "contentscode", "selection": {"filter": "item", "values": ["vaerak-vaesto"]}}], "response": {"format": "json-stat2"}}
	cube = post(STATFIN, cache, "statfin-11rb-2025.json", query)
	sexes = cube["dimension"]["sukupuoli_9_20180101"]["category"]
	if cube["id"] != ["timeperiod_y", "sukupuoli_9_20180101", "contentscode"] or cube["size"] != [1, 2, 1] or sexes["label"] != {"1": "Males", "2": "Females"} or list(sexes["index"]) != ["1", "2"]:
		sys.exit(f"table 11rb answers {cube['id']} of sizes {cube['size']} with sexes {sexes['label']}, not the Males and Females of 2025")
	men, women = cube["value"]
	return women, men


def greenland(cache: str) -> tuple[int, int]:
	"""(women, men) on 1 January 2026."""
	selections = [("place of birth", ["T"]), ("gender", ["M", "K"]), ("age", ["*"]), ("residence type", ["T"]), ("time", ["2026"])]
	query = {"query": [{"code": c, "selection": {"filter": "all" if v == ["*"] else "item", "values": v}} for c, v in selections], "response": {"format": "json-stat2"}}
	cube = post(GREENLAND, cache, "stat-gl-BEXSTA-2026.json", query)
	ids = [c for c, _ in selections]
	if cube["id"] != ids:
		sys.exit(f"table BEXSTA answers {cube['id']} of sizes {cube['size']}, not {ids}")
	sexes, ages = cube["dimension"]["gender"]["category"], cube["size"][2]
	if cube["size"] != [1, 2, ages, 1, 1] or sexes["label"] != {"M": "Men", "K": "Women"}:
		sys.exit(f"table BEXSTA answers sizes {cube['size']} with sexes {sexes['label']}, not the Men and Women of 2026")
	if any(cube["status"].get(str(i)) != "-" for i, n in enumerate(cube["value"]) if n is None):
		sys.exit("table BEXSTA leaves out a cell it does not mark with \"-\", the mark for zero people")
	by = {code: sum(n or 0 for n in cube["value"][i * ages:(i + 1) * ages]) for code, i in sexes["index"].items()}
	return by["K"], by["M"]


def america(cache: str) -> tuple[int, int]:
	"""(women, men) on 1 July 2024."""
	text = source.fetch(CENSUS, cache, "census-nc-est2024-agesex-res.csv").decode("utf-8")
	counts = {r["SEX"]: int(r["POPESTIMATE2024"]) for r in csv.DictReader(io.StringIO(text)) if r["AGE"] == "999"}
	if counts["0"] != counts["1"] + counts["2"]:
		sys.exit(f"the Census Bureau's total {counts['0']} is not its men {counts['1']} and women {counts['2']}")
	return counts["2"], counts["1"]


def britain(cache: str) -> tuple[int, int]:
	"""(women, men) of the United Kingdom on 30 June 2025."""
	data = source.fetch(ONS, cache, "ons-mye25tablesuk.xlsx", magic=b"PK")
	uk = {row[0]: row[1] for row in xlsx.rows(data, "MYE1", aligned=True) if len(row) > 1}
	if uk.get("Country Code") != "K02000001":
		sys.exit(f"MYE1's first column is {uk.get('Country Code')}, not the United Kingdom's K02000001")
	persons, women, men = (int(uk[label]) for label in ("All Persons", "Females", "Males"))
	if persons != women + men:
		sys.exit(f"the ONS's {persons} persons are not its {women} females and {men} males")
	return women, men


# Each locale's reader of (women, men), and its names for women and men.
LOCALES = {
	"bg_BG": (eurostat("BG"), "жена", "мъж"),
	"cs_CZ": (eurostat("CZ"), "žena", "muž"),
	"da_DK": (denmark, "kvinde", "mand"),
	"de_AT": (eurostat("AT"), "Frau", "Mann"),
	"de_DE": (eurostat("DE"), "Frau", "Mann"),
	"el_CY": (eurostat("CY"), "γυναίκα", "άνδρας"),
	"el_GR": (eurostat("EL"), "γυναίκα", "άνδρας"),
	"en_GB": (britain, "female", "male"),
	"en_IE": (eurostat("IE"), "female", "male"),
	"en_US": (america, "female", "male"),
	"es_ES": (eurostat("ES"), "mujer", "hombre"),
	"et_EE": (eurostat("EE"), "naine", "mees"),
	"fi_FI": (finland, "nainen", "mies"),
	"fr_FR": (eurostat("FR"), "femme", "homme"),
	"fr_LU": (eurostat("LU"), "femme", "homme"),
	"hr_HR": (eurostat("HR"), "žena", "muškarac"),
	"hu_HU": (eurostat("HU"), "nő", "férfi"),
	"is_IS": (eurostat("IS"), "kona", "karl"),
	"it_IT": (eurostat("IT"), "donna", "uomo"),
	"kl_GL": (greenland, "arnaq", "angut"),
	"lt_LT": (eurostat("LT"), "moteris", "vyras"),
	"lv_LV": (eurostat("LV"), "sieviete", "vīrietis"),
	"mt_MT": (eurostat("MT"), "mara", "raġel"),
	"nb_NO": (norway, "kvinne", "mann"),
	"nl_BE": (eurostat("BE"), "vrouw", "man"),
	"nl_NL": (eurostat("NL"), "vrouw", "man"),
	"pl_PL": (eurostat("PL"), "kobieta", "mężczyzna"),
	"pt_PT": (eurostat("PT"), "mulher", "homem"),
	"ro_RO": (eurostat("RO"), "femeie", "bărbat"),
	"sk_SK": (eurostat("SK"), "žena", "muž"),
	"sl_SI": (eurostat("SI"), "ženska", "moški"),
	"sv_AX": (aland, "kvinna", "man"),
	"fo_FO": (faroes, "kvinna", "maður"),
	"sv_SE": (sweden, "kvinna", "man"),
}


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out-dir", default=str(ROOT))
	a = p.parse_args()
	for locale, (read, woman, man) in LOCALES.items():
		women, men = read(a.cache)
		tsv.write(Path(a.out_dir) / locale / "sex.tsv", ["code", "name", "count"], [{"code": "f", "name": woman, "count": women}, {"code": "m", "name": man, "count": men}])


if __name__ == "__main__":
	main()
