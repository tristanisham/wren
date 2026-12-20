package compat_test

import (
	"bytes"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/tristanisham/wren/compat"
)

func TestEmbedding(t *testing.T) {
	var out strings.Builder
	var diags []string
	loads, calls := 0, 0
	vm, err := compat.NewVM(compat.Config{
		Write: func(s string) { out.WriteString(s) },
		Error: func(_ compat.ErrorType, _ string, _ int, msg string) { diags = append(diags, msg) },
		ResolveModule: func(from, name string) string {
			if from == "main" && name == "./tools" {
				return "tools"
			}
			return ""
		},
		LoadModule: func(name string) (string, bool) {
			loads++
			if name != "tools" {
				return "", false
			}
			return "var answer = 42", true
		},
		BindForeignMethod: func(module, class string, static bool, signature string) func(*compat.VM) {
			if module != "main" || class != "Host" || !static || signature != "twice(_)" {
				return nil
			}
			return func(vm *compat.VM) {
				calls++
				vm.SetSlotDouble(0, 2*vm.GetSlotDouble(1))
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer vm.Close()
	if vm.HasVariable("missing", "answer") {
		t.Fatal("invented variable")
	}
	if result := vm.Interpret("main", `import "./tools" for answer
class Host {
  foreign static twice(value)
}
System.print(Host.twice(answer))
`); result != compat.Success {
		t.Fatalf("interpret: %v: %v", result, diags)
	}
	if out.String() != "84\n" || loads != 1 || calls != 1 {
		t.Fatalf("output %q, loads %d, calls %d", out.String(), loads, calls)
	}
	if !vm.HasModule("main") || !vm.HasVariable("main", "Host") {
		t.Fatal("missing class")
	}
	vm.EnsureSlots(3)
	vm.GetVariable("main", "Host", 0)
	host := vm.GetSlotHandle(0)
	method := vm.MakeCallHandle("twice(_)")
	defer vm.ReleaseHandle(host)
	defer vm.ReleaseHandle(method)
	vm.CollectGarbage()
	runtime.GC() // the translated engine only holds an integer callback address
	vm.SetSlotHandle(0, host)
	vm.SetSlotDouble(1, 7)
	if vm.Call(method) != compat.Success || vm.GetSlotDouble(0) != 14 {
		t.Fatalf("Go-to-Wren call failed: %v", diags)
	}
	vm.EnsureSlots(3)
	want := []byte{'x', 0, 0xff}
	vm.SetSlotBytes(1, want)
	if got := vm.GetSlotBytes(1); !bytes.Equal(got, want) {
		t.Fatalf("bytes = %v", got)
	}
	vm.SetSlotNewList(0)
	vm.InsertInList(0, -1, 1)
	vm.GetListElement(0, 0, 2)
	if got := vm.GetSlotBytes(2); !bytes.Equal(got, want) {
		t.Fatalf("list bytes = %v", got)
	}
	vm.SetSlotNewMap(0)
	vm.SetSlotString(1, "key")
	vm.SetSlotBool(2, true)
	vm.SetMapValue(0, 1, 2)
	vm.SetSlotNull(2)
	vm.GetMapValue(0, 1, 2)
	if !vm.GetMapContainsKey(0, 1) || !vm.GetSlotBool(2) {
		t.Fatal("map round trip failed")
	}

	if result := vm.Interpret("main", `import "deny"`); result != compat.RuntimeError {
		t.Fatalf("rejected import returned %v", result)
	}
	if len(diags) == 0 || !strings.Contains(diags[0], "Could not resolve module 'deny'") || loads != 1 {
		t.Fatalf("unexpected import rejection: diagnostics=%v loads=%d", diags, loads)
	}
}

func TestIndependentVMs(t *testing.T) {
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out strings.Builder
			vm, err := compat.NewVM(compat.Config{Write: func(s string) { out.WriteString(s) }})
			if err != nil {
				t.Error(err)
				return
			}
			defer vm.Close()
			if result := vm.Interpret("main", `System.print("ok")`); result != compat.Success || out.String() != "ok\n" {
				t.Errorf("VM result %d, output %q", result, out.String())
			}
		}()
	}
	wg.Wait()
}

func TestSeedMatchesLinuxReference(t *testing.T) {
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out strings.Builder
			vm, err := compat.NewVM(compat.Config{Write: func(s string) { out.WriteString(s) }})
			if err != nil {
				t.Error(err)
				return
			}
			defer vm.Close()
			result := vm.Interpret("main", `import "random" for Random
var rng = Random.new(123)
System.print(rng.int())
System.print(rng.int())
System.print(rng.int())
`)
			const linuxC = "4233976191\n3365541850\n3339106215\n"
			if result != compat.Success || out.String() != linuxC {
				t.Errorf("result %d, got %q, want %q", result, out.String(), linuxC)
			}
		}()
	}
	wg.Wait()
}
