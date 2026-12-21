package wren

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"sync"

	"github.com/tristanisham/wren/internal/vm"
)

// VM runs Wren code. Create one with New and release it with Close.
//
// A VM is not safe for concurrent use: use it from one goroutine at a time.
// Separate VMs are independent and may run in parallel.
type VM struct {
	vm  *vm.VM
	ctx context.Context // bounds every run; see NewWithContext

	out     io.Writer
	load    func(name string) (string, error)
	resolve func(importer, name string) string

	classes map[classKey]*Class
	methods map[methodKey]binding

	callHandles map[string]*vm.Handle
	handles     map[*Handle]struct{} // handles to release in Close
	temps       []*Handle            // argument handles of the running Func

	running bool
	closed  bool

	// Collected while Wren code runs.
	diags  []Diagnostic
	rtErr  *RuntimeError
	goErrs []error // errors from Funcs, constructors and the module loader
}

type classKey struct{ module, class string }

type methodKey struct {
	module, class string
	static        bool
	signature     string
}

// Option configures a VM.
type Option func(*VM)

// WithOutput sets where System.print and System.write write. The default
// is os.Stdout. Write errors are ignored.
func WithOutput(w io.Writer) Option {
	return func(v *VM) { v.out = w }
}

// WithModules makes import load modules from fsys: the module "a/b" is the
// file "a/b.wren". With the default resolver, an import of "./x" or "../x"
// is relative to the importing module's name. The built-in modules "meta"
// and "random" are always available.
func WithModules(fsys fs.FS) Option {
	return WithModuleLoader(func(name string) (string, error) {
		b, err := fs.ReadFile(fsys, name+".wren")
		return string(b), err
	})
}

// WithModuleLoader sets the function import uses to get a module's source.
// An error makes the import fail with Wren's "Could not load module" runtime
// error; the RuntimeError then wraps the loader's error, unless Wren code
// catches it.
func WithModuleLoader(load func(name string) (source string, err error)) Option {
	return func(v *VM) { v.load = load }
}

// WithModuleResolver sets how an import's name is turned into a module name,
// given the name of the importing module. The default resolves names that
// start with "./" or "../" against the importer's name with path.Join, and
// leaves other names alone.
func WithModuleResolver(resolve func(importer, name string) string) Option {
	return func(v *VM) { v.resolve = resolve }
}

// DefaultResolve is the default module resolver (see WithModuleResolver).
func DefaultResolve(importer, name string) string {
	if strings.HasPrefix(name, "./") || strings.HasPrefix(name, "../") {
		return path.Join(path.Dir(importer), name)
	}
	return name
}

// New returns a new VM that is not bound to a context: its code runs until
// it finishes, unless a call is given a context of its own, as with
// InterpretContext. It is NewWithContext with context.Background().
func New(opts ...Option) *VM {
	return NewWithContext(context.Background(), opts...)
}

// NewWithContext returns a new VM bound to ctx. When ctx is done, Wren code
// running in the VM is stopped, as if every call had been given ctx (see
// InterpretContext), and later calls that would run Wren code return
// ctx.Err() without running it. Per-call contexts still apply: code stops
// when either context is done.
//
// The VM is not closed when ctx is done; call Close as usual. Funcs can get
// ctx with VM.Context, for example to stop Go work they are blocked in.
func NewWithContext(ctx context.Context, opts ...Option) *VM {
	if ctx == nil {
		panic("wren: nil Context")
	}
	v := &VM{
		ctx:         ctx,
		out:         os.Stdout,
		resolve:     DefaultResolve,
		classes:     map[classKey]*Class{},
		methods:     map[methodKey]binding{},
		callHandles: map[string]*vm.Handle{},
		handles:     map[*Handle]struct{}{},
	}
	for _, opt := range opts {
		opt(v)
	}

	var cfg vm.Configuration
	vm.InitConfiguration(&cfg)
	cfg.WriteFn = func(_ *vm.VM, text string) {
		if v.out != nil {
			io.WriteString(v.out, text)
		}
	}
	cfg.ErrorFn = v.onError
	cfg.ResolveModuleFn = func(_ *vm.VM, importer, name string) (string, bool) {
		return v.resolve(importer, name), true
	}
	cfg.LoadModuleFn = v.loadModule
	cfg.BindForeignClassFn = v.bindClass
	cfg.BindForeignMethodFn = v.bindMethod
	v.vm = vm.NewVM(&cfg)
	return v
}

