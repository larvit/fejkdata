import contextlib
import dataclasses
import datetime
import inspect
import io
import json
import pathlib
import re
import subprocess
import tempfile
import typing
import unittest
import unittest.mock

import fejkdata

DAY = "2026-01-15"
_T = typing.TypeVar("_T")


def unwrapped(result: fejkdata.Result[_T]) -> _T:
	"""Gives a result's value, or raises its error, so a test reads an outcome as assertEqual and assertRaises take one."""
	assert isinstance(result.warnings, list)
	assert not result.warnings
	if result.error is None:
		assert result.value is not None
		return result.value
	assert result.value is None
	raise result.error


def render(template: str, **options: typing.Any) -> str:
	return unwrapped(fejkdata.render(template, **options))


def paths(**options: typing.Any) -> list[str]:
	return unwrapped(fejkdata.paths(**options))


class Render(unittest.TestCase):
	def test_returns_what_the_cli_prints(self) -> None:
		self.assertEqual(render("{/misc.territory[SE].alpha2}!\n", seed=1, today=DAY), "SE!\n")

	def test_the_same_seed_and_day_render_the_same_text(self) -> None:
		first = render("{/sv_SE.person}", seed=7, today=DAY)
		self.assertEqual(render("{/sv_SE.person}", seed=7, today=DAY), first)
		self.assertNotEqual(render("{/sv_SE.person}", seed=8, today=DAY), first)

	def test_today_is_the_day_builtins_read(self) -> None:
		self.assertEqual(render("{date(today,today,'2006-01-02')}", seed=1, today=DAY), DAY)

	def test_today_takes_a_date(self) -> None:
		self.assertEqual(render("{date(today,today,'2006-01-02')}", seed=1, today=datetime.date(2025, 3, 9)), "2025-03-09")

	def test_today_takes_the_day_of_a_datetime(self) -> None:
		moment = datetime.datetime(2025, 3, 9, 10, 30)
		self.assertEqual(render("{date(today,today,'2006-01-02')}", seed=1, today=moment), "2025-03-09")

	def test_repeat_renders_the_template_that_many_times(self) -> None:
		self.assertEqual(render("{/misc.territory[SE].alpha2} ", seed=1, today=DAY, repeat=3), "SE SE SE ")

	def test_a_template_s_own_repeat_and_output_hold_where_none_is_passed(self) -> None:
		self.assertEqual(render('{"format": "{seq()} ", "repeat": 3}', seed=1, today=DAY), "1 2 3 ")
		template = '{"columns": {"id": "{seq()}"}, "repeat": 2, "output": "csv"}'
		self.assertEqual(render(template, seed=1, today=DAY), "id\n1\n2\n")

	def test_a_result_warns_about_each_unique_column_that_joins_drawn_parts(self) -> None:
		column = '''{"format":"{w where length 1 to 2}{v}","w":["a","aa","aaa"],"v":["a","aa"],"unique":true}'''
		opens = 'fejkdata: column "n" is unique and joins several drawn parts'
		written = fejkdata.render('{"columns":{"n":' + column + "}}", seed=1, today=DAY, format="csv")
		self.assertIsNone(written.error)
		self.assertEqual([warning[: len(opens)] for warning in written.warnings], [opens])
		stopped = fejkdata.render('{"columns":{"n":' + column + "}}", seed=1, today=DAY, format="csv", repeat=4)
		self.assertEqual([warning[: len(opens)] for warning in stopped.warnings], [opens])
		self.assertIsNone(stopped.value)
		self.assertIn("row 4", str(stopped.error))
		self.assertNotIn("warning", str(stopped.error))

	def test_an_error_about_an_entry_named_warning_is_no_warning(self) -> None:
		template = '{"output":"csv","dataset":{"warning":{"columns":{"n":{"format":"{v}","v":["a"],"unique":true},"o":{"format":"{v}","v":["a"],"unique":true}},"repeat":2}}}'
		stopped = fejkdata.render(template, seed=1, today=DAY)
		self.assertEqual(stopped.warnings, [])
		self.assertIn('column "n" is unique', str(stopped.error))
		self.assertIn('column "o" is unique', str(stopped.error))

	def test_a_dataset_writes_each_entry_s_rows_and_a_child_reads_its_parent_s(self) -> None:
		template = (
			'{"dataset": {"orders": {"columns": {"customer": "{/dataset.customers.id}"}, "per": "customers"},'
			' "customers": {"columns": {"id": "c{seq()}"}, "repeat": 2}}, "output": "sql"}'
		)
		written = render(template, seed=1, today=DAY)
		self.assertEqual(
			written,
			"INSERT INTO \"customers\" (\"id\") VALUES ('c1'),('c2');\n"
			"INSERT INTO \"orders\" (\"customer\") VALUES ('c1'),('c2');\n",
		)

	def test_repeat_and_format_replace_a_template_s_own(self) -> None:
		template = '{"columns": {"id": "{seq()}"}, "repeat": 2, "output": "csv"}'
		self.assertEqual(render(template, seed=1, today=DAY, repeat=1, format="tsv"), "id\n1\n")

	def test_format_writes_records(self) -> None:
		template = '{"columns": {"code": "{/misc.territory[SE].alpha2}"}}'
		self.assertEqual(render(template, seed=1, today=DAY, repeat=2, format="csv"), "code\nSE\nSE\n")

	def test_table_names_the_sql_target(self) -> None:
		template = '{"columns": {"code": "{/misc.territory[SE].alpha2}"}}'
		out = render(template, seed=1, today=DAY, format="sql", table="countries")
		self.assertEqual(out, "INSERT INTO \"countries\" (\"code\") VALUES ('SE');\n")

	def test_table_names_the_pgcopy_target(self) -> None:
		template = '{"columns": {"code": "{/misc.territory[SE].alpha2}"}}'
		out = render(template, seed=1, today=DAY, format="pgcopy", table="countries")
		self.assertEqual(out, 'COPY "countries" ("code") FROM STDIN;\nSE\n\\.\n')

	def test_separator_goes_between_repeated_renders(self) -> None:
		self.assertEqual(render("x", seed=1, today=DAY, repeat=3, separator=","), "x,x,x")

	def test_a_separator_that_looks_like_a_flag_is_a_value(self) -> None:
		self.assertEqual(render("x", seed=1, today=DAY, repeat=2, separator="--"), "x--x")

	def test_a_unique_column_prints_each_value_once_and_refuses_a_row_too_many(self) -> None:
		template = '{"columns": {"code": {"format": "{letter}{digit}", "letter": ["A", "B"], "digit": ["1", "2", "3"], "unique": true}}}'
		written = render(template, seed=1, today=DAY, repeat=6, format="csv")
		self.assertEqual(sorted(written.split()), ["A1", "A2", "A3", "B1", "B2", "B3", "code"])
		with self.assertRaises(fejkdata.FejkdataError) as raised:
			render(template, seed=1, today=DAY, repeat=7, format="csv")
		self.assertEqual(raised.exception.returncode, 2)
		self.assertIn("{seq()}", str(raised.exception))

	def test_a_unique_column_refuses_a_repeat_the_template_declares(self) -> None:
		template = '{"columns": {"code": {"format": "{letter}{digit}", "letter": ["A", "B"], "digit": ["1", "2", "3"], "unique": true}}, "repeat": 7, "output": "csv"}'
		with self.assertRaises(fejkdata.FejkdataError) as raised:
			render(template, seed=1, today=DAY)
		self.assertEqual(raised.exception.returncode, 2)
		self.assertRegex(str(raised.exception), r"prints 6 values.*7 rows.*\{seq\(\)\}")

	def test_an_empty_table_is_passed_and_the_cli_refuses_it(self) -> None:
		with self.assertRaises(fejkdata.FejkdataError) as raised:
			render('{"columns": {"code": "x"}}', seed=1, today=DAY, format="sql", table="")
		self.assertEqual(str(raised.exception), "fejkdata: --table names the INSERT target, so it cannot be empty")

	def test_an_empty_null_text_is_passed_and_the_cli_refuses_it_outside_csv(self) -> None:
		with self.assertRaises(fejkdata.FejkdataError) as raised:
			render("x", seed=1, today=DAY, null_text="")
		self.assertEqual(raised.exception.returncode, 2)

	def test_null_text_is_what_csv_writes_for_a_null(self) -> None:
		template = '{"columns": {"a": "x", "deleted_at": null}}'
		self.assertEqual(render(template, seed=1, today=DAY, format="csv", null_text="NULL"), "a,deleted_at\nx,NULL\n")

	def test_a_flag_the_format_refuses_returns_the_cli_s_error(self) -> None:
		with self.assertRaises(fejkdata.FejkdataError) as raised:
			render("x", seed=1, today=DAY, null_text="NULL")
		self.assertEqual(raised.exception.returncode, 2)

	def test_an_error_ends_without_the_advice_that_helps_only_at_a_shell(self) -> None:
		with self.assertRaises(fejkdata.FejkdataError) as raised:
			render("{/sv_SE.time}", seed=1, today=DAY, format="csv")
		self.assertNotIn("single quotes", str(raised.exception))
		self.assertEqual(raised.exception.returncode, 1)

	def test_the_shell_advice_it_cuts_is_what_the_cli_lists(self) -> None:
		listed = json.loads((pathlib.Path(__file__).parent.parent / "testdata/shell_advice.json").read_text(encoding="utf-8"))
		self.assertEqual(list(fejkdata._SHELL_ADVICE), listed)

	def test_data_path_adds_the_categories_of_a_folder(self) -> None:
		with tempfile.TemporaryDirectory() as folder:
			(pathlib.Path(folder) / "pets.json").write_text('["pixelfox"]', encoding="utf-8")
			self.assertEqual(render("{/pets}", seed=1, today=DAY, data_path=folder), "pixelfox")

	def test_data_path_takes_a_pathlib_path(self) -> None:
		with tempfile.TemporaryDirectory() as folder:
			(pathlib.Path(folder) / "pets.json").write_text('["pixelfox"]', encoding="utf-8")
			self.assertEqual(render("{/pets}", seed=1, today=DAY, data_path=pathlib.Path(folder)), "pixelfox")

	def test_data_path_takes_several_folders_and_the_last_wins(self) -> None:
		with tempfile.TemporaryDirectory() as team, tempfile.TemporaryDirectory() as project:
			(pathlib.Path(team) / "pets.json").write_text('["pixelfox"]', encoding="utf-8")
			(pathlib.Path(team) / "tools.json").write_text('["hammer"]', encoding="utf-8")
			(pathlib.Path(project) / "pets.json").write_text('["snork"]', encoding="utf-8")
			self.assertEqual(render("{/pets} {/tools}", seed=1, today=DAY, data_path=[team, pathlib.Path(project)]), "snork hammer")
			self.assertEqual(render("{/pets} {/tools}", seed=1, today=DAY, data_path=(project, team)), "pixelfox hammer")

	def test_no_shipped_data_loads_only_the_data_path_folders(self) -> None:
		with tempfile.TemporaryDirectory() as folder:
			(pathlib.Path(folder) / "pets.json").write_text('["pixelfox"]', encoding="utf-8")
			self.assertEqual(render("{/pets}", seed=1, today=DAY, data_path=folder, no_shipped_data=True), "pixelfox")
			with self.assertRaises(fejkdata.FejkdataError) as raised:
				render("{/misc.territory[SE].alpha2}", seed=1, today=DAY, data_path=folder, no_shipped_data=True)
			self.assertEqual(raised.exception.returncode, 2)

	def test_a_folder_the_cli_cannot_read_returns_its_error(self) -> None:
		with self.assertRaises(fejkdata.FejkdataError) as raised:
			render("x", seed=1, today=DAY, data_path="/nonexistent")
		self.assertEqual(str(raised.exception), "fejkdata: data path /nonexistent: no such directory")

	def test_a_record_with_no_table_writes_to_records(self) -> None:
		out = render('{"columns": {"code": "x"}}', seed=1, today=DAY, format="sql")
		self.assertEqual(out, "INSERT INTO \"records\" (\"code\") VALUES ('x');\n")

	def test_data_path_none_and_an_empty_list_add_no_folder(self) -> None:
		self.assertEqual(render("x", seed=1, today=DAY, data_path=None), "x")
		self.assertEqual(render("x", seed=1, today=DAY, data_path=[]), "x")

	def test_no_shipped_data_false_loads_the_shipped_data(self) -> None:
		self.assertEqual(render("{/misc.territory[SE].alpha2}", seed=1, today=DAY, no_shipped_data=False), "SE")

	def test_text_outside_ascii_comes_back_whole(self) -> None:
		self.assertEqual(render("Malmö {/misc.territory[SE].alpha2}", seed=1, today=DAY), "Malmö SE")

	def test_a_template_that_does_not_compile_returns_the_cli_s_error_text(self) -> None:
		with self.assertRaises(fejkdata.FejkdataError) as raised:
			render("{/nope.x}", seed=1, today=DAY)
		self.assertEqual(raised.exception.returncode, 2)
		self.assertEqual(str(raised.exception), 'fejkdata: template: reference {/nope.x}: no entry "nope"')

	def test_an_option_the_cli_refuses_returns_its_error_text(self) -> None:
		with self.assertRaises(fejkdata.FejkdataError) as raised:
			render("x", seed=-1, today=DAY)
		self.assertEqual(raised.exception.returncode, 2)
		self.assertEqual(str(raised.exception), 'fejkdata: --seed needs an unsigned integer, got "-1"')

	def test_a_runtime_error_returns_its_exit_code_and_its_text_without_the_newline(self) -> None:
		with tempfile.TemporaryDirectory() as folder:
			failing = pathlib.Path(folder) / "fejkdata"
			failing.write_text("#!/bin/sh\necho 'fejkdata: the disk is full' >&2\nexit 1\n", encoding="utf-8")
			failing.chmod(0o755)
			with unittest.mock.patch.object(fejkdata, "_BINARY", failing), self.assertRaises(fejkdata.FejkdataError) as raised:
				render("x", seed=1, today=DAY)
		self.assertEqual(raised.exception.returncode, 1)
		self.assertEqual(str(raised.exception), "fejkdata: the disk is full")

	def test_a_result_holds_the_value_no_warning_and_no_error(self) -> None:
		result = fejkdata.render("x", seed=1, today=DAY)
		self.assertEqual((result.value, result.warnings, result.error), ("x", [], None))

	def test_a_refusal_is_returned_with_no_value(self) -> None:
		result = fejkdata.render("{/nope.x}", seed=1, today=DAY)
		self.assertIsNone(result.value)
		self.assertEqual(result.warnings, [])
		assert result.error is not None
		self.assertEqual(result.error.message, 'fejkdata: template: reference {/nope.x}: no entry "nope"')
		self.assertEqual(result.error.returncode, 2)

	def test_a_binary_that_does_not_run_is_an_error_with_no_returncode(self) -> None:
		with tempfile.TemporaryDirectory() as folder, unittest.mock.patch.object(fejkdata, "_BINARY", pathlib.Path(folder) / "fejkdata"):
			for result in (fejkdata.render("x", seed=1, today=DAY), fejkdata.paths()):
				self.assertIsNone(result.value)
				assert result.error is not None
				self.assertIsNone(result.error.returncode)
				self.assertIn("No such file", result.error.message)
				self.assertIsInstance(result.error.__cause__, FileNotFoundError)

	def test_a_template_that_is_no_str_is_refused_as_misuse(self) -> None:
		for template in (5, None, b"x"):
			error = fejkdata.render(template, seed=1, today=DAY).error  # type: ignore[arg-type]
			assert error is not None
			self.assertEqual(error.returncode, 2)
			self.assertIn("a template is a str", error.message)

	def test_a_today_that_is_no_date_or_str_is_refused_as_misuse(self) -> None:
		for today in (20260115, None):
			error = fejkdata.render("x", seed=1, today=today).error  # type: ignore[arg-type]
			assert error is not None
			self.assertEqual(error.returncode, 2)
			self.assertIn("today is a date or a str", error.message)

	def test_an_argument_the_binary_cannot_take_is_an_error_with_no_returncode(self) -> None:
		for result in (fejkdata.render("x", seed=1, today=DAY, separator="\0"), fejkdata.paths(data_path=5)):  # type: ignore[arg-type]
			self.assertIsNone(result.value)
			assert result.error is not None
			self.assertIsNone(result.error.returncode)
			self.assertIsInstance(result.error.__cause__, (ValueError, TypeError))

	def test_a_failure_whose_text_cannot_be_read_is_an_error_named_by_its_type(self) -> None:
		result = fejkdata.paths(data_path=Folder(Unreadable()))
		self.assertIsNone(result.value)
		assert result.error is not None
		self.assertIsNone(result.error.returncode)
		self.assertEqual(result.error.message, "Unreadable")
		self.assertIsInstance(result.error.__cause__, Unreadable)

	def test_a_keyboard_interrupt_passes_through(self) -> None:
		with self.assertRaises(KeyboardInterrupt):
			fejkdata.paths(data_path=Folder(KeyboardInterrupt()))


