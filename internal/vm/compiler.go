package vm

import (
	"fmt"
	"strings"
)

// Port of wren_compiler.c: a single-pass compiler from source to bytecode.

const (
	// The maximum number of module-level variables that may be defined at
	// one time. This limitation comes from the 16 bits used for the
	// arguments to CODE_LOAD_MODULE_VAR and CODE_STORE_MODULE_VAR.
	maxModuleVars = 65536

	// The maximum number of arguments that can be passed to a method.
	maxParameters = 16

	// The maximum name of a method, not including the signature.
	maxMethodName = 64

	// The maximum length of a method signature.
	maxMethodSignature = maxMethodName + (maxParameters * 2) + 6

	// The maximum length of an identifier.
	maxVariableName = 64

	// The maximum number of fields a class can have, including inherited
	// fields.
	maxFields = 255

	// The maximum number of methods that may be defined.
	maxMethods = 65535

	// The maximum number of local (i.e. not module level) variables that
	// can be declared in a single function, method, or chunk of top level
	// code.
	maxLocals = 256

	// The maximum number of upvalues (i.e. variables from enclosing
	// functions) that a function can close over.
	maxUpvalues = 256

	// The maximum number of distinct constants that a function can contain.
	maxConstants = 1 << 16

	// The maximum distance a CODE_JUMP or CODE_JUMP_IF instruction can move
	// the instruction pointer.
	maxJump = 1 << 16

	// The maximum depth that interpolation can nest.
	maxInterpolationNesting = 8
)

type tokenType int

const (
	tokenLeftParen tokenType = iota
	tokenRightParen
	tokenLeftBracket
	tokenRightBracket
	tokenLeftBrace
	tokenRightBrace
	tokenColon
	tokenDot
	tokenDotDot
	tokenDotDotDot
	tokenComma
	tokenStar
	tokenSlash
	tokenPercent
	tokenHash
	tokenPlus
	tokenMinus
	tokenLtLt
	tokenGtGt
	tokenPipe
	tokenPipePipe
	tokenCaret
	tokenAmp
	tokenAmpAmp
	tokenBang
	tokenTilde
	tokenQuestion
	tokenEq
	tokenLt
	tokenGt
	tokenLtEq
	tokenGtEq
	tokenEqEq
	tokenBangEq

	tokenBreak
	tokenContinue
	tokenClass
	tokenConstruct
	tokenElse
	tokenFalse
	tokenFor
	tokenForeign
	tokenIf
	tokenImport
	tokenAs
	tokenIn
	tokenIs
	tokenNull
	tokenReturn
	tokenStatic
	tokenSuper
	tokenThis
	tokenTrue
	tokenVar
	tokenWhile

	tokenField
	tokenStaticField
	tokenName
	tokenNumber

	// A string literal without any interpolation, or the last section of a
	// string following the last interpolated expression.
	tokenString

	// A portion of a string literal preceding an interpolated expression.
	tokenInterpolation

	tokenLine

	tokenError
	tokenEOF

	numTokenTypes
)

type token struct {
	typ tokenType

	// The text of the token.
	text string

	// The 1-based line where the token appears.
	line int

	// The parsed value if the token is a literal.
	value Value
}

type parser struct {
	vm *VM

	// The module being parsed.
	module *ObjModule

	// The source code being parsed.
	source string

	// The beginning of the currently-being-lexed token in source.
	tokenStart int

	// The current character being lexed in source.
	currentChar int

	// The 1-based line number of currentChar.
	currentLine int

	// The upcoming token.
	next token

	// The most recently lexed token.
	current token

	// The most recently consumed/advanced token.
	previous token

	// Tracks the lexing state when tokenizing interpolated strings.
	parens    [maxInterpolationNesting]int
	numParens int

	// Whether compile errors should be printed to stderr or discarded.
	printErrors bool

	// If a syntax or compile error has occurred.
	hasError bool
}

type local struct {
	// The name of the local variable.
	name string

	// The depth in the scope chain that this variable was declared at.
	// Zero is the outermost scope--parameters for a method, or the first
	// local block in top level code. One is the scope within that, etc.
	depth int

	// If this local variable is being used as an upvalue.
	isUpvalue bool
}

type compilerUpvalue struct {
	// True if this upvalue is capturing a local variable from the enclosing
	// function. False if it's capturing an upvalue.
	isLocal bool

	// The index of the local or upvalue being captured in the enclosing
	// function.
	index int
}

// loop bookkeeping that the compiler tracks for the innermost loop.
type loop struct {
	// Index of the instruction that the loop should jump back to.
	start int

	// Index of the argument for the CODE_JUMP_IF instruction used to exit
	// the loop. Stored so we can patch it once we know where the loop ends.
	exitJump int

	// Index of the first instruction of the body of the loop.
	body int

	// Depth of the scope(s) that need to be exited if a break is hit inside
	// the loop.
	scopeDepth int

	// The loop enclosing this one, or nil if this is the outermost loop.
	enclosing *loop
}

type signatureType int

const (
	// A name followed by a (possibly empty) parenthesized parameter list.
	// Also used for binary operators.
	sigMethod signatureType = iota

	// Just a name. Also used for unary operators.
	sigGetter

	// A name followed by "=".
	sigSetter

	// A square bracketed parameter list.
	sigSubscript

	// A square bracketed parameter list followed by "=".
	sigSubscriptSetter

	// A constructor initializer function. This has a distinct signature to
	// prevent it from being invoked directly outside of the constructor on
	// the metaclass.
	sigInitializer
)

type signature struct {
	name  string
	typ   signatureType
	arity int
}

// classInfo is bookkeeping information for compiling a class definition.
type classInfo struct {
	// The name of the class.
	name *ObjString

	// Attributes for the class itself.
	classAttributes *ObjMap
	// Attributes for methods in this class.
	methodAttributes *ObjMap

	// Symbol table for the fields of the class.
	fields SymbolTable

	// Symbols for the methods defined by the class. Used to detect duplicate
	// method definitions.
	methods       []int
	staticMethods []int

	// True if the class being compiled is a foreign class.
	isForeign bool

	// True if the current method being compiled is static.
	inStatic bool

	// The signature of the method being compiled.
	signature *signature
}

type compiler struct {
	parser *parser

	// The compiler for the function enclosing this one, or nil if it's the
	// top level.
	parent *compiler

	// The currently in scope local variables.
	locals        []local
	initialLocals [4]local

	// The upvalues that this function has captured from outer scopes. The
	// count of them is stored in numUpvalues.
	upvalues []compilerUpvalue

	// The current level of block scope nesting, where zero is no nesting. A
	// -1 here means top-level code is being compiled and there is no block
	// scope in effect at all. Any variables declared will be module-level.
	scopeDepth int

	// The current number of slots (locals and temporaries) in use.
	numSlots int

	// The current innermost loop being compiled, or nil if not in a loop.
	loop *loop

	// If this is a compiler for a method, keeps track of the class
	// enclosing it.
	enclosingClass *classInfo

	// The function being compiled.
	fn *ObjFn

	// The constants for the function being compiled.
	constants *ObjMap

	// Whether or not the compiler is for a constructor initializer.
	isInitializer bool

	// The number of attributes seen while parsing. We track this separately
	// as compile time attributes are not stored, so we can't rely on
	// attributes.count to enforce an error message when attributes are used
	// anywhere other than methods or classes.
	numAttributes int

	// Attributes for the next class or method.
	attributes *ObjMap
}

// Describes where a variable is declared.
type scope int

const (
	// A local variable in the current function.
	scopeLocal scope = iota

	// A local variable declared in an enclosing function.
	scopeUpvalue

	// A top-level module variable.
	scopeModule
)

// A reference to a variable and the scope where it is defined. This
// contains enough information to emit correct code to load or store the
// variable.
type variable struct {
	// The stack slot, upvalue slot, or module symbol defining the variable.
	index int

	// Where the variable is declared.
	scope scope
}

func (p *parser) printError(line int, label string, message string) {
	p.hasError = true
	if !p.printErrors {
		return
	}

	// Only report errors if there is a WrenErrorFn to handle them.
	if p.vm.config.ErrorFn == nil {
		return
	}

	full := label + ": " + message

	moduleName := "<unknown>"
	if p.module.name != nil {
		moduleName = p.module.name.value
	}

	p.vm.config.ErrorFn(p.vm, ErrorCompile, moduleName, line, full)
}

// lexError outputs a lexical error.
func (p *parser) lexError(format string, args ...any) {
	p.printError(p.currentLine, "Error", fmt.Sprintf(format, args...))
}

// error outputs a compile or syntax error. This also marks the compilation
// as having an error, which ensures that the resulting code will be
// discarded and never run. This means that after hitting an error, there's
// no need to worry about emitting correct code, but we do want to continue
// parsing (and emitting errors) so that the user gets more than one error
// at a time.
func (c *compiler) error(format string, args ...any) {
	c.errorMessage(fmt.Sprintf(format, args...))
}

func (c *compiler) errorMessage(message string) {
	tok := &c.parser.previous

	// If the parse error was caused by an error token, the lexer has already
	// reported it.
	if tok.typ == tokenError {
		return
	}

	if tok.typ == tokenLine {
		c.parser.printError(tok.line, "Error at newline", message)
	} else if tok.typ == tokenEOF {
		c.parser.printError(tok.line, "Error at end of file", message)
	} else {
		var label string
		if len(tok.text) <= maxVariableName {
			label = "Error at '" + tok.text + "'"
		} else {
			label = "Error at '" + tok.text[:maxVariableName] + "...'"
		}
		c.parser.printError(tok.line, label, message)
	}
}

// addConstant adds constant to the constant pool and returns its index.
func (c *compiler) addConstant(constant Value) int {
	if c.parser.hasError {
		return -1
	}

	// See if we already have a constant for the value. If so, reuse it.
	if c.constants != nil {
		existing := mapGet(c.constants, constant)
		if existing.isNum() {
			return int(existing.asNum())
		}
	}

	// It's a new constant.
	if len(c.fn.constants) < maxConstants {
		c.fn.constants = append(c.fn.constants, constant)

		if c.constants == nil {
			c.constants = newMap(c.parser.vm)
		}
		mapSet(c.parser.vm, c.constants, constant, numVal(float64(len(c.fn.constants)-1)))
	} else {
		c.error("A function may only contain %d unique constants.", maxConstants)
	}

	return len(c.fn.constants) - 1
}

// initCompiler initializes c.
func initCompiler(c *compiler, p *parser, parent *compiler, isMethod bool) {
	c.parser = p
	c.parent = parent
	c.loop = nil
	c.enclosingClass = nil
	c.isInitializer = false

	// Initialize these to nil before allocating in case a GC gets triggered
	// in the middle of initializing the compiler.
	c.fn = nil
	c.constants = nil
	c.attributes = nil

	// Declare a local slot for either the closure or method receiver so that
	// we don't try to reuse that slot for a user-defined local variable. For
	// methods, we name it "this", so that we can resolve references to that
	// like a normal variable. For functions, they have no explicit "this", so
	// we use an empty name. That way references to "this" inside a function
	// walks up the parent chain to find a method enclosing the function,
	// which is correct.
	c.locals = c.initialLocals[:1]
	c.upvalues = nil
	c.numSlots = len(c.locals)

	if isMethod {
		c.locals[0].name = "this"
	} else {
		c.locals[0].name = ""
	}
	c.locals[0].depth = -1
	c.locals[0].isUpvalue = false

	if parent == nil {
		// Compiling top-level code, so the initial scope is module-level.
		c.scopeDepth = -1
	} else {
		// The initial scope for functions and methods is local scope.
		c.scopeDepth = 0
	}

	c.numAttributes = 0
	c.attributes = newMap(p.vm)
	c.fn = newFunction(p.vm, p.module, len(c.locals))
}

// Lexing ---------------------------------------------------------------------

type keyword struct {
	identifier string
	tokenType  tokenType
}

// The table of reserved words and their associated token types.
var keywords = []keyword{
	{"break", tokenBreak},
	{"continue", tokenContinue},
	{"class", tokenClass},
	{"construct", tokenConstruct},
	{"else", tokenElse},
	{"false", tokenFalse},
	{"for", tokenFor},
	{"foreign", tokenForeign},
	{"if", tokenIf},
	{"import", tokenImport},
	{"as", tokenAs},
	{"in", tokenIn},
	{"is", tokenIs},
	{"null", tokenNull},
	{"return", tokenReturn},
	{"static", tokenStatic},
	{"super", tokenSuper},
	{"this", tokenThis},
	{"true", tokenTrue},
	{"var", tokenVar},
	{"while", tokenWhile},
}

