//go:build cgo && ((linux && (amd64 || arm64)) || (darwin && arm64) || (windows && amd64))

package tract

// #include "tract.h"
import "C"

import (
	"runtime"
	"unsafe"
)

// call runs f and turns a failure into an *Error. tract keeps its last error
// per OS thread, so the goroutine stays on one thread for the call and the
// error lookup.
func call(op string, f func() C.enum_TRACT_RESULT) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if f() == C.TRACT_RESULT_OK {
		return nil
	}
	msg := "unknown error"
	if m := C.tract_get_last_error(); m != nil {
		msg = C.GoString(m)
	}
	return &Error{Op: op, Msg: msg}
}

// takeString copies a string tract allocated and frees it.
func takeString(s *C.char) string {
	if s == nil {
		return ""
	}
	defer C.tract_free_cstring(s)
	return C.GoString(s)
}

func cVersion() string { return C.GoString(C.tract_version()) }

func cOnnxCreate() (unsafe.Pointer, error) {
	var o *C.struct_TractOnnx
	err := call("tract_onnx_create", func() C.enum_TRACT_RESULT { return C.tract_onnx_create(&o) })
	return unsafe.Pointer(o), err
}

func cOnnxDestroy(p unsafe.Pointer) {
	o := (*C.struct_TractOnnx)(p)
	C.tract_onnx_destroy(&o)
}

func cOnnxLoad(p unsafe.Pointer, path string) (unsafe.Pointer, error) {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var m *C.struct_TractInferenceModel
	err := call("tract_onnx_load", func() C.enum_TRACT_RESULT {
		return C.tract_onnx_load((*C.struct_TractOnnx)(p), cpath, &m)
	})
	return unsafe.Pointer(m), err
}

func cOnnxLoadBuffer(p unsafe.Pointer, data []byte) (unsafe.Pointer, error) {
	if len(data) == 0 {
		return nil, &Error{Op: "tract_onnx_load_buffer", Msg: "empty model"}
	}
	var m *C.struct_TractInferenceModel
	err := call("tract_onnx_load_buffer", func() C.enum_TRACT_RESULT {
		return C.tract_onnx_load_buffer((*C.struct_TractOnnx)(p), unsafe.Pointer(unsafe.SliceData(data)), C.uintptr_t(len(data)), &m)
	})
	return unsafe.Pointer(m), err
}

func cNnefCreate() (unsafe.Pointer, error) {
	var n *C.struct_TractNnef
	err := call("tract_nnef_create", func() C.enum_TRACT_RESULT { return C.tract_nnef_create(&n) })
	return unsafe.Pointer(n), err
}

func cNnefDestroy(p unsafe.Pointer) {
	n := (*C.struct_TractNnef)(p)
	C.tract_nnef_destroy(&n)
}

func cNnefLoad(p unsafe.Pointer, path string) (unsafe.Pointer, error) {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var m *C.struct_TractModel
	err := call("tract_nnef_load", func() C.enum_TRACT_RESULT {
		return C.tract_nnef_load((*C.struct_TractNnef)(p), cpath, &m)
	})
	return unsafe.Pointer(m), err
}

func cIMCount(p unsafe.Pointer, output bool) (int, error) {
	m := (*C.struct_TractInferenceModel)(p)
	var n C.uintptr_t
	if output {
		err := call("tract_inference_model_output_count", func() C.enum_TRACT_RESULT { return C.tract_inference_model_output_count(m, &n) })
		return int(n), err
	}
	err := call("tract_inference_model_input_count", func() C.enum_TRACT_RESULT { return C.tract_inference_model_input_count(m, &n) })
	return int(n), err
}

func cIMName(p unsafe.Pointer, i int, output bool) (string, error) {
	m := (*C.struct_TractInferenceModel)(p)
	var s *C.char
	if output {
		err := call("tract_inference_model_output_name", func() C.enum_TRACT_RESULT {
			return C.tract_inference_model_output_name(m, C.uintptr_t(i), (**C.int8_t)(unsafe.Pointer(&s)))
		})
		return takeString(s), err
	}
	err := call("tract_inference_model_input_name", func() C.enum_TRACT_RESULT {
		return C.tract_inference_model_input_name(m, C.uintptr_t(i), &s)
	})
	return takeString(s), err
}

