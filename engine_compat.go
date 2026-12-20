package wren

import "github.com/tristanisham/wren/compat"

type compatEngine struct{ vm *compat.VM }

func newEngine(c callbacks) (engine, error) {
	cfg := compat.Config{
		Write:      c.write,
		LoadModule: c.load,
		Error: func(kind compat.ErrorType, module string, line int, message string) {
			c.diagnostic(Diagnostic{Kind: DiagnosticKind(kind), Module: module, Line: line, Message: message})
		},
	}
	if c.resolve != nil {
		cfg.ResolveModule = func(importer, requested string) string {
			name, ok := c.resolve(importer, requested)
			if !ok {
				return ""
			}
			return name
		}
	}
	if c.foreign != nil {
		cfg.BindForeignMethod = func(module, class string, static bool, signature string) func(*compat.VM) {
			if f := c.foreign(ForeignMethod{Module: module, Class: class, Signature: signature, Static: static}); f != nil {
				return func(*compat.VM) { f() }
			}
			return nil
		}
	}
	vm, err := compat.NewVM(cfg)
	if err != nil {
		return nil, err
	}
	return &compatEngine{vm: vm}, nil
}

func (e *compatEngine) interpret(module, source string) int {
	return int(e.vm.Interpret(module, source))
}

func (e *compatEngine) call(signature string) int {
	h := e.vm.MakeCallHandle(signature)
	defer e.vm.ReleaseHandle(h)
	return int(e.vm.Call(h))
}

func (e *compatEngine) close()                     { e.vm.Close() }
func (e *compatEngine) ensureSlots(n int)          { e.vm.EnsureSlots(n) }
func (e *compatEngine) slotCount() int             { return e.vm.GetSlotCount() }
func (e *compatEngine) slotType(i int) int         { return int(e.vm.GetSlotType(i)) }
func (e *compatEngine) getBool(i int) bool         { return e.vm.GetSlotBool(i) }
func (e *compatEngine) getNumber(i int) float64    { return e.vm.GetSlotDouble(i) }
func (e *compatEngine) getBytes(i int) []byte      { return e.vm.GetSlotBytes(i) }
func (e *compatEngine) setNull(i int)              { e.vm.SetSlotNull(i) }
func (e *compatEngine) setBool(i int, x bool)      { e.vm.SetSlotBool(i, x) }
func (e *compatEngine) setNumber(i int, x float64) { e.vm.SetSlotDouble(i, x) }
func (e *compatEngine) setBytes(i int, x []byte)   { e.vm.SetSlotBytes(i, x) }
func (e *compatEngine) hasModule(m string) bool    { return e.vm.HasModule(m) }
func (e *compatEngine) hasVariable(m, n string) bool {
	return e.vm.HasVariable(m, n)
}
func (e *compatEngine) getVariable(m, n string, i int) { e.vm.GetVariable(m, n, i) }
func (e *compatEngine) abortFiber(i int)               { e.vm.AbortFiber(i) }

func (e *compatEngine) capture(slot int) rawRef {
	h := e.vm.GetSlotHandle(slot)
	return rawRef{
		set:     func(i int) { e.vm.SetSlotHandle(i, h) },
		release: func() { e.vm.ReleaseHandle(h) },
	}
}