// isName returns true if c is a valid (non-initial) identifier character.
func isName(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

// isDigit returns true if c is a digit.
func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// atEnd reports whether the parser has consumed the whole source. Unlike
// C's lexer, which stops at the first NUL byte, this goes by position: a NUL
// byte is an ordinary character.
func (p *parser) atEnd() bool { return p.currentChar >= len(p.source) }

// peekChar returns the current character the parser is sitting on, or 0 at
// the end of the source (check atEnd to tell that from a NUL byte).
func (p *parser) peekChar() byte {
	if p.atEnd() {
		return 0
	}
	return p.source[p.currentChar]
}

// peekNextChar returns the character after the current character, or 0 if
// there is none.
func (p *parser) peekNextChar() byte {
	if p.currentChar+1 >= len(p.source) {
		return 0
	}
	return p.source[p.currentChar+1]
}

// nextChar advances the parser forward one character. At the end of the
// source it returns 0 and stays there.
func (p *parser) nextChar() byte {
	if p.atEnd() {
		return 0
	}
	c := p.source[p.currentChar]
	p.currentChar++
	if c == '\n' {
		p.currentLine++
	}
	return c
}

// matchChar consumes the next character if it is c.
func (p *parser) matchChar(c byte) bool {
	if p.peekChar() != c {
		return false
	}
	p.nextChar()
	return true
}

// makeToken sets the parser's next token to the given type and the current
// character range.
func (p *parser) makeToken(typ tokenType) {
	p.next.typ = typ
	p.next.text = p.source[p.tokenStart:p.currentChar]
	p.next.line = p.currentLine

	// Make line tokens appear on the line containing the "\n".
	if typ == tokenLine {
		p.next.line--
	}
}

// twoCharToken: if the current character is c, then consumes it and makes
// a token of type two. Otherwise makes a token of type one.
func (p *parser) twoCharToken(c byte, two, one tokenType) {
	if p.matchChar(c) {
		p.makeToken(two)
	} else {
		p.makeToken(one)
	}
}

// skipLineComment skips the rest of the current line.
func (p *parser) skipLineComment() {
	for p.peekChar() != '\n' && !p.atEnd() {
		p.nextChar()
	}
}

// skipBlockComment skips the rest of a block comment.
func (p *parser) skipBlockComment() {
	nesting := 1
	for nesting > 0 {
		if p.atEnd() {
			p.lexError("Unterminated block comment.")
			return
		}

		if p.peekChar() == '/' && p.peekNextChar() == '*' {
			p.nextChar()
			p.nextChar()
			nesting++
			continue
		}

		if p.peekChar() == '*' && p.peekNextChar() == '/' {
			p.nextChar()
			p.nextChar()
			nesting--
			continue
		}

		// Regular comment character.
		p.nextChar()
	}
}

// readHexDigit reads the next character, which should be a hex digit (0-9,
// a-f, or A-F) and returns its numeric value. If the character isn't a hex
// digit, returns -1.
func (p *parser) readHexDigit() int {
	if p.atEnd() {
		return -1
	}
	c := p.nextChar()
	if c >= '0' && c <= '9' {
		return int(c - '0')
	}
	if c >= 'a' && c <= 'f' {
		return int(c-'a') + 10
	}
	if c >= 'A' && c <= 'F' {
		return int(c-'A') + 10
	}

	// Not a hex digit: leave it for the caller.
	p.currentChar--
	return -1
}

// makeNumber parses the numeric value of the current token.
func (p *parser) makeNumber(isHex bool) {
	var erange bool
	if isHex {
		var v int64
		v, erange = strtollHex(p.source[p.tokenStart:])
		p.next.value = numVal(float64(v))
	} else {
		var f float64
		f, _, erange = strtod(p.source[p.tokenStart:])
		p.next.value = numVal(f)
	}

	// Note that this check is not exact, since a number that is too large
	// in magnitude to fit in a double is still reported this way; the C
	// implementation prints sizeof(long int), which is 8 on 64-bit systems.
	if erange {
		p.lexError("Number literal was too large (%d).", 8)
		p.next.value = numVal(0)
	}

	p.makeToken(tokenNumber)
}

// readHexNumber finishes lexing a hexadecimal number literal.
func (p *parser) readHexNumber() {
	// Skip past the `x` used to denote a hexadecimal literal.
	p.nextChar()

	// Iterate over all the valid hexadecimal digits found.
	for p.readHexDigit() != -1 {
	}

	p.makeNumber(true)
}

// readNumber finishes lexing a number literal.
func (p *parser) readNumber() {
	for isDigit(p.peekChar()) {
		p.nextChar()
	}

	// See if it has a floating point. Make sure there is a digit after the
	// "." so we don't get confused by method calls on number literals.
	if p.peekChar() == '.' && isDigit(p.peekNextChar()) {
		p.nextChar()
		for isDigit(p.peekChar()) {
			p.nextChar()
		}
	}

	// See if the number is in scientific notation.
	if p.matchChar('e') || p.matchChar('E') {
		// Allow a single positive/negative exponent symbol.
		if !p.matchChar('+') {
			p.matchChar('-')
		}

		if !isDigit(p.peekChar()) {
			p.lexError("Unterminated scientific notation.")
		}

		for isDigit(p.peekChar()) {
			p.nextChar()
		}
	}

	p.makeNumber(false)
}

// readName finishes lexing an identifier. Handles reserved words.
func (p *parser) readName(typ tokenType, firstChar byte) {
	var b strings.Builder
	b.WriteByte(firstChar)

	// Read the rest of the identifier.
	for isName(p.peekChar()) || isDigit(p.peekChar()) {
		c := p.nextChar()
		b.WriteByte(c)
	}

	// Update the type if it's a keyword.
	text := p.source[p.tokenStart:p.currentChar]
	for _, k := range keywords {
		if text == k.identifier {
			typ = k.tokenType
			break
		}
	}

	p.next.value = newStringVal(p.vm, b.String())

	p.makeToken(typ)
}

// readHexEscape reads digits hex digits in a string literal and returns
// their number value.
func (p *parser) readHexEscape(digits int, description string) int {
	value := 0
	for i := 0; i < digits; i++ {
		if p.peekChar() == '"' || p.atEnd() {
			p.lexError("Incomplete %s escape sequence.", description)
			break
		}

		digit := p.readHexDigit()
		if digit == -1 {
			p.lexError("Invalid %s escape sequence.", description)
			break
		}

		value = (value * 16) | digit
	}

	return value
}

// readUnicodeEscape reads a hex digit Unicode escape sequence in a string
// literal.
func (p *parser) readUnicodeEscape(b *[]byte, length int) {
	value := p.readHexEscape(length, "Unicode")

	// Grow the buffer enough for the encoded result.
	numBytes := utf8EncodeNumBytes(value)
	if numBytes != 0 {
		*b = utf8Encode(value, *b)
	}
}

func (p *parser) readRawString() {
	var str []byte
	unterminated := false

	// Consume the second and third ".
	p.nextChar()
	p.nextChar()

	skipStart := 0
	firstNewline := -1

	skipEnd := -1
	lastNewline := -1

	for {
		c := p.nextChar()
		c1 := p.peekChar()
		c2 := p.peekNextChar()

		if c == '\r' {
			continue
		}

		if c == '\n' {
			lastNewline = len(str)
			skipEnd = lastNewline
			if firstNewline == -1 {
				firstNewline = len(str)
			}
		}

		if c == '"' && c1 == '"' && c2 == '"' {
			break
		}

		isWhitespace := c == ' ' || c == '\t'
		if !(c == '\n' || isWhitespace) {
			skipEnd = -1
		}

		// If we haven't seen a newline or other character yet, and still
		// seeing whitespace, count the characters as skippable till we know
		// otherwise.
		skippable := skipStart != -1 && isWhitespace && firstNewline == -1
		if skippable {
			skipStart = len(str) + 1
		}

		// We've counted leading whitespace till we hit something else, but
		// it's not a newline, so we reset skipStart since we need these
		// characters.
		if firstNewline == -1 && !isWhitespace && c != '\n' {
			skipStart = -1
		}

		// Fewer than the two characters of a closing """ are left after c.
		if p.currentChar+1 >= len(p.source) {
			p.lexError("Unterminated raw string.")
			// Consume what is left so a final newline is still counted.
			for !p.atEnd() {
				p.nextChar()
			}
			unterminated = true
			break
		}

		str = append(str, c)
	}

	if !unterminated {
		// Consume the second and third ".
		p.nextChar()
		p.nextChar()
	}

	offset := 0
	count := len(str)

	if firstNewline != -1 && skipStart == firstNewline {
		offset = firstNewline + 1
	}
	if lastNewline != -1 && skipEnd == lastNewline {
		count = lastNewline
	}

	if offset > count {
		count -= count
	} else {
		count -= offset
	}

	// When count is 0, offset can be past the end of str (an unterminated
	// raw string holding only a newline); C reads nothing from there.
	text := ""
	if count > 0 {
		text = string(str[offset : offset+count])
	}
	p.next.value = newStringVal(p.vm, text)

	p.makeToken(tokenString)
}

// readString finishes lexing a string literal.
func (p *parser) readString() {
	var str []byte
	typ := tokenString

	for {
		if p.atEnd() {
			p.lexError("Unterminated string.")
			break
		}

		c := p.nextChar()
		if c == '"' {
			break
		}
		if c == '\r' {
			continue
		}

		if c == '%' {
			if p.numParens < maxInterpolationNesting {
				// TODO: Allow format string.
				if p.nextChar() != '(' {
					p.lexError("Expect '(' after '%%'.")
				}

				p.parens[p.numParens] = 1
				p.numParens++
				typ = tokenInterpolation
				break
			}

			p.lexError("Interpolation may only nest %d levels deep.", maxInterpolationNesting)
		}

		if c == '\\' {
			switch p.nextChar() {
			case '"':
				str = append(str, '"')
			case '\\':
				str = append(str, '\\')
			case '%':
				str = append(str, '%')
			case '0':
				str = append(str, 0)
			case 'a':
				str = append(str, '\a')
			case 'b':
				str = append(str, '\b')
			case 'e':
				str = append(str, 033)
			case 'f':
				str = append(str, '\f')
			case 'n':
				str = append(str, '\n')
			case 'r':
				str = append(str, '\r')
			case 't':
				str = append(str, '\t')
			case 'u':
				p.readUnicodeEscape(&str, 4)
			case 'U':
				p.readUnicodeEscape(&str, 8)
			case 'v':
				str = append(str, '\v')
			case 'x':
				str = append(str, byte(p.readHexEscape(2, "byte")))
			default:
				var bad byte
				if p.currentChar-1 < len(p.source) {
					bad = p.source[p.currentChar-1]
				}
				p.lexError("Invalid escape character '%s'.", string([]byte{bad}))
			}
		} else {
			str = append(str, c)
		}
	}

	p.next.value = newStringVal(p.vm, string(str))

	p.makeToken(typ)
}

// nextToken lexes the next token and stores it in p.next.
func (p *parser) nextToken() {
	p.previous = p.current
	p.current = p.next

	// If we are out of tokens, don't try to tokenize any more. We *do* still
	// copy the TOKEN_EOF to previous so that code that expects it to be
	// consumed will still work.
	if p.next.typ == tokenEOF {
		return
	}
	if p.current.typ == tokenEOF {
		return
	}

	for !p.atEnd() {
		p.tokenStart = p.currentChar

		c := p.nextChar()
		switch c {
		case '(':
			// If we are inside an interpolated expression, count the
			// unmatched "(".
			if p.numParens > 0 {
				p.parens[p.numParens-1]++
			}
			p.makeToken(tokenLeftParen)
			return

		case ')':
			// If we are inside an interpolated expression, count the ")".
			if p.numParens > 0 {
				p.parens[p.numParens-1]--
				if p.parens[p.numParens-1] == 0 {
					// This is the final ")", so the interpolation expression
					// has ended. This ")" now begins the next section of the
					// template string.
					p.numParens--
					p.readString()
					return
				}
			}

			p.makeToken(tokenRightParen)
			return

		case '[':
			p.makeToken(tokenLeftBracket)
			return
		case ']':
			p.makeToken(tokenRightBracket)
			return
		case '{':
			p.makeToken(tokenLeftBrace)
			return
		case '}':
			p.makeToken(tokenRightBrace)
			return
		case ':':
			p.makeToken(tokenColon)
			return
		case ',':
			p.makeToken(tokenComma)
			return
		case '*':
			p.makeToken(tokenStar)
			return
		case '%':
			p.makeToken(tokenPercent)
			return
		case '#':
			// Ignore shebang on the first line.
			if p.currentLine == 1 && p.peekChar() == '!' && p.peekNextChar() == '/' {
				p.skipLineComment()
				break
			}
			// Otherwise we treat it as a token.
			p.makeToken(tokenHash)
			return
		case '^':
			p.makeToken(tokenCaret)
			return
		case '+':
			p.makeToken(tokenPlus)
			return
		case '-':
			p.makeToken(tokenMinus)
			return
		case '~':
			p.makeToken(tokenTilde)
			return
		case '?':
			p.makeToken(tokenQuestion)
			return

		case '|':
			p.twoCharToken('|', tokenPipePipe, tokenPipe)
			return
		case '&':
			p.twoCharToken('&', tokenAmpAmp, tokenAmp)
			return
		case '=':
			p.twoCharToken('=', tokenEqEq, tokenEq)
			return
		case '!':
			p.twoCharToken('=', tokenBangEq, tokenBang)
			return

		case '.':
			if p.matchChar('.') {
				p.twoCharToken('.', tokenDotDotDot, tokenDotDot)
				return
			}
			p.makeToken(tokenDot)
			return

		case '/':
			if p.matchChar('/') {
				p.skipLineComment()
				break
			}
			if p.matchChar('*') {
				p.skipBlockComment()
				break
			}
			p.makeToken(tokenSlash)
			return

		case '<':
			if p.matchChar('<') {
				p.makeToken(tokenLtLt)
			} else {
				p.twoCharToken('=', tokenLtEq, tokenLt)
			}
			return

		case '>':
			if p.matchChar('>') {
				p.makeToken(tokenGtGt)
			} else {
				p.twoCharToken('=', tokenGtEq, tokenGt)
			}
			return

		case '\n':
			p.makeToken(tokenLine)
			return

		case ' ', '\r', '\t':
			// Skip forward until we run out of whitespace.
			for p.peekChar() == ' ' || p.peekChar() == '\r' || p.peekChar() == '\t' {
				p.nextChar()
			}

		case '"':
			if p.peekChar() == '"' && p.peekNextChar() == '"' {
				p.readRawString()
				return
			}
			p.readString()
			return

		case '_':
			if p.peekChar() == '_' {
				p.readName(tokenStaticField, c)
			} else {
				p.readName(tokenField, c)
			}
			return

		case '0':
			if p.peekChar() == 'x' {
				p.readHexNumber()
				return
			}
			p.readNumber()
			return

		default:
			if isName(c) {
				p.readName(tokenName, c)
			} else if isDigit(c) {
				p.readNumber()
			} else {
				if c >= 32 && c <= 126 {
					p.lexError("Invalid character '%s'.", string([]byte{c}))
				} else {
					// Don't show non-ASCII values since we didn't UTF-8
					// decode the bytes. Since there are no non-ASCII byte
					// values that are meaningful code units in Wren, the lexer
					// works on raw bytes, even though the source code and
					// console output are UTF-8.
					p.lexError("Invalid byte 0x%x.", c)
				}
				p.next.typ = tokenError
				p.next.text = ""
			}
			return
		}
	}

	// If we get here, we're out of source, so just make EOF tokens.
	p.tokenStart = p.currentChar
	p.makeToken(tokenEOF)
}

// Parsing --------------------------------------------------------------------

// peek returns the type of the current token.
func (c *compiler) peek() tokenType { return c.parser.current.typ }

// peekNext returns the type of the next token.
func (c *compiler) peekNext() tokenType { return c.parser.next.typ }

// match consumes the current token if its type is expected. Returns true if
// a token was consumed.
func (c *compiler) match(expected tokenType) bool {
	if c.peek() != expected {
		return false
	}
	c.parser.nextToken()
	return true
}

// consume consumes the current token. Emits an error if its type is not
// expected.
func (c *compiler) consume(expected tokenType, errorMessage string) {
	c.parser.nextToken()
	if c.parser.previous.typ != expected {
		c.errorMessage(errorMessage)

		// If the next token is the one we want, assume the current one is
		// just a spurious error and discard it to minimize the number of
		// cascaded errors.
		if c.parser.current.typ == expected {
			c.parser.nextToken()
		}
	}
}

// matchLine matches one or more newlines. Returns true if at least one was
// found.
func (c *compiler) matchLine() bool {
	if !c.match(tokenLine) {
		return false
	}
	for c.match(tokenLine) {
	}
	return true
}

// ignoreNewlines discards any newlines starting at the current token.
func (c *compiler) ignoreNewlines() { c.matchLine() }

// consumeLine consumes the current token. Emits an error if it is not a
// newline. Then discards any duplicate newlines following it.
func (c *compiler) consumeLine(errorMessage string) {
	c.consume(tokenLine, errorMessage)
	c.ignoreNewlines()
}

func (c *compiler) allowLineBeforeDot() {
	if c.peek() == tokenLine && c.peekNext() == tokenDot {
		c.parser.nextToken()
	}
}

// Variables and scopes -------------------------------------------------------

// emitByte emits one single-byte argument. Returns its index.
func (c *compiler) emitByte(b int) int {
	c.fn.code = append(c.fn.code, byte(b))

	// Assume the instruction is associated with the most recently consumed
	// token.
	c.fn.debug.sourceLines = append(c.fn.debug.sourceLines, c.parser.previous.line)

	return len(c.fn.code) - 1
}

// emitOp emits one bytecode instruction.
func (c *compiler) emitOp(instruction Code) {
	c.emitByte(int(instruction))

	// Keep track of the stack's high water mark.
	c.numSlots += stackEffects[instruction]
	if c.numSlots > c.fn.maxSlots {
		c.fn.maxSlots = c.numSlots
	}
}

// emitShort emits one 16-bit argument, which will be written big endian.
func (c *compiler) emitShort(arg int) {
	c.emitByte((arg >> 8) & 0xff)
	c.emitByte(arg & 0xff)
}

// emitByteArg emits one bytecode instruction followed by a 8-bit argument.
// Returns the index of the argument in the bytecode.
func (c *compiler) emitByteArg(instruction Code, arg int) int {
	c.emitOp(instruction)
	return c.emitByte(arg)
}

// emitShortArg emits one bytecode instruction followed by a 16-bit
// argument, which will be written big endian.
func (c *compiler) emitShortArg(instruction Code, arg int) {
	c.emitOp(instruction)
	c.emitShort(arg)
}

// emitJump emits instruction followed by a placeholder for a jump offset.
// The placeholder can be patched by calling patchJump. Returns the index of
// the placeholder.
func (c *compiler) emitJump(instruction Code) int {
	c.emitOp(instruction)
	c.emitByte(0xff)
	return c.emitByte(0xff) - 1
}

// emitConstant creates a new constant for the current value and emits the
// bytecode to load it from the constant table.
func (c *compiler) emitConstant(value Value) {
	constant := c.addConstant(value)

	// Compile the code to load the constant.
	c.emitShortArg(opConstant, constant)
}

// addLocal creates a new local variable with name. Assumes the current
// scope is local and the name is unique.
func (c *compiler) addLocal(name string) int {
	c.locals = append(c.locals, local{name: name, depth: c.scopeDepth})
	return len(c.locals) - 1
}

// declareVariable declares a variable in the current scope whose name is
// the given token.
//
// If tok is nil, uses the previously consumed token. Returns its symbol.
func (c *compiler) declareVariable(tok *token) int {
	if tok == nil {
		tok = &c.parser.previous
	}

	if len(tok.text) > maxVariableName {
		c.error("Variable name cannot be longer than %d characters.", maxVariableName)
	}

	// Top-level module scope.
	if c.scopeDepth == -1 {
		line := -1
		symbol := defineVariable(c.parser.vm, c.parser.module, tok.text, nullVal, &line)

		if symbol == -1 {
			c.error("Module variable is already defined.")
		} else if symbol == -2 {
			c.error("Too many module variables defined.")
		} else if symbol == -3 {
			c.error("Variable '%s' referenced before this definition (first use at line %d).",
				tok.text, line)
		}

		return symbol
	}

	// See if there is already a variable with this name declared in the
	// current scope. (Outer scopes are OK: those get shadowed.)
	for i := len(c.locals) - 1; i >= 0; i-- {
		l := &c.locals[i]

		// Once we escape this scope and hit an outer one, we can stop.
		if l.depth < c.scopeDepth {
			break
		}

		if l.name == tok.text {
			c.error("Variable is already declared in this scope.")
			return i
		}
	}

	if len(c.locals) == maxLocals {
		c.error("Cannot declare more than %d variables in one scope.", maxLocals)
		return -1
	}

	return c.addLocal(tok.text)
}

// declareNamedVariable parses a name token and declares a variable in the
// current scope with that name. Returns its slot.
func (c *compiler) declareNamedVariable() int {
	c.consume(tokenName, "Expect variable name.")
	return c.declareVariable(nil)
}

// defineVariable stores a variable with the previously defined symbol in
// the current scope.
func (c *compiler) defineVariable(symbol int) {
	// Store the variable. If it's a local, the result of the initializer is
	// in the correct slot on the stack already so we're done.
	if c.scopeDepth >= 0 {
		return
	}

	// It's a module-level variable, so store the value in the module slot
	// and then discard the temporary for the initializer.
	c.emitShortArg(opStoreModuleVar, symbol)
	c.emitOp(opPop)
}

// pushScope starts a new local block scope.
func (c *compiler) pushScope() { c.scopeDepth++ }

// discardLocals generates code to discard local variables at depth or
// greater. Does *not* actually undeclare variables or pop any scopes,
// though. This is called directly when compiling "break" statements to
// ditch the local variables before jumping out of the loop even though
// they are still in scope *past* the break instruction.
//
// Returns the number of local variables that were eliminated.
func (c *compiler) discardLocals(depth int) int {
	l := len(c.locals) - 1
	for l >= 0 && c.locals[l].depth >= depth {
		// If the local was closed over, make sure the upvalue gets closed
		// when it goes out of scope on the stack. We use emitByte() and not
		// emitOp() here because we don't want to track that stack effect of
		// these pops since the variables are still in scope after the break.
		if c.locals[l].isUpvalue {
			c.emitByte(int(opCloseUpvalue))
		} else {
			c.emitByte(int(opPop))
		}
		l--
	}

	return len(c.locals) - l - 1
}

// popScope closes the last pushed block scope and discards any local
// variables declared in that scope. This should only be called in a
// statement context where no temporaries are still on the stack.
func (c *compiler) popScope() {
	popped := c.discardLocals(c.scopeDepth)
	c.locals = c.locals[:len(c.locals)-popped]
	c.numSlots -= popped
	c.scopeDepth--
}

// resolveLocal attempts to look up the name in the local variables of c.
// If found, returns its index, otherwise returns -1.
func (c *compiler) resolveLocal(name string) int {
	// Look it up in the local scopes. Look in reverse order so that the most
	// nested variable is found first and shadows outer ones.
	for i := len(c.locals) - 1; i >= 0; i-- {
		if c.locals[i].name == name {
			return i
		}
	}
	return -1
}

// addUpvalue adds an upvalue to c's function with the given properties.
// Does not add one if an upvalue for that variable is already in the list.
// Returns the index of the upvalue.
func (c *compiler) addUpvalue(isLocal bool, index int) int {
	// Look for an existing one.
	for i := 0; i < c.fn.numUpvalues; i++ {
		upvalue := &c.upvalues[i]
		if upvalue.index == index && upvalue.isLocal == isLocal {
			return i
		}
	}

	// If we got here, it's a new upvalue.
	if len(c.upvalues) == maxUpvalues {
		c.error("Cannot capture more than %d variables.", maxUpvalues)
		return 0
	}
	c.upvalues = append(c.upvalues, compilerUpvalue{isLocal: isLocal, index: index})
	c.fn.numUpvalues = len(c.upvalues)
	return c.fn.numUpvalues - 1
}

// findUpvalue attempts to look up name in the functions enclosing the one
// being compiled by c. If found, it adds an upvalue for it to this
// compiler's list of upvalues (unless it's already in there) and returns
// its index. If not found, returns -1.
//
// If the name is found outside of the immediately enclosing function, this
// will flatten the closure and add upvalues to all of the intermediate
// functions so that it gets walked down to this one.
//
// If it reaches a method boundary, this stops and returns -1 since methods
// do not close over local variables.
func (c *compiler) findUpvalue(name string) int {
	// If we are at the top level, we didn't find it.
	if c.parent == nil {
		return -1
	}

	// If we hit the method boundary (and the name isn't a static field),
	// then stop looking for it. We'll instead treat it as a self send.
	if (len(name) == 0 || name[0] != '_') && c.parent.enclosingClass != nil {
		return -1
	}

	// See if it's a local variable in the immediately enclosing function.
	l := c.parent.resolveLocal(name)
	if l != -1 {
		// Mark the local as an upvalue so we know to close it when it goes
		// out of scope.
		c.parent.locals[l].isUpvalue = true

		return c.addUpvalue(true, l)
	}

	// See if it's an upvalue in the immediately enclosing function. In
	// other words, if it's a local variable in a non-immediately enclosing
	// function. This "flattens" closures automatically: it adds upvalues to
	// all of the intermediate functions to get from the function where a
	// local is declared all the way into the possibly deeply nested function
	// that is closing over it.
	upvalue := c.parent.findUpvalue(name)
	if upvalue != -1 {
		return c.addUpvalue(false, upvalue)
	}

	// If we got here, we walked all the way up the parent chain and couldn't
	// find it.
	return -1
}

// resolveNonmodule looks up name in the current scope to see what variable
// it refers to. Returns the variable either in local scope, or the
// enclosing function's upvalue list. Does not search the module scope.
// Returns a variable with index -1 if not found.
func (c *compiler) resolveNonmodule(name string) variable {
	// Look it up in the local scopes.
	v := variable{scope: scopeLocal}
	v.index = c.resolveLocal(name)
	if v.index != -1 {
		return v
	}

	// Tt's not a local, so guess that it's an upvalue.
	v.scope = scopeUpvalue
	v.index = c.findUpvalue(name)
	return v
}

// resolveName looks up name in the current scope to see what variable it
// refers to. Returns the variable either in module scope, local scope, or
// the enclosing function's upvalue list. Returns a variable with index -1
// if not found.
func (c *compiler) resolveName(name string) variable {
	v := c.resolveNonmodule(name)
	if v.index != -1 {
		return v
	}

	v.scope = scopeModule
	v.index = c.parser.module.variableNames.find(name)
	return v
}

func (c *compiler) loadLocal(slot int) {
	if slot <= 8 {
		c.emitOp(opLoadLocal0 + Code(slot))
		return
	}

	c.emitByteArg(opLoadLocal, slot)
}

// endCompiler finishes c, which is compiling a function, method, or chunk
// of top level code. If there is a parent compiler, then this emits code in
// the parent compiler to load the resulting function.
func (c *compiler) endCompiler(debugName string) *ObjFn {
	// If we hit an error, don't finish the function since it's borked
	// anyway.
	if c.parser.hasError {
		return nil
	}

	// Mark the end of the bytecode. Since it may contain multiple early
	// returns, we can't rely on CODE_RETURN to tell us we're at the end.
	c.emitOp(opEnd)

	functionBindName(c.fn, debugName)

	// In the function that contains this one, load the resulting function
	// object.
	if c.parent != nil {
		constant := c.parent.addConstant(objVal(c.fn))

		// Wrap the function in a closure. We do this even if it has no
		// upvalues so that the VM can uniformly assume all called objects
		// are closures. This makes creating a function a little slower, but
		// makes invoking them faster. Given that functions are invoked more
		// often than they are created, this is a win.
		c.parent.emitShortArg(opClosure, constant)

		// Emit arguments for each upvalue to know whether to capture a local
		// or an upvalue.
		for i := 0; i < c.fn.numUpvalues; i++ {
			if c.upvalues[i].isLocal {
				c.parent.emitByte(1)
			} else {
				c.parent.emitByte(0)
			}
			c.parent.emitByte(c.upvalues[i].index)
		}
	}

	return c.fn
}

// Grammar ----------------------------------------------------------------------

type precedence int

const (
	precNone precedence = iota
	precLowest
	precAssignment   // =
	precConditional  // ?:
	precLogicalOr    // ||
	precLogicalAnd   // &&
	precEquality     // == !=
	precIs           // is
	precComparison   // < > <= >=
	precBitwiseOr    // |
	precBitwiseXor   // ^
	precBitwiseAnd   // &
	precBitwiseShift // << >>
	precRange        // .. ...
	precTerm         // + -
	precFactor       // * / %
	precUnary        // unary - ! ~
	precCall         // . () []
	precPrimary
)

type grammarFn func(c *compiler, canAssign bool)
type signatureFn func(c *compiler, sig *signature)

type grammarRule struct {
	prefix     grammarFn
	infix      grammarFn
	method     signatureFn
	precedence precedence
	name       string
}

// patchJump replaces the placeholder argument for a previous CODE_JUMP or
// CODE_JUMP_IF instruction with an offset that jumps to the current end of
// bytecode.
func (c *compiler) patchJump(offset int) {
	// -2 to adjust for the bytecode for the jump offset itself.
	jump := len(c.fn.code) - offset - 2
	if jump > maxJump {
		c.error("Too much code to jump over.")
	}

	c.fn.code[offset] = byte((jump >> 8) & 0xff)
	c.fn.code[offset+1] = byte(jump & 0xff)
}

// finishBlock parses a block body, after the initial "{" has been consumed.
//
// Returns true if it was a expression body, false if it was a statement
// body. (More precisely, returns true if a value was left on the stack. An
// empty block returns false.)
func (c *compiler) finishBlock() bool {
	// Empty blocks do nothing.
	if c.match(tokenRightBrace) {
		return false
	}

	// If there's no line after the "{", it's a single-expression body.
	if !c.matchLine() {
		c.expression()
		c.consume(tokenRightBrace, "Expect '}' at end of block.")
		return true
	}

	// Empty blocks (with just a newline inside) do nothing.
	if c.match(tokenRightBrace) {
		return false
	}

	// Compile the definition list.
	for {
		c.definition()
		c.consumeLine("Expect newline after statement.")
		if c.peek() == tokenRightBrace || c.peek() == tokenEOF {
			break
		}
	}

	c.consume(tokenRightBrace, "Expect '}' at end of block.")
	return false
}

// finishBody parses a method or function body, after the initial "{" has
// been consumed.
//
// If c is a constructor initializer, this also emits the code to return
// "this".
func (c *compiler) finishBody() {
	isExpressionBody := c.finishBlock()

	if c.isInitializer {
		// If the initializer body evaluates to a value, discard it.
		if isExpressionBody {
			c.emitOp(opPop)
		}

		// The receiver is always stored in the first local slot.
		c.emitOp(opLoadLocal0)
	} else if !isExpressionBody {
		// Implicitly return null in statement bodies.
		c.emitOp(opNull)
	}

	c.emitOp(opReturn)
}

// validateNumParameters: the VM can only handle a certain number of
// parameters, so check that we haven't exceeded that and give a usable
// error.
func (c *compiler) validateNumParameters(numArgs int) {
	if numArgs == maxParameters+1 {
		// Only show an error at exactly max + 1 so that we can keep parsing
		// the parameters and minimize cascaded errors.
		c.error("Methods cannot have more than %d parameters.", maxParameters)
	}
}

// finishParameterList parses the rest of a comma-separated parameter list
// after the opening delimeter. Updates `arity` in sig with the number of
// parameters.
func (c *compiler) finishParameterList(sig *signature) {
	for {
		c.ignoreNewlines()
		sig.arity++
		c.validateNumParameters(sig.arity)

		// Define a local variable in the method for the parameter.
		c.declareNamedVariable()
		if !c.match(tokenComma) {
			break
		}
	}
}

// methodSymbol gets the symbol for a method name.
func (c *compiler) methodSymbol(name string) int {
	symbol := c.parser.vm.methodNames.ensure(c.parser.vm, name)
	if symbol > maxMethods {
		c.error("Method limit of %d reached.", maxMethods)
	}
	return symbol
}

// signatureParameterList appends characters to b for the given number of
// parameters.
func signatureParameterList(b *strings.Builder, numParams int, leftBracket, rightBracket byte) {
	b.WriteByte(leftBracket)

	// This function may be called with too many parameters. When that
	// happens, a compile error has already been reported, but we need to
	// make sure we don't overflow the string too, hence the MAX_PARAMETERS
	// check.
	for i := 0; i < numParams && i < maxParameters; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('_')
	}
	b.WriteByte(rightBracket)
}

