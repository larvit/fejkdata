"""Read a language model's recall of names, as a script lists it, and write a script's name tables."""
import argparse
import sys
from collections.abc import Collection, Sequence
from pathlib import Path

import tsv


def split(what: str, text: str, fixed: Collection[str] = ()) -> tuple[list[str], list[str]]:
	"""The commoner names of a list, ranked, and the rarer ones below its `=` line; exits on a name listed twice, among these and `fixed`, or not in letters."""
	ordered, _, rarer = (tsv.straight(part).split() for part in text.partition("\n=\n"))
	names = [*fixed, *ordered, *rarer]
	dupes = sorted({n for n in names if names.count(n) > 1})
	if dupes:
		sys.exit(f"{what}: listed twice: {', '.join(dupes)}")
	for name in names:
		if not tsv.NAME.match(name):
			sys.exit(f"{what}: {name!r} is not a name in letters")
	return ordered, rarer


def weighted(what: str, text: str, top: int) -> list[tuple[str, int]]:
	"""The rows (name, count) of a recalled list: the commoner names weigh `top` over the square root of their rank, and the rarer ones the last rank's weight."""
	ordered, rarer = split(what, text)
	rows = [(name, round(top / rank ** 0.5)) for rank, name in enumerate(ordered, start=1)]
	return rows + [(name, round(top / len(ordered) ** 0.5)) for name in rarer]


def ranked(top: Sequence[tuple[str, int]], recalled: str, what: str) -> list[tuple[str, int]]:
	"""The rows (name, count) of a list: the published names as published, the commoner recalled names in order, then the rarer recalled ones, which share a count."""
	ordered, rarer = split(what, recalled, [name for name, _ in top])
	smallest = min(n for _, n in top)
	rows = list(top)
	for rank, name in enumerate(ordered, start=len(top) + 1):
		rows.append((name, smallest * len(top) // rank))
	last = smallest * len(top) // (len(top) + len(ordered))
	return rows + [(name, last) for name in rarer]


def firsts(girls: str, boys: str, top: int) -> list[dict[str, object]]:
	"""The rows (name, sex, count) of recalled girls' and boys' names, each weighed as `weighted` does."""
	rows: list[dict[str, object]] = []
	for sex, what, text in (("f", "girls", girls), ("m", "boys", boys)):
		rows += [{"name": name, "sex": sex, "count": n} for name, n in weighted(what, text, top)]
	return rows


def write(doc: str, out: Path, firsts: list[dict[str, object]], lasts: list[dict[str, object]]) -> None:
	"""Write first-name.tsv and last-name.tsv, sorted, into the folder the command line's `--out` names, or else `out`.

	A file has a sex column where its rows have one.
	"""
	p = argparse.ArgumentParser(description=doc.splitlines()[0])
	p.add_argument("--out", default=str(out))
	folder = Path(p.parse_args().out)
	folder.mkdir(parents=True, exist_ok=True)
	for name, rows in (("first-name.tsv", firsts), ("last-name.tsv", lasts)):
		columns = ["name", "sex", "count"] if "sex" in rows[0] else ["name", "count"]
		tsv.write(folder / name, columns, sorted(rows, key=lambda r: (str(r["name"]), str(r.get("sex", "")))))