func cIMFact(p unsafe.Pointer, i int, output bool) (unsafe.Pointer, error) {
	m := (*C.struct_TractInferenceModel)(p)
	var f *C.struct_TractInferenceFact
	if output {
		err := call("tract_inference_model_output_fact", func() C.enum_TRACT_RESULT {
			return C.tract_inference_model_output_fact(m, C.uintptr_t(i), &f)
		})
		return unsafe.Pointer(f), err
	}
	err := call("tract_inference_model_input_fact", func() C.enum_TRACT_RESULT {
		return C.tract_inference_model_input_fact(m, C.uintptr_t(i), &f)
	})
	return unsafe.Pointer(f), err
}

func cIMSetFact(p unsafe.Pointer, i int, fact unsafe.Pointer, output bool) error {
	m := (*C.struct_TractInferenceModel)(p)
	f := (*C.struct_TractInferenceFact)(fact)
	if output {
		return call("tract_inference_model_set_output_fact", func() C.enum_TRACT_RESULT {
			return C.tract_inference_model_set_output_fact(m, C.uintptr_t(i), f)
		})
	}
	return call("tract_inference_model_set_input_fact", func() C.enum_TRACT_RESULT {
		return C.tract_inference_model_set_input_fact(m, C.uintptr_t(i), f)
	})
}

func cIMAnalyse(p unsafe.Pointer) error {
	return call("tract_inference_model_analyse", func() C.enum_TRACT_RESULT {
		return C.tract_inference_model_analyse((*C.struct_TractInferenceModel)(p))
	})
}

// The Into calls take their model and null the pointer; one they reject
// before taking it is freed here, as the API promises to consume it.
func cIMIntoModel(p unsafe.Pointer) (unsafe.Pointer, error) {
	m := (*C.struct_TractInferenceModel)(p)
	var t *C.struct_TractModel
	err := call("tract_inference_model_into_model", func() C.enum_TRACT_RESULT { return C.tract_inference_model_into_model(&m, &t) })
	if m != nil {
		C.tract_inference_model_destroy(&m)
	}
	return unsafe.Pointer(t), err
}

func cIMDestroy(p unsafe.Pointer) {
	m := (*C.struct_TractInferenceModel)(p)
	C.tract_inference_model_destroy(&m)
}

func cInferenceFactParse(model unsafe.Pointer, spec string) (unsafe.Pointer, error) {
	cspec := C.CString(spec)
	defer C.free(unsafe.Pointer(cspec))
	var f *C.struct_TractInferenceFact
	err := call("tract_inference_fact_parse", func() C.enum_TRACT_RESULT {
		return C.tract_inference_fact_parse((*C.struct_TractInferenceModel)(model), cspec, &f)
	})
	return unsafe.Pointer(f), err
}

func cInferenceFactDump(p unsafe.Pointer) (string, error) {
	var s *C.char
	err := call("tract_inference_fact_dump", func() C.enum_TRACT_RESULT {
		return C.tract_inference_fact_dump((*C.struct_TractInferenceFact)(p), &s)
	})
	return takeString(s), err
}

func cInferenceFactDestroy(p unsafe.Pointer) {
	f := (*C.struct_TractInferenceFact)(p)
	C.tract_inference_fact_destroy(&f)
}

func cModelCount(p unsafe.Pointer, output bool) (int, error) {
	m := (*C.struct_TractModel)(p)
	var n C.uintptr_t
	if output {
		err := call("tract_model_output_count", func() C.enum_TRACT_RESULT { return C.tract_model_output_count(m, &n) })
		return int(n), err
	}
	err := call("tract_model_input_count", func() C.enum_TRACT_RESULT { return C.tract_model_input_count(m, &n) })
	return int(n), err
}

func cModelName(p unsafe.Pointer, i int, output bool) (string, error) {
	m := (*C.struct_TractModel)(p)
	var s *C.char
	if output {
		err := call("tract_model_output_name", func() C.enum_TRACT_RESULT { return C.tract_model_output_name(m, C.uintptr_t(i), &s) })
		return takeString(s), err
	}
	err := call("tract_model_input_name", func() C.enum_TRACT_RESULT { return C.tract_model_input_name(m, C.uintptr_t(i), &s) })
	return takeString(s), err
}

