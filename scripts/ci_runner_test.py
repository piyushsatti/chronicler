#!/usr/bin/env python3
"""CI jobs and release image builds run on GitHub-hosted runners."""

from __future__ import annotations

import re
import unittest
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
WORKFLOWS = (
    ".github/workflows/api.yml",
    ".github/workflows/web.yml",
    ".github/workflows/agent.yml",
    ".github/workflows/repo.yml",
)
RUNS_ON = re.compile(r"^    runs-on: (.+)$", re.MULTILINE)
JOB = re.compile(r"^  ([\w-]+):\n((?:(?:    .*|  #.*)?\n)+)", re.MULTILINE)
BUILD = re.compile(r"docker (?:buildx )?build\b|\bbuild chronicler-|--build\b")


class RunnerSelectionTest(unittest.TestCase):
    def test_ci_jobs_use_hosted_runners(self) -> None:
        for path in WORKFLOWS:
            with self.subTest(workflow=path):
                found = RUNS_ON.findall((REPO / path).read_text())
                assert found, path
                assert set(found) == {"ubuntu-latest"}, (path, found)
        api = (REPO / ".github/workflows/api.yml").read_text()
        assert api.count("/var/run/docker.sock:/var/run/docker.sock") == 1

    def test_release_images_build_on_hosted_runners(self) -> None:
        release = (REPO / ".github/workflows/deploy-release.yml").read_text()
        jobs = dict(JOB.findall(release.split("\njobs:\n", 1)[1]))
        assert RUNS_ON.findall(jobs["images"]) == ["ubuntu-latest"]
        assert "docker buildx build --push" in jobs["images"]
        # The deploy host is too small to build: it only pulls what `images` pushed.
        assert BUILD.search(jobs["backend"]) is None
        assert "needs.images.outputs.api" in jobs["backend"]
        assert "needs.images.outputs.discord" in jobs["backend"]


if __name__ == "__main__":
    unittest.main()
