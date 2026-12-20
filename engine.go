package wren

// Private portability boundary: the Go API stays independent of the
// representation and ownership conventions of the translated Wren VM.
type engine interface {
	interpret(module, source string) int
	call(signature string) int
	close()
	ensureSlots(int)
	slotCount() int
	slotType(int) int
	getBool(int) bool
	getNumber(int) float64
	getBytes(int) []byte
	setNull(int)
	setBool(int, bool)
	setNumber(int, float64)
	setBytes(int, []byte)
	capture(int) rawRef
	hasModule(string) bool
	hasVariable(module, name string) bool
	getVariable(module, name string, slot int)
	abortFiber(int)
}

const (
	slotBool   = 0
	slotNumber = 1
	slotNull   = 5
	slotString = 6
)

type rawRef struct {
	set     func(int)
	release func()
}

type callbacks struct {
	write      func(string)
	diagnostic func(Diagnostic)
	load       func(string) (string, bool)
	resolve    func(string, string) (string, bool)
	foreign    func(ForeignMethod) func()
}
