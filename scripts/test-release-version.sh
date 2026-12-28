#!/bin/sh
# Branch qualification uses the version whose runtime and Agent Chart are tested together.
set -eu
chart=charts/platform-orchestrator-kubernetes-agent-runner/Chart.yaml
version=$(sed -n 's/^appVersion: *"\{0,1\}\([^" ]*\)"\{0,1\} *$/\1/p' "$chart")
printf '%s\n' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[1-9][0-9]*)?$'
test -f "docs/releases/${version%%-rc.*}.md"
printf '%s\n' "$version"
