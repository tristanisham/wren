package vm

import (
	"testing"
	"unsafe"
)

// Value.header converts an object pointer to *Obj, which is only valid if
// every object type embeds Obj as its first field.
func TestObjHeaderFirst(t *testing.T) {
	offsets := map[string]uintptr{
		"ObjClass":    unsafe.Offsetof(ObjClass{}.Obj),
		"ObjClosure":  unsafe.Offsetof(ObjClosure{}.Obj),
		"ObjFiber":    unsafe.Offsetof(ObjFiber{}.Obj),
		"ObjFn":       unsafe.Offsetof(ObjFn{}.Obj),
		"ObjForeign":  unsafe.Offsetof(ObjForeign{}.Obj),
		"ObjInstance": unsafe.Offsetof(ObjInstance{}.Obj),
		"ObjList":     unsafe.Offsetof(ObjList{}.Obj),
		"ObjMap":      unsafe.Offsetof(ObjMap{}.Obj),
		"ObjModule":   unsafe.Offsetof(ObjModule{}.Obj),
		"ObjRange":    unsafe.Offsetof(ObjRange{}.Obj),
		"ObjString":   unsafe.Offsetof(ObjString{}.Obj),
		"ObjUpvalue":  unsafe.Offsetof(ObjUpvalue{}.Obj),
	}
	for name, off := range offsets {
		if off != 0 {
			t.Errorf("%s.Obj is at offset %d, want 0", name, off)
		}
	}
	if n, want := unsafe.Sizeof(Value{}), unsafe.Sizeof(uintptr(0))+8; n != want {
		t.Errorf("Value is %d bytes, want %d (a pointer and a uint64)", n, want)
	}
	// Every ObjType must fit in objTypeMask.
	if int(objUpvalue) > objTypeMask {
		t.Error("ObjType does not fit in objTypeMask")
	}
}
