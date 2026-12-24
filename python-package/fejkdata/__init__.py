"""Fake data for tests, rendered by the fejkdata CLI binary this package carries."""

import dataclasses
import datetime
import functools
import inspect
import os
import pathlib
import subprocess
import typing
from collections.abc import Callable, Iterable

__all__ = ["FejkdataError", "Result", "paths", "render"]

# The last line of some CLI errors, which helps only at a shell: cli/report.go's advice lines,
# which testdata/shell_advice.json pins for both.
_SHELL_ADVICE = (
	"try 'fejkdata --help'",
	"wrap that JSON in single quotes, which keep a shell from expanding its braces",
)
# What cli/report.go prints before each warning.
_WARNING = "fejkdata: warning: "
_Folders = str | os.PathLike[str] | Iterable[str | os.PathLike[str]] | None
_BINARY = pathlib.Path(__file__).parent / "bin" / ("fejkdata.exe" if os.name == "nt" else "fejkdata")
_T = typing.TypeVar("_T")
_P = typing.ParamSpec("_P")


class FejkdataError(Exception):
	"""Why a call returned no value. A call returns it as its result's error, and never raises it.

	For a call the CLI refused, message is the CLI's error text and returncode the CLI's exit code. Arguments the call's
	signature refuses have a returncode of 2, as the CLI's misuse has, and so does a template or a today of the wrong type.
	For any other failure, such as a data_path of the wrong type or a binary that doesn't run, returncode is None, message
	is the text of what Python raised, and __cause__ holds what it raised.
	"""

	def __init__(self, message: str, returncode: int | None) -> None:
		super().__init__(message)
		self.message = message
		self.returncode = returncode


@dataclasses.dataclass(frozen=True)
class Result(typing.Generic[_T]):
	"""What a call returns: its value, or else the error that left it with none. Read error before value.

	value is None exactly where error is set. warnings is empty unless the template is written
	as records and has a unique column whose values fejkdata can't tell apart, as where it joins several drawn parts. A
	run of many rows may then stop at a row whose value an earlier row printed.
	"""

	value: _T | None
	warnings: list[str]
	error: FejkdataError | None


class _Refused(Exception):
	"""A run the CLI refused: the error the call returns, and what the CLI warned about before it."""

	def __init__(self, error: FejkdataError, warnings: list[str]) -> None:
		super().__init__(error.message)
		self.error = error
		self.warnings = warnings


def _returning_result(call: Callable[_P, tuple[_T, list[str]]]) -> Callable[_P, Result[_T]]:
	"""Makes call return a Result: the value and the warnings it returns, and what it raises as the error.

	It keeps a public call from raising, whatever goes wrong, so every public call is decorated with it. Python raises a
	TypeError for arguments the signature refuses, such as a missing seed, before call runs, so those are bound to the
	signature first and returned as misuse. The Result is written into the signature and the annotations, since
	functools.wraps copies the type call itself returns, which help() would then print.

	What Python raises to stop the program passes through, such as a KeyboardInterrupt: it is no outcome of the call, and
	returned as an error it would let a loop of calls run on after Ctrl-C.
	"""
	signature = inspect.signature(call)

	@functools.wraps(call)
	def returning(*args: _P.args, **kwargs: _P.kwargs) -> Result[_T]:
		try:
			signature.bind(*args, **kwargs)
		except TypeError as refused:
			return Result(None, [], FejkdataError(f"fejkdata: {call.__name__}: {refused}", 2))
		try:
			value, warnings = call(*args, **kwargs)
			return Result(value, warnings, None)
		except _Refused as refused:
			return Result(None, refused.warnings, refused.error)
		except FejkdataError as error:
			return Result(None, [], error)
		except Exception as raised:  # noqa: BLE001 no public call raises, whatever went wrong
			unforeseen = FejkdataError(_text(raised), None)
			unforeseen.__cause__ = raised
			return Result(None, [], unforeseen)

	generic: typing.Any = Result
	returned = generic[typing.get_args(signature.return_annotation)[0]]
	described: typing.Any = returning
	described.__signature__ = signature.replace(return_annotation=returned)
	described.__annotations__ = {**described.__annotations__, "return": returned}
	return returning