// signatureToString fills in the full signature string for sig.
func signatureToString(sig *signature) string {
	var b strings.Builder

	// Build the full name from the signature.
	b.WriteString(sig.name)

	switch sig.typ {
	case sigMethod:
		signatureParameterList(&b, sig.arity, '(', ')')

	case sigGetter:
		// The signature is just the name.

	case sigSetter:
		b.WriteByte('=')
		signatureParameterList(&b, 1, '(', ')')

	case sigSubscript:
		signatureParameterList(&b, sig.arity, '[', ']')

	case sigSubscriptSetter:
		signatureParameterList(&b, sig.arity-1, '[', ']')
		b.WriteByte('=')
		signatureParameterList(&b, 1, '(', ')')

	case sigInitializer:
		b.Reset()
		b.WriteString("init ")
		b.WriteString(sig.name)
		signatureParameterList(&b, sig.arity, '(', ')')
	}

	return b.String()
}

// signatureSymbol gets the symbol for a method with sig.
func (c *compiler) signatureSymbol(sig *signature) int {
	return c.methodSymbol(signatureToString(sig))
}

// signatureFromToken returns a signature with typ whose name is from the
// last consumed token.
func (c *compiler) signatureFromToken(typ signatureType) signature {
	tok := &c.parser.previous
	sig := signature{name: tok.text, typ: typ, arity: 0}

	if len(sig.name) > maxMethodName {
		c.error("Method names cannot be longer than %d characters.", maxMethodName)
		sig.name = sig.name[:maxMethodName]
	}

	return sig
}