// Context returns the context the VM was created with (see NewWithContext);
// for a VM made with New it is context.Background().
func (v *VM) Context() context.Context { return v.ctx }

// Close releases the VM. It runs the Finalize function of every foreign
// object still alive. Handles of the VM become invalid.
func (v *VM) Close() error {
	if v.closed {
		return nil
	}
	if v.running {
		return ErrReentrant
	}
	for h := range v.handles {
		h.Release()
	}
	for _, ch := range v.callHandles {
		v.vm.ReleaseHandle(ch)
	}
	v.callHandles = nil
	v.vm.Free()
	v.closed = true
	return nil
}

// Interpret runs source as the module named module, creating the module if
// it does not exist yet (a second call with the same name runs more code in
// the same module). It returns a *CompileError if the source does not
// compile and a *RuntimeError if it aborts with an error.
func (v *VM) Interpret(module, source string) error {
	return v.InterpretContext(context.Background(), module, source)
}

// InterpretContext is like Interpret, but also stops the Wren code when ctx
// is done (the VM's own context, from NewWithContext, applies either way).
// The code is stopped the next time it loops or calls a method written
// in Wren, with a *RuntimeError that wraps the Err of the context that was
// done first. If the code catches the interruption and finishes anyway, that
// Err is returned. A Func that is running at that moment is not interrupted.
func (v *VM) InterpretContext(ctx context.Context, module, source string) error {
	return v.run(ctx, func() vm.InterpretResult { return v.vm.Interpret(module, source) })
}

// CollectGarbage runs Wren's garbage collector now, which calls the Finalize
// function of foreign objects that are no longer reachable. Memory itself is
// managed by the Go runtime; the VM also collects on its own from time to
// time.
func (v *VM) CollectGarbage() {
	if !v.closed && !v.running {
		v.vm.CollectGarbage()
	}
}

// Lookup returns a handle to the top-level variable name of module, such as
// a class to call methods on.
func (v *VM) Lookup(module, name string) (*Handle, error) {
	if err := v.check(); err != nil {
		return nil, err
	}
	if !v.vm.HasModule(module) {
		return nil, fmt.Errorf("wren: no module %q", module)
	}
	if !v.vm.HasVariable(module, name) {
		return nil, fmt.Errorf("wren: module %q has no variable %q", module, name)
	}
	v.vm.EnsureSlots(1)
	v.vm.GetVariable(module, name, 0)
	return v.newHandle(v.vm.GetSlotHandle(0), false), nil
}

// Variable returns the value of the top-level variable name of module,
// converted to Go as described in the package documentation.
func (v *VM) Variable(module, name string) (any, error) {
	if err := v.check(); err != nil {
		return nil, err
	}
	if !v.vm.HasModule(module) {
		return nil, fmt.Errorf("wren: no module %q", module)
	}
	if !v.vm.HasVariable(module, name) {
		return nil, fmt.Errorf("wren: module %q has no variable %q", module, name)
	}
	v.vm.EnsureSlots(1)
	v.vm.GetVariable(module, name, 0)
	return v.vm.GetSlotGo(0, v.wrapOwned), nil
}

// check returns an error if the VM cannot be used now.
func (v *VM) check() error {
	if v.closed {
		return ErrClosed
	}
	if v.running {
		return ErrReentrant
	}
	return nil
}

