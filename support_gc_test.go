//go:build !llgo
// +build !llgo

package funcval_test

import (
	"runtime"
	"testing"

	"github.com/visualfc/funcval"
)

func TestSupport(t *testing.T) {
	want := runtime.Compiler == "gc" && runtime.GOARCH != "wasm32"
	if funcval.IsSupport != want {
		t.Fatalf("IsSupport on %s/%s (%s) = %t, want %t", runtime.GOOS, runtime.GOARCH, runtime.Compiler, funcval.IsSupport, want)
	}
}
