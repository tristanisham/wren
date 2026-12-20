package wren

import "strings"

// Validate before passing signatures to Wren: its handle constructor assumes
// a valid signature and asserts on some bad input. Accept ordinary methods,
// setters, getters, operators, constructors, and subscripts.
func signatureArity(s string) (int, bool) {
	if !validName(s) || len(s) > 102 {
		return 0, false
	}
	prefix := s
	if i := strings.IndexAny(s, "(["); i >= 0 {
		prefix, s = s[:i], s[i:]
	} else {
		s = ""
	}
	if prefix == "" {
		return subscriptArity(s)
	}
	switch prefix {
	case "!", "~":
		return 0, s == ""
	case "-":
		if s == "" {
			return 0, true
		}
		return 1, s == "(_)"
	case "+", "*", "/", "%", "==", "!=", "<", ">", "<=", ">=", "..", "...", "|", "&", "^", "<<", ">>", "is":
		return 1, s == "(_)"
	}
	constructor := strings.HasPrefix(prefix, "init ")
	prefix = strings.TrimPrefix(prefix, "init ")
	if strings.HasSuffix(prefix, "=") {
		return 1, identifier(strings.TrimSuffix(prefix, "=")) && s == "(_)"
	}
	if !identifier(prefix) {
		return 0, false
	}
	if s == "" {
		return 0, !constructor
	}
	n, rest, ok := argumentArity(s, '(', ')')
	return n, ok && rest == ""
}

func subscriptArity(s string) (int, bool) {
	n, rest, ok := argumentArity(s, '[', ']')
	if !ok || n == 0 {
		return 0, false
	}
	if rest == "" {
		return n, true
	}
	return n + 1, rest == "=(_)" && n < 16
}

func argumentArity(s string, left, right byte) (int, string, bool) {
	if len(s) < 2 || s[0] != left {
		return 0, "", false
	}
	n := strings.IndexByte(s, right)
	if n < 0 {
		return 0, "", false
	}
	params := s[1:n]
	if params == "" {
		return 0, s[n+1:], true
	}
	parts := strings.Split(params, ",")
	if len(parts) > 16 {
		return 0, "", false
	}
	for _, p := range parts {
		if p != "_" {
			return 0, "", false
		}
	}
	return len(parts), s[n+1:], true
}

func identifier(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || i > 0 && c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
