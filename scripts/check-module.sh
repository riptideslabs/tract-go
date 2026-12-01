#!/usr/bin/env bash
# Builds and runs a consumer of go.riptides.io/tract@VERSION fetched through a
# local GOPROXY that serves git revision REV the way the Go module proxy will
# once the tag is pushed, then again from a vendor directory.
#
#   scripts/check-module.sh v0.1.0 [REV]
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
version=$1
rev=${2:-HEAD}
work=$(mktemp -d)
trap 'chmod -R u+w "$work"; rm -rf "$work"' EXIT

# Go on Windows takes Windows paths, not Git Bash's.
native() { if command -v cygpath >/dev/null; then cygpath -m "$1"; else printf '%s\n' "$1"; fi; }
proxy=$(native "$work/proxy")
case $proxy in /*) proxy_url=file://$proxy ;; *) proxy_url=file:///$proxy ;; esac

(cd "$root/tools/modcheck" && go run . -repo "$(native "$root")" -rev "$rev" -version "$version" -out "$proxy")

mkdir "$work/consumer"
cp "$root/testdata/linear.onnx" "$work/consumer/"
cat >"$work/consumer/main.go" <<'GO'
package main

import (
	"fmt"
	"log"

	"go.riptides.io/tract"
)

func main() {
	onnx, err := tract.NewOnnx()
	if err != nil {
		log.Fatal(err)
	}
	im, err := onnx.Load("linear.onnx")
	if err != nil {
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
	x, err := tract.NewTensor([]int{1, 3}, []float32{1, 1, 1})
	if err != nil {
		log.Fatal(err)
	}
	out, err := r.Run(x)
	if err != nil {
		log.Fatal(err)
	}
	y, err := tract.TensorData[float32](out[0])
	if err != nil {
		log.Fatal(err)
	}
	if y[0] != 9.5 || y[1] != 11.5 {
		log.Fatalf("y = %v", y)
	}
	fmt.Println("tract", tract.Version(), "ok:", y)
}
GO

cd "$work/consumer"
# A module cache of its own: an earlier run's copy of VERSION must not answer.
export GOPROXY="$proxy_url" GOSUMDB=off GOFLAGS=-mod=mod GOPRIVATE= GONOPROXY= GOWORK=off GOMODCACHE="$(native "$work/modcache")"
go mod init consumer >/dev/null 2>&1
go get "go.riptides.io/tract@$version"
go run .
go mod vendor
ls vendor/go.riptides.io/tract/lib/*/libtract.a >/dev/null
GOFLAGS=-mod=vendor go run .
