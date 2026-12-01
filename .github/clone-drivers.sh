#!/usr/bin/env bash
# Clones the ormy-go driver repos next to this checkout, where tests/go.mod expects them.
# Uses the branch named in $DRIVER_BRANCH when the driver has it, otherwise the default branch.
# A driver folder that already exists is kept: in driver CI it is the driver under test.
set -euo pipefail

for driver in mysql postgres sqlite sqlserver; do
  if [ -d "../$driver" ]; then
    echo "$driver: keeping existing checkout"
    continue
  fi
  url="https://github.com/ormy-go/$driver.git"
  if [ -n "${DRIVER_BRANCH:-}" ] && git ls-remote --exit-code --heads "$url" "$DRIVER_BRANCH" >/dev/null 2>&1; then
    git clone --quiet --depth 1 --branch "$DRIVER_BRANCH" "$url" "../$driver"
  else
    git clone --quiet --depth 1 "$url" "../$driver"
  fi
  echo "$driver: $(git -C "../$driver" rev-parse --abbrev-ref HEAD)"
done
