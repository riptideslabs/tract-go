#!/usr/bin/env bash
# Builds lib/<goos>_<goarch>/libtract.a for this host from the tract commit
# pinned in build.env. CI and the release run it on each platform.
#
#   scripts/build-lib.sh            build for the host
#   PLAT=windows_amd64 scripts/build-lib.sh   cross-build
#   scripts/build-lib.sh --header   also regenerate tract.h (needs cbindgen)
#
# TRACT_SRC points at an existing checkout of the pinned commit to reuse its
# build cache; otherwise it is fetched into .build/tract.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/build.env"
export MACOSX_DEPLOYMENT_TARGET

# PLAT cross-builds another platform's library, given its C cross-compiler
# (x86_64-w64-mingw32-gcc for windows_amd64); by default, the host's.
plat=${PLAT:-}
if [ -z "$plat" ]; then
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
fi
case $plat in
linux_amd64) target=x86_64-unknown-linux-gnu ;;
linux_arm64) target=aarch64-unknown-linux-gnu ;;
darwin_arm64) target=aarch64-apple-darwin ;;
# cgo links with MinGW gcc on Windows, hence Rust's GNU target, not MSVC.
windows_amd64) target=x86_64-pc-windows-gnu ;;
*)
	echo "no prebuilt library for $plat" >&2
	exit 1
	;;
esac

src=$("$root/scripts/fetch-tract.sh")

cargo=(cargo)
rustc=(rustc)
if command -v rustup >/dev/null; then
	cargo=(rustup run "$RUST_TOOLCHAIN" cargo)
	rustc=(rustup run "$RUST_TOOLCHAIN" rustc)
fi
have=$("${rustc[@]}" --version | awk '{print $2}')
if [ "$have" != "$RUST_TOOLCHAIN" ]; then
	echo "warning: rustc $have, the release builds with $RUST_TOOLCHAIN" >&2
fi

# rustc prints the native libraries only when it links, so make it link.
# Warnings are off: they are tract's own (unused workspace dependencies in its
# Cargo.toml), nothing this build can act on. Errors still fail it. That
# setting leaves build scripts' warnings, so the one tract-linalg prints on
# arm64 Linux is dropped from the output: its first fp16 assembler probe
# fails there and the next one, with an .arch pragma, is taken.
touch "$src/api/ffi/src/lib.rs"
log=$(mktemp)
trap 'rm -f "$log"' EXIT
(
	cd "$src"
	"${cargo[@]}" rustc --locked -p tract-ffi --release --no-default-features \
		--target "$target" --crate-type staticlib \
		--config 'profile.release.lto=true' \
		--config 'profile.release.codegen-units=1' \
		--config 'profile.release.panic="abort"' \
		--config 'profile.release.strip="debuginfo"' \
		--config 'build.warnings="allow"' \
		-- --print native-static-libs
) 2>&1 | tee "$log" | { grep -v -E '^warning: tract-linalg@[^:]+: arm64/arm64fp16/dummy_fmla_no_pragma\.S' || true; } >&2

native=$(sed -n 's/.*native-static-libs: //p' "$log" | tail -n 1 | sed 's/ -lSystem / /')
linked=$(sed -n "s|^// #cgo LDFLAGS: .*libtract.a ||p" "$root/link_$plat.go")
if [ "$native" != "$linked" ]; then
	echo "link_$plat.go links '$linked', rustc asks for '$native'" >&2
	exit 1
fi

# The Rust standard library's objects carry LLVM bitcode, which cmd/go
# refuses in a module's #cgo LDFLAGS inputs. Linking never needs it.
# rust-objcopy comes with rustup's llvm-tools component.
objcopy="$("${rustc[@]}" --print sysroot)/lib/rustlib/$("${rustc[@]}" -vV | sed -n 's/^host: //p')/bin/rust-objcopy"
[ -x "$objcopy" ] || objcopy=$objcopy.exe
mkdir -p "$root/lib/$plat"
out="$root/lib/$plat/libtract.a"
case $plat in
darwin_*) sections=(__LLVM,__bitcode __LLVM,__cmdline) ;;
*) sections=(.llvmbc .llvmcmd) ;;
esac
"$objcopy" "${sections[@]/#/--remove-section=}" "$src/target/$target/release/libtract.a" "$out"
echo "lib/$plat/libtract.a ($(wc -c <"$out" | tr -d ' ') bytes)" >&2

if [ "${1:-}" = --header ]; then
	have=$(cbindgen --version | awk '{print $2}')
	if [ "$have" != "$CBINDGEN_VERSION" ]; then
		echo "cbindgen $have, build.env pins $CBINDGEN_VERSION" >&2
		exit 1
	fi
	(cd "$src/api/ffi" && cbindgen -q -l c -o "$root/tract.h")
fi
