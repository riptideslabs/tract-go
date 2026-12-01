//go:build cgo && ((linux && (amd64 || arm64)) || (darwin && arm64) || (windows && amd64))

package tract_test

import (
	"fmt"
	"log"

	"go.riptides.io/tract"
)

func Example() {
	onnx, err := tract.NewOnnx()
	if err != nil {
		log.Fatal(err)
	}
	defer onnx.Close()

	im, err := onnx.Load("testdata/linear.onnx")
	if err != nil {
		log.Fatal(err)
	}
	// Optional: pin the input's type and shape ("N" stays symbolic otherwise).
	if err := im.SetInputFactSpec(0, "1,3,f32"); err != nil {
		log.Fatal(err)
	}
	m, err := im.IntoModel()
	if err != nil {
		log.Fatal(err)
	}
	r, err := m.IntoRunnable()
	if err != nil {
		log.Fatal(err)
	}
	defer r.Close()

	x, err := tract.NewTensor([]int{1, 3}, []float32{1, 1, 1})
	if err != nil {
		log.Fatal(err)
	}
	defer x.Close()
	out, err := r.Run(x)
	if err != nil {
		log.Fatal(err)
	}
	defer out[0].Close()
	y, err := tract.TensorData[float32](out[0])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(y)
	// Output: [9.5 11.5]
}
