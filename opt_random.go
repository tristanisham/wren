package wren

import (
	"encoding/binary"
	"time"
)

// Port of src/optional/wren_opt_random.c.

// The foreign data of a Random instance has the layout of the C struct
//
//	typedef struct { uint32_t state[16]; uint32_t index; } Well512;
//
// stored in native (little-endian) byte order.
const well512Size = 17 * 4

type well512 []byte

func (w well512) state(i uint32) uint32 { return binary.LittleEndian.Uint32(w[i*4:]) }
func (w well512) setState(i uint32, v uint32) {
	binary.LittleEndian.PutUint32(w[i*4:], v)
}
func (w well512) index() uint32     { return binary.LittleEndian.Uint32(w[64:]) }
func (w well512) setIndex(v uint32) { binary.LittleEndian.PutUint32(w[64:], v) }

// advanceState implements the well equidistributed long-period linear PRNG
// (WELL512a).
//
// Code from: http://www.lomont.org/Math/Papers/2008/Lomont_PRNG_2008.pdf
func advanceState(well well512) uint32 {
	var a, b, c, d uint32
	idx := well.index()
	a = well.state(idx)
	c = well.state((idx + 13) & 15)
	b = a ^ c ^ (a << 16) ^ (c << 15)
	c = well.state((idx + 9) & 15)
	c ^= c >> 11
	a = b ^ c
	well.setState(idx, a)
	d = a ^ ((a << 5) & 0xda442d24)

	idx = (idx + 15) & 15
	well.setIndex(idx)
	a = well.state(idx)
	well.setState(idx, a^b^d^(a<<2)^(b<<18)^(c<<28))
	return well.state(idx)
}

// glibcRand reproduces the sequence of glibc's srand()/rand() (the default
// TYPE_3 additive feedback generator), so that seeded Random objects
// produce the same numbers as the C implementation on Linux.
type glibcRand struct {
	buf  []int32
	next int
}

func newGlibcRand(seed uint32) *glibcRand {
	g := &glibcRand{}
	if seed == 0 {
		seed = 1
	}
	r := make([]int32, 344, 344+16)
	r[0] = int32(seed)
	for i := 1; i < 31; i++ {
		word := r[i-1]
		hi := word / 127773
		lo := word % 127773
		word = 16807*lo - 2836*hi
		if word < 0 {
			word += 2147483647
		}
		r[i] = word
	}
	for i := 31; i < 34; i++ {
		r[i] = r[i-31]
	}
	for i := 34; i < 344; i++ {
		r[i] = int32(uint32(r[i-31]) + uint32(r[i-3]))
	}
	g.buf = r
	return g
}

func (g *glibcRand) rand() uint32 {
	i := len(g.buf)
	v := int32(uint32(g.buf[i-31]) + uint32(g.buf[i-3]))
	g.buf = append(g.buf, v)
	return uint32(v) >> 1
}

func randomAllocate(vm *VM) {
	well := well512(vm.SetSlotNewForeign(0, 0, well512Size))
	well.setIndex(0)
}

func randomSeed0(vm *VM) {
	well := well512(vm.GetSlotForeign(0))

	g := newGlibcRand(uint32(time.Now().Unix()))
	for i := uint32(0); i < 16; i++ {
		well.setState(i, g.rand())
	}
}

func randomSeed1(vm *VM) {
	well := well512(vm.GetSlotForeign(0))

	g := newGlibcRand(toUint32(vm.GetSlotDouble(1)))
	for i := uint32(0); i < 16; i++ {
		well.setState(i, g.rand())
	}
}

func randomSeed16(vm *VM) {
	well := well512(vm.GetSlotForeign(0))

	for i := uint32(0); i < 16; i++ {
		well.setState(i, toUint32(vm.GetSlotDouble(int(i)+1)))
	}
}

func randomFloat(vm *VM) {
	well := well512(vm.GetSlotForeign(0))

	// A double has 53 bits of precision in its mantissa, and we'd like to
	// take full advantage of that, so we need 53 bits of random source data.

	// First, start with 32 random bits, shifted to the left 21 bits.
	result := float64(advanceState(well)) * (1 << 21)

	// Then add another 21 random bits.
	result += float64(advanceState(well) & ((1 << 21) - 1))

	// Now we have a number from 0 - (2^53). Divide be the range to get a
	// double from 0 to 1.0 (half-inclusive).
	result /= 9007199254740992.0

	vm.SetSlotDouble(0, result)
}

func randomInt0(vm *VM) {
	well := well512(vm.GetSlotForeign(0))

	vm.SetSlotDouble(0, float64(advanceState(well)))
}

func randomBindForeignClass(vm *VM, module, className string) ForeignClassMethods {
	return ForeignClassMethods{Allocate: randomAllocate}
}

func randomBindForeignMethod(vm *VM, className string, isStatic bool, signature string) ForeignMethodFn {
	switch signature {
	case "<allocate>":
		return randomAllocate
	case "seed_()":
		return randomSeed0
	case "seed_(_)":
		return randomSeed1
	case "seed_(_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_)":
		return randomSeed16
	case "float()":
		return randomFloat
	case "int()":
		return randomInt0
	}
	return nil
}
