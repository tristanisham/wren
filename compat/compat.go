// Package compat provides Wren's slot-based 0.4 embedding interface in Go.
// A VM is not safe for concurrent use. Call Close when finished.
package compat

import (
	"errors"
	"strings"
	"sync"
	"unsafe"

	"github.com/tristanisham/wren/compat/internal/engine"
	"modernc.org/libc"
	"modernc.org/libc/sys/types"
)

type Result int

const (
	Success Result = iota
	CompileError
	RuntimeError
)

type ErrorType int

const (
	ErrorCompile ErrorType = iota
	ErrorRuntime
	ErrorStackTrace
)

type Type int

const (
	TypeBool Type = iota
	TypeNum
	TypeForeign
	TypeList
	TypeMap
	TypeNull
	TypeString
	TypeUnknown
)

// ForeignClassMethods contains the host's foreign allocation and finalization
// callbacks. A finalizer may not call back into the VM.
type ForeignClassMethods struct {
	Allocate func(*VM)
	Finalize func(data uintptr)
}

type Config struct {
	Write      func(text string)
	Error      func(kind ErrorType, module string, line int, message string)
	LoadModule func(name string) (source string, found bool)
	// An empty result rejects the import.
	ResolveModule     func(importer, requested string) string
	BindForeignMethod func(module, class string, isStatic bool, signature string) func(*VM)
	BindForeignClass  func(module, class string) ForeignClassMethods
	// Reallocate is optional. It must provide malloc/realloc/free semantics using
	// non-Go memory; do not return a Go heap address.
	Reallocate                   func(memory, size uintptr, userData uintptr) uintptr
	InitialHeapSize, MinHeapSize uint64
	HeapGrowthPercent            int32
	UserData                     uintptr
}

// VM owns a Wren instance, its handles and its translated runtime state.
type VM struct {
	ptr uintptr
	tls *libc.TLS
	cfg Config
	// The generated engine stores callback pointers as uintptrs. Roots keep the
	// actual Go function values alive until Wren has finished releasing the VM.
	roots   []any
	handles map[*Handle]struct{}
}

type Handle struct {
	vm   *VM
	ptr  uintptr
	call bool
}

var instances sync.Map // map[uintptr]*VM; callbacks enter with the C-style VM address

func VersionNumber() int { return int(engine.XwrenGetVersionNumber(nil)) }

// funcval uses the same function-value representation as the generated engine.
func funcval(f any) uintptr { return (*[2]uintptr)(unsafe.Pointer(&f))[1] }

func (v *VM) keep(f any) uintptr {
	v.roots = append(v.roots, f)
	return funcval(f)
}

func find(ptr uintptr) *VM {
	if v, ok := instances.Load(ptr); ok {
		return v.(*VM)
	}
	return nil
}

func writeCallback(_ *libc.TLS, ptr, text uintptr) {
	if v := find(ptr); v != nil {
		v.cfg.Write(libc.GoString(text))
	}
}

func errorCallback(_ *libc.TLS, ptr uintptr, kind int32, module uintptr, line int32, msg uintptr) {
	if v := find(ptr); v != nil {
		v.cfg.Error(ErrorType(kind), libc.GoString(module), int(line), libc.GoString(msg))
	}
}

func loadCallback(_ *libc.TLS, ptr, name uintptr) engine.WrenLoadModuleResult {
	v := find(ptr)
	if v == nil {
		return engine.WrenLoadModuleResult{}
	}
	s, ok := v.cfg.LoadModule(libc.GoString(name))
	if !ok || strings.ContainsRune(s, 0) {
		return engine.WrenLoadModuleResult{}
	}
	return engine.WrenLoadModuleResult{Fsource: cstring(s), FonComplete: funcval(loadComplete)}
}

func loadComplete(tls *libc.TLS, _, _ uintptr, result engine.WrenLoadModuleResult) {
	libc.Xfree(tls, result.Fsource)
}