func cModelFact(p unsafe.Pointer, i int, output bool) (unsafe.Pointer, error) {
	m := (*C.struct_TractModel)(p)
	var f *C.struct_TractFact
	if output {
		err := call("tract_model_output_fact", func() C.enum_TRACT_RESULT { return C.tract_model_output_fact(m, C.uintptr_t(i), &f) })
		return unsafe.Pointer(f), err
	}
	err := call("tract_model_input_fact", func() C.enum_TRACT_RESULT { return C.tract_model_input_fact(m, C.uintptr_t(i), &f) })
	return unsafe.Pointer(f), err
}

func cModelTransform(p unsafe.Pointer, spec string) error {
	cspec := C.CString(spec)
	defer C.free(unsafe.Pointer(cspec))
	return call("tract_model_transform", func() C.enum_TRACT_RESULT {
		return C.tract_model_transform((*C.struct_TractModel)(p), (*C.int8_t)(unsafe.Pointer(cspec)))
	})
}

func cModelParseFact(p unsafe.Pointer, spec string) (unsafe.Pointer, error) {
	cspec := C.CString(spec)
	defer C.free(unsafe.Pointer(cspec))
	var f *C.struct_TractFact
	err := call("tract_model_parse_fact", func() C.enum_TRACT_RESULT {
		return C.tract_model_parse_fact((*C.struct_TractModel)(p), cspec, &f)
	})
	return unsafe.Pointer(f), err
}

func cModelIntoRunnable(p unsafe.Pointer) (unsafe.Pointer, error) {
	m := (*C.struct_TractModel)(p)
	var r *C.struct_TractRunnable
	err := call("tract_model_into_runnable", func() C.enum_TRACT_RESULT { return C.tract_model_into_runnable(&m, &r) })
	if m != nil {
		C.tract_model_destroy(&m)
	}
	return unsafe.Pointer(r), err
}

func cModelDestroy(p unsafe.Pointer) {
	m := (*C.struct_TractModel)(p)
	C.tract_model_destroy(&m)
}

func cRuntimeForName(name string) (unsafe.Pointer, error) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	var r *C.struct_TractRuntime
	err := call("tract_runtime_for_name", func() C.enum_TRACT_RESULT { return C.tract_runtime_for_name(cname, &r) })
	return unsafe.Pointer(r), err
}

func cRuntimeName(p unsafe.Pointer) (string, error) {
	var s *C.char
	err := call("tract_runtime_name", func() C.enum_TRACT_RESULT { return C.tract_runtime_name((*C.struct_TractRuntime)(p), &s) })
	return takeString(s), err
}

func cRuntimePrepare(p, model unsafe.Pointer) (unsafe.Pointer, error) {
	m := (*C.struct_TractModel)(model)
	var r *C.struct_TractRunnable
	err := call("tract_runtime_prepare", func() C.enum_TRACT_RESULT {
		return C.tract_runtime_prepare((*C.struct_TractRuntime)(p), &m, &r)
	})
	if m != nil {
		C.tract_model_destroy(&m)
	}
	return unsafe.Pointer(r), err
}

func cRuntimeRelease(p unsafe.Pointer) {
	r := (*C.struct_TractRuntime)(p)
	C.tract_runtime_release(&r)
}

func cRunnableCount(p unsafe.Pointer, output bool) (int, error) {
	r := (*C.struct_TractRunnable)(p)
	var n C.uintptr_t
	if output {
		err := call("tract_runnable_output_count", func() C.enum_TRACT_RESULT { return C.tract_runnable_output_count(r, &n) })
		return int(n), err
	}
	err := call("tract_runnable_input_count", func() C.enum_TRACT_RESULT { return C.tract_runnable_input_count(r, &n) })
	return int(n), err
}

func cRunnableFact(p unsafe.Pointer, i int, output bool) (unsafe.Pointer, error) {
	r := (*C.struct_TractRunnable)(p)
	var f *C.struct_TractFact
	if output {
		err := call("tract_runnable_output_fact", func() C.enum_TRACT_RESULT { return C.tract_runnable_output_fact(r, C.uintptr_t(i), &f) })
		return unsafe.Pointer(f), err
	}
	err := call("tract_runnable_input_fact", func() C.enum_TRACT_RESULT { return C.tract_runnable_input_fact(r, C.uintptr_t(i), &f) })
	return unsafe.Pointer(f), err
}

