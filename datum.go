package tract

import "fmt"

// DatumType is the element type of a tensor.
type DatumType int

// The datum types of tract's C API.
const (
	Bool       DatumType = 1
	U8         DatumType = 17
	U16        DatumType = 18
	U32        DatumType = 20
	U64        DatumType = 24
	I8         DatumType = 33
	I16        DatumType = 34
	I32        DatumType = 36
	I64        DatumType = 40
	F16        DatumType = 50
	F32        DatumType = 52
	F64        DatumType = 56
	ComplexI16 DatumType = 66
	ComplexI32 DatumType = 68
	ComplexI64 DatumType = 72
	ComplexF16 DatumType = 82
	ComplexF32 DatumType = 84
	ComplexF64 DatumType = 88
)

var datumTypes = map[DatumType]struct {
	name string
	size int
}{
	Bool: {"bool", 1}, U8: {"u8", 1}, U16: {"u16", 2}, U32: {"u32", 4}, U64: {"u64", 8},
	I8: {"i8", 1}, I16: {"i16", 2}, I32: {"i32", 4}, I64: {"i64", 8},
	F16: {"f16", 2}, F32: {"f32", 4}, F64: {"f64", 8},
	ComplexI16: {"complex<i16>", 4}, ComplexI32: {"complex<i32>", 8}, ComplexI64: {"complex<i64>", 16},
	ComplexF16: {"complex<f16>", 4}, ComplexF32: {"complex<f32>", 8}, ComplexF64: {"complex<f64>", 16},
}

func (d DatumType) String() string {
	if t, ok := datumTypes[d]; ok {
		return t.name
	}
	return fmt.Sprintf("DatumType(%d)", int(d))
}

// Size is the size of one element in bytes, or 0 for an unknown type.
func (d DatumType) Size() int { return datumTypes[d].size }

// Element is a Go type with a tract datum type of the same memory layout.
type Element interface {
	bool | int8 | int16 | int32 | int64 | uint8 | uint16 | uint32 | uint64 | float32 | float64
}

// DatumTypeOf is the datum type of T.
func DatumTypeOf[T Element]() DatumType {
	var zero T
	switch any(zero).(type) {
	case bool:
		return Bool
	case int8:
		return I8
	case int16:
		return I16
	case int32:
		return I32
	case int64:
		return I64
	case uint8:
		return U8
	case uint16:
		return U16
	case uint32:
		return U32
	case uint64:
		return U64
	case float32:
		return F32
	default:
		return F64
	}
}
