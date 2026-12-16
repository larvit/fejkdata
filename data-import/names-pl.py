"""Rebuild data/pl_PL/first-name.tsv and last-name.tsv from the PESEL register's name counts (CC0 1.0).

    data-import/names-pl.py [--first-female URL_OR_FILE] [--first-male URL_OR_FILE] [--last-female URL_OR_FILE]
                            [--last-male URL_OR_FILE] [--first-min N] [--last-min N] [--cache DIR] [--out DIR]

The counts are the register's on 20 January 2026, of the living, from dane.gov.pl's datasets "Lista imion
występujących w rejestrze PESEL" (the field "imię pierwsze", so second names are left out) and "Nazwiska
występujące w rejestrze PESEL", each split by the sex the register holds. A last name has a row for each sex that
bears it, so a woman's is the register's feminine form, such as Kowalska.

- A name is written in capitals there. It takes a capital at the start of each part, a space or a hyphen apart, and
  after an O' or a D'. A particle such as `van` or `del` takes a capital too, since the register does not say
  which spelling its bearers use.
- "Brak danych", "Brak imienia" and "Brak" are what the register writes for no first name, and go. "Brak" stays as a
  last name, which Poles bear.
- A label that is not a name in letters, as `tsv.NAME` says, goes.
- A name holding the African D, Ɖ, or the click letter ǃ goes: the register's few such rows read as mistypings, and
  `ascii` folds neither.
- A first name keeps every one borne by at least --first-min people, a last name by at least --last-min: the lowest of
  5, 10, 20, 50, 100, 200 and 500 that leaves its table at most 60,000 rows, as `docs/decisions.md` chooses for the
  other tables of counted bearers.
"""
import argparse
import re
from collections.abc import Collection, Iterable
from pathlib import Path

import source
import tsv
import xlsx

API = "https://api.dane.gov.pl/1.4/resources/{}/file"
FIRST = {"f": API.format(1159670), "m": API.format(1159669)}
LAST = {"f": API.format(1148811), "m": API.format(1148808)}
OUT = Path(__file__).resolve().parent.parent / "data" / "pl_PL"
CACHE = Path(__file__).resolve().parent / "cache"
NO_FIRST_NAME = frozenset({"Brak", "Brak Danych", "Brak Imienia"})
MISTYPED = frozenset("Ɖǃ")
FIRST_MIN = 5
LAST_MIN = 100


def cased(name: str) -> str:
	"""The register's capitals as a name is written."""
	parts = re.split(r"([ -])", tsv.straight(name).lower())
	return "".join(p[0].upper() + "'" + p[2:].capitalize() if re.match(r"[od]'", p) else p.capitalize() for p in parts)


def counted(rows: Iterable[list[str]], floor: int, skip: Collection[str] = ()) -> list[tuple[str, int]]:
	"""The names of a sheet borne by at least floor people, the commonest first, whose header row, names in skip and labels that are no name are dropped. A row holds the name first and its count last."""
	names = [(cased(cells[0]), int(cells[-1])) for cells in rows if len(cells) >= 2 and cells[-1].isdigit()]
	return tsv.common([(n, c) for n, c in names if n not in skip and not MISTYPED & set(n) and tsv.NAME.match(n)], floor)


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--first-female", default=FIRST["f"])
	p.add_argument("--first-male", default=FIRST["m"])
	p.add_argument("--last-female", default=LAST["f"])
	p.add_argument("--last-male", default=LAST["m"])
	p.add_argument("--first-min", type=int, default=FIRST_MIN, help="bearers a first name needs")
	p.add_argument("--last-min", type=int, default=LAST_MIN, help="bearers a last name needs")
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()

	def sheet(url: str, name: str) -> Iterable[list[str]]:
		return xlsx.rows(source.fetch(url, a.cache, name, magic=b"PK"))

	out = Path(a.out)
	out.mkdir(parents=True, exist_ok=True)
	for file, urls, floor, skip in (("first-name", {"f": a.first_female, "m": a.first_male}, a.first_min, NO_FIRST_NAME), ("last-name", {"f": a.last_female, "m": a.last_male}, a.last_min, ())):
		rows = [{"name": n, "sex": sex, "count": c} for sex, url in urls.items() for n, c in counted(sheet(url, f"pesel-{file}-{sex}-2026-01-20.xlsx"), floor, skip)]
		tsv.write(out / f"{file}.tsv", ["name", "sex", "count"], sorted(rows, key=lambda r: (r["name"], r["sex"])))


if __name__ == "__main__":
	main()
