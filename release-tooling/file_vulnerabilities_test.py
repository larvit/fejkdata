import io
import json
import os
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout
from typing import Any

import file_vulnerabilities

TODO = """# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 7`

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 5 | 0.2.0 |  |  | **Add a thing.** | 2 | 2 | 2 | 4 | 2 | 1 by 7 | 17.9 |

## Details

### 5. Add a thing.

Why.
"""

OSVS = (
	{"id": "GO-2026-0002", "summary": "Denial of service in net/http", "aliases": ["GHSA-2222", "CVE-2026-2"]},
	{"id": "GO-2026-0001", "summary": "Cross-site scripting in html/template", "aliases": ["CVE-2026-1"]},
	{"id": "GO-2026-0003", "summary": "Panic in x/text"},
	{"id": "GO-2026-0004"},
	{"id": "GO-2026-0005", "summary": "Panic: in net/url", "aliases": []},
)
STDLIB = (
	("GO-2026-0002", "stdlib", "v1.27.1", "v1.27.2"),
	("GO-2026-0001", "stdlib", "v1.27.1", "v1.27.10"),
	("GO-2026-0001", "stdlib", "v1.27.1", "v1.27.10"),
)
TEXT = (("GO-2026-0003", "golang.org/x/text", "v0.3.0", "v0.3.8"),)
GO_TAGLINE = "Raise Go to 1.27.10, so the release binaries carry none of Go 1.27.1's known vulnerabilities."


CHANGELOG = """# Changelog

## Unreleased

### Added

- A thing.

## 0.1.0 - 2026-10-13

The first release.
"""


type Finding = tuple[str, str, str, str | None]


def report(*findings: Finding, go: str = "go1.27.1") -> str:
	messages: list[dict[str, Any]] = [{"config": {"go_version": go, "scan_level": "module"}}]
	messages += [{"osv": osv} for osv in OSVS]
	for osv, module, version, fixed in findings:
		finding: dict[str, Any] = {"osv": osv, "trace": [{"module": module, "version": version}]}
		if fixed:
			finding["fixed_version"] = fixed
		messages.append({"finding": finding})
	return "\n".join(json.dumps(m, indent=2) for m in messages)


def file(todo: str, *findings: Finding, patch: str = "0.1.1") -> tuple[str, list[int]]:
	return file_vulnerabilities.file_items(file_vulnerabilities.vulnerable_modules(report(*findings)), todo, patch)


def rows(todo: str) -> list[str]:
	return [line for line in todo.splitlines() if "| **" in line]


