#!/usr/bin/env bash
# Downloads the prebuilt libtract.a for this host from a GitHub release into
# lib/<platform>/, checked against the release's SHA256SUMS, so the binding
# can be worked on from main without a Rust toolchain.
#
#   scripts/fetch-libs.sh v0.1.0
#
# The release must have been built from the tract pinned in build.env.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
version=$1
case "$(uname -s)/$(uname -m)" in
Linux/x86_64) plat=linux_amd64 ;;
Linux/aarch64 | Linux/arm64) plat=linux_arm64 ;;
Darwin/arm64) plat=darwin_arm64 ;;
MINGW64*/x86_64 | MSYS*/x86_64) plat=windows_amd64 ;;
*)
	echo "no prebuilt library for $(uname -s)/$(uname -m)" >&2
	exit 1
	;;
esac

base=https://github.com/riptideslabs/tract-go/releases/download/$version
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL -o "$tmp/SHA256SUMS" "$base/SHA256SUMS"
curl -fsSL -o "$tmp/libtract_$plat.a" "$base/libtract_$plat.a"
(cd "$tmp" && grep " libtract_$plat.a\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi)
mkdir -p "$root/lib/$plat"
mv "$tmp/libtract_$plat.a" "$root/lib/$plat/libtract.a"
echo "lib/$plat/libtract.a from $version" >&2
