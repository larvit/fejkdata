"""Rebuild data/misc/mimetype.tsv from mime-db (MIT), the IANA media type registry with extensions.

    data-import/mimetype.py [--source URL_OR_FILE] [--cache DIR] [--out FILE]

Only types mime-db records as IANA-registered, with a filename extension, ship.

An extension may name two rows: `.xml`, `.rtf`, `.sub`, `.mpp` and `.ac` each do. Separating them would drop a
registered type, or name one by an extension that is not its own: `.mpt` is Project's template, not its document.
Selecting by such an extension is an error that lists both keys, so a caller selects by type.
"""
import argparse
import json
from collections.abc import Iterator, Mapping
from pathlib import Path
from typing import Any

import source
import tsv

SOURCE = "https://raw.githubusercontent.com/jshttp/mime-db/master/db.json"
OUT = Path(__file__).resolve().parent.parent / "data" / "misc" / "mimetype.tsv"
CACHE = Path(__file__).resolve().parent / "cache"
COLUMNS = ["ext", "type"]
FIXUPS = {"application/mp4": "mp4s", "audio/mpeg": "mp3", "audio/ogg": "ogg", "video/quicktime": "mov"}


def rows(db: Mapping[str, Any]) -> Iterator[dict[str, str]]:
	for mimetype, entry in db.items():
		ext = FIXUPS.get(mimetype) or next(iter(entry.get("extensions", [])), None)
		if entry.get("source") == "iana" and ext:
			yield {"ext": "." + ext, "type": mimetype}


def main() -> None:
	p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
	p.add_argument("--cache", default=str(CACHE))
	p.add_argument("--source", default=SOURCE)
	p.add_argument("--out", default=str(OUT))
	a = p.parse_args()
	table = rows(json.loads(source.fetch(a.source, a.cache, "mime-db.json").decode("utf-8")))
	tsv.write(a.out, COLUMNS, sorted(table, key=lambda r: r["type"]))


if __name__ == "__main__":
	main()