func resolveCallback(_ *libc.TLS, ptr, importer, name uintptr) uintptr {
	original := libc.GoString(name)
	v := find(ptr)
	if v == nil {
		return name
	}
	resolved := v.cfg.ResolveModule(libc.GoString(importer), original)
	if resolved == "" || strings.ContainsRune(resolved, 0) {
		return 0
	}
	if resolved == original {
		return name
	}
	// Wren owns the newly allocated name, including when the host supplies a
	// custom allocator.
	if v.cfg.Reallocate != nil {
		p := v.cfg.Reallocate(0, uintptr(len(resolved)+1), v.GetUserData())
		if p == 0 {
			panic("wren: module-name allocation failed")
		}
		b := memory(p, len(resolved)+1)
		copy(b, resolved)
		b[len(resolved)] = 0
		return p
	}
	return cstring(resolved)
}

func bindMethod(_ *libc.TLS, ptr, module, class uintptr, static uint8, signature uintptr) uintptr {
	v := find(ptr)
	if v == nil {
		return 0
	}
	method := v.cfg.BindForeignMethod(libc.GoString(module), libc.GoString(class), static != 0, libc.GoString(signature))
	if method == nil {
		return 0
	}
	return v.keep(func(_ *libc.TLS, _ uintptr) { method(v) })
}

func bindClass(_ *libc.TLS, ptr, module, class uintptr) engine.WrenForeignClassMethods {
	var out engine.WrenForeignClassMethods
	v := find(ptr)
	if v == nil {
		return out
	}
	m := v.cfg.BindForeignClass(libc.GoString(module), libc.GoString(class))
	if m.Allocate != nil {
		out.Fallocate = v.keep(func(_ *libc.TLS, _ uintptr) { m.Allocate(v) })
	}
	if m.Finalize != nil {
		out.Ffinalize = v.keep(func(_ *libc.TLS, p uintptr) { m.Finalize(p) })
	}
	return out
}

func NewVM(cfg Config) (*VM, error) {
	tls := libc.NewTLS()
	v := &VM{tls: tls, cfg: cfg, handles: make(map[*Handle]struct{})}
	p := libc.Xmalloc(tls, types.Size_t(unsafe.Sizeof(engine.WrenConfiguration{})))
	if p == 0 {
		tls.Close()
		return nil, errors.New("wren: allocating configuration")
	}
	defer libc.Xfree(tls, p)
	engine.XwrenInitConfiguration(tls, p)
	c := (*engine.WrenConfiguration)(unsafe.Pointer(p))
	if cfg.Write != nil {
		c.FwriteFn = funcval(writeCallback)
	}
	if cfg.Error != nil {
		c.FerrorFn = funcval(errorCallback)
	}
	if cfg.LoadModule != nil {
		c.FloadModuleFn = funcval(loadCallback)
	}
	if cfg.ResolveModule != nil {
		c.FresolveModuleFn = funcval(resolveCallback)
	}
	if cfg.BindForeignMethod != nil {
		c.FbindForeignMethodFn = funcval(bindMethod)
	}
	if cfg.BindForeignClass != nil {
		c.FbindForeignClassFn = funcval(bindClass)
	}
	if cfg.Reallocate != nil {
		c.FreallocateFn = v.keep(func(_ *libc.TLS, p uintptr, n uint64, userData uintptr) uintptr {
			return cfg.Reallocate(p, uintptr(n), userData)
		})
	}
	if cfg.InitialHeapSize != 0 {
		c.FinitialHeapSize = cfg.InitialHeapSize
	}
	if cfg.MinHeapSize != 0 {
		c.FminHeapSize = cfg.MinHeapSize
	}
	if cfg.HeapGrowthPercent != 0 {
		c.FheapGrowthPercent = cfg.HeapGrowthPercent
	}
	c.FuserData = cfg.UserData
	v.ptr = engine.XwrenNewVM(tls, p)
	if v.ptr == 0 {
		tls.Close()
		return nil, errors.New("wren: allocating VM")
	}
	instances.Store(v.ptr, v)
	return v, nil
}

func (v *VM) Close() {
	if v == nil || v.ptr == 0 {
		return
	}
	for h := range v.handles {
		v.ReleaseHandle(h)
	}
	p := v.ptr
	engine.XwrenFreeVM(v.tls, p)
	instances.Delete(p)
	v.ptr = 0
	v.roots = nil
	v.tls.Close()
}

