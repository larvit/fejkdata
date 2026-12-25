"""Rerun each job of a workflow run that GitHub never gave a runner, and file an issue where none comes in three hours.

  rerun_unstarted.py <run id>

GitHub often lacks macOS arm64 runners. It then cancels the job after about 15 minutes. Rerunning a job also reruns the
jobs that wait for it, and no job that passed. A job that failed on a runner doesn't start a rerun.
Env: FORGE_API_URL, FORGE_REPOSITORY (owner/repo) and FORGE_TOKEN.
"""

import http.client
import sys
import time
from collections.abc import Callable
from dataclasses import dataclass, field
from typing import Any

import publish_release

MAINTAINER = "lillem4n"
NOT_ACQUIRED = "The job was not acquired by Runner"
"""How GitHub's annotation on such a job opens. Without it, a cancelled job may be one that a person cancelled."""
PATIENCE = 3 * 60 * 60
GRACE = 15 * 60
"""How long failed requests are still tried again once those hours are over, so that one doesn't lose the issue."""
PAUSE = 60


@dataclass
class Memory:
	"""What one step leaves for the next.

	`waiting` names the jobs that still wait for a rerun: a rerun of one job lists the others under new ids, and GitHub
	doesn't say whether their annotations follow. `asked` is the job last asked to rerun, set before the request, whose
	reply may be lost.
	"""

	waiting: set[str] = field(default_factory=set)
	asked: dict[str, Any] | None = None


def unstarted(run_id: str, request: publish_release.Request, memory: Memory) -> dict[str, Any] | None:
	"""The first job of the run's latest attempt that never got a runner, or None where a person cancelled the last rerun."""
	cancelled = [j for j in request(f"actions/runs/{run_id}/jobs?per_page=100")["jobs"] if j["conclusion"] == "cancelled"]
	for job in cancelled:
		if not job["runner_id"] and any(a["message"].startswith(NOT_ACQUIRED) for a in request(f"check-runs/{job['id']}/annotations")):
			memory.waiting.add(job["name"])
		elif memory.asked and job["name"] == memory.asked["name"]:
			if job["id"] != memory.asked["id"]:
				return None
			# The rerun never began, so the job still waits for it.
			memory.waiting.add(job["name"])
	return next((dict(job) for job in cancelled if job["name"] in memory.waiting), None)


def superseded(run: dict[str, Any]) -> bool:
	"""Whether the run is of a pull request that has closed or has newer commits."""
	return run["event"] == "pull_request" and all(p["head"]["sha"] != run["head_sha"] for p in run["pull_requests"])


def file_issue(run: dict[str, Any], job: dict[str, Any], request: publish_release.Request) -> None:
	"""File the issue, unless it is open already: an earlier request may have filed it and lost its reply."""
	issue = {
		"title": f"GitHub had no runner for the job {job['name']}",
		"body": f"GitHub didn't give the job {job['name']} of {run['html_url']} a runner in three hours of reruns. Until it "
		"passes, a release doesn't reach PyPI, and a pull request's gate fails.\n\n"
		f"To rerun it and the jobs that wait for it: `gh run rerun --job {job['id']}`",
	}
	filed = next((i for i in request("issues?state=open&per_page=100") if (i["title"], i["body"]) == (issue["title"], issue["body"])), None)
	filed = filed or request("issues", {**issue, "assignees": [MAINTAINER]})
	print(f"gave up, and filed {filed['html_url']}")


def step(run_id: str, request: publish_release.Request, memory: Memory, late: bool) -> bool:
	"""Rerun one job that got no runner, or file the issue once the three hours are over. Returns whether to check again."""
	run = request(f"actions/runs/{run_id}")
	if run["status"] != "completed":
		return True
	job = None if superseded(run) else unstarted(run_id, request, memory)
	if job is None:
		return False
	if late:
		file_issue(run, job, request)
		return False
	print(f"rerunning {job['name']}, which got no runner")
	memory.asked = job
	memory.waiting.discard(job["name"])
	# A run takes a rerun only once it has completed, so a second such job waits for the next step.
	request(f"actions/jobs/{job['id']}/rerun", {})
	return True


def rerun(run_id: str, request: publish_release.Request, sleep: Callable[[float], None], clock: Callable[[], float]) -> None:
	deadline = clock() + PATIENCE
	give_up = None
	memory = Memory()
	while True:
		try:
			if not step(run_id, request, memory, clock() >= deadline):
				return
			give_up = None
		# URLError, a connection dropped before the response and a timeout are each an OSError; one dropped within it isn't.
		except (OSError, http.client.HTTPException) as e:
			if clock() >= deadline:
				give_up = give_up or clock() + GRACE
				if clock() >= give_up:
					raise
			print(f"trying again after: {e!r}")
		sleep(PAUSE)


if __name__ == "__main__":
	rerun(sys.argv[1], publish_release.request, time.sleep, time.monotonic)
