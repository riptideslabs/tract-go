package tract

import (
	"runtime"
	"unsafe"
)

// handle is a pointer to an object owned by tract, released by Close or, if
// its holder is dropped first, by a cleanup.
type handle struct {
	p       unsafe.Pointer
	cleanup runtime.Cleanup
}

// own makes h hold p, freed with free once obj is unreachable unless closed or
// taken before.
func own[T any](obj *T, h *handle, p unsafe.Pointer, free func(unsafe.Pointer)) {
	h.p = p
	h.cleanup = runtime.AddCleanup(obj, free, p)
}

func (h *handle) get() (unsafe.Pointer, error) {
	if h.p == nil {
		return nil, ErrClosed
	}
	return h.p, nil
}

// take hands the pointer to a call that consumes it: h no longer frees it.
func (h *handle) take() (unsafe.Pointer, error) {
	p, err := h.get()
	if err != nil {
		return nil, err
	}
	h.cleanup.Stop()
	h.p = nil
	return p, nil
}

func (h *handle) close(free func(unsafe.Pointer)) error {
	if h.p == nil {
		return nil
	}
	h.cleanup.Stop()
	p := h.p
	h.p = nil
	free(p)
	return nil
}
