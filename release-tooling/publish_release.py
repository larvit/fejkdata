"""Publish the release that CHANGELOG.md's top heading names, tagging SHA.

A heading is `## Unreleased` or `## 0.5.0 - 2026-11-20`. The headings of the releases up to 0.4.0 have brackets, as in
`## [0.4.0] - 2026-11-10`, and are read too. A top heading of Unreleased, or a version already released, publishes nothing.
`publish_release.py check` fails on each heading it can't read. `publish_release.py cuts` prints `true` where the top
heading is a version without a tag, which a push to main would publish, and `false` otherwise.
Env: FORGE_API_URL, FORGE_REPOSITORY (owner/repo), FORGE_TOKEN, SHA, and GITHUB_OUTPUT,
to which it appends `tag=vX.Y.Z` when it publishes a release.
"""

import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.request
from collections.abc import Callable
from typing import Any

Request = Callable[..., Any]
"""Asks the forge's API for a path of the repository, posting data where given."""
Git = Callable[..., "subprocess.CompletedProcess[str]"]

SECTION = re.compile(r"^## \[?(?P<name>[^\]\s]+)\]?[^\n]*\n?(?P<body>.*?)(?=^## |\Z)", re.MULTILINE | re.DOTALL)
"""A changelog section: its heading's name, Unreleased or a version, and its body."""
VERSION = re.compile(r"\d+\.\d+\.\d+")
HEADING = re.compile(r" {0,3}##(?=[ \t]|$)")
"""A line a Markdown renderer shows as a second-level heading."""
READABLE = re.compile(rf"## (?:\[(?:Unreleased|{VERSION.pattern})\]|Unreleased|{VERSION.pattern})(?: - \d{{4}}-\d{{2}}-\d{{2}})?[ \t]*")


def request(path: str, data: dict[str, Any] | None = None) -> Any:
	req = urllib.request.Request(
		f"{os.environ['FORGE_API_URL']}/repos/{os.environ['FORGE_REPOSITORY']}/{path}",
		data=json.dumps(data).encode() if data is not None else None,
		headers={"Authorization": f"token {os.environ['FORGE_TOKEN']}", "Content-Type": "application/json"},
	)
	with urllib.request.urlopen(req, timeout=60) as resp:
		return json.load(resp)


def git(*args: str) -> subprocess.CompletedProcess[str]:
	return subprocess.run(["git", *args], capture_output=True, text=True, check=False)


def published_before(tagged: str, sha: str, section: str, git: Git) -> bool:
	"""Whether `tagged` is an ancestor of `sha` and the top section of `tagged`'s CHANGELOG.md is `section`."""
	ancestry = git("merge-base", "--is-ancestor", tagged, sha)
	if ancestry.returncode not in (0, 1):
		raise RuntimeError(f"git merge-base --is-ancestor {tagged} {sha} exited {ancestry.returncode}: {ancestry.stderr.strip()}")
	then = SECTION.search(git("show", f"{tagged}:CHANGELOG.md").stdout)
	return ancestry.returncode == 0 and then is not None and then[0] == section


def publish(changelog: str, sha: str, request: Request, git: Git) -> tuple[int, str | None]:
	"""Publish the release the changelog's top heading names at the commit, returning the exit code and the tag it published, if any."""
	top = SECTION.search(changelog)
	if top is None:
		print("CHANGELOG.md has no `## ` heading", file=sys.stderr)
		return 1, None
	version, body = top["name"], top["body"].strip()
	if version == "Unreleased":
		print("top heading is Unreleased; nothing to publish")
		return 0, None
	if not VERSION.fullmatch(version):
		print(f"top heading `{version}` is neither Unreleased nor X.Y.Z", file=sys.stderr)
		return 1, None
	tag = f"v{version}"
	# A tag at a commit that is not an ancestor, or whose top changelog section differs, means the version is taken, even when its release is published.
	try:
		at = request(f"git/ref/tags/{tag}")["object"]
		if at["type"] == "tag":
			at = request(f"git/tags/{at['sha']}")["object"]
		if at["sha"] != sha and not published_before(at["sha"], sha, top[0], git):
			print(f"{tag} exists at {at['sha']}, not {sha}; the version is burnt, bump the heading", file=sys.stderr)
			return 1, None
	except urllib.error.HTTPError as e:
		if e.code != 404:
			raise
	try:
		print(f"{tag} already published: {request(f'releases/tags/{tag}')['html_url']}")
		return 0, None
	except urllib.error.HTTPError as e:
		if e.code != 404:
			raise
	release = request("releases", {"body": body, "name": tag, "tag_name": tag, "target_commitish": sha})
	print(release["html_url"])
	return 0, tag


def unreadable_headings(changelog: str) -> list[str]:
	"""Each line of the changelog that renders as a heading but is not Unreleased or a version, with its date where it has one."""
	return [line for line in changelog.splitlines() if HEADING.match(line) and not READABLE.fullmatch(line)]


def cuts(changelog: str, git: Git) -> bool:
	"""Whether the changelog's top heading is a version that has no tag yet."""
	top = SECTION.search(changelog)
	if top is None or not VERSION.fullmatch(top["name"]):
		return False
	tags = git("tag", "--list", f"v{top['name']}")
	if tags.returncode != 0:
		raise RuntimeError(f"git tag exited {tags.returncode}: {tags.stderr.strip()}")
	return not tags.stdout.strip()


def github_output(line: str) -> None:
	with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as f:
		f.write(line + "\n")


def main(argv: list[str], request: Request = request, git: Git = git) -> int:
	if argv not in ([], ["check"], ["cuts"]):
		print("usage: publish_release.py [check | cuts]", file=sys.stderr)
		return 2
	with open("CHANGELOG.md", encoding="utf-8") as f:
		changelog = f.read()
	if argv == ["cuts"]:
		print(str(cuts(changelog, git)).lower())
		return 0
	if argv:
		bad = unreadable_headings(changelog)
		for line in bad:
			print(f"CHANGELOG.md heading `{line}` is neither `## Unreleased` nor `## X.Y.Z - YYYY-MM-DD`", file=sys.stderr)
		return 1 if bad else 0
	code, tag = publish(changelog, os.environ["SHA"], request, git)
	if tag:
		github_output(f"tag={tag}")
	return code


if __name__ == "__main__":
	sys.exit(main(sys.argv[1:]))
