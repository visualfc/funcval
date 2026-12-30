# funcval
golang runtime funcval extract

[![Go](https://github.com/visualfc/funcval/workflows/Go/badge.svg)](https://github.com/visualfc/funcval/actions/workflows/go.yml)

### Compiler support

`IsSupport` reports support for `Get` with the gc compiler and with LLGo on
`amd64` and `arm64`, using the existing decoder. The LLGo check is based on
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
