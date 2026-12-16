"""A table written as the loader admits it."""
import re
import sys
from collections.abc import Collection, Iterable, Mapping, Sequence
from pathlib import Path
from typing import Any

# A person's name: parts of two or more letters, joined by a space, a hyphen or an apostrophe, either `'` or `’`.
# A one-letter part stands only directly before an apostrophe and the part after it, as in `O'Brien` or `N'Diaye`.
NAME = re.compile(r"^([^\W\d_]['’])?[^\W\d_]{2,}([ '’-]([^\W\d_]['’])?[^\W\d_]{2,})*$")


def straight(name: str) -> str:
	"""The name with every `’` written `'`, since the tables hold the ASCII apostrophe only."""
	return name.replace("’", "'")


def common(rows: Iterable[tuple[str, int]], floor: int) -> list[tuple[str, int]]:
	"""The names borne by at least floor people, the commonest first."""
	return sorted((r for r in rows if r[1] >= floor), key=lambda r: (-r[1], r[0]))


SELECTOR = '[]{}"|'  # mirrors inSelector in internal/grammar/path.go


def write(path: str | Path, columns: Sequence[str], rows: Iterable[Mapping[str, Any]], templates: Collection[str] = (), blank: Collection[str] = ()) -> None:
	"""Write the rows as a TSV of a header and at least one row, each cell stripped and free of tabs, newlines and braces. A cell is non-empty outside a column named in blank; a column named in templates may hold braces."""
	lines = ["\t".join(columns)]
	for row in rows:
		cells = [str(row[c]).strip() for c in columns]
		if not all(cell or c in blank for c, cell in zip(columns, cells)) or any(re.search(r"[\t\n]" if c in templates else r"[\t\n{}]", cell) for c, cell in zip(columns, cells)):
			raise ValueError(f"{path}: a cell is empty or holds a tab, newline or brace: {row}")
		lines.append("\t".join(cells))
	if len(lines) < 2:
		raise ValueError(f"{path}: has no rows below its header; a table holds at least one row")
	Path(path).write_text("\n".join(lines) + "\n", encoding="utf-8")
	print(f"{path}: {len(lines) - 1} rows", file=sys.stderr)
