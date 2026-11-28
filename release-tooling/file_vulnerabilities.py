"""Plan known vulnerabilities in todo.md, and name fixed ones. patch_release.py calls `plan`, `known` and `fixed_between`.

  file_vulnerabilities.py check <govulncheck -format json report>
      Prints how many known vulnerabilities the report names, and each one. Exits 1 while it
      names any, else 0, and 2 on a report it cannot read.

`plan` files each module's new vulnerabilities as one security item, and removes each item it
filed once the report names no vulnerability at all. An item goes under the patch after the last
release, or under the plan's next release when that release is a later patch. `plan` also moves
each row under a patch already cut to the patch after the last release. todo.md's `Next ID = N`
gives a filed item its ID. The item's Score is 0.0 until the
maintainer's rank_todo.py, which this repository doesn't hold and CI cannot run, scores it; a
security item ranks first in its release whatever it scores.

What this file knows of todo.md's layout is the patterns below: the item table under its
`| ID |` header, a row's first two cells, the `Next ID` line, the `## Details` heading and
the detail this file writes, and the twelve-cell row `file_items` writes.

Scores, as todo.md's table spells them: L (chance of a defect), E (chance it escapes) and S
(size) are 1, since the fix is a version bump the gate builds and tests; I (damage) is 2, a
release a patch replaces within the hour; R is L + E + I - 2. Moves is `1.1 by 8`: README goal
1.1, installing fejkdata the way one installs other tools, which a flagged binary works against.
"""

import json
import re
import sys
from collections.abc import Iterator
from dataclasses import dataclass, field
from typing import Any

TABLE = re.compile(r"^\| ID \|.*\n\|[-|]+\|\n(?P<rows>(?:\|.*\n)*)", re.MULTILINE)
ROW = re.compile(r"^\| (?P<id>\d+) \| (?P<release>[^|]+?) \|", re.MULTILINE)
FILED = re.compile(r"^### (?P<id>\d+)\. .*\n\ngovulncheck found these in (?P<carried>.+):\n\n(?P<lines>(?:- .*\n)+)\n?", re.MULTILINE)
NEXT_ID = re.compile(r"`Next ID = (\d+)`")
DETAILS = "## Details\n\n"
SCORES = {"L": 1, "E": 1, "I": 2, "R": 2, "S": 1}
MOVES = "1.1 by 8"


@dataclass
class Module:
	path: str
	found_in: str
	fixed: list[str] = field(default_factory=list)
	unfixed: bool = False
	osvs: dict[str, dict[str, Any]] = field(default_factory=dict)

	@property
	def name(self) -> str:
		return "Go" if self.path == "stdlib" else f"`{self.path}`"

	def version(self, version: str) -> str:
		return version.removeprefix("v") if self.path == "stdlib" else version

	@property
	def carried(self) -> str:
		return f"{self.name} {self.version(self.found_in)}"


def messages(report: str) -> Iterator[dict[str, Any]]:
	decoder, at = json.JSONDecoder(), 0
	while at < len(report):
		if report[at].isspace():
			at += 1
			continue
		message, at = decoder.raw_decode(report, at)
		yield message


def vulnerable_modules(report: str) -> list[Module]:
	"""Each module govulncheck found a vulnerability in, Go (stdlib) first, then by path."""
	osvs: dict[str, dict[str, Any]] = {}
	modules: dict[str, Module] = {}
	for message in messages(report):
		if "osv" in message:
			osv = message["osv"]
			osvs[osv["id"]] = {"id": osv["id"], "aliases": osv.get("aliases", []), "summary": osv.get("summary", "")}
		elif "finding" in message:
			finding = message["finding"]
			frame = finding["trace"][0]
			module = modules.setdefault(frame["module"], Module(frame["module"], frame["version"]))
			module.osvs[finding["osv"]] = osvs[finding["osv"]]
			if "fixed_version" in finding:
				module.fixed.append(finding["fixed_version"])
			else:
				module.unfixed = True
	return sorted(modules.values(), key=lambda m: (m.path != "stdlib", m.path))


def version_key(version: str) -> list[int]:
	return [int(part) for part in re.findall(r"\d+", version)]


def tagline(module: Module) -> str:
	if module.unfixed:
		return f"Ship no release while fejkdata carries {module.carried}, some of whose known vulnerabilities no version fixes yet."
	fixed = module.version(max(module.fixed, key=version_key))
	if module.path == "stdlib":
		return f"Raise Go to {fixed}, so the release binaries carry none of {module.carried}'s known vulnerabilities."
	return f"Raise {module.name} to {fixed}, so fejkdata requires no version of it with a known vulnerability."


def detail(module: Module) -> str:
	lines = []
	for osv in sorted(module.osvs.values(), key=lambda o: o["id"]):
		aliases = f" ({', '.join(osv['aliases'])})" if osv["aliases"] else ""
		summary = f": {osv['summary']}" if osv["summary"] else ""
		lines.append(f"- {osv['id']}{aliases}{summary}")
	return f"govulncheck found these in {module.carried}:\n\n" + "\n".join(lines) + "\n"


def item_rows(todo: str) -> tuple[int, int]:
	"""Where the item table's rows start and end in todo.md."""
	table = TABLE.search(todo)
	if table is None:
		raise ValueError("todo.md has no item table to file the item in")
	return table.span("rows")