// runWith passes inputs to run, and returns the nOut tensors it writes.
func runWith(op string, inputs []unsafe.Pointer, nOut int, run func(ins, outs **C.struct_TractTensor) C.enum_TRACT_RESULT) ([]unsafe.Pointer, error) {
	// C-allocated arrays: the pointers they hold are C pointers, and tract only
	// reads the inputs and writes the outputs during the call.
	ins := (**C.struct_TractTensor)(C.calloc(C.size_t(max(len(inputs), 1)), C.size_t(unsafe.Sizeof(uintptr(0)))))
	defer C.free(unsafe.Pointer(ins))
	outs := (**C.struct_TractTensor)(C.calloc(C.size_t(max(nOut, 1)), C.size_t(unsafe.Sizeof(uintptr(0)))))
	defer C.free(unsafe.Pointer(outs))
	inSlice := unsafe.Slice(ins, max(len(inputs), 1))
	for i, p := range inputs {
		inSlice[i] = (*C.struct_TractTensor)(p)
	}
	if err := call(op, func() C.enum_TRACT_RESULT { return run(ins, outs) }); err != nil {
		return nil, err
	}
	res := make([]unsafe.Pointer, nOut)
	for i, p := range unsafe.Slice(outs, max(nOut, 1))[:nOut] {
		res[i] = unsafe.Pointer(p)
	}
	return res, nil
}

func cRunnableRun(p unsafe.Pointer, inputs []unsafe.Pointer, nOut int) ([]unsafe.Pointer, error) {
	return runWith("tract_runnable_run", inputs, nOut, func(ins, outs **C.struct_TractTensor) C.enum_TRACT_RESULT {
		return C.tract_runnable_run((*C.struct_TractRunnable)(p), ins, outs)
	})
}

func cRunnableSpawnState(p unsafe.Pointer) (unsafe.Pointer, error) {
	var s *C.struct_TractState
	err := call("tract_runnable_spawn_state", func() C.enum_TRACT_RESULT {
		return C.tract_runnable_spawn_state((*C.struct_TractRunnable)(p), &s)
	})
	return unsafe.Pointer(s), err
}

func cRunnableRelease(p unsafe.Pointer) {
	r := (*C.struct_TractRunnable)(p)
	C.tract_runnable_release(&r)
}

func cStateCount(p unsafe.Pointer, output bool) (int, error) {
	s := (*C.struct_TractState)(p)
	var n C.uintptr_t
	if output {
		err := call("tract_state_output_count", func() C.enum_TRACT_RESULT { return C.tract_state_output_count(s, &n) })
		return int(n), err
	}
	err := call("tract_state_input_count", func() C.enum_TRACT_RESULT { return C.tract_state_input_count(s, &n) })
	return int(n), err
}

func cStateRun(p unsafe.Pointer, inputs []unsafe.Pointer, nOut int) ([]unsafe.Pointer, error) {
	return runWith("tract_state_run", inputs, nOut, func(ins, outs **C.struct_TractTensor) C.enum_TRACT_RESULT {
		return C.tract_state_run((*C.struct_TractState)(p), ins, outs)
	})
}

func cStateDestroy(p unsafe.Pointer) {
	s := (*C.struct_TractState)(p)
	C.tract_state_destroy(&s)
}

// noData is a valid pointer for empty tensors and scalar shapes: tract builds
// slices from these pointers, which must not be null even when empty.
var noData [8]byte

func cTensorFromBytes(dt DatumType, shape []int, data unsafe.Pointer) (unsafe.Pointer, error) {
	cshape := (*C.uintptr_t)(C.calloc(C.size_t(max(len(shape), 1)), C.size_t(unsafe.Sizeof(C.uintptr_t(0)))))
	defer C.free(unsafe.Pointer(cshape))
	for i, d := range shape {
		unsafe.Slice(cshape, len(shape))[i] = C.uintptr_t(d)
	}
	if data == nil {
		data = unsafe.Pointer(&noData[0])
	}
	var t *C.struct_TractTensor
	err := call("tract_tensor_from_bytes", func() C.enum_TRACT_RESULT {
		return C.tract_tensor_from_bytes(C.DatumType(dt), C.uintptr_t(len(shape)), cshape, data, &t)
	})
	return unsafe.Pointer(t), err
}