// finishArgumentList parses a comma-separated list of arguments. Modifies
// sig to include the arity of the argument list.
func (c *compiler) finishArgumentList(sig *signature) {
	for {
		c.ignoreNewlines()
		sig.arity++
		c.validateNumParameters(sig.arity)
		c.expression()
		if !c.match(tokenComma) {
			break
		}
	}

	// Allow a newline before the closing delimiter.
	c.ignoreNewlines()
}

// callSignature compiles a method call with sig using instruction.
func (c *compiler) callSignature(instruction Code, sig *signature) {
	symbol := c.signatureSymbol(sig)
	c.emitShortArg(instruction+Code(sig.arity), symbol)

	if instruction == opSuper0 {
		// Super calls need to be statically bound to the class's
		// superclass. This ensures we call the right method even when a
		// method containing a super call is inherited by another subclass.
		//
		// We bind it at class definition time by storing a reference to the
		// superclass in a constant. So, here, we create a slot in the
		// constant table and store null in it. When the method is bound,
		// we'll look up the superclass then and store it in the constant
		// slot.
		c.emitShort(c.addConstant(nullVal))
	}
}

// callMethod compiles a method call with numArgs for a method with name.
func (c *compiler) callMethod(numArgs int, name string) {
	symbol := c.methodSymbol(name)
	c.emitShortArg(opCall0+Code(numArgs), symbol)
}

// methodCall compiles an (optional) argument list for a method call with
// methodSignature and then calls it.
func (c *compiler) methodCall(instruction Code, sig *signature) {
	// Make a new signature that contains the updated arity and type based on
	// the arguments we find.
	called := signature{name: sig.name, typ: sigGetter, arity: 0}

	// Parse the argument list, if any.
	if c.match(tokenLeftParen) {
		called.typ = sigMethod

		// Allow new line before an empty argument list
		c.ignoreNewlines()

		// Allow empty an argument list.
		if c.peek() != tokenRightParen {
			c.finishArgumentList(&called)
		}
		c.consume(tokenRightParen, "Expect ')' after arguments.")
	}

	// Parse the block argument, if any.
	if c.match(tokenLeftBrace) {
		// Include the block argument in the arity.
		called.typ = sigMethod
		called.arity++

		fnCompiler := &compiler{}
		initCompiler(fnCompiler, c.parser, c, false)

		// Make a dummy signature to track the arity.
		fnSignature := signature{name: "", typ: sigMethod, arity: 0}

		// Parse the parameter list, if any.
		if c.match(tokenPipe) {
			fnCompiler.finishParameterList(&fnSignature)
			c.consume(tokenPipe, "Expect '|' after function parameters.")
		}

		fnCompiler.fn.arity = fnSignature.arity

		fnCompiler.finishBody()

		// Name the function based on the method its passed to.
		blockName := signatureToString(&called) + " block argument"
		fnCompiler.endCompiler(blockName)
	}

	// TODO: Allow Grace-style mixfix methods?

	// If this is a super() call for an initializer, make sure we got an
	// actual argument list.
	if sig.typ == sigInitializer {
		if called.typ != sigMethod {
			c.error("A superclass constructor must have an argument list.")
		}

		called.typ = sigInitializer
	}

	c.callSignature(instruction, &called)
}

// namedCall compiles a call whose name is the previously consumed token.
// This includes getters, method calls with arguments, and setter calls.
func (c *compiler) namedCall(canAssign bool, instruction Code) {
	// Get the token for the method name.
	sig := c.signatureFromToken(sigGetter)

	if canAssign && c.match(tokenEq) {
		c.ignoreNewlines()

		// Build the setter signature.
		sig.typ = sigSetter
		sig.arity = 1

		// Compile the assigned value.
		c.expression()
		c.callSignature(instruction, &sig)
	} else {
		c.methodCall(instruction, &sig)
		c.allowLineBeforeDot()
	}
}

// loadVariable emits the code to load a variable onto the stack.
func (c *compiler) loadVariable(v variable) {
	switch v.scope {
	case scopeLocal:
		c.loadLocal(v.index)
	case scopeUpvalue:
		c.emitByteArg(opLoadUpvalue, v.index)
	case scopeModule:
		c.emitShortArg(opLoadModuleVar, v.index)
	}
}

// loadThis loads the receiver of the currently enclosing method. Correctly
// handles functions defined inside methods.
func (c *compiler) loadThis() {
	c.loadVariable(c.resolveNonmodule("this"))
}

// loadCoreVariable pushes the value for a module-level variable implicitly
// imported from core.
func (c *compiler) loadCoreVariable(name string) {
	symbol := c.parser.module.variableNames.find(name)
	c.emitShortArg(opLoadModuleVar, symbol)
}

// grouping is a parenthesized expression.
func grouping(c *compiler, canAssign bool) {
	c.expression()
	c.consume(tokenRightParen, "Expect ')' after expression.")
}

// list is a list literal.
func list(c *compiler, canAssign bool) {
	// Instantiate a new list.
	c.loadCoreVariable("List")
	c.callMethod(0, "new()")

	// Compile the list elements. Each one compiles to a ".add()" call.
	for {
		c.ignoreNewlines()

		// Stop if we hit the end of the list.
		if c.peek() == tokenRightBracket {
			break
		}

		// The element.
		c.expression()
		c.callMethod(1, "addCore_(_)")
		if !c.match(tokenComma) {
			break
		}
	}

	// Allow newlines before the closing ']'.
	c.ignoreNewlines()
	c.consume(tokenRightBracket, "Expect ']' after list elements.")
}

