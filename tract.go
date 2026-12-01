package tract

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"
)

// Version is the version of the linked tract library, or "" when unsupported.
func Version() string { return cVersion() }

// Onnx loads ONNX models.
type Onnx struct{ h handle }

// NewOnnx creates an ONNX loader.
func NewOnnx() (*Onnx, error) {
	p, err := cOnnxCreate()
	if err != nil {
		return nil, err
	}
	o := &Onnx{}
	own(o, &o.h, p, cOnnxDestroy)
	return o, nil
}

// Close releases the loader. Models it loaded are unaffected.
func (o *Onnx) Close() error { return o.h.close(cOnnxDestroy) }

// Load parses the .onnx file at path.
func (o *Onnx) Load(path string) (*InferenceModel, error) {
	defer runtime.KeepAlive(o)
	p, err := o.h.get()
	if err != nil {
		return nil, err
	}
	m, err := cOnnxLoad(p, path)
	if err != nil {
		return nil, err
	}
	return newInferenceModel(m), nil
}

// LoadBuffer parses an ONNX model held in memory.
func (o *Onnx) LoadBuffer(data []byte) (*InferenceModel, error) {
	defer runtime.KeepAlive(o)
	p, err := o.h.get()
	if err != nil {
		return nil, err
	}
	m, err := cOnnxLoadBuffer(p, data)
	if err != nil {
		return nil, err
	}
	return newInferenceModel(m), nil
}

// Nnef loads NNEF models.
type Nnef struct{ h handle }

// NewNnef creates an NNEF loader.
func NewNnef() (*Nnef, error) {
	p, err := cNnefCreate()
	if err != nil {
		return nil, err
	}
	n := &Nnef{}
	own(n, &n.h, p, cNnefDestroy)
	return n, nil
}

// Close releases the loader. Models it loaded are unaffected.
func (n *Nnef) Close() error { return n.h.close(cNnefDestroy) }

// Load reads the NNEF model at path: a directory, or a .tar or .tar.gz archive.
func (n *Nnef) Load(path string) (*Model, error) {
	defer runtime.KeepAlive(n)
	p, err := n.h.get()
	if err != nil {
		return nil, err
	}
	m, err := cNnefLoad(p, path)
	if err != nil {
		return nil, err
	}
	return newModel(m), nil
}

// InferenceModel is a loaded ONNX model whose types and shapes may still be
// partly unknown. Set its input facts if needed, then call IntoModel.
type InferenceModel struct{ h handle }

func newInferenceModel(p unsafe.Pointer) *InferenceModel {
	m := &InferenceModel{}
	own(m, &m.h, p, cIMDestroy)
	return m
}

// Close releases the model.
func (m *InferenceModel) Close() error { return m.h.close(cIMDestroy) }

// InputCount is the number of inputs.
func (m *InferenceModel) InputCount() (int, error) { return m.count(false) }

// OutputCount is the number of outputs.
func (m *InferenceModel) OutputCount() (int, error) { return m.count(true) }

func (m *InferenceModel) count(output bool) (int, error) {
	defer runtime.KeepAlive(m)
	p, err := m.h.get()
	if err != nil {
		return 0, err
	}
	return cIMCount(p, output)
}

// InputName is the name of input i.
func (m *InferenceModel) InputName(i int) (string, error) { return m.name(i, false) }

// OutputName is the name of output i.
func (m *InferenceModel) OutputName(i int) (string, error) { return m.name(i, true) }

func (m *InferenceModel) name(i int, output bool) (string, error) {
	defer runtime.KeepAlive(m)
	p, err := m.h.get()
	if err != nil {
		return "", err
	}
	return cIMName(p, i, output)
}

// InputFact is what is known of input i's type and shape.
func (m *InferenceModel) InputFact(i int) (*InferenceFact, error) { return m.fact(i, false) }

