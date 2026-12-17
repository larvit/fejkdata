"""Rebuild data/misc/edge-name-script.tsv: real given and family names in seven scripts, each with its romanized spelling.

    data-import/edge-names.py [--cache DIR] [--out-dir DIR]

The names are those of Wikidata's name items (CC0), a handful of common ones per script, chosen by hand. A row's
romanized spelling is its item's English label. The run exits unless each item has one and still names the name,
as its native label (P1705) or its label in the language. No open source ranks the names of all seven scripts the
same way, so the choice and the even weights are ours.
"""
import argparse
import json
import sys
from pathlib import Path
from typing import Any
from urllib.parse import urlencode

import source
import tsv

API = "https://www.wikidata.org/w/api.php?"
# A script, the language its items are labelled in, the item and the name.
NAMES = [
	("Han", "zh", "Q804943", "王"), ("Han", "zh", "Q686223", "李"), ("Han", "zh", "Q804909", "张"), ("Han", "ja", "Q978692", "佐藤"), ("Han", "zh", "Q104373216", "秀英"),
	("Arabic", "ar", "Q5837762", "محمد"), ("Arabic", "ar", "Q406294", "أحمد"), ("Arabic", "ar", "Q648010", "علي"), ("Arabic", "ar", "Q16276444", "حسن"), ("Arabic", "ar", "Q3607213", "عائشة"),
	("Cyrillic", "ru", "Q16654835", "Иванов"), ("Cyrillic", "ru", "Q39897333", "Мария"), ("Cyrillic", "ru", "Q17501806", "Александр"), ("Cyrillic", "uk", "Q3019250", "Шевченко"), ("Cyrillic", "ru", "Q20187", "Ольга"),
	("Greek", "el", "Q41767955", "Παπαδόπουλος"), ("Greek", "el", "Q17523722", "Γεώργιος"), ("Greek", "el", "Q56449214", "Μαρία"), ("Greek", "el", "Q56447880", "Ελένη"), ("Greek", "el", "Q21484779", "Οικονόμου"),
	("Hebrew", "he", "Q66723764", "כהן"), ("Hebrew", "he", "Q112811894", "לוי"), ("Hebrew", "he", "Q29051199", "יוסף"), ("Hebrew", "he", "Q37535698", "מזרחי"), ("Hebrew", "he", "Q357313", "עדינה"),
	("Devanagari", "hi", "Q2277230", "शर्मा"), ("Devanagari", "hi", "Q477265", "कुमार"), ("Devanagari", "hi", "Q2289233", "सिंह"), ("Devanagari", "hi", "Q35571410", "पटेल"), ("Devanagari", "hi", "Q2111323", "प्रिया"),
	("Thai", "th", "Q118383189", "ชินวัตร"), ("Thai", "th", "Q123688699", "ณรงค์"), ("Thai", "th", "Q106350086", "ปกรณ์"), ("Thai", "th", "Q106350090", "ฉัตรบริรักษ์"), ("Thai", "th", "Q89677725", "โกวิทวาณิช"),
]


def rows(names: list[tuple[str, str, str, str]], entities: dict[str, Any]) -> list[dict[str, str]]:
	"""The table's rows from the API's entities by item; exits on every item that does not name its name or has no English label."""
	found, wrong = [], []
	for script_name, language, item, name in names:
		entity = entities.get(item, {})
		labels = {k: v["value"] for k, v in entity.get("labels", {}).items()}
		native = [c["mainsnak"]["datavalue"]["value"]["text"] for c in entity.get("claims", {}).get("P1705", []) if "datavalue" in c["mainsnak"]]
		if (name in native or labels.get(language) == name) and "en" in labels:
			found.append({"name": name, "script": script_name, "romanized": labels["en"]})
		else:
			wrong.append(f"{item} does not name {name} in {language} with an English label")
	if wrong:
		sys.exit("\n".join(wrong))
	return found


def main() -> None:
	p = argparse.ArgumentParser(description=(__doc__ or "").splitlines()[0])
	p.add_argument("--cache", default=str(Path(__file__).resolve().parent / "cache"))
	p.add_argument("--out-dir", default=str(Path(__file__).resolve().parent.parent / "data" / "misc"))
	args = p.parse_args()
	query = urlencode({"action": "wbgetentities", "format": "json", "props": "claims|labels", "ids": "|".join(item for _, _, item, _ in NAMES)})
	answer = json.loads(source.fetch(API + query, args.cache, "wikidata-edge-names.json", magic=b"{"))
	tsv.write(Path(args.out_dir) / "edge-name-script.tsv", ["name", "script", "romanized"], rows(NAMES, answer["entities"]))


if __name__ == "__main__":
	main()