// mapLiteral is a map literal.
func mapLiteral(c *compiler, canAssign bool) {
	// Instantiate a new map.
	c.loadCoreVariable("Map")
	c.callMethod(0, "new()")

	// Compile the map elements. Each one is compiled to just invoke the
	// subscript setter on the map.
	for {
		c.ignoreNewlines()

		// Stop if we hit the end of the map.
		if c.peek() == tokenRightBrace {
			break
		}

		// The key.
		c.parsePrecedence(precUnary)
		c.consume(tokenColon, "Expect ':' after map key.")
		c.ignoreNewlines()

		// The value.
		c.expression()
		c.callMethod(2, "addCore_(_,_)")
		if !c.match(tokenComma) {
			break
		}
	}

	// Allow newlines before the closing '}'.
	c.ignoreNewlines()
	c.consume(tokenRightBrace, "Expect '}' after map entries.")
}

// unaryOp is a unary operator like `-foo`.
func unaryOp(c *compiler, canAssign bool) {
	rule := getRule(c.parser.previous.typ)

	c.ignoreNewlines()

	// Compile the argument.
	c.parsePrecedence(precUnary + 1)

	// Call the operator method on the left-hand side.
	c.callMethod(0, rule.name[:1])
}

func boolean(c *compiler, canAssign bool) {
	if c.parser.previous.typ == tokenFalse {
		c.emitOp(opFalse)
	} else {
		c.emitOp(opTrue)
	}
}

// getEnclosingClassCompiler walks the compiler chain to find the compiler
// for the nearest class enclosing this one. Returns nil if not currently
// inside a class definition.
func getEnclosingClassCompiler(c *compiler) *compiler {
	for c != nil {
		if c.enclosingClass != nil {
			return c
		}
		c = c.parent
	}
	return nil
}

// getEnclosingClass walks the compiler chain to find the nearest class
// enclosing this one. Returns nil if not currently inside a class
// definition.
func getEnclosingClass(c *compiler) *classInfo {
	c = getEnclosingClassCompiler(c)
	if c == nil {
		return nil
	}
	return c.enclosingClass
}

func field(c *compiler, canAssign bool) {
	// Initialize it with a fake value so we can keep parsing and minimize
	// the number of cascaded errors.
	fieldIndex := maxFields

	enclosingClass := getEnclosingClass(c)

	if enclosingClass == nil {
		c.error("Cannot reference a field outside of a class definition.")
	} else if enclosingClass.isForeign {
		c.error("Cannot define fields in a foreign class.")
	} else if enclosingClass.inStatic {
		c.error("Cannot use an instance field in a static method.")
	} else {
		// Look up the field, or implicitly define it.
		fieldIndex = enclosingClass.fields.ensure(c.parser.vm, c.parser.previous.text)

		if fieldIndex >= maxFields {
			c.error("A class can only have %d fields.", maxFields)
		}
	}

	// If there's an "=" after a field name, it's an assignment.
	isLoad := true
	if canAssign && c.match(tokenEq) {
		// Compile the right-hand side.
		c.expression()
		isLoad = false
	}

	// If we're directly inside a method, use a more optimal instruction.
	if c.parent != nil && c.parent.enclosingClass == enclosingClass {
		if isLoad {
			c.emitByteArg(opLoadFieldThis, fieldIndex)
		} else {
			c.emitByteArg(opStoreFieldThis, fieldIndex)
		}
	} else {
		c.loadThis()
		if isLoad {
			c.emitByteArg(opLoadField, fieldIndex)
		} else {
			c.emitByteArg(opStoreField, fieldIndex)
		}
	}

	c.allowLineBeforeDot()
}

// bareName compiles a read or assignment to v.
func (c *compiler) bareName(canAssign bool, v variable) {
	// If there's an "=" after a bare name, it's a variable assignment.
	if canAssign && c.match(tokenEq) {
		// Compile the right-hand side.
		c.expression()

		// Emit the store instruction.
		switch v.scope {
		case scopeLocal:
			c.emitByteArg(opStoreLocal, v.index)
		case scopeUpvalue:
			c.emitByteArg(opStoreUpvalue, v.index)
		case scopeModule:
			c.emitShortArg(opStoreModuleVar, v.index)
		}
		return
	}

	// Emit the load instruction.
	c.loadVariable(v)

	c.allowLineBeforeDot()
}

func staticField(c *compiler, canAssign bool) {
	classCompiler := getEnclosingClassCompiler(c)
	if classCompiler == nil {
		c.error("Cannot use a static field outside of a class definition.")
		return
	}

	// Look up the name in the scope chain.
	tok := &c.parser.previous

	// If this is the first time we've seen this static field, implicitly
	// define it as a variable in the scope surrounding the class
	// definition.
	if classCompiler.resolveLocal(tok.text) == -1 {
		symbol := classCompiler.declareVariable(nil)

		// Implicitly initialize it to null.
		classCompiler.emitOp(opNull)
		classCompiler.defineVariable(symbol)
	}

	// It definitely exists now, so resolve it properly. This is different
	// from the above resolveLocal() call because we may have already closed
	// over it as an upvalue.
	v := c.resolveName(tok.text)
	c.bareName(canAssign, v)
}

// name compiles a variable name or method call with an implicit receiver.
func name(c *compiler, canAssign bool) {
	// Look for the name in the scope chain up to the nearest enclosing
	// method.
	tok := &c.parser.previous

	v := c.resolveNonmodule(tok.text)
	if v.index != -1 {
		c.bareName(canAssign, v)
		return
	}

	// TODO: The fact that we return above here if the variable is known and
	// parse an optional argument list below if not means that the grammar
	// is not context-free. A line of code in a method like "someName(foo)"
	// is a parse error if "someName" is a defined variable in the
	// surrounding scope and not if it isn't. Fix this. One option is to
	// have "someName(foo)" always resolve to a self-call if there is an
	// argument list, but that makes getters a little confusing.

	// If we're inside a method and the name is lowercase, treat it as a
	// method on this.
	if isLocalName(tok.text) && getEnclosingClass(c) != nil {
		c.loadThis()
		c.namedCall(canAssign, opCall0)
		return
	}

	// Otherwise, look for a module-level variable with the name.
	v.scope = scopeModule
	v.index = c.parser.module.variableNames.find(tok.text)
	if v.index == -1 {
		// Implicitly define a module-level variable in the hopes that we get
		// a real definition later.
		v.index = declareVariable(c.parser.vm, c.parser.module, tok.text, tok.line)

		if v.index == -2 {
			c.error("Too many module variables defined.")
		}
	}

	c.bareName(canAssign, v)
}

func null(c *compiler, canAssign bool) {
	c.emitOp(opNull)
}

// literal is a number or string literal.
func literal(c *compiler, canAssign bool) {
	c.emitConstant(c.parser.previous.value)
}

// stringInterpolation is a string literal that contains interpolated
// expressions.
//
// Interpolation is syntactic sugar for calling ".join()" on a list. So the
// string:
//
//	"a %(b + c) d"
//
// is compiled roughly like:
//
//	["a ", b + c, " d"].join()
func stringInterpolation(c *compiler, canAssign bool) {
	// Instantiate a new list.
	c.loadCoreVariable("List")
	c.callMethod(0, "new()")

	for {
		// The opening string part.
		literal(c, false)
		c.callMethod(1, "addCore_(_)")

		// The interpolated expression.
		c.ignoreNewlines()
		c.expression()
		c.callMethod(1, "addCore_(_)")

		c.ignoreNewlines()
		if !c.match(tokenInterpolation) {
			break
		}
	}

	// The trailing string part.
	c.consume(tokenString, "Expect end of string interpolation.")
	literal(c, false)
	c.callMethod(1, "addCore_(_)")

	// The list of interpolated parts.
	c.callMethod(0, "join()")
}

func super_(c *compiler, canAssign bool) {
	enclosingClass := getEnclosingClass(c)
	if enclosingClass == nil {
		c.error("Cannot use 'super' outside of a method.")
	}

	c.loadThis()

	// TODO: Super operator calls.
	// TODO: There's no syntax for invoking a superclass constructor with a
	// different name from the enclosing one. Figure that out.

	// See if it's a named super call, or an unnamed one.
	if c.match(tokenDot) {
		// Compile the superclass call.
		c.consume(tokenName, "Expect method name after 'super.'.")
		c.namedCall(canAssign, opSuper0)
	} else if enclosingClass != nil {
		// No explicit name, so use the name of the enclosing method. Make
		// sure we check that enclosingClass isn't nil first. We've already
		// reported the error, but we don't want to crash here.
		c.methodCall(opSuper0, enclosingClass.signature)
	}
}

func this_(c *compiler, canAssign bool) {
	if getEnclosingClass(c) == nil {
		c.error("Cannot use 'this' outside of a method.")
		return
	}

	c.loadThis()
}

// subscript is a subscript operator like `foo[bar]`.
func subscript(c *compiler, canAssign bool) {
	sig := signature{name: "", typ: sigSubscript, arity: 0}

	// Parse the argument list.
	c.finishArgumentList(&sig)
	c.consume(tokenRightBracket, "Expect ']' after arguments.")

	c.allowLineBeforeDot()

	if canAssign && c.match(tokenEq) {
		sig.typ = sigSubscriptSetter

		// Compile the assigned value.
		sig.arity++
		c.validateNumParameters(sig.arity)
		c.expression()
	}

	c.callSignature(opCall0, &sig)
}

func call(c *compiler, canAssign bool) {
	c.ignoreNewlines()
	c.consume(tokenName, "Expect method name after '.'.")
	c.namedCall(canAssign, opCall0)
}

func and_(c *compiler, canAssign bool) {
	c.ignoreNewlines()

	// Skip the right argument if the left is false.
	jump := c.emitJump(opAnd)
	c.parsePrecedence(precLogicalAnd)
	c.patchJump(jump)
}

func or_(c *compiler, canAssign bool) {
	c.ignoreNewlines()

	// Skip the right argument if the left is true.
	jump := c.emitJump(opOr)
	c.parsePrecedence(precLogicalOr)
	c.patchJump(jump)
}

func conditional(c *compiler, canAssign bool) {
	// Ignore newline after '?'.
	c.ignoreNewlines()

	// Jump to the else branch if the condition is false.
	ifJump := c.emitJump(opJumpIf)

	// Compile the then branch.
	c.parsePrecedence(precConditional)

	c.consume(tokenColon, "Expect ':' after then branch of conditional operator.")
	c.ignoreNewlines()

	// Jump over the else branch when the if branch is taken.
	elseJump := c.emitJump(opJump)

	// Compile the else branch.
	c.patchJump(ifJump)

	c.parsePrecedence(precAssignment)

	// Patch the jump over the else.
	c.patchJump(elseJump)
}

func infixOp(c *compiler, canAssign bool) {
	rule := getRule(c.parser.previous.typ)

	// An infix operator cannot end an expression.
	c.ignoreNewlines()

	// Compile the right-hand side.
	c.parsePrecedence(rule.precedence + 1)

	// Call the operator method on the left-hand side.
	sig := signature{name: rule.name, typ: sigMethod, arity: 1}
	c.callSignature(opCall0, &sig)
}

// infixSignature compiles a method signature for an infix operator.
func infixSignature(c *compiler, sig *signature) {
	// Add the RHS parameter.
	sig.typ = sigMethod
	sig.arity = 1

	// Parse the parameter name.
	c.consume(tokenLeftParen, "Expect '(' after operator name.")
	c.declareNamedVariable()
	c.consume(tokenRightParen, "Expect ')' after parameter name.")
}

// unarySignature compiles a method signature for an unary operator (i.e.
// "!").
func unarySignature(c *compiler, sig *signature) {
	// Do nothing. The name is already complete.
	sig.typ = sigGetter
}

// mixedSignature compiles a method signature for an operator that can
// either be unary or infix (i.e. "-").
func mixedSignature(c *compiler, sig *signature) {
	sig.typ = sigGetter

	// If there is a parameter, it's an infix operator, otherwise it's unary.
	if c.match(tokenLeftParen) {
		// Add the RHS parameter.
		sig.typ = sigMethod
		sig.arity = 1

		// Parse the parameter name.
		c.declareNamedVariable()
		c.consume(tokenRightParen, "Expect ')' after parameter name.")
	}
}

// maybeSetter compiles an optional setter parameter in a method signature.
//
// Returns true if it was a setter.
func (c *compiler) maybeSetter(sig *signature) bool {
	// See if it's a setter.
	if !c.match(tokenEq) {
		return false
	}

	// It's a setter.
	if sig.typ == sigSubscript {
		sig.typ = sigSubscriptSetter
	} else {
		sig.typ = sigSetter
	}

	// Parse the value parameter.
	c.consume(tokenLeftParen, "Expect '(' after '='.")
	c.declareNamedVariable()
	c.consume(tokenRightParen, "Expect ')' after parameter name.")

	sig.arity++

	return true
}

// subscriptSignature compiles a method signature for a subscript operator.
func subscriptSignature(c *compiler, sig *signature) {
	sig.typ = sigSubscript

	// The signature currently has "[" as its name since that was the token
	// that matched it. Clear that out.
	sig.name = ""

	// Parse the parameters inside the subscript.
	c.finishParameterList(sig)
	c.consume(tokenRightBracket, "Expect ']' after parameters.")

	c.maybeSetter(sig)
}

