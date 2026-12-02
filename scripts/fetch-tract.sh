#!/usr/bin/env bash
# Prints the path of a checkout of the tract commit pinned in build.env:
# TRACT_SRC if set (it must be at that commit), else .build/tract, fetched once
# and moved along when the pin changes.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/build.env"
src=${TRACT_SRC:-$root/.build/tract}
if [ ! -d "$src/.git" ]; then
	git init -q "$src"
	git -C "$src" fetch -q --depth 1 https://github.com/sonos/tract.git "$TRACT_COMMIT"
	git -C "$src" checkout -q FETCH_HEAD
fi
if [ "$(git -C "$src" rev-parse HEAD)" != "$TRACT_COMMIT" ] && [ -z "${TRACT_SRC:-}" ]; then
	git -C "$src" fetch -q --depth 1 https://github.com/sonos/tract.git "$TRACT_COMMIT"
	git -C "$src" checkout -q FETCH_HEAD
fi
if [ "$(git -C "$src" rev-parse HEAD)" != "$TRACT_COMMIT" ]; then
	echo "$src is not at $TRACT_COMMIT" >&2
	exit 1
fi
echo "$src"
