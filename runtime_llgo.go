//go:build llgo
// +build llgo

package funcval

import "runtime"

const IsSupport = runtime.GOOS == "darwin" && runtime.GOARCH == "arm64"