class FileItems(unittest.TestCase):
	def test_no_finding_files_nothing(self) -> None:
		self.assertEqual(file(TODO), (TODO, []))

	def test_files_one_security_item_per_module_atop_the_next_release(self) -> None:
		todo, filed = file(TODO, *STDLIB)
		self.assertEqual(filed, [7])
		self.assertIn("`Next ID = 8`", todo)
		self.assertEqual(rows(todo)[0], f"| 7 | 0.1.1 |  | security | **{GO_TAGLINE}** | 1 | 1 | 2 | 2 | 1 | 1.1 by 8 | 0.0 |")
		self.assertTrue(rows(todo)[1].startswith("| 5 |"))
		self.assertTrue(
			todo.split("## Details\n\n", 1)[1].startswith(
				f"### 7. {GO_TAGLINE}\n\n"
				"govulncheck found these in Go 1.27.1:\n\n"
				"- GO-2026-0001 (CVE-2026-1): Cross-site scripting in html/template\n"
				"- GO-2026-0002 (GHSA-2222, CVE-2026-2): Denial of service in net/http\n\n"
				"### 5. Add a thing."
			)
		)

	def test_a_required_module_gets_its_own_item(self) -> None:
		todo, filed = file(TODO, *STDLIB, *TEXT)
		self.assertEqual(filed, [7, 8])
		self.assertIn(
			"| 8 | 0.1.1 |  | security | **Raise `golang.org/x/text` to v0.3.8, so fejkdata requires no version"
			" of it with a known vulnerability.** |",
			todo,
		)
		self.assertIn("govulncheck found these in `golang.org/x/text` v0.3.0:\n\n- GO-2026-0003: Panic in x/text\n", todo)
		self.assertIn("`Next ID = 9`", todo)
		self.assertEqual([row.split(" | ")[0] for row in rows(todo)], ["| 7", "| 8", "| 5"])
		details = todo.split("## Details\n\n", 1)[1]
		self.assertLess(details.index("### 7."), details.index("### 8."))

	def test_a_fix_only_a_newer_go_minor_has_goes_under_the_patch(self) -> None:
		todo, _ = file(TODO, ("GO-2026-0001", "stdlib", "v1.27.1", "v1.27.3"), ("GO-2026-0002", "stdlib", "v1.27.1", "v1.28.0"))
		self.assertTrue(rows(todo)[0].startswith("| 7 | 0.1.1 |"))

	def test_a_vulnerability_already_planned_is_not_filed_again(self) -> None:
		planned, _ = file(TODO, *STDLIB)
		self.assertEqual(file(planned, *STDLIB), (planned, []))

	def test_a_vulnerability_whose_id_opens_a_planned_one_is_still_filed(self) -> None:
		_, filed = file(TODO + "\nGO-2026-00011 and GO-2026-00021 are another module's.\n", *STDLIB)
		self.assertEqual(filed, [7])

	def test_a_vulnerability_whose_id_ends_a_longer_word_is_still_filed(self) -> None:
		_, filed = file(TODO + "\nXGO-2026-0001 and X-GO-2026-0002 are no ids of Go's.\n", *STDLIB)
		self.assertEqual(filed, [7])

	def test_a_module_newly_vulnerable_is_filed_beside_one_already_planned(self) -> None:
		planned, _ = file(TODO, *STDLIB)
		todo, filed = file(planned, *STDLIB, *TEXT)
		self.assertEqual(filed, [8])
		self.assertIn("| 8 | 0.1.1 |  | security | **Raise `golang.org/x/text`", todo)

	def test_a_vulnerability_no_version_fixes_names_no_target(self) -> None:
		todo, _ = file(TODO, *STDLIB, ("GO-2026-0004", "stdlib", "v1.27.1", ""))
		self.assertIn("- GO-2026-0004\n", todo)
		self.assertIn(
			"| 7 | 0.1.1 |  | security | **Ship no release while fejkdata carries Go 1.27.1, some of whose known"
			" vulnerabilities no version fixes yet.** |",
			todo,
		)

	def test_a_plan_with_no_next_id_is_refused(self) -> None:
		with self.assertRaises(ValueError):
			file(TODO.replace("`Next ID = 7`", ""), *STDLIB)

	def test_a_plan_with_no_details_heading_is_refused(self) -> None:
		with self.assertRaises(ValueError):
			file(TODO.replace("## Details", "## Notes"), *STDLIB)

	def test_a_plan_with_no_items_takes_the_item_under_its_table(self) -> None:
		empty = TODO.split("| 5 |")[0] + "\n## Details\n\n"
		todo, filed = file(empty, *STDLIB)
		self.assertEqual(filed, [7])
		self.assertIn("|---|---|---|---|---|---|---|---|---|---|---|---|\n| 7 | 0.1.1 |  | security |", todo)


class ReleaseFor(unittest.TestCase):
	def test_a_next_release_that_is_no_patch_gets_the_patch(self) -> None:
		self.assertEqual(file_vulnerabilities.release_for(TODO, "0.1.1"), "0.1.1")

	def test_a_planned_patch_above_the_patch_takes_the_item(self) -> None:
		todo = TODO.replace("| 5 | 0.2.0 |", "| 5 | 0.1.2 |")
		self.assertEqual(file_vulnerabilities.release_for(todo, "0.1.1"), "0.1.2")

	def test_a_row_of_another_table_names_no_release(self) -> None:
		self.assertEqual(file_vulnerabilities.release_for(TODO.replace("## Items", "| 1 | 0.1.2 |\n\n## Items"), "0.1.1"), "0.1.1")

	def test_a_plan_with_no_items_takes_the_patch(self) -> None:
		empty = TODO.split("| 5 |")[0] + "\n## Details\n\n"
		self.assertEqual(file_vulnerabilities.release_for(empty, "0.1.1"), "0.1.1")


