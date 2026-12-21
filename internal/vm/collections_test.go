package vm

import (
	"math"
	"slices"
	"testing"
)

// Start packed and compare each operation with a plain Go container. Use
// Value as the key so that signed zeros and NaN payloads stay distinct.
func FuzzCollections(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add([]byte{255, 254, 253, 252, 251, 250, 249, 248})
	f.Fuzz(func(t *testing.T, ops []byte) {
		vm := &VM{}
		m, l := newMap(vm), newList(vm, 0)
		want := make(map[Value]Value)
		var list []Value
		for i := range 32 {
			k := numVal(float64(i))
			mapSet(vm, m, k, k)
			want[k] = k
			listAppend(vm, l, k)
			list = append(list, k)
		}
		if m.dense == nil || l.scalars == nil {
			t.Fatal("expected packed storage")
		}
		obj := newStringVal(vm, "object")
		special := []Value{obj, numVal(math.Copysign(0, -1)), numVal(math.NaN()), numVal(0.25), numVal(1 << 40), trueVal, falseVal, nullVal}
		for _, op := range ops[:min(len(ops), 512)] {
			k := numVal(float64(op % 64))
			if op >= 248 {
				k = special[op-248]
			}
			v := numVal(float64(op))
			if op%13 == 0 {
				v = special[op%8]
			}
			i := int(op) % (len(list) + 1)
			switch op % 4 {
			case 0, 1:
				mapSet(vm, m, k, v)
				want[k] = v
				listInsert(vm, l, v, i)
				list = slices.Insert(list, i, v)
			case 2:
				expected, ok := want[k]
				if !ok {
					expected = nullVal
				}
				if got := mapRemoveKey(vm, m, k); got != expected {
					t.Fatalf("remove %v: got %v, want %v", k, got, expected)
				}
				delete(want, k)
				if i < len(list) {
					if listRemoveAt(l, i) != list[i] {
						t.Fatal("removed wrong list element")
					}
					list = slices.Delete(list, i, i+1)
				}
			case 3:
				if i < len(list) {
					l.set(vm, i, v)
					list[i] = v
				}
			}
			if int(m.count) != len(want) || l.count() != len(list) {
				t.Fatal("wrong collection size")
			}
		}
		for i, v := range list {
			if l.at(i) != v {
				t.Fatalf("list mismatch at %d", i)
			}
		}
		for i := range m.capacity {
			e := m.entryAt(i)
			if e.key.isUndefined() {
				continue
			}
			if v, ok := want[e.key]; !ok || e.value != v || mapGet(m, e.key) != v {
				t.Fatalf("map mismatch for %v", e.key)
			}
			delete(want, e.key)
		}
		if len(want) != 0 {
			t.Fatalf("missed %d keys", len(want))
		}
	})
}

func TestDenseMapTransitions(t *testing.T) {
	vm := &VM{}
	for _, key := range []Value{numVal(math.Copysign(0, -1)), numVal(-1), numVal(1.5), numVal(1 << 32), nullVal, newStringVal(vm, "key")} {
		m := newMap(vm)
		for i := range 256 {
			mapSet(vm, m, numVal(float64(i)), falseVal)
		}
		if m.dense == nil || !mapGet(m, key).isUndefined() {
			t.Fatal("unexpected dense lookup")
		}
		mapSet(vm, m, key, trueVal)
		if m.count != 257 || mapGet(m, key) != trueVal {
			t.Fatal("lost key on expansion")
		}
		for i := range 256 {
			if mapRemoveKey(vm, m, numVal(float64(i))) != falseVal {
				t.Fatalf("lost key %d", i)
			}
		}
	}
	m := newMap(vm)
	for i := range 256 {
		mapSet(vm, m, numVal(float64(i)), nullVal)
	}
	for i := range 255 {
		mapRemoveKey(vm, m, numVal(float64(i)))
	}
	if m.dense != nil || m.count != 1 || mapGet(m, numVal(255)) != nullVal {
		t.Fatal("sparse map did not shrink correctly")
	}
}

func TestHostNaNPayloads(t *testing.T) {
	for _, bits := range []uint64{undefinedBits, nullBits, objBits | uint64(objList), qnan &^ (1 << 51)} {
		v := hostNumber(math.Float64frombits(bits))
		if !v.isNum() || !math.IsNaN(v.asNum()) {
			t.Errorf("NaN %x interpreted as a tag", bits)
		}
	}
}
