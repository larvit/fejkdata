"""Rebuild data/misc/edge-string.tsv, edge-string-kind.tsv and edge-string-control.json from the Big List of Naughty
Strings and a few strings of our own.

    data-import/naughty.py [--cache DIR] [--out DIR]

- The list is minimaxir/big-list-of-naughty-strings at the commit below, under the MIT licence DATA-LICENSES.md gives.
  `blns.txt` names each section, which becomes a kind; a section this script has no kind for stops the import.
- A table cell can't hold a tab, a line break or a NUL, and may not start or end with a space, so each such string
  goes to the JSON category edge-string-control instead.
- `emoji` also holds strings of our own, and `unicode` and `lookalike` hold only strings of our own. They are written
  below as escapes, for what the list leaves out: decomposed accents, zero-width and right-to-left characters, İ and ı, lookalike letters, odd
  spaces, emoji built from several code points, and text a tool may read as another type.
"""
import argparse
import json
import re
from pathlib import Path

import source
import tsv

COMMIT = "db33ec7b1d5d9616a88c76394b7d0897bd0b97eb"
URL = f"https://raw.githubusercontent.com/minimaxir/big-list-of-naughty-strings/{COMMIT}/blns.txt"
ROOT = Path(__file__).resolve().parent.parent / "data" / "misc"
CACHE = Path(__file__).resolve().parent / "cache"
KINDS = {
	"Reserved Strings": "reserved",
	"Numeric Strings": "numeric",
	"Special Characters": "special-characters",
	"Unicode Symbols": "unicode-symbols",
	"Unicode Subscript/Superscript/Accents": "unicode-accents",
	"Quotation Marks": "quotes",
	"Two-Byte Characters": "two-byte",
	"Special Unicode Characters Union": "unicode-union",
	"Changing length when lowercased": "lowercase-length",
	"Japanese Emoticons": "japanese-emoticons",
	"Emoji": "emoji",
	"Unicode Numbers": "unicode-numbers",
	"Right-To-Left Strings": "right-to-left",
	"Ogham Text": "ogham",
	"Trick Unicode": "trick-unicode",
	"Zalgo Text": "zalgo",
	"Unicode Upsidedown": "upside-down",
	"Unicode font": "unicode-font",
	"Script Injection": "script-injection",
	"SQL Injection": "sql-injection",
	"Server Code Injection": "server-code-injection",
	"Command Injection (Ruby)": "command-injection",
	"Unwanted Interpolation": "unwanted-interpolation",
	"File Inclusion": "file-inclusion",
	"Known CVEs and Vulnerabilities": "known-vulnerabilities",
	"MSDOS/Windows Special Filenames": "windows-filenames",
	"Scunthorpe Problem": "scunthorpe",
	"Human injection": "human-injection",
	"Terminal escape codes": "terminal-escape",
	"iOS Vulnerabilities": "ios",
}
OWN = {
	# Decomposed accents, zero-width, right-to-left, astral, İ, ı, ß, lookalike letters and odd spaces.
	"unicode": ["e\u0301", "a\u030a", "a\u200bb", "a\u200db", "\ufeffabc", "\u202eabc", "\u200fabc", "\U0001d54f",
		"\U00010437", "\u0130", "\u0131", "\u00df", "\u0430pple", "\u212a", "a\u00a0b", "a\u2003b", "a\u3000b", "a\u2028b"],
	# Skin tones, flags, joined families and keycaps.
	"emoji": ["\U0001f44d\U0001f3fd", "\U0001f1f8\U0001f1ea", "\U0001f468\u200d\U0001f469\u200d\U0001f467", "1\ufe0f\u20e3"],
	"lookalike": ["null", "true", "=1+1", "1/2", "MARCH1", "false", "NaN", "1E10", "0123", "2.5e-3"],
}
CONTROL = ["a\tb", "a\nb", "a\r\nb", "a\x00b"]
CONTROL_CHARS = re.compile("[\t\n\r\x00]|^\\s|\\s$")


def sections(text: str) -> list[tuple[str, str]]:
	"""The (kind, string) pairs of blns.txt, whose section headers are a `#\\t` line after a blank one and before a `#`."""
	lines = text.split("\n")
	kind = ""
	found = []
	for i, line in enumerate(lines):
		if line.startswith("#\t") and (i == 0 or lines[i - 1] == "") and lines[i + 1:i + 2] == ["#"]:
			kind = KINDS[line[2:]]
		if line and not line.startswith("#"):
			found.append((kind, line))
	return found


def escaped(string: str) -> str:
	"""The string as a template writes it, a brace doubled."""
	return string.replace("{", "{{").replace("}", "}}")


def main() -> None:
	p = argparse.ArgumentParser(description=(__doc__ or "").splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--out", default=str(ROOT))
	args = p.parse_args()
	out = Path(args.out)
	text = source.fetch(URL, args.cache, f"blns-{COMMIT}.txt", magic=b"#").decode()
	found = sections(text) + [(kind, s) for kind, strings in OWN.items() for s in strings]
	rows = list(dict.fromkeys((kind, s) for kind, s in found if not CONTROL_CHARS.search(s)))
	control = list(dict.fromkeys(CONTROL + [s for _, s in found if CONTROL_CHARS.search(s)]))
	kinds = sorted({kind for kind, _ in rows})
	tsv.write(out / "edge-string-kind.tsv", ["kind"], [{"kind": kind} for kind in kinds])
	lines = ["edge-string-kind\tstring"] + [f"{kind}\t{escaped(s)}" for kind, s in rows]
	(out / "edge-string.tsv").write_text("\n".join(lines) + "\n", encoding="utf-8", newline="")
	(out / "edge-string-control.json").write_text(json.dumps([escaped(s) for s in control], indent="\t") + "\n", encoding="utf-8")


if __name__ == "__main__":
	main()