// OutputFact is what is known of output i's type and shape.
func (m *InferenceModel) OutputFact(i int) (*InferenceFact, error) { return m.fact(i, true) }

func (m *InferenceModel) fact(i int, output bool) (*InferenceFact, error) {
	defer runtime.KeepAlive(m)
	p, err := m.h.get()
	if err != nil {
		return nil, err
	}
	f, err := cIMFact(p, i, output)
	if err != nil {
		return nil, err
	}
	return newInferenceFact(f), nil
}

// SetInputFact sets input i's type and shape. f stays owned by the caller.
func (m *InferenceModel) SetInputFact(i int, f *InferenceFact) error { return m.setFact(i, f, false) }

// SetOutputFact sets output i's type and shape. f stays owned by the caller.
func (m *InferenceModel) SetOutputFact(i int, f *InferenceFact) error { return m.setFact(i, f, true) }

func (m *InferenceModel) setFact(i int, f *InferenceFact, output bool) error {
	defer runtime.KeepAlive(m)
	defer runtime.KeepAlive(f)
	if f == nil {
		return errors.New("tract: nil fact")
	}
	p, err := m.h.get()
	if err != nil {
		return err
	}
	fp, err := f.h.get()
	if err != nil {
		return err
	}
	return cIMSetFact(p, i, fp, output)
}

// SetInputFactSpec sets input i's type and shape from a spec such as
// "1,S,i64" or "B,224,224,3,f32" (letters are symbolic dimensions).
func (m *InferenceModel) SetInputFactSpec(i int, spec string) error {
	return m.setFactSpec(i, spec, false)
}

// SetOutputFactSpec sets output i's type and shape from a spec.
func (m *InferenceModel) SetOutputFactSpec(i int, spec string) error {
	return m.setFactSpec(i, spec, true)
}

func (m *InferenceModel) setFactSpec(i int, spec string, output bool) error {
	f, err := m.ParseFact(spec)
	if err != nil {
		return err
	}
	defer f.Close()
	return m.setFact(i, f, output)
}

// ParseFact parses a fact spec in the context of this model.
func (m *InferenceModel) ParseFact(spec string) (*InferenceFact, error) {
	defer runtime.KeepAlive(m)
	p, err := m.h.get()
	if err != nil {
		return nil, err
	}
	f, err := cInferenceFactParse(p, spec)
	if err != nil {
		return nil, err
	}
	return newInferenceFact(f), nil
}

// Analyse runs type and shape inference on the model.
func (m *InferenceModel) Analyse() error {
	defer runtime.KeepAlive(m)
	p, err := m.h.get()
	if err != nil {
		return err
	}
	return cIMAnalyse(p)
}

// IntoModel turns the model into a typed Model. It consumes m, even on error.
func (m *InferenceModel) IntoModel() (*Model, error) {
	p, err := m.h.take()
	if err != nil {
		return nil, err
	}
	t, err := cIMIntoModel(p)
	if err != nil {
		return nil, err
	}
	return newModel(t), nil
}

// Model is a typed model, ready to be transformed and made runnable.
type Model struct{ h handle }

func newModel(p unsafe.Pointer) *Model {
	m := &Model{}
	own(m, &m.h, p, cModelDestroy)
	return m
}

// Close releases the model.
func (m *Model) Close() error { return m.h.close(cModelDestroy) }

// InputCount is the number of inputs.
func (m *Model) InputCount() (int, error) { return m.count(false) }

// OutputCount is the number of outputs.
func (m *Model) OutputCount() (int, error) { return m.count(true) }

func (m *Model) count(output bool) (int, error) {
	defer runtime.KeepAlive(m)
	p, err := m.h.get()
	if err != nil {
		return 0, err
	}
	return cModelCount(p, output)
}

// InputName is the name of input i.
func (m *Model) InputName(i int) (string, error) { return m.name(i, false) }

// OutputName is the name of output i.
func (m *Model) OutputName(i int) (string, error) { return m.name(i, true) }