class Unreadable(Exception):
	def __str__(self) -> str:
		raise RuntimeError("no text")


class Folder:
	def __init__(self, raised: BaseException) -> None:
		self.raised = raised

	def __fspath__(self) -> str:
		raise self.raised


class Paths(unittest.TestCase):
	def test_lists_the_shipped_paths_as_strings(self) -> None:
		listed = paths()
		self.assertIsInstance(listed, list)
		self.assertIn("sv_SE.address.postal-code", listed)
		self.assertIn("misc.territory", listed)
		self.assertTrue(all(isinstance(path, str) for path in listed))

	def test_a_path_carries_no_leading_slash_and_none_is_empty(self) -> None:
		self.assertFalse([path for path in paths() if path == "" or path.startswith("/")])

	def test_data_path_adds_the_categories_of_a_folder(self) -> None:
		with tempfile.TemporaryDirectory() as folder:
			(pathlib.Path(folder) / "pets.json").write_text('["pixelfox"]', encoding="utf-8")
			self.assertNotIn("pets", paths())
			self.assertIn("pets", paths(data_path=folder))
			self.assertIn("sv_SE.person", paths(data_path=pathlib.Path(folder)))

	def test_data_path_takes_several_folders(self) -> None:
		with tempfile.TemporaryDirectory() as team, tempfile.TemporaryDirectory() as project:
			(pathlib.Path(team) / "pets.json").write_text('["pixelfox"]', encoding="utf-8")
			(pathlib.Path(project) / "tools.json").write_text('["hammer"]', encoding="utf-8")
			listed = paths(data_path=[team, pathlib.Path(project)])
			self.assertIn("pets", listed)
			self.assertIn("tools", listed)

	def test_no_shipped_data_lists_only_the_data_path_folders(self) -> None:
		with tempfile.TemporaryDirectory() as folder:
			(pathlib.Path(folder) / "pets.json").write_text('["pixelfox"]', encoding="utf-8")
			self.assertEqual(paths(data_path=folder, no_shipped_data=True), ["pets"])

	def test_it_lists_what_the_cli_lists_in_the_order_it_prints(self) -> None:
		with tempfile.TemporaryDirectory() as folder:
			(pathlib.Path(folder) / "pets.json").write_text('["pixelfox"]', encoding="utf-8")
			printed = subprocess.run([fejkdata._BINARY, "--list", f"--data-path={folder}"], capture_output=True, check=True).stdout
			self.assertEqual(paths(data_path=folder), printed.decode().splitlines())

	def test_a_path_holding_a_space_or_a_line_separator_other_than_a_newline_stays_whole(self) -> None:
		with tempfile.TemporaryDirectory() as folder:
			for name in ("my pets", "a b", "c\x85d"):
				(pathlib.Path(folder) / f"{name}.json").write_text('["x"]', encoding="utf-8")
			self.assertEqual(paths(data_path=folder, no_shipped_data=True), ["a b", "c\x85d", "my pets"])

	def test_a_folder_the_cli_cannot_read_returns_its_error(self) -> None:
		with self.assertRaises(fejkdata.FejkdataError) as raised:
			paths(data_path="/nonexistent")
		self.assertEqual(str(raised.exception), "fejkdata: data path /nonexistent: no such directory")
		self.assertEqual(raised.exception.returncode, 1)

	def test_arguments_the_signature_refuses_are_returned_as_misuse(self) -> None:
		refused: list[tuple[str, fejkdata.Result[typing.Any]]] = [
			("positional", fejkdata.paths("/tmp")),  # type: ignore[call-arg]
			("seed", fejkdata.render("x", today="2026-01-15")),  # type: ignore[call-arg]
			("repeet", fejkdata.render("x", seed=1, today="2026-01-15", repeet=3)),  # type: ignore[call-arg]
		]
		for named, result in refused:
			with self.subTest(named=named):
				self.assertIsNone(result.value)
				self.assertEqual(result.warnings, [])
				assert result.error is not None
				self.assertEqual(result.error.returncode, 2)
				self.assertIn(named, result.error.message)

	def test_every_public_call_returns_a_keyword_it_does_not_have_as_misuse(self) -> None:
		public = {name: getattr(fejkdata, name) for name in fejkdata.__all__ if name not in ("FejkdataError", "Result")}
		calls = {name: call for name, call in public.items() if callable(call)}
		self.assertTrue(calls)
		for name, call in calls.items():
			with self.subTest(call=name):
				result = call(no_such_keyword=True)
				self.assertIsInstance(result, fejkdata.Result)
				self.assertIsNone(result.value)
				self.assertEqual(result.error.returncode, 2)

	def test_a_call_keeps_its_signature(self) -> None:
		self.assertEqual(list(inspect.signature(fejkdata.render).parameters)[:3], ["template", "seed", "today"])
		self.assertEqual(fejkdata.render.__name__, "render")

	def test_a_call_s_signature_and_annotations_say_it_returns_a_result(self) -> None:
		for call, returned in ((fejkdata.render, fejkdata.Result[str]), (fejkdata.paths, fejkdata.Result[list[str]])):
			with self.subTest(call=call.__name__):
				self.assertEqual(inspect.signature(call).return_annotation, returned)
				self.assertEqual(call.__annotations__["return"], returned)

	def test_a_result_is_frozen(self) -> None:
		result = fejkdata.render("x", seed=1, today="2026-01-15")
		with self.assertRaises(dataclasses.FrozenInstanceError):
			result.value = "y"  # type: ignore[misc]

	def test_the_public_names_are_exported(self) -> None:
		self.assertEqual(fejkdata.__all__, ["FejkdataError", "Result", "paths", "render"])


