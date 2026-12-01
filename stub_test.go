//go:build !(cgo && ((linux && (amd64 || arm64)) || (darwin && arm64) || (windows && amd64)))

package tract_test

import (
	"errors"
	"testing"

	"go.riptides.io/tract"
)

func TestStubIsUnsupported(t *testing.T) {
	if v := tract.Version(); v != "" {
		t.Fatalf("Version() = %q", v)
	}
	if _, err := tract.NewOnnx(); !errors.Is(err, tract.ErrUnsupported) {
		t.Fatalf("NewOnnx() = %v", err)
	}
	if _, err := tract.NewTensor([]int{1}, []float32{1}); !errors.Is(err, tract.ErrUnsupported) {
		t.Fatalf("NewTensor() = %v", err)
	}
	if _, err := tract.RuntimeForName("default"); !errors.Is(err, tract.ErrUnsupported) {
		t.Fatalf("RuntimeForName() = %v", err)
	}
}