func (m *Model) name(i int, output bool) (string, error) {
	defer runtime.KeepAlive(m)
	p, err := m.h.get()
	if err != nil {
		return "", err
	}
	return cModelName(p, i, output)
}

// InputFact is input i's type and shape.
func (m *Model) InputFact(i int) (*Fact, error) { return m.fact(i, false) }

// OutputFact is output i's type and shape.
func (m *Model) OutputFact(i int) (*Fact, error) { return m.fact(i, true) }

func (m *Model) fact(i int, output bool) (*Fact, error) {
	defer runtime.KeepAlive(m)
	p, err := m.h.get()
	if err != nil {
		return nil, err
	}
	f, err := cModelFact(p, i, output)
	if err != nil {
		return nil, err
	}
	return newFact(f), nil
}

// Transform applies a named transform, such as "f32_to_f16", or a JSON object
// with a "name" key and its parameters.
func (m *Model) Transform(spec string) error {
	defer runtime.KeepAlive(m)
	p, err := m.h.get()
	if err != nil {
		return err
	}
	return cModelTransform(p, spec)
}

// ParseFact parses a fact spec in the context of this model.
func (m *Model) ParseFact(spec string) (*Fact, error) {
	defer runtime.KeepAlive(m)
	p, err := m.h.get()
	if err != nil {
		return nil, err
	}
	f, err := cModelParseFact(p, spec)
	if err != nil {
		return nil, err
	}
	return newFact(f), nil
}

// IntoRunnable optimises the model for the default CPU runtime. It consumes m,
// even on error.
func (m *Model) IntoRunnable() (*Runnable, error) {
	p, err := m.h.take()
	if err != nil {
		return nil, err
	}
	r, err := cModelIntoRunnable(p)
	if err != nil {
		return nil, err
	}
	return newRunnable(r), nil
}

// Runtime prepares models for a backend.
type Runtime struct{ h handle }

// RuntimeForName returns a runtime by name. "default" is the CPU runtime,
// which names itself "cpu".
func RuntimeForName(name string) (*Runtime, error) {
	p, err := cRuntimeForName(name)
	if err != nil {
		return nil, err
	}
	r := &Runtime{}
	own(r, &r.h, p, cRuntimeRelease)
	return r, nil
}

// Close releases the runtime.
func (r *Runtime) Close() error { return r.h.close(cRuntimeRelease) }

// Name is the runtime's name.
func (r *Runtime) Name() (string, error) {
	defer runtime.KeepAlive(r)
	p, err := r.h.get()
	if err != nil {
		return "", err
	}
	return cRuntimeName(p)
}

// Prepare makes m runnable on this runtime. It consumes m, even on error.
func (r *Runtime) Prepare(m *Model) (*Runnable, error) {
	defer runtime.KeepAlive(r)
	if m == nil {
		return nil, errors.New("tract: nil model")
	}
	p, err := r.h.get()
	if err != nil {
		return nil, err
	}
	mp, err := m.h.take()
	if err != nil {
		return nil, err
	}
	rp, err := cRuntimePrepare(p, mp)
	if err != nil {
		return nil, err
	}
	return newRunnable(rp), nil
}

// Runnable is a model ready to run. Run is safe for concurrent use.
type Runnable struct{ h handle }

func newRunnable(p unsafe.Pointer) *Runnable {
	r := &Runnable{}
	own(r, &r.h, p, cRunnableRelease)
	return r
}

// Close releases the runnable. States spawned from it stay valid.
func (r *Runnable) Close() error { return r.h.close(cRunnableRelease) }

// InputCount is the number of inputs.
func (r *Runnable) InputCount() (int, error) { return r.count(false) }

// OutputCount is the number of outputs.
func (r *Runnable) OutputCount() (int, error) { return r.count(true) }

