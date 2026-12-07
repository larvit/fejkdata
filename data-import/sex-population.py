"""Rebuild data/sv_SE/sex.tsv, nb_NO/sex.tsv, da_DK/sex.tsv, fi_FI/sex.tsv, de_DE/sex.tsv, et_EE/sex.tsv, lt_LT/sex.tsv, lv_LV/sex.tsv, fr_FR/sex.tsv, en_US/sex.tsv, kl_GL/sex.tsv, is_IS/sex.tsv, de_AT/sex.tsv, nl_BE/sex.tsv, bg_BG/sex.tsv, hr_HR/sex.tsv, el_CY/sex.tsv, el_GR/sex.tsv, cs_CZ/sex.tsv, en_IE/sex.tsv, hu_HU/sex.tsv, it_IT/sex.tsv, fr_LU/sex.tsv, mt_MT/sex.tsv and en_GB/sex.tsv: the people of each sex.

    data-import/sex-population.py [--cache DIR] [--out-dir DIR]

- sv_SE: SCB's table BefolkningR1860N, the population at the end of 2024 (CC0 1.0, "Källa: SCB")
- nb_NO: Statistics Norway's StatBank table 07459, the population on 1 January 2026, all ages summed
  (CC BY 4.0, "Kilde: Statistisk sentralbyrå")
- da_DK: Statistics Denmark's table FOLK1A, the population on 1 January 2026 (CC BY 4.0, "Kilde: Danmarks Statistik")
- fi_FI: Statistics Finland's table 11rb, the population on 31 December 2025 (CC BY 4.0, "Source: Statistics Finland")
- de_DE: Eurostat's table demo_pjan, the population of Germany on 1 January 2025, from the Federal Statistical
  Office (CC BY 4.0, "Source: Eurostat")
- et_EE: Eurostat's table demo_pjan, the population of Estonia on 1 January 2025, from Statistics Estonia
  (CC BY 4.0, "Source: Eurostat")
- lt_LT: Eurostat's table demo_pjan, the population of Lithuania on 1 January 2025, from Statistics Lithuania
  (CC BY 4.0, "Source: Eurostat")
- lv_LV: Eurostat's table demo_pjan, the population of Latvia on 1 January 2025, from the Central Statistical Bureau
  of Latvia (CC BY 4.0, "Source: Eurostat")
- fr_FR: Eurostat's table demo_pjan, the population of France on 1 January 2025, from INSEE (CC BY 4.0,
  "Source: Eurostat"); Eurostat marks the figure provisional
- en_US: the Census Bureau's national population estimates by age and sex, the resident population on
  1 July 2024 (vintage 2024, public domain)
- kl_GL: Statistics Greenland's table BEXSTA, the population on 1 January 2026, all ages summed ("Data and content
  may be used with attribution", footer of stat.gl/en); a cell it leaves out and marks "-" counts zero
- is_IS: Eurostat's table demo_pjan, the population of Iceland on 1 January 2025, from Statistics Iceland (CC BY 4.0,
  "Source: Eurostat")
- de_AT: Eurostat's table demo_pjan, the population of Austria on 1 January 2025, from Statistics Austria (CC BY 4.0,
  "Source: Eurostat")
- nl_BE: the people of Belgium as a whole, not of Flanders: Statbel's population structure table has the Flemish
  Region's, but would add a second import for weights that no draw of `nl_BE.person` reads. Eurostat's table
  demo_pjan, the population of Belgium on 1 January 2025, from Statbel (CC BY 4.0,
  "Source: Eurostat")
- bg_BG: Eurostat's table demo_pjan, the population of Bulgaria on 1 January 2025, from the National Statistical
  Institute; Eurostat's licence is CC BY 4.0, and its credit is "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026"
- hr_HR: Eurostat's table demo_pjan, the population of Croatia on 1 January 2025, from the Croatian Bureau of
  Statistics; Eurostat's licence is CC BY 4.0, and its credit is "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026"
- el_CY: Eurostat's table demo_pjan, the population of Cyprus on 1 January 2025; Eurostat's licence is CC BY 4.0, and
  its credit is "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026"
- el_GR: Eurostat's table demo_pjan, the population of Greece on 1 January 2025; Eurostat's licence is CC BY 4.0, and
  its credit is "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026"
- en_IE: Eurostat's table demo_pjan, the population of Ireland on 1 January 2025; Eurostat's licence is CC BY 4.0, and
  its credit is "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026"
- cs_CZ: Eurostat's table demo_pjan, the population of Czechia on 1 January 2025; Eurostat's licence is CC BY 4.0, and its credit is "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026"
- hu_HU: Eurostat's table demo_pjan, the population of Hungary on 1 January 2025; Eurostat's licence is CC BY 4.0, and
  its credit is "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026"
- it_IT: Eurostat's table demo_pjan, the population of Italy on 1 January 2025; Eurostat's licence is CC BY 4.0, and
  its credit is "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026"
- fr_LU: Eurostat's table demo_pjan, the population of Luxembourg on 1 January 2025; Eurostat's licence is CC BY 4.0, and
  its credit is "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026"
- mt_MT: Eurostat's table demo_pjan, the population of Malta on 1 January 2025; Eurostat's licence is CC BY 4.0, and
  its credit is "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026"
- en_GB: the ONS's mid-2025 population estimates for the UK, the column of the United Kingdom (K02000001) in sheet
  MYE1, the population on 30 June 2025. Its licence is the Open Government Licence v3.0, and its credit is
  "Source: Office for National Statistics licensed under the Open Government Licence v3.0"

The names are ours: `kvinna` and `man`, `kvinne` and `mann`, `kvinde` and `mand`, `nainen` and `mies`, `Frau` and `Mann`, `naine` and `mees`, `moteris` and `vyras`, `sieviete` and `vīrietis`, `femme` and `homme`, `female` and `male`, `arnaq` and `angut`, `kona` and `karl`, `vrouw` and `man`, `жена` and `мъж`, `žena` and `muškarac`, `γυναίκα` and `άνδρας`, `žena` and `muž`, `nő` and `férfi`, `donna` and `uomo`, `mara` and `raġel`.
"""
import argparse
import csv
import io
import json
import sys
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
CENSUS = "https://www2.census.gov/programs-surveys/popest/datasets/2020-2024/national/asrh/nc-est2024-agesex-res.csv"
ROOT = Path(__file__).resolve().parent.parent / "data"
CACHE = Path(__file__).resolve().parent / "cache"
JSON = {"Content-Type": "application/json"}
NAMES = {"sv_SE": ("kvinna", "man"), "nb_NO": ("kvinne", "mann"), "da_DK": ("kvinde", "mand"), "fi_FI": ("nainen", "mies"), "de_DE": ("Frau", "Mann"), "et_EE": ("naine", "mees"), "lt_LT": ("moteris", "vyras"), "lv_LV": ("sieviete", "vīrietis"), "fr_FR": ("femme", "homme"), "en_US": ("female", "male"), "kl_GL": ("arnaq", "angut"), "is_IS": ("kona", "karl"), "de_AT": ("Frau", "Mann"), "nl_BE": ("vrouw", "man"), "bg_BG": ("жена", "мъж"), "hr_HR": ("žena", "muškarac"), "el_CY": ("γυναίκα", "άνδρας"), "el_GR": ("γυναίκα", "άνδρας"), "cs_CZ": ("žena", "muž"), "en_IE": ("female", "male"), "hu_HU": ("nő", "férfi"), "it_IT": ("donna", "uomo"), "fr_LU": ("femme", "homme"), "mt_MT": ("mara", "raġel"), "en_GB": ("female", "male")}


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


