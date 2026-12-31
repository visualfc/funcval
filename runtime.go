//go:build !llgo
// +build !llgo

package funcval

import "runtime"

const (
	// On wasm32 the first word holds an indirect-call handle.
	IsSupport = runtime.Compiler == "gc" && runtime.GOARCH != "wasm32"
)