func (r *Runnable) count(output bool) (int, error) {
	defer runtime.KeepAlive(r)
	p, err := r.h.get()
	if err != nil {
		return 0, err
	}
	return cRunnableCount(p, output)
}

// InputFact is input i's type and shape.
func (r *Runnable) InputFact(i int) (*Fact, error) { return r.fact(i, false) }

// OutputFact is output i's type and shape.
func (r *Runnable) OutputFact(i int) (*Fact, error) { return r.fact(i, true) }

func (r *Runnable) fact(i int, output bool) (*Fact, error) {
	defer runtime.KeepAlive(r)
	p, err := r.h.get()
	if err != nil {
		return nil, err
	}
	f, err := cRunnableFact(p, i, output)
	if err != nil {
		return nil, err
	}
	return newFact(f), nil
}

// Run runs the model on one tensor per input, in order, and returns one tensor
// per output. The inputs stay owned by the caller; the caller owns and must
// Close the outputs.
func (r *Runnable) Run(inputs ...*Tensor) ([]*Tensor, error) {
	defer runtime.KeepAlive(r)
	defer runtime.KeepAlive(inputs)
	p, err := r.h.get()
	if err != nil {
		return nil, err
	}
	ins, err := tensorPointers(inputs)
	if err != nil {
		return nil, err
	}
	nIn, err := cRunnableCount(p, false)
	if err != nil {
		return nil, err
	}
	if len(ins) != nIn {
		return nil, fmt.Errorf("tract: model has %d inputs, got %d", nIn, len(ins))
	}
	nOut, err := cRunnableCount(p, true)
	if err != nil {
		return nil, err
	}
	outs, err := cRunnableRun(p, ins, nOut)
	if err != nil {
		return nil, err
	}
	return newTensors(outs), nil
}

// SpawnState creates a state for running a stateful model step by step.
func (r *Runnable) SpawnState() (*State, error) {
	defer runtime.KeepAlive(r)
	p, err := r.h.get()
	if err != nil {
		return nil, err
	}
	s, err := cRunnableSpawnState(p)
	if err != nil {
		return nil, err
	}
	st := &State{}
	own(st, &st.h, s, cStateDestroy)
	return st, nil
}

// State runs a stateful model step by step. It is not safe for concurrent use.
type State struct{ h handle }

// Close releases the state.
func (s *State) Close() error { return s.h.close(cStateDestroy) }

// Run runs one step, like [Runnable.Run].
func (s *State) Run(inputs ...*Tensor) ([]*Tensor, error) {
	defer runtime.KeepAlive(s)
	defer runtime.KeepAlive(inputs)
	p, err := s.h.get()
	if err != nil {
		return nil, err
	}
	ins, err := tensorPointers(inputs)
	if err != nil {
		return nil, err
	}
	nIn, err := cStateCount(p, false)
	if err != nil {
		return nil, err
	}
	if len(ins) != nIn {
		return nil, fmt.Errorf("tract: model has %d inputs, got %d", nIn, len(ins))
	}
	nOut, err := cStateCount(p, true)
	if err != nil {
		return nil, err
	}
	outs, err := cStateRun(p, ins, nOut)
	if err != nil {
		return nil, err
	}
	return newTensors(outs), nil
}

// Tensor is an n-dimensional array owned by tract.
type Tensor struct{ h handle }

func newTensor(p unsafe.Pointer) *Tensor {
	t := &Tensor{}
	own(t, &t.h, p, cTensorDestroy)
	return t
}

func newTensors(ps []unsafe.Pointer) []*Tensor {
	ts := make([]*Tensor, len(ps))
	for i, p := range ps {
		ts[i] = newTensor(p)
	}
	return ts
}

func tensorPointers(ts []*Tensor) ([]unsafe.Pointer, error) {
	ps := make([]unsafe.Pointer, len(ts))
	for i, t := range ts {
		if t == nil {
			return nil, fmt.Errorf("tract: input %d is nil", i)
		}
		p, err := t.h.get()
		if err != nil {
			return nil, fmt.Errorf("tract: input %d: %w", i, err)
		}
		ps[i] = p
	}
	return ps, nil
}

