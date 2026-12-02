# tract-go

[![Go Reference](https://pkg.go.dev/badge/go.riptides.io/tract.svg)](https://pkg.go.dev/go.riptides.io/tract)
[![CI](https://github.com/riptideslabs/tract-go/actions/workflows/ci.yml/badge.svg)](https://github.com/riptideslabs/tract-go/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/riptideslabs/tract-go)](https://github.com/riptideslabs/tract-go/releases/latest)

Go bindings for [tract](https://github.com/sonos/tract), Sonos' self-contained
neural network inference engine: run ONNX and NNEF models in-process, on the
CPU, from Go.

```
go get go.riptides.io/tract
```

The module ships tract's C API as prebuilt static libraries, so programs link it
in: no shared library to install or load at run time, and no Rust toolchain to
build. That also means a binary signed with Apple's hardened runtime has no
third-party library for library validation to reject.

| Platform      | Library                         |
|---------------|---------------------------------|
| linux/amd64   | `lib/linux_amd64/libtract.a`    |
| linux/arm64   | `lib/linux_arm64/libtract.a`    |
| darwin/arm64  | `lib/darwin_arm64/libtract.a`   |
| windows/amd64 | `lib/windows_amd64/libtract.a`  |

Building needs cgo and a C toolchain: on macOS the Xcode command line tools, on
Windows a MinGW-w64 gcc on the `PATH` (from MSYS2 or llvm-mingw, as for any cgo
package there; the Windows library is built for Rust's GNU target to link with
it).
On other platforms, or with `CGO_ENABLED=0`, the package compiles against a stub
whose every call returns `tract.ErrUnsupported`, so code using it still builds
everywhere.

## Use

```go
onnx, err := tract.NewOnnx()
if err != nil {
	return err
}
defer onnx.Close()

im, err := onnx.Load("model.onnx")
if err != nil {
	return err
}
// Optional: pin input types and shapes; letters are symbolic dimensions.
if err := im.SetInputFactSpec(0, "1,S,i64"); err != nil {
	return err
}
m, err := im.IntoModel() // consumes im
if err != nil {
	return err
}
r, err := m.IntoRunnable() // consumes m
if err != nil {
	return err
}
defer r.Close()

ids, err := tract.NewTensor([]int{1, 4}, []int64{101, 2023, 2003, 102})
if err != nil {
	return err
}
defer ids.Close()
out, err := r.Run(ids)
if err != nil {
	return err
}
defer out[0].Close()
logits, err := tract.TensorData[float32](out[0])
```

- Every object holds memory owned by tract: `Close` it. A dropped object is
  released by a cleanup eventually, but at no predictable time.
- `IntoModel`, `IntoRunnable` and `Runtime.Prepare` consume their model, even
  when they fail.
- `Runnable.Run` is safe for concurrent use: each run gets a state of its own.
  Nothing else may be used concurrently with its `Close`.
- Tensors copy their data in and out; `NewTensorFromBytes` takes raw data for
  types without a Go equivalent, such as `tract.F16`.
- tract's C API does not catch Rust panics: one aborts the process.

The API follows tract's C API (`tract.h`); see the package
documentation for the rest.

## Versions

A release is numbered after the tract line it carries: `v0.23.N` links tract
0.23.x, `v0.24.N` tract 0.24.x, and the patch number is this module's own.
`build.env` pins the exact tract commit, the Rust toolchain and the cbindgen
that generates `tract.h`; a release names its tract version in its notes, and
`tract.Version()` reports it at run time. See [RELEASING.md](RELEASING.md).

The library adds about 17 MB to a stripped binary. `go get` downloads every
platform's library in one module zip: they are 26 MB (darwin/arm64)
and 46 MB (linux/arm64) uncompressed, and the zip with those two is 20 MB.

## Building the libraries

The prebuilt libraries live only in release commits; `main` does not carry
them. To work on the binding from `main`, either fetch a release's library for
your host:

```
scripts/fetch-libs.sh v0.1.0
```

or build it, which takes rustup and a few minutes:

```
rustup toolchain install "$(sed -n 's/^RUST_TOOLCHAIN=//p' build.env)" -c llvm-tools
scripts/build-lib.sh
go test -race ./...
```

`scripts/build-lib.sh --header` also regenerates `tract.h` (needs
`cargo install cbindgen` at the pinned version). See [RELEASING.md](RELEASING.md)
for how a version is cut.

## License

The Go code is licensed under either of [Apache License 2.0](LICENSE-APACHE) or
[MIT](LICENSE-MIT), at your option, as tract itself is. The prebuilt libraries
contain tract and the Rust crates it depends on, all under permissive licenses;
each release lists them in `lib/THIRD-PARTY-NOTICES.txt`.
