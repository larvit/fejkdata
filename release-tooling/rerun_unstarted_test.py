import http.client
import io
import re
import unittest
import urllib.error
from contextlib import redirect_stdout
from email.message import Message
from typing import Any
from unittest import mock

import rerun_unstarted
from fixtures import repository_file

NOT_ACQUIRED = {"message": "The job was not acquired by Runner of type hosted even after multiple attempts"}
UNSTARTED = {"id": 7, "name": "wheel on macos-26", "conclusion": "cancelled", "runner_id": 0}
PASSED = {"id": 8, "name": "tests", "conclusion": "success", "runner_id": 3}
FAILED = {"id": 9, "name": "wheel on macos-26", "conclusion": "failure", "runner_id": 4}


def refused(code: int) -> urllib.error.HTTPError:
	return urllib.error.HTTPError("https://forge.example", code, "no", Message(), None)


class Forge:
	"""A fake forge that holds one run, whose attempts have the jobs given, the last one for good. Each sleep moves its clock on."""

	def __init__(self, *attempts: list[dict[str, Any]], minutes: int = 15, **run: Any) -> None:
		self.attempts = list(attempts)
		self.minutes = minutes
		self.run = {"event": "push", "head_sha": "a", "html_url": "https://forge.example/run", "pull_requests": [], "status": "completed", **run}
		self.annotations = [NOT_ACQUIRED]
		self.annotated: set[int] | None = None
		self.now = 0.0
		self.busy_until = 0.0
		self.reran: list[str] = []
		self.issues: list[dict[str, Any]] = []
		self.failures: list[Exception] = []
		self.lost_replies: set[str] = set()

	def request(self, path: str, data: dict[str, Any] | None = None) -> Any:
		if self.failures:
			raise self.failures.pop(0)
		reply = self.reply(path, data)
		if path in self.lost_replies:
			self.lost_replies.remove(path)
			raise TimeoutError
		return reply

	def reply(self, path: str, data: dict[str, Any] | None) -> Any:
		if path == "issues":
			self.issues.append(data or {})
			return {"html_url": "https://forge.example/issue"}
		if path == "issues?state=open&per_page=100":
			return [{**i, "html_url": "https://forge.example/issue"} for i in self.issues]
		if path.endswith("/rerun"):
			assert data is not None and self.now >= self.busy_until
			self.reran.append(path)
			self.busy_until = self.now + self.minutes * 60
			if len(self.attempts) > 1:
				self.attempts.pop(0)
			return {}
		if path.endswith("/annotations"):
			return self.annotations if self.annotated is None or int(path.split("/")[1]) in self.annotated else []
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
		other = {**UNSTARTED, "name": "wheel on macos-15-intel"}
		forge = Forge([UNSTARTED, {**other, "id": 6}], [PASSED, {**other, "id": 16}], [PASSED])
		# A rerun lists the run's other jobs under new ids, whose annotations may be missing.
		forge.annotated = {6, 7}
		forge.rerun()
		self.assertEqual(forge.reran, ["actions/jobs/7/rerun", "actions/jobs/16/rerun"])

	def test_a_rerun_that_someone_cancels_does_not_rerun_again(self) -> None:
		forge = Forge([UNSTARTED], [{**UNSTARTED, "id": 17}])
		forge.annotated = {7}
		forge.rerun()
		self.assertEqual((forge.reran, forge.issues), (["actions/jobs/7/rerun"], []))

	def test_a_rerun_that_someone_cancels_stops_the_reruns_of_the_other_jobs_too(self) -> None:
		other = {**UNSTARTED, "name": "wheel on macos-15-intel"}
		for runner in (0, 4):
			with self.subTest(runner=runner):
				forge = Forge([UNSTARTED, {**other, "id": 6}], [{**UNSTARTED, "id": 17, "runner_id": runner}, {**other, "id": 16}])
				forge.annotated = {6, 7}
				forge.rerun()
				self.assertEqual((forge.reran, forge.issues), (["actions/jobs/7/rerun"], []))

	def test_a_rerun_whose_reply_is_lost_and_that_someone_cancels_does_not_rerun_again(self) -> None:
		forge = Forge([UNSTARTED], [{**UNSTARTED, "id": 17}])
		forge.annotated = {7}
		forge.lost_replies = {"actions/jobs/7/rerun"}
		forge.rerun()
		self.assertEqual((forge.reran, forge.issues), (["actions/jobs/7/rerun"], []))

	def test_a_copied_job_whose_rerun_request_fails_is_asked_for_again(self) -> None:
		other = {**UNSTARTED, "name": "wheel on macos-15-intel"}
		forge = Forge([UNSTARTED, {**other, "id": 6}], [PASSED, {**other, "id": 16}], [PASSED])
		forge.annotated = {6, 7}
		reply, refusals = forge.reply, [refused(502)]

		def refuse_once(path: str, data: dict[str, Any] | None) -> Any:
			if path == "actions/jobs/16/rerun" and refusals:
				raise refusals.pop()
			return reply(path, data)

		with mock.patch.object(forge, "reply", refuse_once):
			forge.rerun()
		self.assertEqual(forge.reran, ["actions/jobs/7/rerun", "actions/jobs/16/rerun"])

	def test_an_issue_whose_reply_is_lost_is_not_filed_twice(self) -> None:
		forge = Forge([UNSTARTED])
		forge.lost_replies = {"issues"}
		forge.rerun()
		self.assertEqual(len(forge.issues), 1)

	def test_a_rerun_that_ends_long_after_the_three_hours_still_files_its_issue_past_a_failed_request(self) -> None:
		forge = Forge([UNSTARTED], minutes=100)
		sleep = forge.sleep

		def fail_when_the_late_rerun_ends(seconds: float) -> None:
			sleep(seconds)
			if len(forge.reran) == 2 and forge.now == forge.busy_until:
				forge.failures = [refused(502)]

		with mock.patch.object(forge, "sleep", fail_when_the_late_rerun_ends):
			forge.rerun()
		self.assertGreater(forge.now, rerun_unstarted.PATIENCE + rerun_unstarted.GRACE)
		self.assertEqual((len(forge.issues), forge.failures), (1, []))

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
		self.assertIn(UNSTARTED["name"], issue["title"])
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
		forge.failures = [refused(502), refused(403), ConnectionResetError(), TimeoutError(), http.client.IncompleteRead(b"")]
		forge.rerun()
		self.assertEqual(len(forge.reran), 1)
		forge = Forge([UNSTARTED])
		sleep = forge.sleep

		def fail_once_late(seconds: float) -> None:
			if forge.now < rerun_unstarted.PATIENCE <= forge.now + seconds:
				forge.failures = [refused(502)]
			sleep(seconds)

		with mock.patch.object(forge, "sleep", fail_once_late):
			forge.rerun()
		self.assertEqual(len(forge.issues), 1)
		forge = Forge([UNSTARTED])
		forge.failures = [refused(502) for _ in range(1000)]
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