func elements(shape []int) (int, error) {
	n := 1
	for _, d := range shape {
		if d < 0 {
			return 0, fmt.Errorf("tract: negative dimension in shape %v", shape)
		}
		if d != 0 && n > int(^uint(0)>>1)/d {
			return 0, fmt.Errorf("tract: shape %v overflows", shape)
		}
		n *= d
	}
	return n, nil
}

// NewTensor copies data, laid out in row-major order, into a tensor of shape.
func NewTensor[T Element](shape []int, data []T) (*Tensor, error) {
	n, err := elements(shape)
	if err != nil {
		return nil, err
	}
	if len(data) != n {
		return nil, fmt.Errorf("tract: shape %v needs %d elements, got %d", shape, n, len(data))
	}
	var ptr unsafe.Pointer
	if n > 0 {
		ptr = unsafe.Pointer(unsafe.SliceData(data))
	}
	p, err := cTensorFromBytes(DatumTypeOf[T](), shape, ptr)
	runtime.KeepAlive(data)
	if err != nil {
		return nil, err
	}
	return newTensor(p), nil
}

// NewTensorFromBytes copies raw little-endian element data into a tensor, for
// datum types without a Go equivalent such as F16.
func NewTensorFromBytes(dt DatumType, shape []int, data []byte) (*Tensor, error) {
	if dt.Size() == 0 {
		return nil, fmt.Errorf("tract: unknown datum type %v", dt)
	}
	n, err := elements(shape)
	if err != nil {
		return nil, err
	}
	if n > int(^uint(0)>>1)/dt.Size() || len(data) != n*dt.Size() {
		return nil, fmt.Errorf("tract: shape %v of %v needs %d bytes, got %d", shape, dt, n*dt.Size(), len(data))
	}
	var ptr unsafe.Pointer
	if n > 0 {
		ptr = unsafe.Pointer(unsafe.SliceData(data))
	}
	p, err := cTensorFromBytes(dt, shape, ptr)
	runtime.KeepAlive(data)
	if err != nil {
		return nil, err
	}
	return newTensor(p), nil
}

// Close releases the tensor.
func (t *Tensor) Close() error { return t.h.close(cTensorDestroy) }

// DatumType is the element type.
func (t *Tensor) DatumType() (DatumType, error) {
	dt, _, _, err := t.bytes(false)
	return dt, err
}

// Shape is the tensor's shape.
func (t *Tensor) Shape() ([]int, error) {
	_, shape, _, err := t.bytes(false)
	return shape, err
}

// Bytes is a copy of the tensor's raw element data.
func (t *Tensor) Bytes() ([]byte, error) {
	_, _, data, err := t.bytes(true)
	return data, err
}

func (t *Tensor) bytes(withData bool) (DatumType, []int, []byte, error) {
	defer runtime.KeepAlive(t)
	p, err := t.h.get()
	if err != nil {
		return 0, nil, nil, err
	}
	return cTensorAsBytes(p, withData)
}

// TensorData is a copy of t's elements, which must be of type T.
func TensorData[T Element](t *Tensor) ([]T, error) {
	dt, _, data, err := t.bytes(true)
	if err != nil {
		return nil, err
	}
	if want := DatumTypeOf[T](); dt != want {
		return nil, fmt.Errorf("tract: tensor holds %v, not %v", dt, want)
	}
	out := make([]T, len(data)/dt.Size())
	if len(out) > 0 {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(out))), len(data)), data)
	}
	return out, nil
}

// ConvertTo returns a copy of t converted to dt.
func (t *Tensor) ConvertTo(dt DatumType) (*Tensor, error) {
	defer runtime.KeepAlive(t)
	p, err := t.h.get()
	if err != nil {
		return nil, err
	}
	c, err := cTensorConvertTo(p, dt)
	if err != nil {
		return nil, err
	}
	return newTensor(c), nil
}

