//go:build llgo
// +build llgo

package funcval

import "runtime"

const IsSupport = runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64"