// parameterList parses an optional parenthesized parameter list. Updates
// `type` and `arity` in sig to match what was parsed.
func (c *compiler) parameterList(sig *signature) {
	// The parameter list is optional.
	if !c.match(tokenLeftParen) {
		return
	}

	sig.typ = sigMethod

	// Allow new line before an empty argument list
	c.ignoreNewlines()

	// Allow an empty parameter list.
	if c.match(tokenRightParen) {
		return
	}

	c.finishParameterList(sig)
	c.consume(tokenRightParen, "Expect ')' after parameters.")
}

// namedSignature compiles a method signature for a named method or setter.
func namedSignature(c *compiler, sig *signature) {
	sig.typ = sigGetter

	// If it's a setter, it can't also have a parameter list.
	if c.maybeSetter(sig) {
		return
	}

	// Regular named method with an optional parameter list.
	c.parameterList(sig)
}

// constructorSignature compiles a method signature for a constructor.
func constructorSignature(c *compiler, sig *signature) {
	c.consume(tokenName, "Expect constructor name after 'construct'.")

	// Capture the name.
	*sig = c.signatureFromToken(sigInitializer)

	if c.match(tokenEq) {
		c.error("A constructor cannot be a setter.")
	}

	if !c.match(tokenLeftParen) {
		c.error("A constructor cannot be a getter.")
		return
	}

	// Allow an empty parameter list.
	if c.match(tokenRightParen) {
		return
	}

	c.finishParameterList(sig)
	c.consume(tokenRightParen, "Expect ')' after parameters.")
}

// rules is the grammar table. It is indexed by token type and initialized
// in init() to break the initialization cycle through getRule.
var rules [numTokenTypes]grammarRule

func init() {
	unused := grammarRule{nil, nil, nil, precNone, ""}
	prefix := func(fn grammarFn) grammarRule { return grammarRule{fn, nil, nil, precNone, ""} }
	infix := func(prec precedence, fn grammarFn) grammarRule { return grammarRule{nil, fn, nil, prec, ""} }
	infixOperator := func(prec precedence, name string) grammarRule {
		return grammarRule{nil, infixOp, infixSignature, prec, name}
	}
	prefixOperator := func(name string) grammarRule {
		return grammarRule{unaryOp, nil, unarySignature, precNone, name}
	}
	operator := func(name string) grammarRule {
		return grammarRule{unaryOp, infixOp, mixedSignature, precTerm, name}
	}

	rules = [numTokenTypes]grammarRule{
		tokenLeftParen:     prefix(grouping),
		tokenRightParen:    unused,
		tokenLeftBracket:   {list, subscript, subscriptSignature, precCall, ""},
		tokenRightBracket:  unused,
		tokenLeftBrace:     prefix(mapLiteral),
		tokenRightBrace:    unused,
		tokenColon:         unused,
		tokenDot:           infix(precCall, call),
		tokenDotDot:        infixOperator(precRange, ".."),
		tokenDotDotDot:     infixOperator(precRange, "..."),
		tokenComma:         unused,
		tokenStar:          infixOperator(precFactor, "*"),
		tokenSlash:         infixOperator(precFactor, "/"),
		tokenPercent:       infixOperator(precFactor, "%"),
		tokenHash:          unused,
		tokenPlus:          infixOperator(precTerm, "+"),
		tokenMinus:         operator("-"),
		tokenLtLt:          infixOperator(precBitwiseShift, "<<"),
		tokenGtGt:          infixOperator(precBitwiseShift, ">>"),
		tokenPipe:          infixOperator(precBitwiseOr, "|"),
		tokenPipePipe:      infix(precLogicalOr, or_),
		tokenCaret:         infixOperator(precBitwiseXor, "^"),
		tokenAmp:           infixOperator(precBitwiseAnd, "&"),
		tokenAmpAmp:        infix(precLogicalAnd, and_),
		tokenBang:          prefixOperator("!"),
		tokenTilde:         prefixOperator("~"),
		tokenQuestion:      infix(precAssignment, conditional),
		tokenEq:            unused,
		tokenLt:            infixOperator(precComparison, "<"),
		tokenGt:            infixOperator(precComparison, ">"),
		tokenLtEq:          infixOperator(precComparison, "<="),
		tokenGtEq:          infixOperator(precComparison, ">="),
		tokenEqEq:          infixOperator(precEquality, "=="),
		tokenBangEq:        infixOperator(precEquality, "!="),
		tokenBreak:         unused,
		tokenContinue:      unused,
		tokenClass:         unused,
		tokenConstruct:     {nil, nil, constructorSignature, precNone, ""},
		tokenElse:          unused,
		tokenFalse:         prefix(boolean),
		tokenFor:           unused,
		tokenForeign:       unused,
		tokenIf:            unused,
		tokenImport:        unused,
		tokenAs:            unused,
		tokenIn:            unused,
		tokenIs:            infixOperator(precIs, "is"),
		tokenNull:          prefix(null),
		tokenReturn:        unused,
		tokenStatic:        unused,
		tokenSuper:         prefix(super_),
		tokenThis:          prefix(this_),
		tokenTrue:          prefix(boolean),
		tokenVar:           unused,
		tokenWhile:         unused,
		tokenField:         prefix(field),
		tokenStaticField:   prefix(staticField),
		tokenName:          {name, nil, namedSignature, precNone, ""},
		tokenNumber:        prefix(literal),
		tokenString:        prefix(literal),
		tokenInterpolation: prefix(stringInterpolation),
		tokenLine:          unused,
		tokenError:         unused,
		tokenEOF:           unused,
	}
}

// getRule gets the grammarRule associated with tokens of typ.
func getRule(typ tokenType) *grammarRule { return &rules[typ] }

// parsePrecedence is the main entrypoint for the top-down operator
// precedence parser.
func (c *compiler) parsePrecedence(prec precedence) {
	c.parser.nextToken()
	prefix := rules[c.parser.previous.typ].prefix

	if prefix == nil {
		c.error("Expected expression.")
		return
	}

	// Track if the precendence of the surrounding expression is low enough
	// to allow an assignment inside this one. We can't compile an
	// assignment like a normal expression because it requires us to handle
	// the LHS specially -- it needs to be an lvalue, not an rvalue. So, for
	// each of the kinds of expressions that are valid lvalues -- names,
	// subscripts, fields, etc. -- we pass in whether or not it appears in a
	// context loose enough to allow "=". If so, it will parse the "=" itself
	// and handle it appropriately.
	canAssign := prec <= precConditional
	prefix(c, canAssign)

	for prec <= rules[c.parser.current.typ].precedence {
		c.parser.nextToken()
		infix := rules[c.parser.previous.typ].infix
		infix(c, canAssign)
	}
}

// expression parses an expression. Unlike statements, expressions leave a
// resulting value on the stack.
func (c *compiler) expression() {
	c.parsePrecedence(precLowest)
}

// getByteCountForArguments returns the number of bytes for the arguments
// to the instruction at ip in fn's bytecode.
func getByteCountForArguments(bytecode []byte, constants []Value, ip int) int {
	instruction := Code(bytecode[ip])
	switch instruction {
	case opNull, opFalse, opTrue, opPop, opCloseUpvalue, opReturn, opEnd,
		opLoadLocal0, opLoadLocal1, opLoadLocal2, opLoadLocal3, opLoadLocal4,
		opLoadLocal5, opLoadLocal6, opLoadLocal7, opLoadLocal8,
		opConstruct, opForeignConstruct, opForeignClass, opEndModule, opEndClass:
		return 0

	case opLoadLocal, opStoreLocal, opLoadUpvalue, opStoreUpvalue,
		opLoadFieldThis, opStoreFieldThis, opLoadField, opStoreField, opClass:
		return 1

	case opConstant, opLoadModuleVar, opStoreModuleVar,
		opCall0, opCall1, opCall2, opCall3, opCall4, opCall5, opCall6, opCall7,
		opCall8, opCall9, opCall10, opCall11, opCall12, opCall13, opCall14,
		opCall15, opCall16, opJump, opLoop, opJumpIf, opAnd, opOr,
		opMethodInstance, opMethodStatic, opImportModule, opImportVariable:
		return 2

	case opSuper0, opSuper1, opSuper2, opSuper3, opSuper4, opSuper5, opSuper6,
		opSuper7, opSuper8, opSuper9, opSuper10, opSuper11, opSuper12,
		opSuper13, opSuper14, opSuper15, opSuper16, opForIter:
		return 4

	case opClosure:
		constant := int(bytecode[ip+1])<<8 | int(bytecode[ip+2])
		loadedFn := constants[constant].asFn()

		// There are two bytes for the constant, then two for each upvalue.
		return 2 + (loadedFn.numUpvalues * 2)
	}

	panic("unreachable")
}

// startLoop marks the beginning of a loop. Keeps track of the current
// instruction so we know what to loop back to at the end of the body.
func (c *compiler) startLoop(l *loop) {
	l.enclosing = c.loop
	l.start = len(c.fn.code) - 1
	l.scopeDepth = c.scopeDepth
	c.loop = l
}

// testExitLoop emits the CODE_JUMP_IF instruction used to test the loop
// condition and potentially exit the loop. Keeps track of the instruction
// so we can patch it later once we know where the end of the body is.
func (c *compiler) testExitLoop() {
	c.loop.exitJump = c.emitJump(opJumpIf)
}

// loopBody compiles the body of the loop and tracks its extent so that
// contained "break" statements can be handled correctly.
func (c *compiler) loopBody() {
	c.loop.body = len(c.fn.code)
	c.statement()
}

// endLoop ends the current innermost loop. Patches up all jumps and breaks
// now that we know where the end of the loop is.
func (c *compiler) endLoop() {
	// We don't check for overflow here since the forward jump over the loop
	// body will report an error for the same problem.
	loopOffset := len(c.fn.code) - c.loop.start + 2
	c.emitShortArg(opLoop, loopOffset)

	c.patchJump(c.loop.exitJump)

	// Find any break placeholder instructions (which will be CODE_END in the
	// bytecode) and replace them with real jumps.
	i := c.loop.body
	for i < len(c.fn.code) {
		if Code(c.fn.code[i]) == opEnd {
			c.fn.code[i] = byte(opJump)
			c.patchJump(i + 1)
			i += 3
		} else {
			// Skip this instruction and its arguments.
			i += 1 + getByteCountForArguments(c.fn.code, c.fn.constants, i)
		}
	}

	c.loop = c.loop.enclosing
}

func (c *compiler) forStatement() {
	// A for statement like:
	//
	//     for (i in sequence.expression) {
	//       System.print(i)
	//     }
	//
	// Is compiled to bytecode almost as if the source looked like this:
	//
	//     {
	//       var seq_ = sequence.expression
	//       var iter_
	//       while (iter_ = seq_.iterate(iter_)) {
	//         var i = seq_.iteratorValue(iter_)
	//         System.print(i)
	//       }
	//     }
	//
	// It's not exactly this, because the synthetic variables `seq_` and
	// `iter_` actually get names that aren't valid Wren identfiers, but that's
	// the basic idea.
	//
	// The important parts are:
	// - The sequence expression is only evaluated once.
	// - The .iterate() method is used to advance the iterator and determine
	//   if it should exit the loop.
	// - The .iteratorValue() method is used to get the value at the current
	//   iterator position.

	// Create a scope for the hidden local variables used for the iterator.
	c.pushScope()

	c.consume(tokenLeftParen, "Expect '(' after 'for'.")
	c.consume(tokenName, "Expect for loop variable name.")

	// Remember the name of the loop variable.
	loopVarName := c.parser.previous.text

	c.consume(tokenIn, "Expect 'in' after loop variable.")
	c.ignoreNewlines()

	// Evaluate the sequence expression and store it in a hidden local
	// variable. The space in the variable name ensures it won't collide with
	// a user-defined variable.
	c.expression()

	// Verify that there is space to hidden local variables.
	// Note that we expect only two addLocal calls next to each other in the
	// following code.
	if len(c.locals)+2 > maxLocals {
		c.error("Cannot declare more than %d variables in one scope. (Not enough space for for-loops internal variables)",
			maxLocals)
		return
	}
	seqSlot := c.addLocal("seq ")

	// Create another hidden local for the iterator object.
	null(c, false)
	iterSlot := c.addLocal("iter ")

	c.consume(tokenRightParen, "Expect ')' after loop expression.")

	l := &loop{}
	c.startLoop(l)

	// FOR_ITER (not in the C implementation) does what the code after it
	// does, for the built-in List and Range, whose iterate(_) and
	// iteratorValue(_) cannot be redefined: it advances the iterator, exits
	// the loop or pushes the value, and jumps to the body. For any other
	// sequence, or an iterator those methods would reject, it does nothing
	// and the code after it runs. Its operands are the two slots, then the
	// offsets of the body and of the exit JUMP_IF from the end of the
	// operands.
	c.emitOp(opForIter)
	c.emitByte(seqSlot)
	c.emitByte(iterSlot)
	bodyOffset := c.emitByte(0)
	jumpIfOffset := c.emitByte(0)
	forIterEnd := len(c.fn.code)

	// Advance the iterator by calling the ".iterate" method on the sequence.
	c.loadLocal(seqSlot)
	c.loadLocal(iterSlot)

	// Update and test the iterator.
	c.callMethod(1, "iterate(_)")
	c.emitByteArg(opStoreLocal, iterSlot)
	c.fn.code[jumpIfOffset] = byte(len(c.fn.code) - forIterEnd)
	c.testExitLoop()

	// Get the current value in the sequence by calling ".iteratorValue".
	c.loadLocal(seqSlot)
	c.loadLocal(iterSlot)
	c.callMethod(1, "iteratorValue(_)")
	// At most 20 bytes of code between, so the offsets fit in a byte.
	c.fn.code[bodyOffset] = byte(len(c.fn.code) - forIterEnd)

	// Bind the loop variable in its own scope. This ensures we get a fresh
	// variable each iteration so that closures for it don't all see the
	// same one.
	c.pushScope()
	c.addLocal(loopVarName)

	c.loopBody()

	// Loop variable.
	c.popScope()

	c.endLoop()

	// Hidden variables.
	c.popScope()
}

