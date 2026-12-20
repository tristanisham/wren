package wren

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
)

// Config controls how Wren interacts with Go. By default, output is discarded
// and only built-in modules are available.
type Config struct {
	Output        io.Writer
	LoadModule    Loader
	ResolveModule func(importer, requested string) (string, error)
	Foreign       map[ForeignMethod]HostFunc
}

// ForeignMethod identifies a foreign declaration in Wren. Signature uses Wren's
// signature syntax: for example hello(_), a getter such as name, or a setter
// such as name=(_).
type ForeignMethod struct {
	Module    string
	Class     string
	Signature string
	Static    bool
}

// HostFunc implements a foreign Wren method. The receiver and arguments are
// borrowed for the duration of the call. A nil result denotes Wren null.
// Returning an error aborts the current fiber, which Wren can catch.
type HostFunc func(receiver Value, args []Value) (Value, error)

// VM owns a Wren interpreter, its loaded modules, and its references. Use New
// to create it. The zero value is closed.
type VM struct {
	engine     engine
	refs       map[*Reference]rawRef
	active     bool
	diagnostic []Diagnostic
	hostErr    error
}

// New constructs an isolated Wren VM. Call Close when done.
func New(config Config) (*VM, error) { return newVM(config, newEngine) }

func newVM(config Config, factory func(callbacks) (engine, error)) (*VM, error) {
	v := &VM{refs: make(map[*Reference]rawRef)}
	foreign := make(map[ForeignMethod]HostFunc, len(config.Foreign))
	for method, f := range config.Foreign {
		if !validName(method.Module) || !validName(method.Class) || !validName(method.Signature) || f == nil {
			return nil, fmt.Errorf("wren: invalid foreign binding: %+v", method)
		}
		foreign[method] = f
	}
	c := callbacks{diagnostic: func(d Diagnostic) {
		v.diagnostic = append(v.diagnostic, d)
	}}
	if config.Output != nil {
		c.write = func(text string) {
			if v.hostErr != nil {
				return
			}
			n, err := io.WriteString(config.Output, text)
			if err == nil && n != len(text) {
				err = io.ErrShortWrite
			}
			if err != nil {
				v.hostErr = fmt.Errorf("wren: write output: %w", err)
			}
		}
	}
	if config.LoadModule != nil {
		c.load = func(name string) (string, bool) {
			source, err := config.LoadModule(name)
			if err == nil && strings.IndexByte(source, 0) >= 0 {
				err = errors.New("module source contains NUL")
			}
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				v.hostErr = errors.Join(v.hostErr, fmt.Errorf("wren: load %q: %w", name, err))
			}
			return source, err == nil
		}
	}
	if config.ResolveModule != nil {
		c.resolve = func(importer, requested string) (string, bool) {
			name, err := config.ResolveModule(importer, requested)
			if err == nil && !validName(name) {
				err = errors.New("module name must be nonempty and contain no NUL")
			}
			if err != nil {
				v.hostErr = errors.Join(v.hostErr, fmt.Errorf("wren: resolve %q: %w", requested, err))
			}
			return name, err == nil
		}
	}
	if len(foreign) != 0 {
		c.foreign = func(method ForeignMethod) func() {
			if f := foreign[method]; f != nil {
				return func() { v.invokeForeign(f) }
			}
			return nil
		}
	}
	e, err := factory(c)
	if err != nil {
		return nil, err
	}
	v.engine = e
	return v, nil
}

// Run compiles and executes source within the named module. Later Run calls can
// add declarations to that module, and Get can retrieve its bindings.
func (v *VM) Run(module, source string) error {
	if err := v.enter(); err != nil {
		return err
	}
	defer v.leave()
	if !validName(module) || strings.IndexByte(source, 0) >= 0 {
		return errors.New("wren: module must be nonempty; module and source must not contain NUL")
	}
	return v.result(v.engine.interpret(module, source))
}

// Get looks up a module-level variable. An absent module or variable returns
// ErrUndefined. A result of type *Reference is tied to this VM.
func (v *VM) Get(module, name string) (Value, error) {
	if err := v.enter(); err != nil {
		return nil, err
	}
	defer v.leave()
	if !validName(module) || !validName(name) {
		return nil, errors.New("wren: module and variable names must be nonempty and contain no NUL")
	}
	if !v.engine.hasModule(module) || !v.engine.hasVariable(module, name) {
		return nil, fmt.Errorf("%w: %s in %s", ErrUndefined, name, module)
	}
	v.engine.ensureSlots(1)
	v.engine.getVariable(module, name, 0)
	return v.value(0), nil
}

