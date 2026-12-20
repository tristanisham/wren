// Package wrensrc embeds the Wren-language sources of the core library and
// the optional modules, the same files the C implementation compiles in, for
// the Go implementation in internal/vm.
package wrensrc

import _ "embed"

// Core is the Wren half of the core library (src/vm/wren_core.wren).
//
//go:embed vm/wren_core.wren
var Core string

// Meta is the optional meta module (src/optional/wren_opt_meta.wren).
//
//go:embed optional/wren_opt_meta.wren
var Meta string

// Random is the optional random module (src/optional/wren_opt_random.wren).
//
//go:embed optional/wren_opt_random.wren
var Random string
