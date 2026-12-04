"""Rebuild data/fr_FR/word.json and word-noun.tsv, word-verb.tsv, word-adj.tsv and word-adv.tsv from the English Wiktionary's French entries.

    data-import/word-fr.py [--wiktionary URL_OR_FILE] [--cache DIR] [--out DIR]

kaikki.org extracts those entries (CC BY-SA 4.0), one JSON object a line, each with its part of speech, head template and
forms. A row is a headword in lower-case letters alone, whose head template calls it a noun, verb, adjective or adverb, not
a form or a participle, so a verb is an infinitive and never a conjugated form, and which has a sense that is not a form or
variant of another entry.
A noun carries its first plural, or its own spelling where Wiktionary marks it invariable; a noun with neither is dropped.

- kaikki.org gives a conjugated form the generic head template alone, which is how the French head template keeps a
  verb an infinitive.
- A noun carries `plural`, as `de_DE`'s does: a French article needs the noun's gender and its elision, and `des` before a
  plural needs neither. `fr_FR.sentence` builds on plural nouns, infinitives and adverbs, which take no agreement.
- Wikidata's French lexemes (CC0) hold 12,800 nouns, and Lexique 3.83 (CC BY-SA 4.0) lists a plural for 16,000 of its
  28,000, only where its corpus held one. Neither reaches the tens of thousands of nouns the other locales hold. Valid
  while neither reaches 20,000 nouns with a plural.
"""
from collections.abc import Mapping
from functools import partial
from pathlib import Path
from typing import Any

import wiktionary_entries
import wordtables

WIKTIONARY = "https://kaikki.org/dictionary/French/kaikki.org-dictionary-French.jsonl"
OUT = Path(__file__).resolve().parent.parent / "data" / "fr_FR"
FORMS = {"noun": "plural", "verb": "", "adj": "", "adv": ""}
HEADS = {
	"noun": {"fr-noun", "noun", "nouns"},
	"verb": {"fr-verb", "verb"},
	"adj": {"fr-adj", "fr-adjective", "adj", "adjective"},
	"adv": {"fr-adv", "fr-adverb", "adverb"},
}

def plural(entry: Mapping[str, Any]) -> str:
	for form in entry.get("forms", []):
		if "plural" in form.get("tags", []):
			return str(form["form"])
	if any("invariable" in sense.get("tags", []) for sense in entry.get("senses", [])):
		return str(entry["word"])
	return ""


candidates = partial(wiktionary_entries.candidates, parts=HEADS, forms=FORMS, plural=plural)

if __name__ == "__main__":
	wordtables.main(__doc__, "", OUT, FORMS, [wordtables.Source(flag="wiktionary", url=WIKTIONARY, name="kaikki-french.jsonl", magic=b"{", candidates=candidates)], wordtables.lower_letters)
