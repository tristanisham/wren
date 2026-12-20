// Package wren embeds the Wren scripting language in Go. It keeps Wren source
// compatibility while providing Go values, errors, module resolution, and
// foreign method bindings instead of exposing the VM's slot-based C API.
//
// A VM is stateful and not safe for concurrent use. Host callbacks run
// synchronously and must not reenter their VM. A VM is not an execution sandbox:
// only run scripts you trust and expose only the host capabilities they need.
package wren