class Retarget(unittest.TestCase):
	def test_a_row_under_a_patch_already_cut_moves_to_the_patch(self) -> None:
		todo = TODO.replace("| 5 | 0.2.0 |", "| 5 | 0.1.1 |")
		self.assertIn("\n| 5 | 0.1.2 |", file_vulnerabilities.retarget(todo, "0.1.2"))

	def test_a_blocked_row_under_a_patch_already_cut_moves_to_the_patch(self) -> None:
		todo = TODO.replace("| 5 | 0.2.0 |  |", "| 5 | 0.1.1 | 3, 4 |")
		self.assertIn("\n| 5 | 0.1.2 | 3, 4 |", file_vulnerabilities.retarget(todo, "0.1.2"))

	def test_only_the_item_table_s_rows_move_and_every_one_of_them(self) -> None:
		todo = (
			TODO.replace("## Items", "| 1 | 0.1.1 |\n\n## Items")
			.replace("| 5 | 0.2.0 |", "| 5 | 0.1.1 |")
			.replace("\n\n## Details", "\n| 6 | 0.1.1 |  |  | **Add another.** | 2 | 2 | 2 | 4 | 2 | 1 by 7 | 17.9 |\n\n## Details\n\n| 2 | 0.1.1 |")
		)
		moved = file_vulnerabilities.retarget(todo, "0.1.2")
		self.assertIn("| 1 | 0.1.1 |\n\n## Items", moved)
		self.assertIn("\n| 5 | 0.1.2 |", moved)
		self.assertIn("\n| 6 | 0.1.2 |", moved)
		self.assertIn("## Details\n\n| 2 | 0.1.1 |", moved)

	def test_a_row_under_an_older_minor_stays(self) -> None:
		todo = TODO.replace("| 5 | 0.2.0 |", "| 5 | 0.1.0 |")
		self.assertEqual(file_vulnerabilities.retarget(todo, "0.1.1"), todo)

	def test_a_row_under_a_later_release_stays(self) -> None:
		self.assertEqual(file_vulnerabilities.retarget(TODO, "0.1.2"), TODO)


class FixedBetween(unittest.TestCase):
	def test_names_each_module_s_vulnerability_the_older_report_has_and_the_newer_lacks(self) -> None:
		self.assertEqual(
			file_vulnerabilities.fixed_between(report(*STDLIB, *TEXT), report(STDLIB[0])),
			"GO-2026-0001 (CVE-2026-1), GO-2026-0003",
		)

	def test_a_vulnerability_found_in_two_modules_is_named_once(self) -> None:
		both = (("GO-2026-0003", "golang.org/x/text", "v0.3.0", "v0.3.8"), ("GO-2026-0003", "golang.org/x/net", "v0.1.0", "v0.2.0"))
		self.assertEqual(file_vulnerabilities.fixed_between(report(*both), report()), "GO-2026-0003")

	def test_a_vulnerability_with_no_alias_has_no_parentheses(self) -> None:
		gone = (("GO-2026-0004", "stdlib", "v1.27.1", "v1.27.2"),)
		self.assertEqual(file_vulnerabilities.fixed_between(report(*gone), report()), "GO-2026-0004")

	def test_names_nothing_when_nothing_was_fixed(self) -> None:
		self.assertEqual(file_vulnerabilities.fixed_between(report(*STDLIB), report(*STDLIB)), "")


class Resolve(unittest.TestCase):
	def setUp(self) -> None:
		self.planned, _ = file(TODO, *STDLIB, *TEXT)

	def test_an_item_whose_vulnerabilities_are_gone_leaves_the_plan(self) -> None:
		todo, fixed = file_vulnerabilities.resolve(self.planned, file_vulnerabilities.vulnerable_modules(report(*TEXT)))
		self.assertNotIn("\n| 7 |", todo)
		self.assertNotIn("### 7.", todo)
		self.assertIn("\n| 8 |", todo)
		self.assertIn("### 8.", todo)
		self.assertIn("### 5. Add a thing.", todo)
		self.assertEqual(
			fixed,
			[("Go 1.27.1", "GO-2026-0001 (CVE-2026-1), GO-2026-0002 (GHSA-2222, CVE-2026-2)")],
		)

	def test_an_item_with_any_vulnerability_left_stays(self) -> None:
		todo, fixed = file_vulnerabilities.resolve(
			self.planned, file_vulnerabilities.vulnerable_modules(report(STDLIB[0], *TEXT))
		)
		self.assertEqual((todo, fixed), (self.planned, []))

	def test_a_fixed_item_after_one_still_open_is_dropped(self) -> None:
		todo, fixed = file_vulnerabilities.resolve(self.planned, file_vulnerabilities.vulnerable_modules(report(*STDLIB)))
		self.assertIn("\n| 7 |", todo)
		self.assertNotIn("\n| 8 |", todo)
		self.assertEqual(len(fixed), 1)

	def test_a_summary_holding_a_colon_leaves_the_line_s_ids_whole(self) -> None:
		planned, _ = file(TODO, ("GO-2026-0005", "stdlib", "v1.27.1", "v1.27.2"))
		_, fixed = file_vulnerabilities.resolve(planned, [])
		self.assertEqual(fixed, [("Go 1.27.1", "GO-2026-0005")])

	def test_a_clean_report_resolves_every_filed_item_and_no_other(self) -> None:
		todo, fixed = file_vulnerabilities.resolve(self.planned, [])
		self.assertEqual(rows(todo), rows(TODO))
		self.assertEqual(fixed[1], ("`golang.org/x/text` v0.3.0", "GO-2026-0003"))


