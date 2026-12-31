# funcval
golang runtime funcval extract

[![Go](https://github.com/visualfc/funcval/workflows/Go/badge.svg)](https://github.com/visualfc/funcval/actions/workflows/go.yml)

### Compiler support

`IsSupport` reports support for `Get` with the gc compiler on architectures other than
`wasm32`. In Go 1.28rc1, `js/wasm` and `wasip1/wasm` pass the full test suite.
On `wasip1/wasm32`, function values store an indirect-call handle where `Get`
expects the entry address returned by `reflect.Value.Pointer()`. Check `IsSupport`
before calling `Get` on a new target.

LLGo support covers `amd64` and `arm64`. The LLGo check is based on
`GOARCH`. The full test suite passed with LLGo dev `2f6bfe17322b` at `-O0` and
`-O2` on `linux/amd64`, `linux/arm64`, and `darwin/arm64`. Other OS combinations
on these architectures have not been verified.

`Get` returns the entry of the supplied function value after unwrapping
`reflect.MakeFunc`. Separate method-value expressions can have different entry
addresses. The layout of captured data depends on the compiler and function.

### extract closure env variable

_func Get(fn interface{}) (fv *FuncVal, makefunc int)_

```
package main

import (
	"unsafe"

	"github.com/visualfc/funcval"
)

func main() {
	a := 1
	b := "hello"
	c := 10
	fn := func() {
		println(a, b, c)
	}
	c = 20
	fv, _ := funcval.Get(fn)
	type closure struct {
		funcval.FuncVal
		a int
		b string
		c *int
	}
	env := (*closure)(unsafe.Pointer(fv))
	println(env.a, env.b, *env.c)
}

```
