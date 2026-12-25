"""Rerun each job of a workflow run that GitHub never gave a runner, and file an issue where none comes in three hours.

  rerun_unstarted.py <run id>

GitHub often lacks macOS arm64 runners. It then cancels the job after about 15 minutes. A job that failed on a runner
isn't rerun, and neither is one that passed.
Env: FORGE_API_URL, FORGE_REPOSITORY (owner/repo) and FORGE_TOKEN.
"""

import sys
import time
import urllib.error
from collections.abc import Callable
from typing import Any

import publish_release

MAINTAINER = "lillem4n"
NOT_ACQUIRED = "The job was not acquired by Runner"
"""How GitHub's annotation on such a job opens. A job that a person cancelled before it started has none."""
PATIENCE = 3 * 60 * 60
PAUSE = 60


def unstarted(run_id: str, request: publish_release.Request) -> dict[str, Any] | None:
	"""The first job of the run's latest attempt that never got a runner."""
	for job in request(f"actions/runs/{run_id}/jobs?per_page=100")["jobs"]:
		never_ran = job["conclusion"] == "cancelled" and not job["runner_id"]
		if never_ran and any(a["message"].startswith(NOT_ACQUIRED) for a in request(f"check-runs/{job['id']}/annotations")):
			return dict(job)
	return None


def superseded(run: dict[str, Any]) -> bool:
	"""Whether the run is of a pull request that has closed or has newer commits."""
	return run["event"] == "pull_request" and all(p["head"]["sha"] != run["head_sha"] for p in run["pull_requests"])


def step(run_id: str, request: publish_release.Request, late: bool) -> bool:
	"""Rerun one job, or file the issue where it is late. Returns whether there is more to wait for."""
	run = request(f"actions/runs/{run_id}")
	if run["status"] != "completed":
		return True
	job = None if superseded(run) else unstarted(run_id, request)
	if job is None:
		return False
	if late:
		issue = request("issues", {
			"title": "A macOS runner never started, so a check is missing",
			"body": f"In three hours of reruns, GitHub gave a job of {run['html_url']} no runner. The jobs that wait for it, "
			f"such as a release's upload to PyPI, haven't run.\n\nTry again later: `gh run rerun --job {job['id']}`",
			"assignees": [MAINTAINER],
		})
		print(f"gave up, and filed {issue['html_url']}")
		return False
	print(f"rerunning job {job['id']}, which got no runner")
	# A run takes a rerun only once it has completed, so a second such job waits for the next step.
	request(f"actions/jobs/{job['id']}/rerun", {})
	return True


def rerun(run_id: str, request: publish_release.Request, sleep: Callable[[float], None], clock: Callable[[], float]) -> None:
	deadline = clock() + PATIENCE
	while True:
		late = clock() >= deadline
		try:
			if not step(run_id, request, late):
				return
		except urllib.error.URLError as e:
			if late:
				raise
			print(f"trying again after: {e}")
		sleep(PAUSE)


if __name__ == "__main__":
	rerun(sys.argv[1], publish_release.request, time.sleep, time.monotonic)