def _text(raised: Exception) -> str:
	"""The text of raised, or the name of its type where reading the text raises too."""
	try:
		return str(raised)
	except Exception:  # noqa: BLE001 no public call raises, whatever went wrong
		return type(raised).__name__


@_returning_result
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
) -> tuple[str, list[str]]:
	"""Renders template as `fejkdata --seed … --today …` does. The result's value is what it prints.

	today is a date, or a string such as 2026-01-15. repeat, format, table, data_path, separator and null_text pass the CLI flag
	of their name unless they are None, and no_shipped_data passes its flag when True. Without repeat, JSON text
	that is an object keeps the "repeat" at its top, and any other template renders once. Without format, such an object keeps its
	"output", and any other template renders as text. A template that declares a "dataset" refuses repeat, since each of its
	entries holds its own. data_path takes a folder or several, the last winning
	on a clash. A render the CLI refuses returns a FejkdataError as the result's error, and so does every other failure.
	"""
	if not isinstance(template, str):
		raise FejkdataError("fejkdata: a template is a str; pass a dict through json.dumps first", 2)
	if not isinstance(today, (str, datetime.date)):
		raise FejkdataError("fejkdata: today is a date or a str such as 2026-01-15", 2)
	day = today if isinstance(today, str) else today.strftime("%Y-%m-%d")
	flags = _data_flags(data_path, no_shipped_data)
	for flag, value in (("repeat", repeat), ("format", format), ("table", table), ("separator", separator), ("null-text", null_text)):
		if value is not None:
			flags.append(f"--{flag}={value}")
	return _run(["--seed", str(seed), "--today", day, *flags], template)


@_returning_result
def paths(
	*,
	data_path: _Folders = None,
	no_shipped_data: bool = False,
) -> tuple[list[str], list[str]]:
	"""Lists every path the data offers, in the order `fejkdata --list` prints them, as the result's value.

	data_path and no_shipped_data mean what they do for render. A path has no leading slash, which a reference in a template
	adds: "sv_SE.person" is written {/sv_SE.person}. A folder the CLI refuses returns a FejkdataError as the result's error.
	"""
	listed, warnings = _run(["--list", *_data_flags(data_path, no_shipped_data)], "")
	return listed.split("\n")[:-1], warnings


def _data_flags(data_path: _Folders, no_shipped_data: bool) -> list[str]:
	folders = [data_path] if isinstance(data_path, (str, os.PathLike)) else data_path or ()
	flags = [f"--data-path={os.fspath(folder)}" for folder in folders]
	if no_shipped_data:
		flags.append("--no-shipped-data")
	return flags


def _run(arguments: list[str], template: str) -> tuple[str, list[str]]:
	"""What the CLI prints, and what it warns about. A run it refuses raises a _Refused."""
	done = subprocess.run(
		[_BINARY, *arguments],
		input=template.encode(),
		capture_output=True,
		check=False,
	)
	printed = done.stderr.decode().strip()
	if done.returncode != 0:
		for advice in _SHELL_ADVICE:
			printed = printed.removesuffix("\n" + advice)
	warnings, message = _split_warnings(printed, done.returncode != 0)
	if done.returncode != 0:
		raise _Refused(FejkdataError(message, done.returncode), warnings)
	return done.stdout.decode(), warnings


def _split_warnings(printed: str, failed: bool) -> tuple[list[str], str]:
	"""The warnings the CLI printed, one a line ahead of any error, and the error's text. The last line of
	a call that failed is never a warning, since an error may name a dataset entry called warning."""
	warnings = []
	while printed.startswith(_WARNING) and not (failed and "\n" not in printed):
		line, _, printed = printed.partition("\n")
		warnings.append("fejkdata: " + line.removeprefix(_WARNING))
	return warnings, printed
