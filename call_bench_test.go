package wren_test

import (
	"testing"

	"github.com/tristanisham/wren"
)

func BenchmarkHandleCall(b *testing.B) {
	v := wren.New()
	defer v.Close()
	if err := v.Interpret("main", "class Calc { static add(a, b) { a + b } }"); err != nil {
		b.Fatal(err)
	}
	calc, err := v.Lookup("main", "Calc")
	if err != nil {
		b.Fatal(err)
	}
	defer calc.Release()
	for b.Loop() {
		if got, err := calc.Call("add(_,_)", 20, 22); err != nil || got != 42.0 {
			b.Fatalf("got %v, err %v", got, err)
		}
	}
}