// run runs Wren code started by start, watching ctx and the VM's context,
// and turns the result into an error.
func (v *VM) run(ctx context.Context, start func() vm.InterpretResult) error {
	if err := v.check(); err != nil {
		return err
	}
	if err := v.ctx.Err(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	v.running = true
	v.diags, v.rtErr, v.goErrs = nil, nil, nil
	defer func() { v.running = false }()

	// A background context can never interrupt a run. Keep the mutex,
	// channels and callbacks off the normal embedding path.
	var result vm.InterpretResult
	var stopErr error
	if v.ctx.Done() == nil && ctx.Done() == nil {
		result = start()
	} else {
		result, stopErr = v.runInterruptible(ctx, start)
	}
	fired := stopErr != nil

	switch result {
	case vm.ResultSuccess:
		if fired {
			// The code caught the interruption and finished anyway.
			return stopErr
		}
		return nil
	case vm.ResultCompileError:
		return &CompileError{Diagnostics: v.diags}
	}
	e := v.rtErr
	if e == nil {
		e = &RuntimeError{Message: "runtime error"}
	}
	if fired {
		e.causes = append(e.causes, stopErr)
	}
	for _, err := range v.goErrs {
		if err.Error() == e.Message {
			e.causes = append(e.causes, err)
		}
	}
	if len(v.diags) > 0 {
		e.causes = append(e.causes, &CompileError{Diagnostics: v.diags})
	}
	return e
}

func (v *VM) runInterruptible(ctx context.Context, start func() vm.InterpretResult) (vm.InterpretResult, error) {
	// The first context to be done interrupts the code; its Err is the
	// result. stopErr is only read after every watcher has finished.
	var (
		mu      sync.Mutex
		stopErr error
	)
	watch := func(c context.Context) (stop func()) {
		done := make(chan struct{})
		stopWatching := context.AfterFunc(c, func() {
			defer close(done)
			mu.Lock()
			defer mu.Unlock()
			if stopErr == nil {
				stopErr = c.Err()
				v.vm.Interrupt(stopErr.Error())
			}
		})
		return func() {
			if !stopWatching() {
				<-done // the interrupt was requested; wait until it is recorded
			}
		}
	}
	var stops [2]func()
	if v.ctx.Done() != nil {
		stops[0] = watch(v.ctx)
	}
	if ctx.Done() != nil && ctx.Done() != v.ctx.Done() {
		stops[1] = watch(ctx)
	}
	result := start()
	for _, stop := range stops {
		if stop != nil {
			stop()
		}
	}
	v.vm.ClearInterrupt()
	return result, stopErr
}

func (v *VM) onError(_ *vm.VM, typ vm.ErrorType, module string, line int, message string) {
	switch typ {
	case vm.ErrorCompile:
		v.diags = append(v.diags, Diagnostic{Module: module, Line: line, Message: message})
	case vm.ErrorRuntime:
		v.rtErr = &RuntimeError{Message: message}
	case vm.ErrorStackTrace:
		if v.rtErr != nil {
			v.rtErr.Stack = append(v.rtErr.Stack, Frame{Module: module, Line: line, Function: message})
		}
	}
}

func (v *VM) loadModule(_ *vm.VM, name string) (vm.LoadModuleResult, bool) {
	if v.load == nil {
		return vm.LoadModuleResult{}, false
	}
	src, err := v.load(name)
	if err != nil {
		// Wren reports "Could not load module 'name'."; keep the cause.
		v.goErrs = append(v.goErrs, &moduleError{name: name, err: err})
		return vm.LoadModuleResult{}, false
	}
	return vm.LoadModuleResult{Source: src}, true
}

// moduleError carries a module loader's error. Its message matches the
// runtime error Wren reports so that run attaches it.
type moduleError struct {
	name string
	err  error
}

func (e *moduleError) Error() string { return "Could not load module '" + e.name + "'." }
func (e *moduleError) Unwrap() error { return e.err }
