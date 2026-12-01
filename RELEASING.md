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

## Updating tract

1. Set `TRACT_TAG` and `TRACT_COMMIT` in `build.env` (the commit the tag points
   to), and `RUST_TOOLCHAIN` if tract needs a newer Rust.
2. `scripts/build-lib.sh --header` regenerates `tract.h`. Wrap any new
   functions the binding should expose; if rustc asks for different native
   libraries, the script says so: update the matching `link_*.go`.
3. Update the version `TestVersion` expects, open a pull request, and release a
   new minor version once CI passes.
