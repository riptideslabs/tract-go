// Package tract runs ONNX and NNEF neural networks in-process with Sonos'
// tract (https://github.com/sonos/tract), a self-contained CPU inference
// engine written in Rust.
//
// The tract C API is linked statically from the prebuilt libraries this
// module ships for linux/amd64, linux/arm64, darwin/arm64 and windows/amd64
// (built for MinGW, which cgo uses there), so a program using it needs no
// shared library at run time and no Rust toolchain to build.
// Other platforms, and builds with cgo disabled, compile against a stub whose
// every call returns [ErrUnsupported].
//
// A model goes through the same stages as in tract's other APIs:
//
//	onnx, _ := tract.NewOnnx()
//	defer onnx.Close()
//	im, _ := onnx.Load("model.onnx")            // *InferenceModel
//	_ = im.SetInputFactSpec(0, "1,S,i64")       // optional: types and shapes
//	m, _ := im.IntoModel()                      // *Model (consumes im)
//	r, _ := m.IntoRunnable()                    // *Runnable (consumes m)
//	defer r.Close()
//	out, _ := r.Run(input)                      // []*Tensor
//
// Every object holds memory owned by tract: Close it when done. A finalizer
// releases objects that are dropped without Close, but at an unpredictable
// time. Methods whose name starts with Into, and [Runtime.Prepare], consume
// their receiver or argument whether they succeed or not.
//
// A [Runnable] may be run from several goroutines at once: every Run uses a
// state of its own. Other objects must not be used concurrently with their
// Close.
//
// A Rust panic inside tract aborts the process: the C API does not turn
// panics into errors.
package tract