func (c *compiler) ifStatement() {
	// Compile the condition.
	c.consume(tokenLeftParen, "Expect '(' after 'if'.")
	c.expression()
	c.consume(tokenRightParen, "Expect ')' after if condition.")

	// Jump to the else branch if the condition is false.
	ifJump := c.emitJump(opJumpIf)

	// Compile the then branch.
	c.statement()

	// Compile the else branch if there is one.
	if c.match(tokenElse) {
		// Jump over the else branch when the if branch is taken.
		elseJump := c.emitJump(opJump)
		c.patchJump(ifJump)

		c.statement()

		// Patch the jump over the else.
		c.patchJump(elseJump)
	} else {
		c.patchJump(ifJump)
	}
}

func (c *compiler) whileStatement() {
	l := &loop{}
	c.startLoop(l)

	// Compile the condition.
	c.consume(tokenLeftParen, "Expect '(' after 'while'.")
	c.expression()
	c.consume(tokenRightParen, "Expect ')' after while condition.")

	c.testExitLoop()
	c.loopBody()
	c.endLoop()
}

// statement compiles a simple statement. These can only appear at the
// top-level or within curly blocks. Simple statements exclude variable
// binding statements like "var" and "class" which are not allowed directly
// in places like the branches of an "if" statement.
//
// Unlike expressions, statements do not leave a value on the stack.
func (c *compiler) statement() {
	if c.match(tokenBreak) {
		if c.loop == nil {
			c.error("Cannot use 'break' outside of a loop.")
			return
		}

		// Since we will be jumping out of the scope, make sure any locals in
		// it are discarded first.
		c.discardLocals(c.loop.scopeDepth + 1)

		// Emit a placeholder instruction for the jump to the end of the body.
		// When we're done compiling the loop body and know where the end is,
		// we'll replace these with `CODE_JUMP` instructions with appropriate
		// offsets. We use `CODE_END` here because that can't occur in the
		// middle of bytecode.
		c.emitJump(opEnd)
	} else if c.match(tokenContinue) {
		if c.loop == nil {
			c.error("Cannot use 'continue' outside of a loop.")
			return
		}

		// Since we will be jumping out of the scope, make sure any locals in
		// it are discarded first.
		c.discardLocals(c.loop.scopeDepth + 1)

		// emit a jump back to the top of the loop
		loopOffset := len(c.fn.code) - c.loop.start + 2
		c.emitShortArg(opLoop, loopOffset)
	} else if c.match(tokenFor) {
		c.forStatement()
	} else if c.match(tokenIf) {
		c.ifStatement()
	} else if c.match(tokenReturn) {
		// Compile the return value.
		if c.peek() == tokenLine {
			// If there's no expression after return, initializers should
			// return 'this' and regular methods should return null
			if c.isInitializer {
				c.emitOp(opLoadLocal0)
			} else {
				c.emitOp(opNull)
			}
		} else {
			if c.isInitializer {
				c.error("A constructor cannot return a value.")
			}

			c.expression()
		}

		c.emitOp(opReturn)
	} else if c.match(tokenWhile) {
		c.whileStatement()
	} else if c.match(tokenLeftBrace) {
		// Block statement.
		c.pushScope()
		if c.finishBlock() {
			// Block was an expression, so discard it.
			c.emitOp(opPop)
		}
		c.popScope()
	} else {
		// Expression statement.
		c.expression()
		c.emitOp(opPop)
	}
}

// createConstructor creates a matching constructor method for an
// initializer with sig and initializerSymbol.
//
// Construction is a two-stage process in Wren that involves two separate
// methods. There is a static method that allocates a new instance of the
// class. It then invokes an initializer method on the new instance,
// forwarding along all of the constructor arguments to it.
//
// The allocator method always has a fixed implementation:
//
//	CODE_CONSTRUCT - Replace the class in slot 0 with a new instance of it.
//	CODE_CALL      - Invoke the initializer on the new instance.
//
// This creates that method and calls the initializer with
// initializerSymbol.
func (c *compiler) createConstructor(sig *signature, initializerSymbol int) {
	methodCompiler := &compiler{}
	initCompiler(methodCompiler, c.parser, c, true)

	// Allocate the instance.
	if c.enclosingClass.isForeign {
		methodCompiler.emitOp(opForeignConstruct)
	} else {
		methodCompiler.emitOp(opConstruct)
	}

	// Run its initializer.
	methodCompiler.emitShortArg(opCall0+Code(sig.arity), initializerSymbol)

	// Return the instance.
	methodCompiler.emitOp(opReturn)

	methodCompiler.endCompiler("")
}

// defineMethod loads the enclosing class onto the stack and then binds the
// function already on the stack as a method on that class.
func (c *compiler) defineMethod(classVariable variable, isStatic bool, methodSymbol int) {
	// Load the class. We have to do this for each method because we can't
	// keep the class on top of the stack. If there are static fields, they
	// will be locals above the initial variable slot for the class on the
	// stack. To skip past those, we just load the class each time right
	// before defining a method.
	c.loadVariable(classVariable)

	// Define the method.
	instruction := opMethodInstance
	if isStatic {
		instruction = opMethodStatic
	}
	c.emitShortArg(instruction, methodSymbol)
}

// declareMethod declares a method in the enclosing class with sig.
//
// Reports an error if a method with that signature is already declared.
// Returns the symbol for the method.
func (c *compiler) declareMethod(sig *signature, name string) int {
	symbol := c.signatureSymbol(sig)

	// See if the class has already declared method with this signature.
	info := c.enclosingClass
	methods := &info.methods
	if info.inStatic {
		methods = &info.staticMethods
	}
	for _, m := range *methods {
		if m == symbol {
			staticPrefix := ""
			if info.inStatic {
				staticPrefix = "static "
			}
			c.error("Class %s already defines a %smethod '%s'.",
				info.name.value, staticPrefix, name)
			break
		}
	}

	*methods = append(*methods, symbol)
	return symbol
}

func (c *compiler) consumeLiteral(message string) Value {
	if c.match(tokenFalse) {
		return falseVal
	}
	if c.match(tokenTrue) {
		return trueVal
	}
	if c.match(tokenNumber) {
		return c.parser.previous.value
	}
	if c.match(tokenString) {
		return c.parser.previous.value
	}
	if c.match(tokenName) {
		return c.parser.previous.value
	}

	c.errorMessage(message)
	c.parser.nextToken()
	return nullVal
}

func (c *compiler) matchAttribute() bool {
	if c.match(tokenHash) {
		c.numAttributes++
		runtimeAccess := c.match(tokenBang)
		if c.match(tokenName) {
			group := c.parser.previous.value
			ahead := c.peek()
			if ahead == tokenEq || ahead == tokenLine {
				key := group
				value := nullVal
				if c.match(tokenEq) {
					value = c.consumeLiteral("Expect a Bool, Num, String or Identifier literal for an attribute value.")
				}
				if runtimeAccess {
					c.addToAttributeGroup(nullVal, key, value)
				}
			} else if c.match(tokenLeftParen) {
				c.ignoreNewlines()
				if c.match(tokenRightParen) {
					c.error("Expected attributes in group, group cannot be empty.")
				} else {
					for c.peek() != tokenRightParen {
						c.consume(tokenName, "Expect name for attribute key.")
						key := c.parser.previous.value
						value := nullVal
						if c.match(tokenEq) {
							value = c.consumeLiteral("Expect a Bool, Num, String or Identifier literal for an attribute value.")
						}
						if runtimeAccess {
							c.addToAttributeGroup(group, key, value)
						}
						c.ignoreNewlines()
						if !c.match(tokenComma) {
							break
						}
						c.ignoreNewlines()
					}

					c.ignoreNewlines()
					c.consume(tokenRightParen, "Expected ')' after grouped attributes.")
				}
			} else {
				c.error("Expect an equal, newline or grouping after an attribute key.")
			}
		} else {
			c.error("Expect an attribute definition after #.")
		}

		c.consumeLine("Expect newline after attribute.")
		return true
	}

	return false
}

// method compiles a method definition inside a class body.
//
// Returns true if it compiled successfully, or false if the method couldn't
// be parsed.
func (c *compiler) method(classVariable variable) bool {
	// Parse any attributes before the method and store them.
	if c.matchAttribute() {
		return c.method(classVariable)
	}

	// TODO: What about foreign constructors?
	isForeign := c.match(tokenForeign)
	isStatic := c.match(tokenStatic)
	c.enclosingClass.inStatic = isStatic

	sigFn := rules[c.parser.current.typ].method
	c.parser.nextToken()

	if sigFn == nil {
		c.error("Expect method definition.")
		return false
	}

	// Build the method signature.
	sig := c.signatureFromToken(sigGetter)
	c.enclosingClass.signature = &sig

	methodCompiler := &compiler{}
	initCompiler(methodCompiler, c.parser, c, true)

	// Compile the method signature.
	sigFn(methodCompiler, &sig)

	methodCompiler.isInitializer = sig.typ == sigInitializer

	if isStatic && sig.typ == sigInitializer {
		c.error("A constructor cannot be static.")
	}

	// Include the full signature in debug messages in stack traces.
	fullSignature := signatureToString(&sig)

	// Copy any attributes the compiler collected into the enclosing class.
	c.copyMethodAttributes(isForeign, isStatic, fullSignature)

	// Check for duplicate methods. Doesn't matter that it's already been
	// defined, error will discard bytecode anyway.
	// Check if the method table already contains this symbol.
	methodSymbol := c.declareMethod(&sig, fullSignature)

	if isForeign {
		// Define a constant for the signature.
		c.emitConstant(newStringVal(c.parser.vm, fullSignature))
	} else {
		c.consume(tokenLeftBrace, "Expect '{' to begin method body.")
		methodCompiler.finishBody()
		methodCompiler.endCompiler(fullSignature)
	}

	// Define the method. For a constructor, this defines the instance
	// initializer method.
	c.defineMethod(classVariable, isStatic, methodSymbol)

	if sig.typ == sigInitializer {
		// Also define a matching constructor method on the metaclass.
		sig.typ = sigMethod
		constructorSymbol := c.signatureSymbol(&sig)

		c.createConstructor(&sig, methodSymbol)
		c.defineMethod(classVariable, true, constructorSymbol)
	}

	return true
}

// classDefinition compiles a class definition. Assumes the "class" token
// has already been consumed (along with a possibly preceding "foreign"
// token).
func (c *compiler) classDefinition(isForeign bool) {
	// Create a variable to store the class in.
	var classVariable variable
	if c.scopeDepth == -1 {
		classVariable.scope = scopeModule
	} else {
		classVariable.scope = scopeLocal
	}
	classVariable.index = c.declareNamedVariable()

	// Create shared class name value
	classNameString := newStringVal(c.parser.vm, c.parser.previous.text)

	// Create class name string to track method duplicates
	className := classNameString.asString()

	// Make a string constant for the name.
	c.emitConstant(classNameString)

	// Load the superclass (if there is one).
	if c.match(tokenIs) {
		c.parsePrecedence(precCall)
	} else {
		// Implicitly inherit from Object.
		c.loadCoreVariable("Object")
	}

	// Store a placeholder for the number of fields argument. We don't know
	// the count until we've compiled all the methods to see which fields are
	// used.
	numFieldsInstruction := -1
	if isForeign {
		c.emitOp(opForeignClass)
	} else {
		numFieldsInstruction = c.emitByteArg(opClass, 255)
	}

	// Store it in its name.
	c.defineVariable(classVariable.index)

	// Push a local variable scope. Static fields in a class body are hoisted
	// out into local variables declared in this scope. Methods that use them
	// will have upvalues referencing them.
	c.pushScope()

	info := &classInfo{}
	info.isForeign = isForeign
	info.name = className

	// Allocate attribute maps if necessary.
	// A method will allocate the methods one if needed
	if c.attributes.count > 0 {
		info.classAttributes = newMap(c.parser.vm)
	}
	info.methodAttributes = nil
	// Copy any existing attributes into the class
	c.copyAttributes(info.classAttributes)

	// Set up a symbol table for the class's fields. We'll initially compile
	// them to slots starting at zero. When the method is bound to the class,
	// the bytecode will be adjusted by [wrenBindMethod] to take inherited
	// fields into account.
	c.enclosingClass = info

	// Compile the method definitions.
	c.consume(tokenLeftBrace, "Expect '{' after class declaration.")
	c.matchLine()

	for !c.match(tokenRightBrace) {
		if !c.method(classVariable) {
			break
		}

		// Don't require a newline after the last definition.
		if c.match(tokenRightBrace) {
			break
		}

		c.consumeLine("Expect newline after definition in class.")
	}

	// If any attributes are present,
	// instantiate a ClassAttributes instance for the class
	// and send it over to CODE_END_CLASS
	hasAttr := info.classAttributes != nil || info.methodAttributes != nil
	if hasAttr {
		c.emitClassAttributes(info)
		c.loadVariable(classVariable)
		// At the moment, we don't have other uses for CODE_END_CLASS,
		// so we put it inside this condition. Later, we can always
		// emit it and use it as needed.
		c.emitOp(opEndClass)
	}

	// Update the class with the number of fields.
	if !isForeign {
		c.fn.code[numFieldsInstruction] = byte(info.fields.count())
	}

	// Clear symbol tables for tracking field and method names.
	info.fields.clear()
	c.enclosingClass = nil
	c.popScope()
}

