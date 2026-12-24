import json
import re
import unittest

from fixtures import repository_file

STAGE = re.compile(r"^FROM (\S+)(?: AS (\S+))?$", re.MULTILINE)


def stages() -> dict[str, tuple[set[str], str]]:
	"""Each stage of the Dockerfile by name, the final one as "": the stages it builds on or copies from, and its text."""
	dockerfile = repository_file("Dockerfile")
	starts = list(STAGE.finditer(dockerfile))
	named = {start[2] or "": start for start in starts}
	found = {}
	for name, start in named.items():
		later = [s.start() for s in starts if s.start() > start.start()]
		text = dockerfile[start.start():min(later, default=len(dockerfile))]
		read = {start[1], *re.findall(r"--from=(\S+)", text)}
		found[name] = (read & set(named), text)
	return found


def built_with(targets: list[str]) -> set[str]:
	built: set[str] = set()
	waiting = list(targets)
	while waiting:
		name = waiting.pop()
		if name not in built:
			built.add(name)
			waiting.extend(stages()[name][0])
	return built


def jobs(workflow: str) -> dict[str, str]:
	body = repository_file(workflow).split("\njobs:\n", 1)[1]
	parts = re.split(r"^  ([\w-]+):.*\n", body, flags=re.MULTILINE)
	return dict(zip(parts[1::2], parts[2::2]))


class TheGatesBuild(unittest.TestCase):
	def assert_builds_every_check(self, targets: list[str]) -> None:
		checking = {name for name, (_, text) in stages().items() if "touch /tested" in text}
		self.assertEqual(checking - built_with(targets), set())

	def test_a_pull_requests_jobs_build_every_stage_that_checks(self) -> None:
		(matrix,) = re.findall(r"^        target: \[(.+)\]$", jobs(".github/workflows/test.yml")["test"], re.MULTILINE)
		self.assert_builds_every_check(matrix.split(", "))

	def test_docker_build_alone_builds_every_stage_that_checks(self) -> None:
		self.assert_builds_every_check([""])


class TheWheelRunners(unittest.TestCase):
	def test_a_dry_run_waits_for_no_macos_26_runner_and_a_release_checks_both_macos_wheels(self) -> None:
		((released, dry_run),) = re.findall(
			r"runner: \$\{\{ fromJSON\(inputs\.tag && '(.+)' \|\| '(.+)'\) \}\}", jobs(".github/workflows/packages.yml")["wheels"]
		)
		self.assertLessEqual({"macos-15-intel", "macos-26"}, set(json.loads(released)))
		self.assertNotIn("macos-26", json.loads(dry_run))
		self.assertLess(set(json.loads(dry_run)), set(json.loads(released)))


class TheDryRunsFiles(unittest.TestCase):
	def test_hold_the_markdown_the_packages_build_from_and_no_other(self) -> None:
		(paths,) = re.findall(r'echo "packaging=\$\(changed (.+)\)"', repository_file(".github/workflows/test.yml"))
		listed = set(paths.replace("'", "").split())
		# The wheels and the npm package carry these, and their own READMEs.
		self.assertLessEqual({"DATA-LICENSES.md", "python-package", "npm-package"}, listed)
		# GoReleaser only copies these into its archives.
		self.assertEqual(listed & {"README.md", "CHANGELOG.md", "docs/locales"}, set())


if __name__ == "__main__":
	unittest.main()
