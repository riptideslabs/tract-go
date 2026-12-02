# Releasing

Run the **Release** workflow from `main` with the version to tag, e.g.
`v0.1.0`. It:

1. builds `libtract.a` on each platform from the inputs `build.env` pins, with
   no build cache, and attests each library's build provenance;
2. commits the three libraries and `lib/THIRD-PARTY-NOTICES.txt` on top of
   `main`, in a commit no branch points to;
3. tests that exact commit on each platform with Go alone, and builds a
   consumer module that gets it through a local `GOPROXY` the way `go get`
   will, plain and vendored (`scripts/check-module.sh`);
4. tags the commit and creates the GitHub release, with the libraries,
   `SHA256SUMS` and the notices as assets, and notes from
   `scripts/release-notes.sh`.

A tag is final: once the Go module proxy has served a version, it serves that
content forever, so a broken release is fixed with a new version, never by
moving a tag. If the run fails after tagging, re-run its failed jobs: the
publish job leaves an existing tag on the release commit, and an existing
GitHub release, as they are.

## Versions

A release is `v0.Y.N`, where `0.Y` is the tract line `build.env` pins: tract
0.23.x ships as `v0.23.N`, tract 0.24.x as `v0.24.N`. The patch number is this
module's own, for a tract patch release and a binding fix alike; the release
notes name the exact tract version. A new tract minor version starts a new line
at `v0.Y.0`, and the binding's breaking changes wait for one. The Release
workflow refuses a version off the pinned line. (`v0.1.0` predates this.)

## Updating tract

The **New tract release** workflow checks every Monday, or when run by hand.
When sonos/tract has a release newer than `build.env` pins, it pushes a branch
that moves the pin (`scripts/update-tract.sh`) and regenerates `tract.h`, runs
CI on it, and opens a pull request for it (or, where the repository does not
let Actions open pull requests, an issue linking to one). Before merging:

1. If `tract.h` changed, wrap the new functions worth exposing, and fix the
   binding for any function that changed or went away.
2. If CI fails because tract needs a newer Rust, bump `RUST_TOOLCHAIN`; if it
   fails because rustc asks for different native libraries, `build-lib.sh`
   names the `link_*.go` to update.

Then run the Release workflow with the version the pull request names: the
next `v0.Y.N` on the same tract line, or `v0.Y.0` for a new one.

To move to a tract tag by hand, run `scripts/update-tract.sh <tag>` (it needs
cbindgen at the pinned version) and open the pull request yourself.