class Main(unittest.TestCase):
	def setUp(self) -> None:
		cwd = os.getcwd()
		tmp = tempfile.TemporaryDirectory()
		self.addCleanup(tmp.cleanup)
		os.chdir(tmp.name)
		self.addCleanup(os.chdir, cwd)
		with open("todo.md", "w", encoding="utf-8") as f:
			f.write(TODO)

	def run_main(self, *argv: str, findings: tuple[Finding, ...] = ()) -> tuple[int, str, str]:
		with open("report.json", "w", encoding="utf-8") as f:
			f.write(report(*findings))
		out, err = io.StringIO(), io.StringIO()
		with redirect_stdout(out), redirect_stderr(err):
			code = file_vulnerabilities.main(list(argv))
		return code, out.getvalue(), err.getvalue()

	def plan(self, findings: tuple[Finding, ...] = ()) -> tuple[list[tuple[str, str]], str, str]:
		with open("report.json", "w", encoding="utf-8") as f:
			f.write(report(*findings))
		err = io.StringIO()
		with redirect_stderr(err):
			fixed = file_vulnerabilities.plan("report.json", "todo.md", "0.1.1")
		with open("todo.md", encoding="utf-8") as f:
			return fixed, err.getvalue(), f.read()

	def test_check_passes_a_clean_report(self) -> None:
		self.assertEqual(self.run_main("check", "report.json")[:2], (0, "No known vulnerabilities\n"))

	def test_check_fails_a_finding_and_names_the_count_and_each_vulnerability(self) -> None:
		self.assertEqual(
			self.run_main("check", "report.json", findings=STDLIB)[:2],
			(1, "2 known vulnerabilities: GO-2026-0001 (CVE-2026-1), GO-2026-0002 (GHSA-2222, CVE-2026-2)\n"),
		)
		self.assertEqual(self.run_main("check", "report.json", findings=TEXT)[:2], (1, "1 known vulnerability: GO-2026-0003\n"))

	def test_plan_files_a_finding_under_the_patch_and_names_no_fix(self) -> None:
		fixed, err, todo = self.plan(STDLIB)
		self.assertEqual((fixed, err), ([], "todo.md item 7 plans the fix.\n"))
		self.assertIn("\n| 7 | 0.1.1 |  | security |", todo)

	def test_plan_drops_a_fixed_item_and_names_what_it_fixed(self) -> None:
		self.plan(STDLIB)
		fixed, err, todo = self.plan()
		self.assertEqual(err, "todo.md drops 1 fixed item.\n")
		self.assertEqual(fixed, [("Go 1.27.1", "GO-2026-0001 (CVE-2026-1), GO-2026-0002 (GHSA-2222, CVE-2026-2)")])
		self.assertNotIn("\n| 7 |", todo)

	def test_plan_drops_nothing_while_any_vulnerability_is_known(self) -> None:
		self.plan((*STDLIB, *TEXT))
		fixed, err, todo = self.plan(TEXT)
		self.assertEqual((fixed, err), ([], "Nothing to plan.\n"))
		self.assertIn("\n| 7 |", todo)

	def test_plan_on_a_clean_report_with_nothing_filed_changes_nothing(self) -> None:
		self.assertEqual(self.plan()[:2], ([], "Nothing to plan.\n"))

	def test_a_plan_it_cannot_read_is_refused(self) -> None:
		with open("todo.md", "w", encoding="utf-8") as f:
			f.write(TODO.replace("`Next ID = 7`", ""))
		with self.assertRaisesRegex(ValueError, "todo.md has no `Next ID = N` line to number the item by"):
			self.plan(STDLIB)

	def test_a_missing_file_exits_2(self) -> None:
		code, _, err = self.run_main("check", "missing.json")
		self.assertEqual((code, err), (2, "cannot read missing.json: No such file or directory\n"))

	def test_an_unknown_command_exits_2_with_the_usage(self) -> None:
		code, _, err = self.run_main("plan", "report.json", "todo.md", "--patch", "0.1.1")
		self.assertEqual(code, 2)
		self.assertIn("file_vulnerabilities.py check", err)


if __name__ == "__main__":
	unittest.main()
