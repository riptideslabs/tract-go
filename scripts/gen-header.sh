#!/usr/bin/env bash
# Regenerates tract.h from the tract commit build.env pins, with the pinned
# cbindgen.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/build.env"
src=$("$root/scripts/fetch-tract.sh")
have=$(cbindgen --version | awk '{print $2}')
if [ "$have" != "$CBINDGEN_VERSION" ]; then
	echo "cbindgen $have, build.env pins $CBINDGEN_VERSION" >&2
	exit 1
fi
# cbindgen runs cargo metadata; tract's rust-toolchain.toml would pick stable.
export RUSTUP_TOOLCHAIN=$RUST_TOOLCHAIN
(cd "$src/api/ffi" && cbindgen -q -l c -o "$root/tract.h")