class ReadmeExamples(unittest.TestCase):
	"""Runs each `python` block of a README, and holds what it prints to the `text` block after it."""

	def run_blocks(self, markdown: str) -> int:
		names: dict[str, object] = {}
		blocks = re.findall(r"^```(\w+)\n(.*?)^```$", markdown, re.DOTALL | re.MULTILINE)
		ran = 0
		for (language, code), (after, printed) in zip(blocks, [*blocks[1:], ("", "")], strict=True):
			if language != "python":
				continue
			self.assertEqual(after, "text", code)
			with contextlib.redirect_stdout(io.StringIO()) as out:
				exec(code, names)  # noqa: S102 the code is the repository's own README
			self.assertEqual(out.getvalue(), printed, code)
			ran += 1
		return ran

	def test_the_package_s_readme(self) -> None:
		readme = pathlib.Path(__file__).with_name("README.md").read_text(encoding="utf-8")
		self.assertEqual(self.run_blocks(readme), 6)

	def test_the_repository_s_readme(self) -> None:
		readme = pathlib.Path(__file__).parent.with_name("README.md").read_text(encoding="utf-8")
		self.assertEqual(self.run_blocks(readme), 1)

	def test_a_python_block_with_no_text_block_after_it_fails(self) -> None:
		with self.assertRaises(AssertionError):
			self.run_blocks("```python\nprint(1)\n```\n\nIt prints 1.\n")

	def test_a_python_block_that_prints_something_else_fails(self) -> None:
		with self.assertRaises(AssertionError):
			self.run_blocks("```python\nprint(1)\n```\n\n```text\n2\n```\n")


if __name__ == "__main__":
	unittest.main()
