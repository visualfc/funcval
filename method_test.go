package funcval_test

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/visualfc/funcval"
)

func increment(n int) int { return n + 1 }

type counter struct{ n int }

func (c counter) add(n int) int { return c.n + n }

func (c *counter) invoke(args []reflect.Value) []reflect.Value {
	return []reflect.Value{reflect.ValueOf(c.add(int(args[0].Int())))}
}

func TestFunctionEntries(t *testing.T) {
	requireSupport(t)
	for _, fn := range []func(int) int{increment, counter{41}.add} {
		fv, wrappers := funcval.Get(fn)
		if fv == nil || wrappers != 0 || fv.Fn != reflect.ValueOf(fn).Pointer() {
			t.Fatalf("Get(%T) = (%v, %d); want the original entry and no wrappers", fn, fv, wrappers)
		}
	}
}

func TestMakeFuncBoundReceiver(t *testing.T) {
	requireSupport(t)
	c := &counter{41}
	method := c.invoke
	wrapped := reflect.MakeFunc(reflect.TypeOf(increment), method).Interface().(func(int) int)
	fv, wrappers := funcval.Get(wrapped)
	if fv == nil || wrappers != 1 || fv.Fn != reflect.ValueOf(method).Pointer() {
		t.Fatalf("Get(wrapped) = (%v, %d); want the bound method entry and one wrapper", fv, wrappers)
	}
	closure := (*struct {
		funcval.FuncVal
		receiver *counter
	})(unsafe.Pointer(fv))
	if closure.receiver != c {
		t.Fatalf("receiver = %p, want %p", closure.receiver, c)
	}
	if got := wrapped(1); got != 42 {
		t.Fatalf("wrapped(1) = %d, want 42", got)
	}
}
