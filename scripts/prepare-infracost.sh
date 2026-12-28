#!/bin/sh
set -eu
source_dir="${1:?source directory required}"
test ! -e "$source_dir"
archive="$(mktemp)"
trap 'rm -f "$archive"' EXIT HUP INT TERM
curl --proto '=https' --tlsv1.2 --connect-timeout 15 --max-time 120 -fsSL \
 https://codeload.github.com/infracost/infracost/tar.gz/05ef09940a2ac78df0893ff9a72cc927f01f6dd0 -o "$archive"
printf '%s  %s\n' f147974a80f588d55d11026adb541d4c4aa96fdc39a7cfe56879dbdad3d0eefe "$archive" | sha256sum -c -
mkdir "$source_dir"
tar -xzf "$archive" --strip-components=1 -C "$source_dir"
