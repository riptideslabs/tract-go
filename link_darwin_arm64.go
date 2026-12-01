//go:build cgo

package tract

// The libraries after libtract.a are what rustc reports as its
// native-static-libs for this target, less -lSystem, which Go links anyway;
// scripts/build-lib.sh checks them.

// #cgo LDFLAGS: ${SRCDIR}/lib/darwin_arm64/libtract.a -liconv -lc -lm
import "C"

// Keeps lib/darwin_arm64, and its libtract.a, in go mod vendor.
import _ "go.riptides.io/tract/lib/darwin_arm64"
