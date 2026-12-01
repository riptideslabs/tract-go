//go:build !(cgo && ((linux && (amd64 || arm64)) || (darwin && arm64) || (windows && amd64)))

package tract

import "unsafe"

// Without cgo or a prebuilt library every call fails with ErrUnsupported.

func cVersion() string { return "" }

func cOnnxCreate() (unsafe.Pointer, error)                     { return nil, ErrUnsupported }
func cOnnxDestroy(unsafe.Pointer)                              {}
func cOnnxLoad(unsafe.Pointer, string) (unsafe.Pointer, error) { return nil, ErrUnsupported }
func cOnnxLoadBuffer(unsafe.Pointer, []byte) (unsafe.Pointer, error) {
	return nil, ErrUnsupported
}
func cNnefCreate() (unsafe.Pointer, error)                     { return nil, ErrUnsupported }
func cNnefDestroy(unsafe.Pointer)                              {}
func cNnefLoad(unsafe.Pointer, string) (unsafe.Pointer, error) { return nil, ErrUnsupported }

func cIMCount(unsafe.Pointer, bool) (int, error)                 { return 0, ErrUnsupported }
func cIMName(unsafe.Pointer, int, bool) (string, error)          { return "", ErrUnsupported }
func cIMFact(unsafe.Pointer, int, bool) (unsafe.Pointer, error)  { return nil, ErrUnsupported }
func cIMSetFact(unsafe.Pointer, int, unsafe.Pointer, bool) error { return ErrUnsupported }
func cIMAnalyse(unsafe.Pointer) error                            { return ErrUnsupported }
func cIMIntoModel(unsafe.Pointer) (unsafe.Pointer, error)        { return nil, ErrUnsupported }
func cIMDestroy(unsafe.Pointer)                                  {}
func cInferenceFactParse(unsafe.Pointer, string) (unsafe.Pointer, error) {
	return nil, ErrUnsupported
}
func cInferenceFactDump(unsafe.Pointer) (string, error) { return "", ErrUnsupported }
func cInferenceFactDestroy(unsafe.Pointer)              {}

func cModelCount(unsafe.Pointer, bool) (int, error)                { return 0, ErrUnsupported }
func cModelName(unsafe.Pointer, int, bool) (string, error)         { return "", ErrUnsupported }
func cModelFact(unsafe.Pointer, int, bool) (unsafe.Pointer, error) { return nil, ErrUnsupported }
func cModelTransform(unsafe.Pointer, string) error                 { return ErrUnsupported }
func cModelParseFact(unsafe.Pointer, string) (unsafe.Pointer, error) {
	return nil, ErrUnsupported
}
func cModelIntoRunnable(unsafe.Pointer) (unsafe.Pointer, error) { return nil, ErrUnsupported }
func cModelDestroy(unsafe.Pointer)                              {}

func cRuntimeForName(string) (unsafe.Pointer, error) { return nil, ErrUnsupported }
func cRuntimeName(unsafe.Pointer) (string, error)    { return "", ErrUnsupported }
func cRuntimePrepare(unsafe.Pointer, unsafe.Pointer) (unsafe.Pointer, error) {
	return nil, ErrUnsupported
}
func cRuntimeRelease(unsafe.Pointer) {}

func cRunnableCount(unsafe.Pointer, bool) (int, error)                { return 0, ErrUnsupported }
func cRunnableFact(unsafe.Pointer, int, bool) (unsafe.Pointer, error) { return nil, ErrUnsupported }
func cRunnableRun(unsafe.Pointer, []unsafe.Pointer, int) ([]unsafe.Pointer, error) {
	return nil, ErrUnsupported
}
func cRunnableSpawnState(unsafe.Pointer) (unsafe.Pointer, error) { return nil, ErrUnsupported }
func cRunnableRelease(unsafe.Pointer)                            {}

func cStateCount(unsafe.Pointer, bool) (int, error) { return 0, ErrUnsupported }
func cStateRun(unsafe.Pointer, []unsafe.Pointer, int) ([]unsafe.Pointer, error) {
	return nil, ErrUnsupported
}
func cStateDestroy(unsafe.Pointer) {}

func cTensorFromBytes(DatumType, []int, unsafe.Pointer) (unsafe.Pointer, error) {
	return nil, ErrUnsupported
}
func cTensorAsBytes(unsafe.Pointer, bool) (DatumType, []int, []byte, error) {
	return 0, nil, nil, ErrUnsupported
}
func cTensorDump(unsafe.Pointer) (string, error)                         { return "", ErrUnsupported }
func cTensorConvertTo(unsafe.Pointer, DatumType) (unsafe.Pointer, error) { return nil, ErrUnsupported }
func cTensorClone(unsafe.Pointer) (unsafe.Pointer, error)                { return nil, ErrUnsupported }
func cTensorDestroy(unsafe.Pointer)                                      {}

func cFactRank(unsafe.Pointer) (int, error)                { return 0, ErrUnsupported }
func cFactDatumType(unsafe.Pointer) (DatumType, error)     { return 0, ErrUnsupported }
func cFactDim(unsafe.Pointer, int) (unsafe.Pointer, error) { return nil, ErrUnsupported }
func cFactDump(unsafe.Pointer) (string, error)             { return "", ErrUnsupported }
func cFactDestroy(unsafe.Pointer)                          {}
func cDimToInt64(unsafe.Pointer) (int64, error)            { return 0, ErrUnsupported }
func cDimDump(unsafe.Pointer) (string, error)              { return "", ErrUnsupported }
func cDimDestroy(unsafe.Pointer)                           {}
