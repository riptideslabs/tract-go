//go:build cgo

package tract

// The libraries after libtract.a are what rustc reports as its
// native-static-libs for this target; scripts/build-lib.sh checks them.

// #cgo LDFLAGS: ${SRCDIR}/lib/windows_amd64/libtract.a -lkernel32 -lntdll -luserenv -lws2_32 -ldbghelp -lsynchronization
import "C"

// Keeps lib/windows_amd64, and its libtract.a, in go mod vendor.
import _ "go.riptides.io/tract/lib/windows_amd64"
