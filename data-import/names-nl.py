"""Rebuild data/nl_NL/first-name.tsv and last-name.tsv from the Electoral Council's candidate lists.

    data-import/names-nl.py [--cache DIR] [--out DIR]

No open file of Dutch name counts was found. The Meertens Institute forbids reusing a substantial part of its
databases, its first-name database among them, without permission (https://meertens.knaw.nl/disclaimer). CBG forbids
reusing what its website holds without permission (https://cbg.nl/algemene-voorwaarden), and no licence was found for
its family-name database or for the Social Insurance Bank's baby names. The Electoral Council (Kiesraad) publishes
under CC0 a row for each candidate in the municipal elections of 2022 and 2026, so this script counts the names of
those rows. Candidates are adults who stood for a council, and more of them are men than women. Valid while no one
publishes Dutch name counts under a licence the project takes.

- Rows with the same initials, tussenvoegsel, surname and town count as one candidate, so one who moved between the
  elections counts twice. The first name and the sex are each the newest list's, or an older one's where it states
  none.
- A first name is the `Roepnaam`, the name the candidate goes by, counted under the sex the list states. A candidate
  whose rows state no sex counts no first name.
- A last name is the `Tussenvoegsel` and the `Achternaam`, such as `van 't Hof`. Rows differ in capitals, so a name
  counts in any case and is written as most rows write it.
- A name that fewer than 5 candidates bear is dropped, so no table holds a rare person's name. 5 is the fewest bearers
  Statbel publishes a first name with in a Belgian municipality.
- `tsv.NAME` checks a name with the `'t ` of a tussenvoegsel taken out, and a name it refuses is dropped.
"""
import argparse
import csv
import io
from collections import Counter
from collections.abc import Iterable
from pathlib import Path

import source
import tsv

DATASETS = "https://data.overheid.nl/sites/default/files/dataset/"
LISTS = {
	"kiesraad-gr2022.csv": DATASETS + "08b04bec-3332-4c76-bb0c-68bfaeb5df43/resources/GR2022_alle-kandidaten_2022-02-22T08.34.csv",
	"kiesraad-gr2026.csv": DATASETS + "09cf04e7-11ac-4b53-a2cc-baccf95e82fd/resources/Kandidatenlijsten_GR2026.csv",
}
SEX = {"m": "m", "male": "m", "v": "f", "female": "f"}
FLOOR = 5
OUT = Path(__file__).resolve().parent.parent / "data" / "nl_NL"
CACHE = Path(__file__).resolve().parent / "cache"


def people(files: Iterable[bytes]) -> list[tuple[str, str, str]]:
	"""Each candidate once, as (first name, sex, last name), from lists given oldest first."""
	seen: dict[tuple[str, ...], list[str]] = {}
	for body in reversed(list(files)):
		for row in csv.DictReader(io.StringIO(body.decode("utf-8-sig")), delimiter=";"):
			first, between, last, town = (tsv.straight(row[c].strip()) for c in ("Roepnaam", "Tussenvoegsel", "Achternaam", "Woonplaats"))
			key = (row["Initialen"].strip(), between.lower(), last.lower(), town.lower())
			person = seen.setdefault(key, ["", "", f"{between} {last}".strip()])
			person[0] = person[0] or first
			person[1] = person[1] or SEX.get(row["Geslacht"], "")
	return [(first, sex, last) for first, sex, last in seen.values()]


def counted(names: Iterable[str]) -> list[tuple[str, int]]:
	"""The (name, bearers) of each name that FLOOR or more bear, in the spelling most of them write."""
	spellings: dict[str, Counter[str]] = {}
	for name in names:
		spellings.setdefault(name.lower(), Counter())[name] += 1
	out = []
	for written in spellings.values():
		name = max(written, key=lambda n: (written[n], n))
		total = sum(written.values())
		if total >= FLOOR and tsv.NAME.match(name.replace("'t ", "")):
			out.append((name, total))
	return out


def firsts(candidates: list[tuple[str, str, str]]) -> list[dict[str, object]]:
	"""The rows (name, sex, count)."""
	rows: list[dict[str, object]] = [{"name": name, "sex": sex, "count": n} for sex in ("f", "m") for name, n in counted(first for first, s, _ in candidates if s == sex)]
	return sorted(rows, key=lambda r: (str(r["name"]), str(r["sex"])))


def lasts(candidates: list[tuple[str, str, str]]) -> list[dict[str, object]]:
	"""The rows (name, count)."""
	return [{"name": name, "count": n} for name, n in sorted(counted(last for _, _, last in candidates))]


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	out = Path(a.out)
	out.mkdir(parents=True, exist_ok=True)
	candidates = people(source.fetch(url, a.cache, name, magic=b"\xef\xbb\xbf") for name, url in LISTS.items())
	tsv.write(out / "first-name.tsv", ["name", "sex", "count"], firsts(candidates))
	tsv.write(out / "last-name.tsv", ["name", "count"], lasts(candidates))


if __name__ == "__main__":
	main()
