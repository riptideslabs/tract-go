//go:build cgo

package tract

// The libraries after libtract.a are what rustc reports as its
// native-static-libs for this target; scripts/build-lib.sh checks them.

// #cgo LDFLAGS: ${SRCDIR}/lib/linux_amd64/libtract.a -lgcc_s -lutil -lrt -lpthread -lm -ldl -lc
import "C"

// Keeps lib/linux_amd64, and its libtract.a, in go mod vendor.
import _ "go.riptides.io/tract/lib/linux_amd64"