// Interpret executes source in a named module. Like the C API it accepts
// text without embedded NUL bytes.
func (v *VM) Interpret(module, source string) Result {
	if strings.ContainsRune(module, 0) || strings.ContainsRune(source, 0) {
		if v.cfg.Error != nil {
			v.cfg.Error(ErrorCompile, module, 0, "NUL byte in source or module name")
		}
		return CompileError
	}
	m := cstring(module)
	defer libc.Xfree(v.tls, m)
	s := cstring(source)
	defer libc.Xfree(v.tls, s)
	return Result(engine.XwrenInterpret(v.tls, v.live(), m, s))
}

func (v *VM) live() uintptr {
	if v == nil || v.ptr == 0 {
		panic("wren: VM is closed")
	}
	return v.ptr
}

func cstring(s string) uintptr {
	p, err := libc.CString(s)
	if err != nil {
		panic(err)
	}
	return p
}

func memory(p uintptr, n int) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(p)), n)
}

func cbool(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

func (v *VM) makeHandle(p uintptr, call bool) *Handle {
	h := &Handle{vm: v, ptr: p, call: call}
	v.handles[h] = struct{}{}
	return h
}

func (v *VM) checkedHandle(h *Handle, call bool) uintptr {
	if h == nil || h.ptr == 0 || h.vm != v || h.call != call {
		panic("wren: invalid handle")
	}
	return h.ptr
}

func (v *VM) MakeCallHandle(signature string) *Handle {
	s := cstring(signature)
	defer libc.Xfree(v.tls, s)
	return v.makeHandle(engine.XwrenMakeCallHandle(v.tls, v.live(), s), true)
}
func (v *VM) Call(h *Handle) Result {
	return Result(engine.XwrenCall(v.tls, v.live(), v.checkedHandle(h, true)))
}
func (v *VM) ReleaseHandle(h *Handle) {
	if h == nil || h.ptr == 0 || h.vm != v {
		return
	}
	engine.XwrenReleaseHandle(v.tls, v.live(), h.ptr)
	delete(v.handles, h)
	h.ptr = 0
}
func (v *VM) GetSlotHandle(slot int) *Handle {
	return v.makeHandle(engine.XwrenGetSlotHandle(v.tls, v.live(), int32(slot)), false)
}
func (v *VM) SetSlotHandle(slot int, h *Handle) {
	engine.XwrenSetSlotHandle(v.tls, v.live(), int32(slot), v.checkedHandle(h, false))
}
func (v *VM) GetSlotString(slot int) string {
	return libc.GoString(engine.XwrenGetSlotString(v.tls, v.live(), int32(slot)))
}
func (v *VM) SetSlotString(slot int, s string) {
	p := cstring(s)
	defer libc.Xfree(v.tls, p)
	engine.XwrenSetSlotString(v.tls, v.live(), int32(slot), p)
}
func (v *VM) GetSlotBytes(slot int) []byte {
	l := libc.Xmalloc(v.tls, 4)
	defer libc.Xfree(v.tls, l)
	p := engine.XwrenGetSlotBytes(v.tls, v.live(), int32(slot), l)
	return append([]byte{}, memory(p, int(*(*int32)(unsafe.Pointer(l))))...)
}
func (v *VM) SetSlotBytes(slot int, b []byte) {
	p := libc.Xmalloc(v.tls, types.Size_t(len(b)+1))
	defer libc.Xfree(v.tls, p)
	copy(memory(p, len(b)), b)
	engine.XwrenSetSlotBytes(v.tls, v.live(), int32(slot), p, uint64(len(b)))
}
func (v *VM) SetSlotNewForeign(slot, classSlot int, size uintptr) uintptr {
	return engine.XwrenSetSlotNewForeign(v.tls, v.live(), int32(slot), int32(classSlot), uint64(size))
}
func (v *VM) GetVariable(module, name string, slot int) {
	m := cstring(module)
	defer libc.Xfree(v.tls, m)
	n := cstring(name)
	defer libc.Xfree(v.tls, n)
	engine.XwrenGetVariable(v.tls, v.live(), m, n, int32(slot))
}
func (v *VM) HasModule(module string) bool {
	m := cstring(module)
	defer libc.Xfree(v.tls, m)
	return engine.XwrenHasModule(v.tls, v.live(), m) != 0
}
func (v *VM) HasVariable(module, name string) bool {
	m := cstring(module)
	defer libc.Xfree(v.tls, m)
	n := cstring(name)
	defer libc.Xfree(v.tls, n)
	return engine.XwrenHasModule(v.tls, v.live(), m) != 0 && engine.XwrenHasVariable(v.tls, v.live(), m, n) != 0
}

func (v *VM) CollectGarbage() { engine.XwrenCollectGarbage(v.tls, v.live()) }

func (v *VM) GetSlotCount() int { return int(engine.XwrenGetSlotCount(v.tls, v.live())) }

func (v *VM) EnsureSlots(count int) { engine.XwrenEnsureSlots(v.tls, v.live(), int32(count)) }

func (v *VM) GetSlotType(slot int) Type {
	return Type(engine.XwrenGetSlotType(v.tls, v.live(), int32(slot)))
}

func (v *VM) GetSlotBool(slot int) bool {
	return engine.XwrenGetSlotBool(v.tls, v.live(), int32(slot)) != 0
}

func (v *VM) GetSlotDouble(slot int) float64 {
	return engine.XwrenGetSlotDouble(v.tls, v.live(), int32(slot))
}

func (v *VM) GetSlotForeign(slot int) uintptr {
	return engine.XwrenGetSlotForeign(v.tls, v.live(), int32(slot))
}

func (v *VM) SetSlotBool(slot int, value bool) {
	engine.XwrenSetSlotBool(v.tls, v.live(), int32(slot), cbool(value))
}

func (v *VM) SetSlotDouble(slot int, value float64) {
	engine.XwrenSetSlotDouble(v.tls, v.live(), int32(slot), value)
}

func (v *VM) SetSlotNewList(slot int) { engine.XwrenSetSlotNewList(v.tls, v.live(), int32(slot)) }

func (v *VM) SetSlotNewMap(slot int) { engine.XwrenSetSlotNewMap(v.tls, v.live(), int32(slot)) }

func (v *VM) SetSlotNull(slot int) { engine.XwrenSetSlotNull(v.tls, v.live(), int32(slot)) }

func (v *VM) GetListCount(slot int) int {
	return int(engine.XwrenGetListCount(v.tls, v.live(), int32(slot)))
}

func (v *VM) GetListElement(listSlot int, index int, elementSlot int) {
	engine.XwrenGetListElement(v.tls, v.live(), int32(listSlot), int32(index), int32(elementSlot))
}

func (v *VM) SetListElement(listSlot int, index int, elementSlot int) {
	engine.XwrenSetListElement(v.tls, v.live(), int32(listSlot), int32(index), int32(elementSlot))
}

func (v *VM) InsertInList(listSlot int, index int, elementSlot int) {
	engine.XwrenInsertInList(v.tls, v.live(), int32(listSlot), int32(index), int32(elementSlot))
}

func (v *VM) GetMapCount(slot int) int {
	return int(engine.XwrenGetMapCount(v.tls, v.live(), int32(slot)))
}

func (v *VM) GetMapContainsKey(mapSlot int, keySlot int) bool {
	return engine.XwrenGetMapContainsKey(v.tls, v.live(), int32(mapSlot), int32(keySlot)) != 0
}

func (v *VM) GetMapValue(mapSlot int, keySlot int, valueSlot int) {
	engine.XwrenGetMapValue(v.tls, v.live(), int32(mapSlot), int32(keySlot), int32(valueSlot))
}

func (v *VM) SetMapValue(mapSlot int, keySlot int, valueSlot int) {
	engine.XwrenSetMapValue(v.tls, v.live(), int32(mapSlot), int32(keySlot), int32(valueSlot))
}

func (v *VM) RemoveMapValue(mapSlot int, keySlot int, removedValueSlot int) {
	engine.XwrenRemoveMapValue(v.tls, v.live(), int32(mapSlot), int32(keySlot), int32(removedValueSlot))
}

func (v *VM) AbortFiber(slot int) { engine.XwrenAbortFiber(v.tls, v.live(), int32(slot)) }

func (v *VM) GetUserData() uintptr { return engine.XwrenGetUserData(v.tls, v.live()) }

func (v *VM) SetUserData(data uintptr) { engine.XwrenSetUserData(v.tls, v.live(), data) }
