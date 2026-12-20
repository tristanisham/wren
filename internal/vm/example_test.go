package vm_test

import (
	"fmt"

	wren "github.com/tristanisham/wren/internal/vm"
)

func Example() {
	var config wren.Configuration
	wren.InitConfiguration(&config)
	config.WriteFn = func(vm *wren.VM, text string) { fmt.Print(text) }
	config.ErrorFn = func(vm *wren.VM, typ wren.ErrorType, module string, line int, message string) {
		fmt.Printf("error: [%s line %d] %s\n", module, line, message)
	}

	vm := wren.NewVM(&config)
	defer vm.Free()

	vm.Interpret("main", `
class Greeter {
  static greet(name) { "Hello, %(name)!" }
}
System.print(Greeter.greet("Go"))
`)

	// Call a Wren method from Go.
	vm.EnsureSlots(2)
	vm.GetVariable("main", "Greeter", 0)
	greet := vm.MakeCallHandle("greet(_)")
	defer vm.ReleaseHandle(greet)
	vm.SetSlotString(1, "embedder")
	vm.Call(greet)
	fmt.Println(vm.GetSlotString(0))

	// Output:
	// Hello, Go!
	// Hello, embedder!
}