def release_for(todo: str, patch: str) -> str:
	"""The release a security item goes under: the patch, or the plan's next release when that is a patch above it."""
	first = ROW.search(todo, *item_rows(todo))
	if first and not first["release"].endswith(".0") and version_key(first["release"]) > version_key(patch):
		return str(first["release"])
	return patch


def retarget(todo: str, patch: str) -> str:
	"""todo.md with each row under a patch below the given one, a patch already cut, moved to it."""
	def move(row: re.Match[str]) -> str:
		release: str = row["release"]
		if release.endswith(".0") or version_key(release) >= version_key(patch):
			return row[0]
		return f"| {row['id']} | {patch} |"

	start, end = item_rows(todo)
	return todo[:start] + ROW.sub(move, todo[start:end]) + todo[end:]


def file_items(modules: list[Module], todo: str, patch: str) -> tuple[str, list[int]]:
	"""Return todo.md with an item for each module whose vulnerabilities it does not yet name, and the items' IDs."""
	rows_at, _ = item_rows(todo)
	if NEXT_ID.search(todo) is None:
		raise ValueError("todo.md has no `Next ID = N` line to number the item by")
	if DETAILS not in todo:
		raise ValueError(f"todo.md has no {DETAILS.strip()!r} heading to put the item's detail under")
	details_at = todo.index(DETAILS) + len(DETAILS)
	filed = []
	for module in modules:
		if all(re.search(rf"(?<![\w-]){re.escape(osv)}(?![\w-])", todo) for osv in module.osvs):
			continue
		release = release_for(todo, patch)
		next_id = int(NEXT_ID.findall(todo)[0])
		line = tagline(module)
		scores = " | ".join(str(SCORES[k]) for k in "LEIRS")
		row = f"| {next_id} | {release} |  | security | **{line}** | {scores} | {MOVES} | 0.0 |\n"
		text = f"### {next_id}. {line}\n\n{detail(module)}\n"
		todo = todo[:rows_at] + row + todo[rows_at:]
		rows_at += len(row)
		details_at += len(row)
		todo = todo[:details_at] + text + todo[details_at:]
		details_at += len(text)
		todo = NEXT_ID.sub(f"`Next ID = {next_id + 1}`", todo, count=1)
		filed.append(next_id)
	return todo, filed


def resolve(todo: str, modules: list[Module]) -> tuple[str, list[tuple[str, str]]]:
	"""Return todo.md without the items this script filed whose vulnerabilities the report no longer names, and for each
	what carried them and their names."""
	known = {osv for module in modules for osv in module.osvs}
	fixed = []
	for item in list(FILED.finditer(todo)):
		lines = item["lines"].splitlines()
		if any(line[2:].split(" ", 1)[0].rstrip(":") in known for line in lines):
			continue
		todo = todo.replace(item[0], "", 1)
		todo = re.sub(rf"^\| {item['id']} \|.*\n", "", todo, count=1, flags=re.MULTILINE)
		named = ", ".join(line[2:].split(": ", 1)[0] for line in lines)
		fixed.append((item["carried"], named))
	return todo, fixed


def fixed_between(older: str, newer: str) -> str:
	"""The vulnerabilities the older report's text names and the newer one's does not."""
	still = {osv for module in vulnerable_modules(newer) for osv in module.osvs}
	return listed({i: osv for module in vulnerable_modules(older) for i, osv in module.osvs.items() if i not in still})


def listed(osvs: dict[str, dict[str, Any]]) -> str:
	"""Each vulnerability by ID, with its aliases, in ID order."""
	return ", ".join(o["id"] + (f" ({', '.join(o['aliases'])})" if o["aliases"] else "") for _, o in sorted(osvs.items()))


def known(report: str) -> str:
	"""How many vulnerabilities the report's text names, and each one, or "" where it names none."""
	osvs = {i: osv for module in vulnerable_modules(report) for i, osv in module.osvs.items()}
	if not osvs:
		return ""
	return f"{len(osvs)} known {'vulnerability' if len(osvs) == 1 else 'vulnerabilities'}: {listed(osvs)}"


def read(path: str) -> str:
	try:
		with open(path, encoding="utf-8") as f:
			return f.read()
	except OSError as err:
		raise ValueError(f"cannot read {path}: {err.strerror}") from err


def plan(report_path: str, todo_path: str, patch: str) -> list[tuple[str, str]]:
	"""Plans the report in todo.md, and returns, for each item it dropped as fixed, what carried the vulnerabilities and their names."""
	modules = vulnerable_modules(read(report_path))
	todo = retarget(read(todo_path), patch)
	todo, filed = file_items(modules, todo, patch)
	todo, fixed = resolve(todo, modules) if not modules else (todo, [])
	with open(todo_path, "w", encoding="utf-8") as f:
		f.write(todo)
	if filed:
		items = ", ".join(map(str, filed))
		say(f"todo.md {'item ' + items + ' plans' if len(filed) == 1 else 'items ' + items + ' plan'} the fix.")
	if fixed:
		say(f"todo.md drops {len(fixed)} fixed {'item' if len(fixed) == 1 else 'items'}.")
	if not filed and not fixed:
		say("Nothing to plan.")
	return fixed


def say(message: str) -> None:
	print(message, file=sys.stderr)


def main(argv: list[str]) -> int:
	try:
		match argv:
			case ["check", report_path]:
				found = known(read(report_path))
				print(found or "No known vulnerabilities")
				return 1 if found else 0
	except ValueError as err:
		say(str(err))
		return 2
	say(__doc__)
	return 2


if __name__ == "__main__":
	sys.exit(main(sys.argv[1:]))
