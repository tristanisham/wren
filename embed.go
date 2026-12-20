package wren

import _ "embed"

// The Wren-language halves of the core library and the optional modules are
// the same files the C implementation compiles in.

//go:embed src/vm/wren_core.wren
var coreModuleSource string

//go:embed src/optional/wren_opt_meta.wren
var metaSource string

//go:embed src/optional/wren_opt_random.wren
var randomSource string
