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
		self.assertNotEqual(checking, set())
		self.assertEqual(checking - built_with(targets), set())

	def test_a_pull_requests_jobs_build_every_stage_that_checks(self) -> None:
		(matrix,) = re.findall(r"^        target: \[(.+)\]$", jobs(".github/workflows/test.yml")["test"], re.MULTILINE)
		self.assert_builds_every_check(matrix.split(", "))

	def test_the_steps_run_for_one_target_name_one_the_matrix_has(self) -> None:
		job = jobs(".github/workflows/test.yml")["test"]
		(matrix,) = re.findall(r"^        target: \[(.+)\]$", job, re.MULTILINE)
		named = set(re.findall(r"matrix\.target == '([\w-]+)'", job))
		self.assertNotEqual(named, set())
		self.assertLessEqual(named, set(matrix.split(", ")))

	def test_a_change_to_the_list_of_raced_tests_runs_the_build(self) -> None:
		(paths,) = re.findall(r'code=\$\(changed (.+)\)"$', jobs(".github/workflows/test.yml")["changes"], re.MULTILINE)
		self.assertIn("internal/racepick/tests.txt", paths.split())

	def test_the_halves_of_the_root_tests_hold_every_test(self) -> None:
		chosen = {name: found[0] for name, (_, text) in stages().items() if (found := re.findall(r'-\w+ "\$ROOT_TESTS"', text))}
		self.assertEqual(chosen, {"latest-root-first": '-run "$ROOT_TESTS"', "latest-root-rest": '-skip "$ROOT_TESTS"'})

	def test_the_pull_request_that_cuts_a_release_runs_every_test_with_the_race_detector(self) -> None:
		job = jobs(".github/workflows/test.yml")["test"]
		self.assertIn("RACE: ${{ needs.changes.outputs.release == 'true' && '-race' || '' }}", job)
		(build,) = re.findall(r"run: docker buildx build .*matrix\.target.*", job)
		self.assertIn('--build-arg RACE="$RACE"', build)

	def test_the_latest_go_tests_take_the_race_argument_and_refuse_an_unpicked_test(self) -> None:
		self.assertIn("ARG RACE\n", stages()["latest-source"][1])
		testing = {name: text for name, (_, text) in stages().items() if name.startswith("latest-") and "go test" in text}
		self.assertNotEqual(testing, {})
		for name, text in testing.items():
			with self.subTest(name):
				self.assertIn("latest-source", built_with([name]))
				for command in re.findall(r"go test .*", text):
					self.assertIn("go test $RACE -tags racepick", command)

	def test_a_stage_runs_the_picked_tests_with_the_race_detector(self) -> None:
		_, text = stages()["latest-race"]
		self.assertIn("go run ./internal/racepick/run", text)

	def test_a_quick_linux_build_starts_and_renders(self) -> None:
		_, text = stages()["cli"]
		self.assertRegex(text, r"go build -o /fejkdata [\s\S]*\| /fejkdata [\s\S]*touch /tested")

	def test_docker_build_alone_builds_every_stage_that_checks(self) -> None:
		self.assert_builds_every_check([""])


class ThePackagesDryRun(unittest.TestCase):
	def test_only_a_release_and_the_pull_request_that_cuts_one_check_the_macos_26_wheel(self) -> None:
		((every, without),) = re.findall(
			r"runner: \$\{\{ fromJSON\(\(inputs\.tag \|\| inputs\.every-runner\) && '(.+)' \|\| '(.+)'\) \}\}", jobs(".github/workflows/packages.yml")["wheels"]
		)
		self.assertLessEqual({"macos-15-intel", "macos-26"}, set(json.loads(every)))
		self.assertEqual(set(json.loads(every)) - set(json.loads(without)), {"macos-26"})

	def test_a_pull_request_runs_it_when_it_changes_the_packaging_or_cuts_a_release(self) -> None:
		job = jobs(".github/workflows/test.yml")["packages-dry-run"]
		self.assertIn(
			"if: github.event_name == 'pull_request' && (needs.changes.outputs.packaging == 'true' || needs.changes.outputs.release == 'true')\n", job
		)
		self.assertIn("every-runner: ${{ needs.changes.outputs.release == 'true' }}\n", job)
		# Bash ignores a failure of a command inside an echo's $(…), which would skip the dry run.
		changes = jobs(".github/workflows/test.yml")["changes"]
		self.assertRegex(changes, r'(?m)^ +release="\$\(python3 release-tooling/publish_release\.py cuts\)"$')
		self.assertIn('echo "release=$release"\n', changes)


if __name__ == "__main__":
	unittest.main()
