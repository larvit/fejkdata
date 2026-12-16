import json
import tempfile
import unittest
from pathlib import Path

from geo_test import script

names_sk = script("names-sk")


def xml(name_column: str, *rows: tuple[str, str, str]) -> str:
	columns = "".join(f'<column name="{c}" />' for c in (name_column, "Pohlavie", "Počet"))
	body = "".join(f'<row col_0="{n}" col_1="{s}" col_2="{c}" />' for n, s, c in rows)
	return f'\ufeff<?xml version="1.0" encoding="utf-8"?><ds><rs name="RS_Data"><def>{columns}</def><data>{body}</data></rs></ds>'


def zvolen(*rows: tuple[str, str, str]) -> str:
	detail = {"Columns": [{"Name": n} for n in ("KrstneMeno", "Pohlavie", "Pocet")], "Rows": [{"KrstneMeno": n, "Pohlavie": s, "Pocet": c} for n, s, c in rows]}
	return json.dumps({"Detail": detail}, ensure_ascii=False)


def read(files: dict[str, str]) -> tuple[list[tuple[str, str, int]], list[tuple[str, str, int]]]:
	defaults = {
		"presov-first.xml": xml("Krstné meno"),
		"trencin-first.xml": xml("Krstné meno"),
		"zvolen-first.json": zvolen(),
		"presov-last.xml": xml("Priezvisko"),
		"trencin-last.xml": xml("Priezvisko"),
	}
	with tempfile.TemporaryDirectory() as cache:
		for name, text in {**defaults, **files}.items():
			Path(cache, name).write_text(text, encoding="utf-8")
		firsts, lasts = names_sk.tables(cache)
	return tuple([(str(r["name"]), str(r["sex"]), int(str(r["count"]))) for r in rows] for rows in (firsts, lasts))


class Tables(unittest.TestCase):
	def test_a_first_name_and_sex_weigh_the_sum_over_three_towns(self) -> None:
		firsts, _ = read({
			"presov-first.xml": xml("Krstné meno", ("Mária", "žena", "3"), ("Alex", "muž", "1")),
			"trencin-first.xml": xml("Krstné meno", ("Mária", "žena", "5"), ("Alex", "žena", "2")),
			"zvolen-first.json": zvolen(("Mária", "žena", "7")),
		})
		self.assertEqual(firsts, [("Alex", "f", 2), ("Alex", "m", 1), ("Mária", "f", 15)])

	def test_a_last_name_and_sex_weigh_the_sum_over_two_towns(self) -> None:
		_, lasts = read({
			"presov-last.xml": xml("Priezvisko", ("Kováč", "muž", "3"), ("Kováčová", "žena", "4")),
			"trencin-last.xml": xml("Priezvisko", ("Kováč", "muž", "2")),
		})
		self.assertEqual(lasts, [("Kováč", "m", 5), ("Kováčová", "f", 4)])

	def test_the_label_for_a_name_not_determined_is_dropped(self) -> None:
		firsts, lasts = read({
			"presov-first.xml": xml("Krstné meno", ("neurčené", "muž", "1"), ("Neurčené", "muž", "1"), ("Ján", "muž", "1")),
			"presov-last.xml": xml("Priezvisko", ("Neurčené", "žena", "1"), ("Nezníková", "žena", "6")),
		})
		self.assertEqual((firsts, lasts), ([("Ján", "m", 1)], [("Nezníková", "f", 6)]))

	def test_runs_of_spaces_are_one_and_a_name_not_in_letters_is_dropped(self) -> None:
		firsts, lasts = read({
			"trencin-first.xml": xml("Krstné meno", ("Daniel  Tadeáš", "muž", "1"), ("Khalid S.A.", "muž", "1")),
			"trencin-last.xml": xml("Priezvisko", ("da Silva", "muž", "1"), ("Jacko- Lysák", "muž", "1"), ("O’Brien", "muž", "2")),
		})
		self.assertEqual((firsts, lasts), ([("Daniel Tadeáš", "m", 1)], [("O'Brien", "m", 2), ("da Silva", "m", 1)]))

	def test_a_sex_but_zena_and_muz_stops_the_script(self) -> None:
		with self.assertRaises(SystemExit):
			read({"presov-first.xml": xml("Krstné meno", ("Alex", "iné", "1"))})

	def test_other_columns_stop_the_script(self) -> None:
		for name, text in (("presov-first.xml", xml("Meno")), ("zvolen-first.json", json.dumps({"Detail": {"Columns": [], "Rows": []}}))):
			with self.subTest(name), self.assertRaises(SystemExit):
				read({name: text})
