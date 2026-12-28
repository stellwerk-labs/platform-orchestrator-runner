#!/usr/bin/env python3
import importlib.util
import os
from pathlib import Path
import re
import subprocess
import tempfile
import textwrap
import unittest

spec = importlib.util.spec_from_file_location("candidate", Path(__file__).with_name("candidate-release.py"))
candidate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(candidate)
chart_spec = importlib.util.spec_from_file_location("chart_release", Path(__file__).with_name("chart-release-preflight.py"))
chart_release = importlib.util.module_from_spec(chart_spec)
chart_spec.loader.exec_module(chart_release)
SHA = "a" * 40


class CandidateReleaseTests(unittest.TestCase):
    def test_chart_release_checks_destinations_before_push(self):
        text = Path(__file__).parents[1].joinpath(".github/workflows/chart-publish.yaml").read_text()
        guard, push = "- name: Refuse existing chart and release destinations", "- name: Push Chart"
        self.assertIn("group: runner-chart-${{ github.repository }}", text)
        self.assertLess(text.index(guard), text.index(push))
        preflight = text[text.index(guard):text.index(push)]
        self.assertIn('helm show chart "${CHART_NAME}-${CHART_VERSION}.tgz"', preflight)
        self.assertIn('tag=(--tag "$GITHUB_REF_NAME")', preflight)
        self.assertIn('chart-release-preflight.py "$name" "$version" "${tag[@]}"', preflight)

    def test_chart_destination_is_exact_for_a_tag_and_manual_package(self):
        name = "platform-orchestrator-kubernetes-agent-runner"
        for version in ("0.5.0", "0.5.0-rc.8", "0.5.0-beta"):
            with self.subTest(version=version):
                self.assertEqual(chart_release.chart_destination(name, version, f"chart-v{version}"), version)
        self.assertEqual(chart_release.chart_destination(name, "0.5.0+build.2", None), "0.5.0_build.2")
        for version, tag in (("0.5.0", "chart-v0.5.1"), ("0.5.0", "v0.5.0"), ("latest", None)):
            with self.subTest(version=version, tag=tag), self.assertRaises(ValueError):
                chart_release.chart_destination(name, version, tag)
        for tag in (None, "chart-v0.5.0"):
            with self.subTest(tag=tag), self.assertRaises(ValueError):
                chart_release.chart_destination("other-chart", "0.5.0", tag)

    def test_chart_release_sets_prerelease_without_replacing_runner_latest(self):
        text = Path(__file__).parents[1].joinpath(".github/workflows/chart-publish.yaml").read_text()
        step = text.split("      - name: Create GitHub release\n", 1)[1]
        self.assertIn("if: github.event_name == 'push'", step)
        self.assertIn("CHART_VERSION: ${{ steps.get_name_version.outputs.VERSION }}", step)
        run = re.search(r"^        run: \|\n((?:^          .*\n|^\n)+)", step, re.MULTILINE)
        self.assertIsNotNone(run)

        chart = "platform-orchestrator-kubernetes-agent-runner"
        script = textwrap.dedent(run.group(1)).replace("${{ steps.get_name_version.outputs.NAME }}", chart)
        self.assertNotIn("${{", script)
        script = 'PATH=/dev/null\ngh() { printf "%s\\0" "$@"; }\n' + script

        with tempfile.TemporaryDirectory() as directory:
            releases = Path(directory) / "docs/releases"
            releases.mkdir(parents=True)
            for version, extra_args in (
                ("0.5.0", []),
                ("0.5.0-rc.1", ["--prerelease"]),
                ("0.5.0-beta", ["--prerelease"]),
            ):
                with self.subTest(version=version):
                    tag = f"chart-v{version}"
                    notes = releases / f"{tag}.md"
                    notes.write_text("Chart release notes.\n")
                    result = subprocess.run(
                        ["bash", "--noprofile", "--norc", "-c", script],
                        cwd=directory,
                        env={
                            "PATH": os.environ.get("PATH", os.defpath),
                            "HOME": directory,
                            "CHART_VERSION": version,
                            "GITHUB_REF_NAME": tag,
                        },
                        capture_output=True,
                        check=True,
                        timeout=5,
                    )
                    expected = [
                        "release", "create", tag, f"{chart}-{version}.tgz",
                        "--verify-tag", "--latest=false", *extra_args,
                        "--notes-file", notes.relative_to(directory).as_posix(),
                    ]
                    self.assertEqual(result.stdout, ("\0".join(expected) + "\0").encode())

    def test_canonical_candidate_and_exact_commit(self):
        for tag in ("v3.1.0-rc.1", "v3.1.0-rc.12", "v0.7.0-rc.1"):
            with self.subTest(tag=tag):
                candidate.validate_identity(tag, SHA, SHA, SHA)

    def test_stable_tags_and_noncanonical_or_injected_input_fail(self):
        for tag in ("v3.1.0", "latest", "v03.1.0-rc.1", "v3.1.0-rc.0", "v3.1.0-rc.01",
                    "v3.1.0-rc.1+build", "../notes", "v3.1.0-rc.1\nother", "v3.1.0-rc.1;echo unsafe"):
            with self.subTest(tag=tag), self.assertRaises(ValueError):
                candidate.validate_identity(tag, SHA, SHA, SHA)

    def test_retargeted_tags_and_mismatched_checkout_fail(self):
        for values in (("a" * 39, SHA, SHA), (SHA, "b" * 40, SHA),
                       (SHA, SHA, "b" * 40), ("A" * 40, SHA, SHA)):
            with self.subTest(values=values), self.assertRaises(ValueError):
                candidate.validate_identity("v3.1.0-rc.1", *values)

    def test_canonical_stable_and_exact_commit(self):
        for tag in ("v3.1.0", "v0.7.0", "v12.34.56"):
            with self.subTest(tag=tag):
                candidate.validate_stable_identity(tag, SHA, SHA, SHA)

    def test_candidate_tags_and_noncanonical_stable_input_fail(self):
        for tag in ("v3.1.0-rc.1", "latest", "v03.1.0", "v3.01.0", "v3.1.00",
                    "v3.1", "v3.1.0+build", "../notes", "v3.1.0\nother", "v3.1.0;echo unsafe"):
            with self.subTest(tag=tag), self.assertRaises(ValueError):
                candidate.validate_stable_identity(tag, SHA, SHA, SHA)

    def test_stable_retargeting_and_mismatched_checkout_fail(self):
        for values in (("a" * 39, SHA, SHA), (SHA, "b" * 40, SHA),
                       (SHA, SHA, "b" * 40), ("A" * 40, SHA, SHA)):
            with self.subTest(values=values), self.assertRaises(ValueError):
                candidate.validate_stable_identity("v3.1.0", *values)

    def test_reviewed_release_notes_are_nonempty_in_checked_out_source(self):
        previous_directory = Path.cwd()
        with tempfile.TemporaryDirectory() as temporary_directory:
            root = Path(temporary_directory)
            notes = root / "docs/releases"
            notes.mkdir(parents=True)
            (notes / "v3.1.0.md").write_text("Reviewed notes.\n")
            (notes / "v3.1.1.md").write_text("")
            (notes / "v3.1.2.md").write_text(" \n\t")
            try:
                os.chdir(root)
                candidate.validate_release_notes("v3.1.0", "stable")
                for tag in ("v3.1.1", "v3.1.2", "v3.1.3"):
                    with self.subTest(tag=tag), self.assertRaises(ValueError):
                        candidate.validate_release_notes(tag, "stable")
            finally:
                os.chdir(previous_directory)

    def test_preexisting_environment_requires_reviewers(self):
        candidate.validate_environment({
            "name": "public-release-candidate",
            "protection_rules": [{"type": "required_reviewers", "reviewers": [{"type": "Team", "reviewer": {"id": 1}}]}],
        })
        for environment in ({}, {"name": "public-release-candidate"},
                            {"name": "public-release-candidate", "protection_rules": [{"type": "required_reviewers", "reviewers": []}]},
                            {"name": "public-release-candidate", "protection_rules": [{"type": "wait_timer", "wait_timer": 5}]}):
            with self.subTest(environment=environment), self.assertRaises(ValueError):
                candidate.validate_environment(environment)

    def test_release_and_image_absence_fail_closed(self):
        candidate.validate_absence_status(404)
        for status in (200, 401, 403, 429, 500, 503):
            with self.subTest(status=status), self.assertRaises(ValueError):
                candidate.validate_absence_status(status)
        candidate.validate_release_page("v3.1.0-rc.1", [])
        candidate.validate_release_page("v3.1.0-rc.1", [{"tag_name": "v3.0.0", "draft": False}])
        for draft in (True, False):
            with self.subTest(draft=draft), self.assertRaises(ValueError):
                candidate.validate_release_page("v3.1.0-rc.1", [{"tag_name": "v3.1.0-rc.1", "draft": draft}])
        for page in ({"message": "not found"}, [None], [{}], [{"tag_name": "v3.0.0", "draft": "false"}],
                     [{"tag_name": "v3.0.0", "draft": False}] * 101):
            with self.subTest(page=page), self.assertRaises(ValueError):
                candidate.validate_release_page("v3.1.0-rc.1", page)

    def test_candidate_publication_is_manual_guarded_and_ci_gated(self):
        text = Path(__file__).parents[1].joinpath(".github/workflows/build-and-push.yaml").read_text()
        jobs = dict(re.findall(r"^  ([a-z-]+):\n(.*?)(?=^  [a-z-]+:\n|\Z)", text, re.M | re.S))
        publication = jobs["candidate-release"]
        image_step = next(step for step in publication.split("\n      - ")
                          if "uses: docker/build-push-action@" in step)
        self.assertIn("\n          context: .\n", image_step,
                      "Build the checked-out approved SHA, not the workflow event's default Git context")
        for required in ("github.repository == 'stellwerk-labs/platform-orchestrator-runner'",
                         "github.event_name == 'workflow_dispatch'", "environment: public-release-candidate",
                         "- release-preflight", "- test-unit", "- test-integration", "- helm-validate",
                         "--verify-tag --prerelease --latest=false",
                         "ref: ${{ inputs.candidate_sha }}", "--check-image-absent \"$GITHUB_REPOSITORY\""):
            self.assertIn(required, publication)
        for forbidden in ("git tag ", ":latest", "--force"):
            self.assertNotIn(forbidden, publication)
        self.assertNotIn("--draft", publication)
        self.assertNotIn("gh release edit", publication)
        preflight = jobs["release-preflight"]
        self.assertIn("/environments/public-release-candidate", preflight)
        self.assertIn("if: github.event_name == 'workflow_dispatch'", preflight)
        self.assertNotIn("--stable", publication)

    def test_stable_tag_publication_is_exact_guarded_and_ci_gated(self):
        text = Path(__file__).parents[1].joinpath(".github/workflows/build-and-push.yaml").read_text()
        jobs = dict(re.findall(r"^  ([a-z-]+):\n(.*?)(?=^  [a-z-]+:\n|\Z)", text, re.M | re.S))
        stable = jobs["stable-release"]
        stable_condition = next(line for line in stable.splitlines() if line.strip().startswith("if:"))
        self.assertIn("github.repository == 'stellwerk-labs/platform-orchestrator-runner'", stable_condition)
        self.assertIn("github.event_name == 'push'", stable_condition)
        self.assertIn("startsWith(github.ref, 'refs/tags/v')", stable_condition)
        self.assertIn("!contains(github.ref_name, '-rc.')", stable_condition)
        for gate in ("release-preflight", "test-unit", "test-integration", "helm-validate"):
            self.assertIn("- " + gate, stable)
        for gate in ("test-unit", "test-integration", "helm-validate"):
            self.assertIn("inputs.candidate_sha || github.ref", jobs[gate])
            self.assertIn("needs: release-preflight", jobs[gate])
        for required in ("ref: ${{ github.ref }}", "--stable",
                         "--check-image-absent \"$GITHUB_REPOSITORY\"",
                         "STABLE_SHA: ${{ github.sha }}",
                         "group: release-${{ github.repository }}", "cancel-in-progress: false",
                         "gh release create \"$STABLE_TAG\" --verify-tag --draft",
                         "gh release edit \"$STABLE_TAG\" --draft=false",
                         "--notes-file \"docs/releases/$STABLE_TAG.md\""):
            self.assertIn(required, stable)
        self.assertNotIn("environment: public-release-candidate", stable)
        self.assertNotIn("--prerelease", stable)

        image_step = next(step for step in stable.split("\n      - ")
                          if "uses: docker/build-push-action@" in step)
        for required in ("\n          context: .\n", "\n          sbom: true\n",
                         "\n          provenance: mode=max\n",
                         "org.opencontainers.image.version=${{ github.ref_name }}",
                         "org.opencontainers.image.revision=${{ github.sha }}"):
            self.assertIn(required, image_step)
        self.assertIn("steps.image.outputs.digest", stable)
        self.assertIn("docker buildx imagetools inspect", stable)
        self.assertLess(stable.index("gh release create"), stable.index("docker/build-push-action@"))
        self.assertLess(stable.index("docker/build-push-action@"), stable.index("docker buildx imagetools inspect"))
        self.assertLess(stable.index("docker buildx imagetools inspect"), stable.index("gh release edit"))

    def test_preflight_checks_both_release_types_before_expensive_gates(self):
        text = Path(__file__).parents[1].joinpath(".github/workflows/build-and-push.yaml").read_text()
        jobs = dict(re.findall(r"^  ([a-z-]+):\n(.*?)(?=^  [a-z-]+:\n|\Z)", text, re.M | re.S))
        preflight = jobs["release-preflight"]
        self.assertIn("ref: ${{ inputs.candidate_sha || github.ref }}", preflight)
        self.assertIn("if: github.event_name == 'workflow_dispatch'", preflight)
        self.assertIn("if: github.event_name == 'push'", preflight)
        self.assertIn("STABLE_SHA: ${{ github.sha }}", preflight)
        self.assertEqual(2, preflight.count("--check-image-absent \"$GITHUB_REPOSITORY\""))
        self.assertIn("--stable", preflight)
        for gate in ("test-unit", "test-integration", "helm-validate"):
            self.assertIn("needs: release-preflight", jobs[gate])

    def test_release_trigger_ownership_avoids_duplicate_gate_runs(self):
        workflows = Path(__file__).parents[1] / ".github/workflows"
        ci_trigger = (workflows / "ci.yaml").read_text().split("\nenv:", 1)[0]
        self.assertIn('    branches-ignore:\n      - "release/module-management-rc.*"', ci_trigger)
        self.assertIn('    tags-ignore:\n      - "v*-rc.*"', ci_trigger)
        self.assertIn('      - "v*.*.*"', ci_trigger)
        ordinary_ci = (workflows / "ci.yaml").read_text()
        self.assertIn("run: python3 scripts/candidate-release_test.py", ordinary_ci)
        release_trigger = (workflows / "build-and-push.yaml").read_text().split("\npermissions:", 1)[0]
        self.assertIn("  workflow_dispatch:\n", release_trigger)
        self.assertIn('    tags:\n      - "v*.*.*"\n      - "!v*-rc.*"', release_trigger)

    def test_integration_final_image_requires_actual_release_context(self):
        root = Path(__file__).parents[1]
        for workflow, expected in (("ci.yaml", "v3.3.1"),
                                   ("build-and-push.yaml", "${{ inputs.candidate_tag || github.ref_name }}")):
            text = (root / ".github/workflows" / workflow).read_text()
            jobs = dict(re.findall(r"^  ([a-z-]+):\n(.*?)(?=^  [a-z-]+:\n|\Z)", text, re.M | re.S))
            if workflow == "ci.yaml":
                self.assertIn('version="$(scripts/test-release-version.sh)"', jobs["test-unit"])
                self.assertIn('--build-arg RELEASE_VERSION="$version"', jobs["test-unit"])
            integration = jobs["test-integration"]
            if workflow == "ci.yaml":
                self.assertIn('version="$(scripts/test-release-version.sh)"', integration)
            else:
                self.assertIn("RELEASE_VERSION: " + expected, integration)
            self.assertLess(integration.index("uses: docker/setup-buildx-action@v4"),
                            integration.index("reproducible-containers/buildkit-cache-dance@"))
        environment = dict(os.environ)
        environment.pop("RELEASE_VERSION", None)
        command = ["make", "--no-print-directory", "-n", "-C", "integration-tests"]
        for version in ("v3.3.1-rc.1", "v3.3.1"):
            result = subprocess.run(command + ["build-platform-orchestrator-runner"], cwd=root,
                                    env=dict(environment, RELEASE_VERSION=version),
                                    capture_output=True, text=True, timeout=10)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertIn('--load --no-cache-filter security --build-arg RELEASE_VERSION="' + version + '"', result.stdout)
        missing = subprocess.run(command + ["build-platform-orchestrator-runner"], cwd=root,
                                 env=environment, capture_output=True, text=True, timeout=10)
        self.assertNotEqual(missing.returncode, 0)
        self.assertIn("RELEASE_VERSION is required to build the final Runner image", missing.stderr)
        self.assertNotIn("docker build", missing.stdout)
        cleanup = subprocess.run(command + ["clean"], cwd=root, env=environment,
                                 capture_output=True, text=True, timeout=10)
        self.assertEqual(cleanup.returncode, 0, cleanup.stderr)


if __name__ == "__main__":
    unittest.main()
