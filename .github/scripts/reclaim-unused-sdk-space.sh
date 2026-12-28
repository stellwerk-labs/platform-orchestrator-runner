#!/usr/bin/env bash
set -euo pipefail

# BuildKit and Go both use this GitHub-hosted worker's disk.
test "$RUNNER_ENVIRONMENT" = github-hosted
df -h "$RUNNER_TEMP"
sudo python3 - <<'PYTHON'
import os
import shutil

for sdk in ('/usr/local/lib/android/sdk', '/usr/share/dotnet', '/opt/ghc'):
    if os.path.isdir(sdk) and not os.path.islink(sdk):
        print(f'Remove unused SDK at {sdk}', flush=True)
        shutil.rmtree(sdk)
PYTHON
df -h "$RUNNER_TEMP"