def eurostat(cache: str, geo: str) -> tuple[int, int]:
	"""(women, men) of a country on 1 January 2025."""
	cube = json.loads(source.fetch(EUROSTAT.format(geo=geo), cache, f"eurostat-demo_pjan-{geo}-2025.json", magic=b"{"))
	sexes = cube["dimension"]["sex"]["category"]
	if cube["id"] != ["freq", "unit", "age", "sex", "geo", "time"] or cube["size"] != [1, 1, 1, 2, 1, 1] or sexes["label"] != {"M": "Males", "F": "Females"}:
		sys.exit(f"table demo_pjan answers {cube['id']} of sizes {cube['size']} with sexes {sexes['label']}, not the Males and Females of {geo} in 2025")
	counts = {code: cube["value"][str(i)] for code, i in sexes["index"].items()}
	return counts["F"], counts["M"]


def germany(cache: str) -> tuple[int, int]:
	return eurostat(cache, "DE")


def estonia(cache: str) -> tuple[int, int]:
	return eurostat(cache, "EE")


def lithuania(cache: str) -> tuple[int, int]:
	return eurostat(cache, "LT")


def latvia(cache: str) -> tuple[int, int]:
	return eurostat(cache, "LV")


def france(cache: str) -> tuple[int, int]:
	return eurostat(cache, "FR")


def austria(cache: str) -> tuple[int, int]:
	return eurostat(cache, "AT")


def belgium(cache: str) -> tuple[int, int]:
	return eurostat(cache, "BE")


def bulgaria(cache: str) -> tuple[int, int]:
	return eurostat(cache, "BG")


def croatia(cache: str) -> tuple[int, int]:
	return eurostat(cache, "HR")


def cyprus(cache: str) -> tuple[int, int]:
	return eurostat(cache, "CY")


def greece(cache: str) -> tuple[int, int]:
	return eurostat(cache, "EL")


def czechia(cache: str) -> tuple[int, int]:
	return eurostat(cache, "CZ")


def ireland(cache: str) -> tuple[int, int]:
	return eurostat(cache, "IE")


def hungary(cache: str) -> tuple[int, int]:
	return eurostat(cache, "HU")


def italy(cache: str) -> tuple[int, int]:
	return eurostat(cache, "IT")


def luxembourg(cache: str) -> tuple[int, int]:
	return eurostat(cache, "LU")


def malta(cache: str) -> tuple[int, int]:
	return eurostat(cache, "MT")


def iceland(cache: str) -> tuple[int, int]:
	return eurostat(cache, "IS")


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


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out-dir", default=str(ROOT))
	a = p.parse_args()
	for locale, read in (("sv_SE", sweden), ("nb_NO", norway), ("da_DK", denmark), ("fi_FI", finland), ("de_DE", germany), ("et_EE", estonia), ("lt_LT", lithuania), ("lv_LV", latvia), ("fr_FR", france), ("en_US", america), ("kl_GL", greenland), ("is_IS", iceland), ("de_AT", austria), ("nl_BE", belgium), ("bg_BG", bulgaria), ("hr_HR", croatia), ("el_CY", cyprus), ("el_GR", greece), ("cs_CZ", czechia), ("en_IE", ireland), ("hu_HU", hungary), ("it_IT", italy), ("fr_LU", luxembourg), ("mt_MT", malta), ("en_GB", britain)):
		(women, men), (woman, man) = read(a.cache), NAMES[locale]
		tsv.write(Path(a.out_dir) / locale / "sex.tsv", ["code", "name", "count"], [{"code": "f", "name": woman, "count": women}, {"code": "m", "name": man, "count": men}])


if __name__ == "__main__":
	main()
