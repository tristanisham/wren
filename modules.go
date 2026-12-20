package wren

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// Loader retrieves Wren source by canonical module name. fs.ErrNotExist
// declines an import and lets Wren look for a built-in module.
type Loader func(name string) (source string, err error)

// FSLoader reads modules from filesystem using slash-separated module names.
// It adds .wren when the name has no .wren suffix. It rejects absolute paths,
// traversal outside the root, and backslashes. A host that needs real filesystem
// confinement must also supply an fs.FS that cannot escape through symlinks.
func FSLoader(filesystem fs.FS) Loader {
	return func(name string) (string, error) {
		if filesystem == nil || name == "." || !fs.ValidPath(name) || strings.ContainsAny(name, "\\\x00") {
			return "", fmt.Errorf("module %q: %w", name, fs.ErrInvalid)
		}
		if !strings.HasSuffix(name, ".wren") {
			name += ".wren"
		}
		b, err := fs.ReadFile(filesystem, name)
		return string(b), err
	}
}

// ResolveRelative resolves ./ and ../ imports against the importing module.
// Bare names are kept as-is, including Wren's optional built-in modules.
func ResolveRelative(importer, requested string) (string, error) {
	switch {
	case strings.HasPrefix(requested, "./"), strings.HasPrefix(requested, "../"):
		requested = path.Join(path.Dir(importer), requested)
	}
	if requested == "." || !fs.ValidPath(requested) || strings.ContainsAny(requested, "\\\x00") {
		return "", fmt.Errorf("module %q: %w", requested, fs.ErrInvalid)
	}
	return requested, nil
}
