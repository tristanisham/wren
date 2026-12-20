package vm

import wrensrc "github.com/tristanisham/wren/src"

// The Wren-language halves of the core library and the optional modules are
// the same files the C implementation compiles in.
var (
	coreModuleSource = wrensrc.Core
	metaSource       = wrensrc.Meta
	randomSource     = wrensrc.Random
)
