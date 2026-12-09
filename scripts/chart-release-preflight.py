#!/usr/bin/env python3
"""Check the agent chart destination before pushing a package."""
import argparse
import importlib.util
from pathlib import Path
import re

spec = importlib.util.spec_from_file_location("candidate", Path(__file__).with_name("candidate-release.py"))
candidate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(candidate)

CHART_NAME = "platform-orchestrator-kubernetes-agent-runner"
CHART_REPOSITORY = f"stellwerk-labs/charts/{CHART_NAME}"
CHART_VERSION = re.compile(
    r"(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)"
    r"(?:-[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*)?(?:\+[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*)?"
)


def chart_destination(name, version, tag):
    if name != CHART_NAME:
        raise ValueError(f"packaged chart must be named {CHART_NAME}")
    if not CHART_VERSION.fullmatch(version):
        raise ValueError("chart version must be SemVer")
    if tag is not None and tag != f"chart-v{version}":
        raise ValueError("chart tag and packaged version differ")
    # Helm maps the SemVer build-metadata separator to an OCI tag character.
    return version.replace("+", "_")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("name")
    parser.add_argument("version")
    parser.add_argument("--tag")
    args = parser.parse_args()
    destination = chart_destination(args.name, args.version, args.tag)
    if args.tag is not None:
        candidate.validate_release_notes(args.tag, "chart")
        candidate.assert_release_unreserved(args.tag)
    candidate.assert_image_absent(CHART_REPOSITORY, destination)
    print(f"Verified agent chart destinations are unused for {args.version}.")


if __name__ == "__main__":
    main()
