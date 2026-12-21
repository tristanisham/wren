package vm

// Port of wren_opcodes.h. The order must match the C implementation.

// Code is a bytecode instruction.
type Code byte

const (
	opConstant Code = iota
	opNull
	opFalse
	opTrue
	opLoadLocal0
	opLoadLocal1
	opLoadLocal2
	opLoadLocal3
	opLoadLocal4
	opLoadLocal5
	opLoadLocal6
	opLoadLocal7
	opLoadLocal8
	opLoadLocal
	opStoreLocal
	opLoadUpvalue
	opStoreUpvalue
	opLoadModuleVar
	opStoreModuleVar
	opLoadFieldThis
	opStoreFieldThis
	opLoadField
	opStoreField
	opPop
	opCall0
	opCall1
	opCall2
	opCall3
	opCall4
	opCall5
	opCall6
	opCall7
	opCall8
	opCall9
	opCall10
	opCall11
	opCall12
	opCall13
	opCall14
	opCall15
	opCall16
	opSuper0
	opSuper1
	opSuper2
	opSuper3
	opSuper4
	opSuper5
	opSuper6
	opSuper7
	opSuper8
	opSuper9
	opSuper10
	opSuper11
	opSuper12
	opSuper13
	opSuper14
	opSuper15
	opSuper16
	opJump
	opLoop
	opJumpIf
	opAnd
	opOr
	opCloseUpvalue
	opReturn
	opClosure
	opConstruct
	opForeignConstruct
	opClass
	opEndClass
	opForeignClass
	opMethodInstance
	opMethodStatic
	opEndModule
	opImportModule
	opImportVariable
	opEnd

	// Not in the C implementation. See forStatement in the compiler.
	opForIter
)

// stackEffects is the net change in stack size each instruction causes.
var stackEffects = [...]int{
	opConstant:         1,
	opNull:             1,
	opFalse:            1,
	opTrue:             1,
	opLoadLocal0:       1,
	opLoadLocal1:       1,
	opLoadLocal2:       1,
	opLoadLocal3:       1,
	opLoadLocal4:       1,
	opLoadLocal5:       1,
	opLoadLocal6:       1,
	opLoadLocal7:       1,
	opLoadLocal8:       1,
	opLoadLocal:        1,
	opStoreLocal:       0,
	opLoadUpvalue:      1,
	opStoreUpvalue:     0,
	opLoadModuleVar:    1,
	opStoreModuleVar:   0,
	opLoadFieldThis:    1,
	opStoreFieldThis:   0,
	opLoadField:        0,
	opStoreField:       -1,
	opPop:              -1,
	opCall0:            0,
	opCall1:            -1,
	opCall2:            -2,
	opCall3:            -3,
	opCall4:            -4,
	opCall5:            -5,
	opCall6:            -6,
	opCall7:            -7,
	opCall8:            -8,
	opCall9:            -9,
	opCall10:           -10,
	opCall11:           -11,
	opCall12:           -12,
	opCall13:           -13,
	opCall14:           -14,
	opCall15:           -15,
	opCall16:           -16,
	opSuper0:           0,
	opSuper1:           -1,
	opSuper2:           -2,
	opSuper3:           -3,
	opSuper4:           -4,
	opSuper5:           -5,
	opSuper6:           -6,
	opSuper7:           -7,
	opSuper8:           -8,
	opSuper9:           -9,
	opSuper10:          -10,
	opSuper11:          -11,
	opSuper12:          -12,
	opSuper13:          -13,
	opSuper14:          -14,
	opSuper15:          -15,
	opSuper16:          -16,
	opJump:             0,
	opLoop:             0,
	opJumpIf:           -1,
	opAnd:              -1,
	opOr:               -1,
	opCloseUpvalue:     -1,
	opReturn:           0,
	opClosure:          1,
	opConstruct:        0,
	opForeignConstruct: 0,
	opClass:            -1,
	opEndClass:         -2,
	opForeignClass:     -1,
	opMethodInstance:   -2,
	opMethodStatic:     -2,
	opEndModule:        1,
	opImportModule:     1,
	opImportVariable:   1,
	opEnd:              0,
	opForIter:          0,
}
