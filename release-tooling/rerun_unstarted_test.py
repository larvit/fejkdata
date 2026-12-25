import io
import re
import unittest
import urllib.error
from contextlib import redirect_stdout
from email.message import Message
from typing import Any

import rerun_unstarted
from fixtures import repository_file

NOT_ACQUIRED = {"message": "The job was not acquired by Runner of type hosted even after multiple attempts"}
UNSTARTED = {"id": 7, "name": "wheel on macos-26", "conclusion": "cancelled", "runner_id": 0}
PASSED = {"id": 8, "name": "tests", "conclusion": "success", "runner_id": 3}
FAILED = {"id": 9, "name": "wheel on macos-26", "conclusion": "failure", "runner_id": 4}


class Forge:
	"""A fake forge that holds one run, whose attempts have the jobs given, the last one for good. Each sleep moves its clock on."""

	def __init__(self, *attempts: list[dict[str, Any]], minutes: int = 15, **run: Any) -> None:
		self.attempts = list(attempts)
		self.minutes = minutes
		self.run = {"event": "push", "head_sha": "a", "html_url": "https://forge.example/run", "pull_requests": [], "status": "completed", **run}
		self.annotations = [NOT_ACQUIRED]
		self.now = 0.0
		self.busy_until = 0.0
		self.reran: list[str] = []
		self.issues: list[dict[str, Any]] = []
		self.failures: list[int] = []

	def request(self, path: str, data: dict[str, Any] | None = None) -> Any:
		if self.failures:
			raise urllib.error.HTTPError(path, self.failures.pop(0), "no", Message(), None)
		if path == "issues":
			self.issues.append(data or {})
			return {"html_url": "https://forge.example/issue"}
		if path.endswith("/rerun"):
			assert data is not None and self.now >= self.busy_until
			self.reran.append(path)
			self.busy_until = self.now + self.minutes * 60
			if len(self.attempts) > 1:
				self.attempts.pop(0)
			return {}
		if path.endswith("/annotations"):
			return self.annotations
		if path.endswith("/jobs?per_page=100"):
			return {"jobs": self.attempts[0]}
		assert path == "actions/runs/5"
		return self.run if self.now >= self.busy_until else {**self.run, "status": "in_progress"}

	def sleep(self, seconds: float) -> None:
		self.now += seconds

	def rerun(self) -> None:
		with redirect_stdout(io.StringIO()):
			rerun_unstarted.rerun("5", self.request, self.sleep, lambda: self.now)


class Rerun(unittest.TestCase):
	def test_only_the_job_that_got_no_runner_reruns_until_it_gets_one(self) -> None:
		for last in (PASSED, FAILED):
			with self.subTest(last=last["conclusion"]):
				forge = Forge([PASSED, UNSTARTED], [PASSED, UNSTARTED], [PASSED, last])
				forge.rerun()
				self.assertEqual(forge.reran, ["actions/jobs/7/rerun"] * 2)
				self.assertEqual(forge.issues, [])

	def test_two_jobs_without_a_runner_rerun_one_after_the_other(self) -> None:
		forge = Forge([UNSTARTED, {**UNSTARTED, "id": 6}], [PASSED, {**UNSTARTED, "id": 6}], [PASSED])
		forge.rerun()
		self.assertEqual(forge.reran, ["actions/jobs/7/rerun", "actions/jobs/6/rerun"])

	def test_a_job_that_failed_or_that_someone_cancelled_does_not_rerun(self) -> None:
		for job, annotations in ((FAILED, [NOT_ACQUIRED]), (UNSTARTED, []), ({**UNSTARTED, "runner_id": 4}, [NOT_ACQUIRED])):
			with self.subTest(job=job, annotations=annotations):
				forge = Forge([job])
				forge.annotations = annotations
				forge.rerun()
				self.assertEqual((forge.reran, forge.issues), ([], []))

	def test_after_three_hours_without_a_runner_it_files_one_issue_and_stops(self) -> None:
		forge = Forge([UNSTARTED])
		forge.rerun()
		self.assertGreaterEqual(forge.now, 3 * 60 * 60)
		self.assertLess(forge.now, 3.5 * 60 * 60)
		(issue,) = forge.issues
		self.assertEqual(issue["assignees"], [rerun_unstarted.MAINTAINER])
		self.assertIn("https://forge.example/run", issue["body"])
		self.assertIn("gh run rerun --job 7", issue["body"])

	def test_a_pull_request_that_moved_on_or_closed_reruns_nothing(self) -> None:
		for heads, reran in ((["a"], 1), (["b"], 0), ([], 0)):
			with self.subTest(heads=heads):
				forge = Forge([UNSTARTED], [PASSED], event="pull_request", pull_requests=[{"head": {"sha": sha}} for sha in heads])
				forge.rerun()
				self.assertEqual((len(forge.reran), forge.issues), (reran, []))

	def test_a_request_the_forge_fails_is_tried_again_until_the_three_hours_are_over(self) -> None:
		forge = Forge([UNSTARTED], [PASSED])
		forge.failures = [502, 403]
		forge.rerun()
		self.assertEqual(len(forge.reran), 1)
		forge = Forge([UNSTARTED])
		forge.failures = [502] * 1000
		with self.assertRaises(urllib.error.HTTPError):
			forge.rerun()
		self.assertLess(forge.now, 3.5 * 60 * 60)


class TheWorkflow(unittest.TestCase):
	def test_it_follows_each_workflow_that_waits_for_macos_26(self) -> None:
		(followed,) = re.findall(r"^    workflows: \[(.+)\]$", repository_file(".github/workflows/rerun-unstarted.yml"), re.MULTILINE)
		names = [re.findall(r"\Aname: (.+)$", repository_file(f".github/workflows/{w}.yml"), re.MULTILINE)[0] for w in ("test", "packages")]
		self.assertEqual(followed.split(", "), names)


if __name__ == "__main__":
	unittest.main()