// Invoke calls an ordinary Wren method by name. The method signature is
// inferred from the number of arguments. Use Call for operators and subscripts.
func (v *VM) Invoke(receiver Value, method string, args ...Value) (Value, error) {
	if !identifier(method) || len(args) > 16 {
		return nil, fmt.Errorf("wren: invalid method %q or more than 16 arguments", method)
	}
	signature := method + "()"
	if len(args) != 0 {
		signature = method + "(_" + strings.Repeat(",_", len(args)-1) + ")"
	}
	return v.Call(receiver, signature, args...)
}

// Property reads a named Wren property.
func (v *VM) Property(receiver Value, name string) (Value, error) {
	if !identifier(name) {
		return nil, fmt.Errorf("wren: invalid property %q", name)
	}
	return v.Call(receiver, name)
}

// Call invokes a Wren signature on a receiver. For instance, Call(class,
// "make(_)", Number(2)) invokes make(2), while Call(object, "name") reads the
// name getter. Signature uses Wren's method syntax. Calls and script execution
// return independent diagnostic snapshots.
func (v *VM) Call(receiver Value, signature string, args ...Value) (Value, error) {
	if err := v.enter(); err != nil {
		return nil, err
	}
	defer v.leave()
	arity, ok := signatureArity(signature)
	if !ok {
		return nil, fmt.Errorf("wren: invalid call signature %q", signature)
	}
	if len(args) != arity {
		return nil, fmt.Errorf("wren: %s wants %d arguments, got %d", signature, arity, len(args))
	}
	v.engine.ensureSlots(1 + len(args))
	if err := v.assign(0, receiver); err != nil {
		return nil, fmt.Errorf("wren: receiver: %w", err)
	}
	for i, arg := range args {
		if err := v.assign(i+1, arg); err != nil {
			return nil, fmt.Errorf("wren: argument %d: %w", i, err)
		}
	}
	if err := v.result(v.engine.call(signature)); err != nil {
		return nil, err
	}
	return v.value(0), nil
}

// Close releases all references and the VM. It can be called repeatedly, but
// not while a script or host callback is executing.
func (v *VM) Close() error {
	if v == nil || v.engine == nil {
		return nil
	}
	if v.active {
		return ErrBusy
	}
	for r := range v.refs {
		v.release(r)
	}
	v.engine.close()
	v.engine = nil
	return nil
}

func (v *VM) enter() error {
	if v == nil || v.engine == nil {
		return ErrClosed
	}
	if v.active {
		return ErrBusy
	}
	v.active = true
	v.hostErr = nil
	v.diagnostic = v.diagnostic[:0]
	return nil
}

func (v *VM) leave() { v.active = false }

func (v *VM) result(result int) error {
	var kind error
	switch result {
	case 0:
		return v.hostErr
	case 1:
		kind = ErrCompile
	default:
		kind = ErrRuntime
	}
	err := &ScriptError{Kind: kind, Diagnostics: append([]Diagnostic(nil), v.diagnostic...)}
	if v.hostErr != nil {
		return errors.Join(err, v.hostErr)
	}
	return err
}

func (v *VM) value(slot int) Value {
	switch v.engine.slotType(slot) {
	case slotBool:
		return Bool(v.engine.getBool(slot))
	case slotNumber:
		return Number(v.engine.getNumber(slot))
	case slotNull:
		return nil
	case slotString:
		return String(v.engine.getBytes(slot))
	default:
		r := &Reference{owner: v}
		v.refs[r] = v.engine.capture(slot)
		return r
	}
}

func (v *VM) assign(slot int, value Value) error {
	switch value := value.(type) {
	case nil:
		v.engine.setNull(slot)
	case Bool:
		v.engine.setBool(slot, bool(value))
	case Number:
		v.engine.setNumber(slot, float64(value))
	case String:
		v.engine.setBytes(slot, []byte(value))
	case *Reference:
		if value == nil || value.owner != v {
			return ErrReference
		}
		h, found := v.refs[value]
		if !found {
			return ErrReference
		}
		h.set(slot)
	default:
		return fmt.Errorf("wren: unsupported Go value %T", value)
	}
	return nil
}

func (v *VM) release(r *Reference) {
	if h, found := v.refs[r]; found {
		delete(v.refs, r)
		h.release()
	}
	r.owner = nil
}

func (v *VM) invokeForeign(f HostFunc) {
	count := v.engine.slotCount()
	if count == 0 {
		return
	}
	args := make([]Value, count-1)
	receiver := v.value(0)
	if r, ok := receiver.(*Reference); ok {
		defer v.release(r)
	}
	for i := range args {
		args[i] = v.value(i + 1)
		if r, ok := args[i].(*Reference); ok {
			defer v.release(r)
		}
	}
	ret, err := f(receiver, args)
	if err == nil {
		err = v.assign(0, ret)
	}
	if err != nil {
		v.engine.setBytes(0, []byte(err.Error()))
		v.engine.abortFiber(0)
	}
}

func validName(s string) bool {
	return s != "" && strings.IndexByte(s, 0) < 0
}
