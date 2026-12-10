#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

chart=charts/platform-orchestrator-kubernetes-agent-runner
# Parent of the native chart feature. CI fetches the history containing it.
parent=d583b84c8a47d6778729178ec6ef6578506d1bc3
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
baseline="$scratch/$chart"
if [ -n "${NATIVE_CHART_BASELINE:-}" ]; then
    mkdir -p "$(dirname "$baseline")"
    cp -R "$NATIVE_CHART_BASELINE" "$baseline"
else
    git archive -o "$scratch/parent.tar" "$parent" "$chart"
    tar -xf "$scratch/parent.tar" -C "$scratch"
    helm dependency build "$baseline"
fi

# Keep the full resource comparison, including the airgap Job name derived
# from the version and image. Only the two release metadata fields follow HEAD.
awk -F: '
    FILENAME == ARGV[1] {
        if ($1 == "version" || $1 == "appVersion") {
            metadata[$1] = $0
            candidate[$1]++
        }
        next
    }
    $1 in metadata {
        print metadata[$1]
        frozen[$1]++
        next
    }
    { print }
    END {
        for (field in candidate) {
            if (candidate[field] != 1 || frozen[field] != 1) exit 1
        }
        if (length(metadata) != 2) exit 1
    }
' "$chart/Chart.yaml" "$baseline/Chart.yaml" > "$scratch/Chart.yaml" || {
    echo 'Expected one version and appVersion in each chart' >&2
    exit 1
}
mv "$scratch/Chart.yaml" "$baseline/Chart.yaml"

NATIVE_CHART_BASELINE="$baseline" GOWORK=off go test -tags=chartintegration ./internal/chartpackaging -count=1 -timeout=180s