// importStatement compiles an "import" statement.
//
// An import compiles to a series of instructions. Given:
//
//	import "foo" for Bar, Baz
//
// We compile a single IMPORT_MODULE "foo" instruction to load the module
// itself. When that finishes executing the imported module, it leaves the
// ObjModule in vm->lastModule. Then, for Bar and Baz, we:
//
//   - Declare a variable in the current scope with that name.
//   - Emit an IMPORT_VARIABLE instruction to load the variable's value from
//     the other module.
//   - Compile the code to store that value in the variable in this scope.
func (c *compiler) importStatement() {
	c.ignoreNewlines()
	c.consume(tokenString, "Expect a string after 'import'.")
	moduleConstant := c.addConstant(c.parser.previous.value)

	// Load the module.
	c.emitShortArg(opImportModule, moduleConstant)

	// Discard the unused result value from calling the module body's
	// closure.
	c.emitOp(opPop)

	// The for clause is optional.
	if !c.match(tokenFor) {
		return
	}

	// Compile the comma-separated list of variables to import.
	for {
		c.ignoreNewlines()

		c.consume(tokenName, "Expect variable name.")

		// We need to hold onto the source variable, in order to reference it
		// in the import later.
		sourceVariableToken := c.parser.previous

		// Define a string constant for the original variable name.
		sourceVariableConstant := c.addConstant(newStringVal(c.parser.vm, sourceVariableToken.text))

		// Store the symbol we care about for the variable
		slot := -1
		if c.match(tokenAs) {
			// import "module" for Source as Dest
			// Use 'Dest' as the name by declaring a new variable for it.
			// This parses a name after the 'as' and defines it.
			slot = c.declareNamedVariable()
		} else {
			// import "module" for Source
			// Uses 'Source' as the name directly
			slot = c.declareVariable(&sourceVariableToken)
		}

		// Load the variable from the other module.
		c.emitShortArg(opImportVariable, sourceVariableConstant)

		// Store the result in the variable here.
		c.defineVariable(slot)
		if !c.match(tokenComma) {
			break
		}
	}
}

// variableDefinition compiles a "var" variable definition statement.
func (c *compiler) variableDefinition() {
	// Grab its name, but don't declare it yet. A (local) variable shouldn't
	// be in scope in its own initializer.
	c.consume(tokenName, "Expect variable name.")
	nameToken := c.parser.previous

	// Compile the initializer.
	if c.match(tokenEq) {
		c.ignoreNewlines()
		c.expression()
	} else {
		// Default initialize it to null.
		null(c, false)
	}

	// Now put it in scope.
	symbol := c.declareVariable(&nameToken)
	c.defineVariable(symbol)
}

// definition compiles a "definition". These are the statements that bind
// new variables. They can only appear at the top level of a block and are
// prohibited in places like the non-curly body of an if or while.
func (c *compiler) definition() {
	if c.matchAttribute() {
		c.definition()
		return
	}

	if c.match(tokenClass) {
		c.classDefinition(false)
		return
	} else if c.match(tokenForeign) {
		c.consume(tokenClass, "Expect 'class' after 'foreign'.")
		c.classDefinition(true)
		return
	}

	c.disallowAttributes()

	if c.match(tokenImport) {
		c.importStatement()
	} else if c.match(tokenVar) {
		c.variableDefinition()
	} else {
		c.statement()
	}
}

// compile compiles source, a string of Wren source code located in module,
// to an ObjFn that will execute that code when invoked. Returns nil if the
// source contains any syntax errors.
//
// If isExpression is true, source should be a single expression, and this
// compiles it to a function that evaluates and returns that expression.
// Otherwise, source should be a series of top level statements.
//
// If printErrors is true, any compile errors are output to stderr.
// Otherwise, they are silently discarded.
func compile(vm *VM, module *ObjModule, source string, isExpression, printErrors bool) *ObjFn {
	// Skip the UTF-8 BOM if there is one.
	if strings.HasPrefix(source, "\xEF\xBB\xBF") {
		source = source[3:]
	}

	p := &parser{}
	p.vm = vm
	p.module = module
	p.source = source

	p.tokenStart = 0
	p.currentChar = 0
	p.currentLine = 1
	p.numParens = 0

	// Zero-init the current token. This will get copied to previous when
	// nextToken() is called below.
	p.next.typ = tokenError
	p.next.text = ""
	p.next.line = 0
	p.next.value = undefinedVal

	p.printErrors = printErrors
	p.hasError = false

	// Read the first token into next
	p.nextToken()
	// Copy next -> current
	p.nextToken()

	numExistingVariables := len(module.variables)

	c := &compiler{}
	initCompiler(c, p, nil, false)
	c.ignoreNewlines()

	if isExpression {
		c.expression()
		c.consume(tokenEOF, "Expect end of expression.")
	} else {
		for !c.match(tokenEOF) {
			c.definition()

			// If there is no newline, it must be the end of file on the same
			// line.
			if !c.matchLine() {
				c.consume(tokenEOF, "Expect end of file.")
				break
			}
		}

		c.emitOp(opEndModule)
	}

	c.emitOp(opReturn)

	// See if there are any implicitly declared module-level variables that
	// never got an explicit definition. They will have values that are
	// numbers indicating the line where the variable was first used.
	for i := numExistingVariables; i < len(p.module.variables); i++ {
		if p.module.variables[i].isNum() {
			// Synthesize a token for the original use site.
			p.previous.typ = tokenName
			p.previous.text = p.module.variableNames.data[i].value
			p.previous.line = int(p.module.variables[i].asNum())
			c.error("Variable is used but not defined.")
		}
	}

	return c.endCompiler("(script)")
}

// bindMethodCode is called when the bytecode for fn has been compiled into
// a method on classObj. It patches up the bytecode to account for inherited
// fields and to statically bind superclass calls.
func bindMethodCode(classObj *ObjClass, fn *ObjFn) {
	ip := 0
	for {
		instruction := Code(fn.code[ip])
		switch instruction {
		case opLoadField, opStoreField, opLoadFieldThis, opStoreFieldThis:
			// Shift this class's fields down past the inherited ones. We
			// don't check for overflow here because we'll see if the number
			// of fields overflows when the subclass is created.
			fn.code[ip+1] += byte(classObj.superclass.numFields)

		case opSuper0, opSuper1, opSuper2, opSuper3, opSuper4, opSuper5,
			opSuper6, opSuper7, opSuper8, opSuper9, opSuper10, opSuper11,
			opSuper12, opSuper13, opSuper14, opSuper15, opSuper16:
			// Fill in the constant slot with a reference to the superclass.
			constant := int(fn.code[ip+3])<<8 | int(fn.code[ip+4])
			fn.constants[constant] = objVal(classObj.superclass)

		case opClosure:
			// Bind the nested closure too.
			constant := int(fn.code[ip+1])<<8 | int(fn.code[ip+2])
			bindMethodCode(classObj, fn.constants[constant].asFn())

		case opEnd:
			return
		}
		ip += 1 + getByteCountForArguments(fn.code, fn.constants, ip)
	}
}

func (c *compiler) disallowAttributes() {
	if c.numAttributes > 0 {
		c.error("Attributes can only specified before a class or a method")
		mapClear(c.attributes)
		c.numAttributes = 0
	}
}

// addToAttributeGroup adds an attribute to a given group in the compiler
// attribues map.
func (c *compiler) addToAttributeGroup(group, key, value Value) {
	vm := c.parser.vm

	groupMapValue := mapGet(c.attributes, group)
	if groupMapValue.isUndefined() {
		groupMapValue = objVal(newMap(vm))
		mapSet(vm, c.attributes, group, groupMapValue)
	}

	// We store them as a map
	groupMap := groupMapValue.asMap()

	// Var keys are stored as a list
	keyItemsValue := mapGet(groupMap, key)
	if keyItemsValue.isUndefined() {
		keyItemsValue = objVal(newList(vm, 0))
		mapSet(vm, groupMap, key, keyItemsValue)
	}

	// Add the value to the list of values for that key
	keyItems := keyItemsValue.asList()
	listAppend(vm, keyItems, value)
}

// emitAttributes emits the attributes as a map.
func (c *compiler) emitAttributes(attributes *ObjMap) {
	// Instantiate a new map for the attributes
	c.loadCoreVariable("Map")
	c.callMethod(0, "new()")

	// The attributes are stored as group = map(key = list[value])
	for groupIdx := uint32(0); groupIdx < attributes.capacity; groupIdx++ {
		groupEntry := &attributes.entries[groupIdx]
		if groupEntry.key.isUndefined() {
			continue
		}

		// group key
		c.emitConstant(groupEntry.key)

		// group value is gonna be a map
		c.loadCoreVariable("Map")
		c.callMethod(0, "new()")

		groupItems := groupEntry.value.asMap()
		for itemIdx := uint32(0); itemIdx < groupItems.capacity; itemIdx++ {
			itemEntry := &groupItems.entries[itemIdx]
			if itemEntry.key.isUndefined() {
				continue
			}

			c.emitConstant(itemEntry.key)
			// Attribute other values are a list
			c.loadCoreVariable("List")
			c.callMethod(0, "new()")

			items := itemEntry.value.asList()
			for i := range items.count() {
				c.emitConstant(items.at(i))
				c.callMethod(1, "addCore_(_)")
			}

			// Add the list to the map
			c.callMethod(2, "addCore_(_,_)")
		}

		// Add the key/value to the map
		c.callMethod(2, "addCore_(_,_)")
	}
}

// emitAttributeMethods: methods are stored as method <-> attributes, so we
// have to have an indirection to resolve for methods.
func (c *compiler) emitAttributeMethods(attributes *ObjMap) {
	// Instantiate a new map for the attributes
	c.loadCoreVariable("Map")
	c.callMethod(0, "new()")

	for methodIdx := uint32(0); methodIdx < attributes.capacity; methodIdx++ {
		methodEntry := &attributes.entries[methodIdx]
		if methodEntry.key.isUndefined() {
			continue
		}
		c.emitConstant(methodEntry.key)
		attributeMap := methodEntry.value.asMap()
		c.emitAttributes(attributeMap)
		c.callMethod(2, "addCore_(_,_)")
	}
}

// emitClassAttributes emits the final ClassAttributes object.
func (c *compiler) emitClassAttributes(info *classInfo) {
	c.loadCoreVariable("ClassAttributes")

	if info.classAttributes != nil {
		c.emitAttributes(info.classAttributes)
	} else {
		null(c, false)
	}

	if info.methodAttributes != nil {
		c.emitAttributeMethods(info.methodAttributes)
	} else {
		null(c, false)
	}

	c.callMethod(2, "new(_,_)")
}

// copyAttributes copies the current attributes stored in the compiler into
// a destination map. It also resets the counter, since the intent is to
// consume the attributes.
func (c *compiler) copyAttributes(into *ObjMap) {
	c.numAttributes = 0

	if c.attributes.count == 0 {
		return
	}
	if into == nil {
		return
	}

	vm := c.parser.vm

	// Note we copy the actual values as is since we'll take ownership and
	// clear the original map
	for attrIdx := uint32(0); attrIdx < c.attributes.capacity; attrIdx++ {
		attrEntry := &c.attributes.entries[attrIdx]
		if attrEntry.key.isUndefined() {
			continue
		}
		mapSet(vm, into, attrEntry.key, attrEntry.value)
	}

	mapClear(c.attributes)
}

// copyMethodAttributes copies the current attributes stored in the compiler
// into the method specific attributes map. It also resets the counter,
// since the intent is to consume the attributes.
func (c *compiler) copyMethodAttributes(isForeign, isStatic bool, fullSignature string) {
	c.numAttributes = 0

	if c.attributes.count == 0 {
		return
	}

	vm := c.parser.vm

	// Make a map for this method to copy into
	methodAttr := newMap(vm)
	c.copyAttributes(methodAttr)

	// Include 'foreign static ' in front as needed
	prefix := ""
	if isForeign {
		prefix += "foreign "
	}
	if isStatic {
		prefix += "static "
	}
	fullSignatureWithPrefix := prefix + fullSignature

	if c.enclosingClass.methodAttributes == nil {
		c.enclosingClass.methodAttributes = newMap(vm)
	}

	key := newStringVal(vm, fullSignatureWithPrefix)
	mapSet(vm, c.enclosingClass.methodAttributes, key, objVal(methodAttr))
}