func cTensorAsBytes(p unsafe.Pointer, withData bool) (DatumType, []int, []byte, error) {
	var (
		dt    C.DatumType
		rank  C.uintptr_t
		shape *C.uintptr_t
		data  unsafe.Pointer
	)
	err := call("tract_tensor_as_bytes", func() C.enum_TRACT_RESULT {
		return C.tract_tensor_as_bytes((*C.struct_TractTensor)(p), &dt, &rank, &shape, &data)
	})
	if err != nil {
		return 0, nil, nil, err
	}
	dims := make([]int, int(rank))
	n := 1
	if rank > 0 {
		for i, d := range unsafe.Slice(shape, int(rank)) {
			dims[i] = int(d)
			n *= int(d)
		}
	}
	if !withData {
		return DatumType(dt), dims, nil, nil
	}
	size := n * DatumType(dt).Size()
	if size == 0 || data == nil {
		return DatumType(dt), dims, []byte{}, nil
	}
	out := make([]byte, size)
	copy(out, unsafe.Slice((*byte)(data), size))
	return DatumType(dt), dims, out, nil
}

func cTensorDump(p unsafe.Pointer) (string, error) {
	var s *C.char
	err := call("tract_tensor_dump", func() C.enum_TRACT_RESULT { return C.tract_tensor_dump((*C.struct_TractTensor)(p), &s) })
	return takeString(s), err
}

func cTensorConvertTo(p unsafe.Pointer, dt DatumType) (unsafe.Pointer, error) {
	var t *C.struct_TractTensor
	err := call("tract_tensor_convert_to", func() C.enum_TRACT_RESULT {
		return C.tract_tensor_convert_to((*C.struct_TractTensor)(p), C.DatumType(dt), &t)
	})
	return unsafe.Pointer(t), err
}

func cTensorClone(p unsafe.Pointer) (unsafe.Pointer, error) {
	var t *C.struct_TractTensor
	err := call("tract_tensor_clone", func() C.enum_TRACT_RESULT { return C.tract_tensor_clone((*C.struct_TractTensor)(p), &t) })
	return unsafe.Pointer(t), err
}

func cTensorDestroy(p unsafe.Pointer) {
	t := (*C.struct_TractTensor)(p)
	C.tract_tensor_destroy(&t)
}

func cFactRank(p unsafe.Pointer) (int, error) {
	var n C.uintptr_t
	err := call("tract_fact_rank", func() C.enum_TRACT_RESULT { return C.tract_fact_rank((*C.struct_TractFact)(p), &n) })
	return int(n), err
}

func cFactDatumType(p unsafe.Pointer) (DatumType, error) {
	var dt C.DatumType
	err := call("tract_fact_datum_type", func() C.enum_TRACT_RESULT { return C.tract_fact_datum_type((*C.struct_TractFact)(p), &dt) })
	return DatumType(dt), err
}

func cFactDim(p unsafe.Pointer, axis int) (unsafe.Pointer, error) {
	var d *C.struct_TractDim
	err := call("tract_fact_dim", func() C.enum_TRACT_RESULT {
		return C.tract_fact_dim((*C.struct_TractFact)(p), C.uintptr_t(axis), &d)
	})
	return unsafe.Pointer(d), err
}

func cFactDump(p unsafe.Pointer) (string, error) {
	var s *C.char
	err := call("tract_fact_dump", func() C.enum_TRACT_RESULT { return C.tract_fact_dump((*C.struct_TractFact)(p), &s) })
	return takeString(s), err
}

func cFactDestroy(p unsafe.Pointer) {
	f := (*C.struct_TractFact)(p)
	C.tract_fact_destroy(&f)
}

func cDimToInt64(p unsafe.Pointer) (int64, error) {
	var v C.int64_t
	err := call("tract_dim_to_int64", func() C.enum_TRACT_RESULT { return C.tract_dim_to_int64((*C.struct_TractDim)(p), &v) })
	return int64(v), err
}

func cDimDump(p unsafe.Pointer) (string, error) {
	var s *C.char
	err := call("tract_dim_dump", func() C.enum_TRACT_RESULT { return C.tract_dim_dump((*C.struct_TractDim)(p), &s) })
	return takeString(s), err
}

func cDimDestroy(p unsafe.Pointer) {
	d := (*C.struct_TractDim)(p)
	C.tract_dim_destroy(&d)
}
