#!/usr/bin/env bash
# Writes the Markdown release notes for VERSION to stdout, from build.env and
# the release assets in DIR (libtract_<platform>.a and SHA256SUMS). With REPO
# set (owner/name) and gh signed in, GitHub's list of changes since the
# previous release follows.
#
#   REPO=riptideslabs/tract-go scripts/release-notes.sh v0.1.0 assets
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/build.env"
version=$1
dir=$2

cat <<EOF
Built from [tract ${TRACT_TAG}](https://github.com/sonos/tract/releases/tag/${TRACT_TAG}) (\`${TRACT_COMMIT:0:12}\`) with Rust ${RUST_TOOLCHAIN}.

## Install

\`\`\`
go get go.riptides.io/tract@${version}
\`\`\`

The libraries below ship inside the module, so building needs cgo and a C
toolchain, not Rust. They are attached here too, for use without Go.

## Platforms

| Platform | Library | Size |
|---|---|---|
EOF

for f in "$dir"/libtract_*.a; do
	name=$(basename "$f")
	plat=${name#libtract_}
	plat=${plat%.a}
	size=$((($(wc -c <"$f") + 500000) / 1000000))
	echo "| ${plat/_//} | \`${name}\` | ${size} MB |"
done

cat <<'EOF'

## Verify

Each library has a build provenance attestation from this repository's
release workflow, and `SHA256SUMS` lists their digests:

```
gh attestation verify libtract_linux_amd64.a --owner riptideslabs
sha256sum --ignore-missing -c SHA256SUMS
```

`THIRD-PARTY-NOTICES.txt` lists the licenses of the Rust crates the libraries
contain.
EOF

if [ -n "${REPO:-}" ]; then
	# The release tags sit off main, so GitHub finds no base by itself: name the
	# latest release before this one, a prerelease only for a prerelease.
	pre=false
	case $version in *-*) pre=true ;; esac
	previous=$(gh release list -R "$REPO" --exclude-drafts --limit 50 --json tagName,isPrerelease \
		--jq "[.[] | select(.tagName != \"$version\") | select($pre or (.isPrerelease | not))][0].tagName // empty")
	base=()
	[ -z "$previous" ] || base=(-f previous_tag_name="$previous")
	if changes=$(gh api "repos/${REPO}/releases/generate-notes" -f tag_name="${version}" "${base[@]}" --jq .body 2>/dev/null); then
		printf '\n%s\n' "$changes"
	else
		echo "warning: no generated list of changes for ${version}" >&2
	fi
fi
