#include "textflag.h"

// continueHandled is the vectored continue handler. Windows calls it with
// CX = *EXCEPTION_POINTERS, and reads the answer from AX. It changes only
// registers a function may change in Windows' calling convention.
//
// A handler that dealt with the fault by going on elsewhere has changed the
// instruction pointer in the context, which otherwise is still the fault's
// address: then the program goes on (EXCEPTION_CONTINUE_EXECUTION). Any other
// fault is left to the handlers after this one (EXCEPTION_CONTINUE_SEARCH),
// so one that nobody handled still ends the program with Go's report of it.
//
// So is every breakpoint, wherever a handler left the instruction pointer: it
// is code asking to be stopped, and is no part of how an add-on deals with a
// null reference.
TEXT ·continueHandled(SB),NOSPLIT|NOFRAME,$0-0
	MOVQ 0(CX), AX              // ExceptionRecord
	MOVQ 8(CX), DX              // ContextRecord
	CMPL 0(AX), $0x80000003     // ExceptionCode, EXCEPTION_BREAKPOINT
	JEQ  search
	MOVQ 16(AX), AX             // ExceptionAddress
	CMPQ AX, 0xf8(DX)           // Rip
	JEQ  search
	MOVL $-1, AX
	RET
search:
	XORL AX, AX
	RET

// func handlerAddress() uintptr
TEXT ·handlerAddress(SB),NOSPLIT,$0-8
	LEAQ ·continueHandled(SB), AX
	MOVQ AX, ret+0(FP)
	RET
