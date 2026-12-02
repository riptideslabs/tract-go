//go:build cgo && ((linux && (amd64 || arm64)) || (darwin && arm64) || (windows && amd64))

package tract_test

import (
	"errors"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"

	"go.riptides.io/tract"
)

const linear = "testdata/linear.onnx" // y = x @ W + b, x: [N, 3] f32

// linearRunnable loads testdata/linear.onnx into a runnable, its batch left symbolic.
func linearRunnable(t *testing.T) *tract.Runnable {
	t.Helper()
	onnx, err := tract.NewOnnx()
	if err != nil {
		t.Fatal(err)
	}
	defer onnx.Close()
	im, err := onnx.Load(linear)
	if err != nil {
		t.Fatal(err)
	}
	m, err := im.IntoModel()
	if err != nil {
		t.Fatal(err)
	}
	r, err := m.IntoRunnable()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func runLinear(t testing.TB, r *tract.Runnable, x []float32, rows int) []float32 {
	t.Helper()
	in, err := tract.NewTensor([]int{rows, 3}, x)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := r.Run(in)
	if err != nil {
		t.Fatal(err)
	}
	defer out[0].Close()
	y, err := tract.TensorData[float32](out[0])
	if err != nil {
		t.Fatal(err)
	}
	return y
}

// TestVersion checks the linked library is the tract build.env pins.
func TestVersion(t *testing.T) {
	env, err := os.ReadFile("build.env")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^TRACT_TAG=v(\S+)\r?$`).FindSubmatch(env)
	if m == nil {
		t.Fatal("build.env has no TRACT_TAG")
	}
	if v := tract.Version(); v != string(m[1]) {
		t.Fatalf("Version() = %q, build.env pins %s", v, m[1])
	}
}

func TestRunLinear(t *testing.T) {
	r := linearRunnable(t)
	got := runLinear(t, r, []float32{1, 0, 0, 0, 1, 1}, 2)
	if want := []float32{1.5, 1.5, 8.5, 9.5}; !reflect.DeepEqual(got, want) {
		t.Fatalf("y = %v, want %v", got, want)
	}
	// The batch is symbolic: any number of rows runs.
	if got := runLinear(t, r, []float32{1, 1, 1}, 1); !reflect.DeepEqual(got, []float32{9.5, 11.5}) {
		t.Fatalf("y = %v", got)
	}
}

func TestModelInspection(t *testing.T) {
	onnx, err := tract.NewOnnx()
	if err != nil {
		t.Fatal(err)
	}
	defer onnx.Close()
	im, err := onnx.Load(linear)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := im.InputCount(); err != nil || n != 1 {
		t.Fatalf("InputCount() = %d, %v", n, err)
	}
	if name, err := im.InputName(0); err != nil || name != "x" {
		t.Fatalf("InputName(0) = %q, %v", name, err)
	}
	if name, err := im.OutputName(0); err != nil || name != "y" {
		t.Fatalf("OutputName(0) = %q, %v", name, err)
	}
	if err := im.SetInputFactSpec(0, "4,3,f32"); err != nil {
		t.Fatal(err)
	}
	m, err := im.IntoModel()
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	f, err := m.OutputFact(0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if rank, err := f.Rank(); err != nil || rank != 2 {
		t.Fatalf("Rank() = %d, %v", rank, err)
	}
	if dt, err := f.DatumType(); err != nil || dt != tract.F32 {
		t.Fatalf("DatumType() = %v, %v", dt, err)
	}
	d, err := f.Dim(0)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if n, err := d.Int64(); err != nil || n != 4 {
		t.Fatalf("Dim(0) = %d, %v", n, err)
	}
	if s := f.String(); s != "4,2,f32" {
		t.Fatalf("String() = %q", s)
	}
}

func TestSymbolicDim(t *testing.T) {
	onnx, _ := tract.NewOnnx()
	defer onnx.Close()
	im, err := onnx.Load(linear)
	if err != nil {
		t.Fatal(err)
	}
	m, err := im.IntoModel()
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	f, err := m.InputFact(0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d, err := f.Dim(0)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if s := d.String(); s != "N" {
		t.Fatalf("Dim(0) = %q", s)
	}
	if _, err := d.Int64(); err == nil {
		t.Fatal("Int64() of a symbol succeeded")
	}
}

func TestLoadBuffer(t *testing.T) {
	data, err := os.ReadFile(linear)
	if err != nil {
		t.Fatal(err)
	}
	onnx, _ := tract.NewOnnx()
	defer onnx.Close()
	im, err := onnx.LoadBuffer(data)
	if err != nil {
		t.Fatal(err)
	}
	im.Close()
	if _, err := onnx.LoadBuffer(nil); err == nil {
		t.Fatal("LoadBuffer(nil) succeeded")
	}
}

func TestErrors(t *testing.T) {
	onnx, _ := tract.NewOnnx()
	defer onnx.Close()
	_, err := onnx.Load("testdata/missing.onnx")
	var te *tract.Error
	if !errors.As(err, &te) || te.Op != "tract_onnx_load" || te.Msg == "" {
		t.Fatalf("Load(missing) = %#v", err)
	}
	if _, err := onnx.LoadBuffer([]byte("not a model")); err == nil {
		t.Fatal("LoadBuffer(garbage) succeeded")
	}
}

func TestRunChecksInputs(t *testing.T) {
	r := linearRunnable(t)
	if _, err := r.Run(); err == nil || !strings.Contains(err.Error(), "1 inputs, got 0") {
		t.Fatalf("Run() = %v", err)
	}
	if _, err := r.Run(nil); err == nil {
		t.Fatal("Run(nil) succeeded")
	}
	wrong, _ := tract.NewTensor([]int{2, 2}, []float32{1, 2, 3, 4})
	defer wrong.Close()
	if _, err := r.Run(wrong); err == nil {
		t.Fatal("Run with a [2, 2] input succeeded")
	}
}

func TestCloseAndConsume(t *testing.T) {
	onnx, _ := tract.NewOnnx()
	im, err := onnx.Load(linear)
	if err != nil {
		t.Fatal(err)
	}
	if err := onnx.Close(); err != nil {
		t.Fatal(err)
	}
	if err := onnx.Close(); err != nil {
		t.Fatal("second Close:", err)
	}
	if _, err := onnx.Load(linear); !errors.Is(err, tract.ErrClosed) {
		t.Fatalf("Load after Close = %v", err)
	}
	m, err := im.IntoModel()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := im.InputCount(); !errors.Is(err, tract.ErrClosed) {
		t.Fatalf("InputCount after IntoModel = %v", err)
	}
	if _, err := im.IntoModel(); !errors.Is(err, tract.ErrClosed) {
		t.Fatalf("second IntoModel = %v", err)
	}
	r, err := m.IntoRunnable()
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
	x, _ := tract.NewTensor([]int{1, 3}, []float32{1, 2, 3})
	defer x.Close()
	if _, err := r.Run(x); !errors.Is(err, tract.ErrClosed) {
		t.Fatalf("Run after Close = %v", err)
	}
	x.Close()
	if _, err := tract.TensorData[float32](x); !errors.Is(err, tract.ErrClosed) {
		t.Fatalf("TensorData after Close = %v", err)
	}
}

func roundTrip[T tract.Element](t *testing.T, data []T) {
	t.Helper()
	shape := []int{len(data)}
	x, err := tract.NewTensor(shape, data)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	got, err := tract.TensorData[T](x)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, data) {
		t.Fatalf("%T: got %v, want %v", data, got, data)
	}
	if dt, _ := x.DatumType(); dt != tract.DatumTypeOf[T]() {
		t.Fatalf("%T: DatumType() = %v", data, dt)
	}
	if s, _ := x.Shape(); !reflect.DeepEqual(s, shape) {
		t.Fatalf("%T: Shape() = %v", data, s)
	}
}

func TestTensorRoundTrip(t *testing.T) {
	roundTrip(t, []bool{true, false, true})
	roundTrip(t, []int8{-128, 0, 127})
	roundTrip(t, []int16{-32768, 1, 32767})
	roundTrip(t, []int32{-1 << 31, 2, 1<<31 - 1})
	roundTrip(t, []int64{-1 << 63, 3, 1<<63 - 1})
	roundTrip(t, []uint8{0, 1, 255})
	roundTrip(t, []uint16{0, 1, 65535})
	roundTrip(t, []uint32{0, 1, 1<<32 - 1})
	roundTrip(t, []uint64{0, 1, 1<<64 - 1})
	roundTrip(t, []float32{-1.5, 0, 3.25})
	roundTrip(t, []float64{-1.5, 0, 3.25})
}

func TestTensorShapes(t *testing.T) {
	scalar, err := tract.NewTensor([]int{}, []int64{42})
	if err != nil {
		t.Fatal(err)
	}
	defer scalar.Close()
	if s, _ := scalar.Shape(); len(s) != 0 {
		t.Fatalf("scalar Shape() = %v", s)
	}
	if v, _ := tract.TensorData[int64](scalar); !reflect.DeepEqual(v, []int64{42}) {
		t.Fatalf("scalar = %v", v)
	}
	empty, err := tract.NewTensor[float32]([]int{0, 3}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	if v, err := tract.TensorData[float32](empty); err != nil || len(v) != 0 {
		t.Fatalf("empty = %v, %v", v, err)
	}
	if _, err := tract.NewTensor([]int{2, 2}, []float32{1, 2, 3}); err == nil {
		t.Fatal("NewTensor with too few elements succeeded")
	}
	if _, err := tract.NewTensor([]int{-1}, []float32{}); err == nil {
		t.Fatal("NewTensor with a negative dimension succeeded")
	}
	if _, err := tract.TensorData[int32](scalar); err == nil {
		t.Fatal("TensorData of the wrong type succeeded")
	}
}

func TestTensorFromBytesAndConvert(t *testing.T) {
	// 1.0 and -2.0 as little-endian f16.
	h, err := tract.NewTensorFromBytes(tract.F16, []int{2}, []byte{0x00, 0x3c, 0x00, 0xc0})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	f, err := h.ConvertTo(tract.F32)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if v, _ := tract.TensorData[float32](f); !reflect.DeepEqual(v, []float32{1, -2}) {
		t.Fatalf("f16 to f32 = %v", v)
	}
	c, err := f.Clone()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if b, _ := c.Bytes(); len(b) != 8 {
		t.Fatalf("Bytes() = %v", b)
	}
	if s := c.String(); !strings.Contains(s, "F32") && !strings.Contains(s, "f32") {
		t.Fatalf("String() = %q", s)
	}
	if _, err := tract.NewTensorFromBytes(tract.F16, []int{2}, []byte{1}); err == nil {
		t.Fatal("NewTensorFromBytes with too few bytes succeeded")
	}
}

func TestRuntimeAndState(t *testing.T) {
	rt, err := tract.RuntimeForName("default")
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	if name, err := rt.Name(); err != nil || name != "cpu" {
		t.Fatalf("Name() = %q, %v", name, err)
	}
	onnx, _ := tract.NewOnnx()
	defer onnx.Close()
	im, err := onnx.Load(linear)
	if err != nil {
		t.Fatal(err)
	}
	m, err := im.IntoModel()
	if err != nil {
		t.Fatal(err)
	}
	r, err := rt.Prepare(m)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := m.InputCount(); !errors.Is(err, tract.ErrClosed) {
		t.Fatalf("model after Prepare = %v", err)
	}
	st, err := r.SpawnState()
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	// A state outlives the runnable it was spawned from.
	r.Close()
	runtime.GC()
	x, _ := tract.NewTensor([]int{1, 3}, []float32{1, 1, 1})
	defer x.Close()
	out, err := st.Run(x)
	if err != nil {
		t.Fatal(err)
	}
	defer out[0].Close()
	if v, _ := tract.TensorData[float32](out[0]); !reflect.DeepEqual(v, []float32{9.5, 11.5}) {
		t.Fatalf("state run = %v", v)
	}
	if _, err := rt.Prepare(nil); err == nil {
		t.Fatal("Prepare(nil) succeeded")
	}
	if _, err := tract.RuntimeForName("no-such-runtime"); err == nil {
		t.Fatal("RuntimeForName(no-such-runtime) succeeded")
	}
}

func TestConcurrentRun(t *testing.T) {
	r := linearRunnable(t)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			x := float32(g)
			for range 200 {
				got := runLinear(t, r, []float32{x, 0, 0}, 1)
				if want := []float32{x + 0.5, 2*x - 0.5}; !reflect.DeepEqual(got, want) {
					t.Errorf("goroutine %d: %v, want %v", g, got, want)
					return
				}
			}
		}()
	}
	wg.Wait()
}

func BenchmarkRunLinear(b *testing.B) {
	onnx, _ := tract.NewOnnx()
	defer onnx.Close()
	im, _ := onnx.Load(linear)
	m, _ := im.IntoModel()
	r, err := m.IntoRunnable()
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	for b.Loop() {
		runLinear(b, r, []float32{1, 2, 3}, 1)
	}
}