// Clone returns an independent copy of t.
func (t *Tensor) Clone() (*Tensor, error) {
	defer runtime.KeepAlive(t)
	p, err := t.h.get()
	if err != nil {
		return nil, err
	}
	c, err := cTensorClone(p)
	if err != nil {
		return nil, err
	}
	return newTensor(c), nil
}

// String is tract's debug rendering of the tensor.
func (t *Tensor) String() string {
	defer runtime.KeepAlive(t)
	p, err := t.h.get()
	if err != nil {
		return err.Error()
	}
	s, err := cTensorDump(p)
	if err != nil {
		return err.Error()
	}
	return s
}

// Fact is the type and shape of a typed model's input or output.
type Fact struct{ h handle }

func newFact(p unsafe.Pointer) *Fact {
	f := &Fact{}
	own(f, &f.h, p, cFactDestroy)
	return f
}

// Close releases the fact.
func (f *Fact) Close() error { return f.h.close(cFactDestroy) }

// Rank is the number of dimensions.
func (f *Fact) Rank() (int, error) {
	defer runtime.KeepAlive(f)
	p, err := f.h.get()
	if err != nil {
		return 0, err
	}
	return cFactRank(p)
}

// DatumType is the element type.
func (f *Fact) DatumType() (DatumType, error) {
	defer runtime.KeepAlive(f)
	p, err := f.h.get()
	if err != nil {
		return 0, err
	}
	return cFactDatumType(p)
}

// Dim is the dimension along axis, concrete or symbolic.
func (f *Fact) Dim(axis int) (*Dim, error) {
	defer runtime.KeepAlive(f)
	p, err := f.h.get()
	if err != nil {
		return nil, err
	}
	d, err := cFactDim(p, axis)
	if err != nil {
		return nil, err
	}
	dim := &Dim{}
	own(dim, &dim.h, d, cDimDestroy)
	return dim, nil
}

// String is the fact as a spec, such as "1,S,i64".
func (f *Fact) String() string {
	defer runtime.KeepAlive(f)
	p, err := f.h.get()
	if err != nil {
		return err.Error()
	}
	s, err := cFactDump(p)
	if err != nil {
		return err.Error()
	}
	return s
}

// InferenceFact is what is known of an InferenceModel input's or output's
// type and shape.
type InferenceFact struct{ h handle }

func newInferenceFact(p unsafe.Pointer) *InferenceFact {
	f := &InferenceFact{}
	own(f, &f.h, p, cInferenceFactDestroy)
	return f
}

// Close releases the fact.
func (f *InferenceFact) Close() error { return f.h.close(cInferenceFactDestroy) }

// String is the fact as a spec.
func (f *InferenceFact) String() string {
	defer runtime.KeepAlive(f)
	p, err := f.h.get()
	if err != nil {
		return err.Error()
	}
	s, err := cInferenceFactDump(p)
	if err != nil {
		return err.Error()
	}
	return s
}

// Dim is a tensor dimension: a number or an expression over symbols.
type Dim struct{ h handle }

// Close releases the dimension.
func (d *Dim) Close() error { return d.h.close(cDimDestroy) }

// Int64 is the dimension's value; it fails for a symbolic dimension.
func (d *Dim) Int64() (int64, error) {
	defer runtime.KeepAlive(d)
	p, err := d.h.get()
	if err != nil {
		return 0, err
	}
	return cDimToInt64(p)
}

// String is the dimension, such as "3" or "S".
func (d *Dim) String() string {
	defer runtime.KeepAlive(d)
	p, err := d.h.get()
	if err != nil {
		return err.Error()
	}
	s, err := cDimDump(p)
	if err != nil {
		return err.Error()
	}
	return s
}
