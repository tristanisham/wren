package wren

// Port of wren_utils.c.

// SymbolTable maps names to small integer indexes. Lookups are linear in the
// C implementation; an index map is kept alongside to make lookups fast
// without changing the observable numbering.
type SymbolTable struct {
	data  []*ObjString
	index map[string]int
}

func (t *SymbolTable) count() int { return len(t.data) }

func (t *SymbolTable) add(vm *VM, name string) int {
	symbol := newString(vm, name)
	t.data = append(t.data, symbol)
	if t.index == nil {
		t.index = make(map[string]int)
	}
	if _, ok := t.index[name]; !ok {
		t.index[name] = len(t.data) - 1
	}
	return len(t.data) - 1
}

func (t *SymbolTable) ensure(vm *VM, name string) int {
	if existing := t.find(name); existing != -1 {
		return existing
	}
	return t.add(vm, name)
}

func (t *SymbolTable) find(name string) int {
	if t.index == nil {
		return -1
	}
	if i, ok := t.index[name]; ok {
		return i
	}
	return -1
}

func (t *SymbolTable) clear() {
	t.data = nil
	t.index = nil
}

func utf8EncodeNumBytes(value int) int {
	if value <= 0x7f {
		return 1
	}
	if value <= 0x7ff {
		return 2
	}
	if value <= 0xffff {
		return 3
	}
	if value <= 0x10ffff {
		return 4
	}
	return 0
}

// utf8Encode appends the UTF-8 encoding of value to bytes.
func utf8Encode(value int, bytes []byte) []byte {
	switch {
	case value <= 0x7f:
		// Single byte (i.e. fits in ASCII).
		return append(bytes, byte(value&0x7f))
	case value <= 0x7ff:
		// Two byte sequence: 110xxxxx 10xxxxxx.
		return append(bytes,
			byte(0xc0|((value&0x7c0)>>6)),
			byte(0x80|(value&0x3f)))
	case value <= 0xffff:
		// Three byte sequence: 1110xxxx 10xxxxxx 10xxxxxx.
		return append(bytes,
			byte(0xe0|((value&0xf000)>>12)),
			byte(0x80|((value&0xfc0)>>6)),
			byte(0x80|(value&0x3f)))
	case value <= 0x10ffff:
		// Four byte sequence: 11110xxx 10xxxxxx 10xxxxxx 10xxxxxx.
		return append(bytes,
			byte(0xf0|((value&0x1c0000)>>18)),
			byte(0x80|((value&0x3f000)>>12)),
			byte(0x80|((value&0xfc0)>>6)),
			byte(0x80|(value&0x3f)))
	}
	panic("unreachable")
}

// utf8Decode decodes the UTF-8 sequence starting at the beginning of bytes.
// Returns -1 if the bytes are not a valid UTF-8 sequence.
func utf8Decode(bytes string) int {
	b := bytes[0]
	if b <= 0x7f {
		return int(b)
	}

	var value int
	var remainingBytes int
	switch {
	case b&0xe0 == 0xc0:
		value = int(b & 0x1f)
		remainingBytes = 1
	case b&0xf0 == 0xe0:
		value = int(b & 0x0f)
		remainingBytes = 2
	case b&0xf8 == 0xf0:
		value = int(b & 0x07)
		remainingBytes = 3
	default:
		// Invalid UTF-8 sequence.
		return -1
	}

	// Don't read past the end of the buffer on truncated UTF-8.
	if remainingBytes > len(bytes)-1 {
		return -1
	}

	for i := 1; i <= remainingBytes; i++ {
		// Valid UTF-8 continuation bytes look like 0b10xxxxxx.
		if bytes[i]&0xc0 != 0x80 {
			return -1
		}
		value = value<<6 | int(bytes[i]&0x3f)
	}
	return value
}

func utf8DecodeNumBytes(b byte) int {
	// If the byte starts with 10xxxxx, it's the middle of a UTF-8 sequence,
	// so don't count it at all.
	if b&0xc0 == 0x80 {
		return 0
	}
	// The first byte's high bits tell us how many bytes are in the UTF-8
	// sequence.
	if b&0xf8 == 0xf0 {
		return 4
	}
	if b&0xf0 == 0xe0 {
		return 3
	}
	if b&0xe0 == 0xc0 {
		return 2
	}
	return 1
}

func powerOf2Ceil(n int) int {
	n--
	n |= n >> 1
	n |= n >> 2
	n |= n >> 4
	n |= n >> 8
	n |= n >> 16
	n++
	return n
}

// validateIndexRaw returns the index if it is valid (negative values count
// from the end), or -1.
func validateIndexRaw(count int, value int64) int {
	if value < 0 {
		value = int64(count) + value
	}
	if value >= 0 && value < int64(count) {
		return int(value)
	}
	return -1
}
