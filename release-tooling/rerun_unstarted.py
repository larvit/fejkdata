"""Rerun each job of a workflow run that GitHub never gave a runner, and file an issue where none comes in three hours.

  rerun_unstarted.py <run id>

GitHub often lacks macOS arm64 runners. It then cancels the job after about 15 minutes. Rerunning a job also reruns the
jobs that wait for it, and no job that passed. A job that failed on a runner doesn't start a rerun.
Env: FORGE_API_URL, FORGE_REPOSITORY (owner/repo) and FORGE_TOKEN.
"""

import sys
import time
from collections.abc import Callable
from typing import Any

import publish_release

MAINTAINER = "lillem4n"
NOT_ACQUIRED = "The job was not acquired by Runner"
"""How GitHub's annotation on such a job opens. Without it, a cancelled job may be one that a person cancelled."""
PATIENCE = 3 * 60 * 60
GRACE = 15 * 60
"""How long after those hours a failed request is still tried again, so that one doesn't lose the issue."""
PAUSE = 60


def unstarted(run_id: str, request: publish_release.Request, waiting: set[str]) -> dict[str, Any] | None:
	"""The first job of the run's latest attempt that never got a runner.

	Adds the name of each such job to `waiting`: a rerun of one job lists the others under new ids, and GitHub doesn't
	say whether their annotations follow.
	"""
	never_ran = [j for j in request(f"actions/runs/{run_id}/jobs?per_page=100")["jobs"] if j["conclusion"] == "cancelled" and not j["runner_id"]]
	for job in never_ran:
		if any(a["message"].startswith(NOT_ACQUIRED) for a in request(f"check-runs/{job['id']}/annotations")):
			waiting.add(job["name"])
	return next((dict(job) for job in never_ran if job["name"] in waiting), None)


def superseded(run: dict[str, Any]) -> bool:
	"""Whether the run is of a pull request that has closed or has newer commits."""
	return run["event"] == "pull_request" and all(p["head"]["sha"] != run["head_sha"] for p in run["pull_requests"])


def step(run_id: str, request: publish_release.Request, waiting: set[str], late: bool) -> bool:
	"""Rerun one job that got no runner, or file the issue once the three hours are over. Returns whether to check again."""
	run = request(f"actions/runs/{run_id}")
	if run["status"] != "completed":
		return True
	job = None if superseded(run) else unstarted(run_id, request, waiting)
	if job is None:
		return False
	if late:
		issue = request("issues", {
			"title": f"GitHub had no runner for the job {job['name']}",
			"body": f"GitHub didn't give the job {job['name']} of {run['html_url']} a runner in three hours of reruns. Until it "
			"passes, a release doesn't reach PyPI, and a pull request's gate fails.\n\n"
			f"To rerun it and the jobs that wait for it: `gh run rerun --job {job['id']}`",
			"assignees": [MAINTAINER],
		})
		print(f"gave up, and filed {issue['html_url']}")
		return False
	print(f"rerunning {job['name']}, which got no runner")
	# A run takes a rerun only once it has completed, so a second such job waits for the next step.
	request(f"actions/jobs/{job['id']}/rerun", {})
	waiting.remove(job["name"])
	return True


def rerun(run_id: str, request: publish_release.Request, sleep: Callable[[float], None], clock: Callable[[], float]) -> None:
	deadline = clock() + PATIENCE
	waiting: set[str] = set()
	while True:
		try:
			if not step(run_id, request, waiting, clock() >= deadline):
				return
		# URLError, a dropped connection and a timeout are each an OSError.
		except OSError as e:
			if clock() >= deadline + GRACE:
				raise
			print(f"trying again after: {e!r}")
		sleep(PAUSE)


if __name__ == "__main__":
	rerun(sys.argv[1], publish_release.request, time.sleep, time.monotonic)
