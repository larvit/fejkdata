"""Fake data for tests, rendered by the fejkdata CLI binary this package carries."""

import datetime
import os
import pathlib
import subprocess
from collections.abc import Iterable

__all__ = ["FejkdataError", "paths", "render"]

# The last line of some CLI errors, which helps only at a shell: cli/report.go's advice lines,
# which testdata/shell_advice.json pins for both.
_SHELL_ADVICE = (
	"try 'fejkdata --help'",
	"wrap that JSON in single quotes, which keep a shell from expanding its braces",
)
_Folders = str | os.PathLike[str] | Iterable[str | os.PathLike[str]] | None
_BINARY = pathlib.Path(__file__).parent / "bin" / ("fejkdata.exe" if os.name == "nt" else "fejkdata")


class FejkdataError(Exception):
	"""A call the CLI refused, a render or a listing. The message is the CLI's error text, and returncode the CLI's exit code."""

	def __init__(self, message: str, returncode: int) -> None:
		super().__init__(message)
		self.returncode = returncode


def render(
	template: str,
	*,
	seed: int,
	today: datetime.date | str,
	repeat: int | None = None,
	format: str | None = None,
	table: str | None = None,
	data_path: _Folders = None,
	no_shipped_data: bool = False,
	separator: str | None = None,
	null_text: str | None = None,
) -> str:
	"""Renders template as `fejkdata --seed … --today …` does, and returns what it prints.

	today is a date, or a string such as 2026-01-15. repeat, format, table, data_path, separator and null_text pass the CLI flag
	of their name unless they are None, and no_shipped_data passes its flag when True. Without repeat, JSON text
	that is an object keeps the "repeat" at its top, and any other template renders once. Without format, such an object keeps its
	"output", and any other template renders as text. A template that declares a "dataset" refuses repeat, since each of its
	entries holds its own. data_path takes a folder or several, the last winning
	on a clash. A render the CLI refuses raises FejkdataError.
	"""
	day = today if isinstance(today, str) else today.strftime("%Y-%m-%d")
	flags = _data_flags(data_path, no_shipped_data)
	for flag, value in (("repeat", repeat), ("format", format), ("table", table), ("separator", separator), ("null-text", null_text)):
		if value is not None:
			flags.append(f"--{flag}={value}")
	return _run(["--seed", str(seed), "--today", day, *flags], template)


def paths(
	*,
	data_path: _Folders = None,
	no_shipped_data: bool = False,
) -> list[str]:
	"""Lists every path the data offers, in the order `fejkdata --list` prints them.

	data_path and no_shipped_data mean what they do for render. A path has no leading slash, which a reference in a template
	adds: "sv_SE.person" is written {/sv_SE.person}. A folder the CLI refuses raises FejkdataError.
	"""
	return _run(["--list", *_data_flags(data_path, no_shipped_data)], "").split("\n")[:-1]


def _data_flags(data_path: _Folders, no_shipped_data: bool) -> list[str]:
	folders = [data_path] if isinstance(data_path, (str, os.PathLike)) else data_path or ()
	flags = [f"--data-path={os.fspath(folder)}" for folder in folders]
	if no_shipped_data:
		flags.append("--no-shipped-data")
	return flags


def _run(arguments: list[str], template: str) -> str:
	done = subprocess.run(
		[_BINARY, *arguments],
		input=template.encode(),
		capture_output=True,
		check=False,
	)
	if done.returncode != 0:
		message = done.stderr.decode().strip()
		for advice in _SHELL_ADVICE:
			message = message.removesuffix("\n" + advice)
		raise FejkdataError(message, done.returncode)
	return done.stdout.decode()
