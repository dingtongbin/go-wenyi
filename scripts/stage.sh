#!/usr/bin/env sh
# SPDX-License-Identifier: Apache-2.0
# Stages the wenyi shared library and its sibling runtime libraries into
# <repo>/bin (ignored by git). Usage: scripts/stage.sh [source-dir]
set -eu
repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
src=${1:-${WENYI_ROOT:+$WENYI_ROOT/build/shared}}
if [ -z "${src:-}" ]; then
  src="$repo_root/../wenyi/build/shared"
fi
if [ ! -d "$src" ]; then
  echo "native library directory not found: $src" >&2
  exit 1
fi
mkdir -p "$repo_root/bin"
for name in libwenyi.so libwenyi.dylib libwenyi.dll SDL3.so SDL3.dylib SDL3.dll libfreetype-6.dll libharfbuzz-0.dll; do
  if [ -f "$src/$name" ]; then
    cp -f "$src/$name" "$repo_root/bin/$name"
    echo "staged $name -> $repo_root/bin"
  fi
done
if [ ! -f "$repo_root/bin/libwenyi.so" ] && [ ! -f "$repo_root/bin/libwenyi.dylib" ] && [ ! -f "$repo_root/bin/libwenyi.dll" ]; then
  echo "libwenyi shared library was not found in $src" >&2
  exit 1
fi
