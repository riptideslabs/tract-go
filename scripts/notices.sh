#!/usr/bin/env bash
# Writes lib/THIRD-PARTY-NOTICES.txt for the crates libtract.a bundles.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/build.env"
src=$("$root/scripts/fetch-tract.sh")
have=$(cargo about --version | awk '{print $2}')
if [ "$have" != "$CARGO_ABOUT_VERSION" ]; then
	echo "cargo-about $have, build.env pins $CARGO_ABOUT_VERSION" >&2
	exit 1
fi
cargo about generate --manifest-path "$src/api/ffi/Cargo.toml" --no-default-features \
	-c "$root/about.toml" -o "$root/lib/THIRD-PARTY-NOTICES.txt" "$root/about.hbs"
