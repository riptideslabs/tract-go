#!/usr/bin/env bash
# Points build.env at a tract release tag, by the commit it names, and
# regenerates tract.h from it.
#
#   scripts/update-tract.sh v0.23.12
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tag=$1
remote=https://github.com/sonos/tract.git
commit=$(git ls-remote "$remote" "refs/tags/$tag^{}" | cut -f1)
[ -n "$commit" ] || commit=$(git ls-remote "$remote" "refs/tags/$tag" | cut -f1)
if [ -z "$commit" ]; then
	echo "sonos/tract has no tag $tag" >&2
	exit 1
fi
sed -i.bak -e "s|^TRACT_TAG=.*|TRACT_TAG=$tag|" -e "s|^TRACT_COMMIT=.*|TRACT_COMMIT=$commit|" "$root/build.env"
rm "$root/build.env.bak"
"$root/scripts/gen-header.sh"
echo "build.env: tract $tag ($commit)" >&2
