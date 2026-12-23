package faultguard_test

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/internal/faultguard"
	"golang.org/x/sys/windows"
)

// The faulting code and its handler stand for another program's code in this
// process, so they are machine code outside Go's: read reads the address in
// CX and returns, breakpoint stops at a breakpoint and returns, and skip is a
// vectored exception handler that deals with a fault, as .NET's does, by going
// on at another instruction, here the one after the read.
var (
	read = []byte{
		0x48, 0x8b, 0x01, // mov rax, [rcx]
		0xc3, // ret
	}
	breakpoint = []byte{
		0xcc, // int3
		0xc3, // ret
	}
	skip = []byte{
		0x48, 0x8b, 0x01, // mov rax, [rcx]        the exception's record
		0x81, 0x38, 0x05, 0x00, 0x00, 0xc0, // cmp dword [rax], 0xc0000005
		0x75, 0x12, // jne search
		0x48, 0x8b, 0x51, 0x08, // mov rdx, [rcx+8]      its context
		0x48, 0x83, 0x82, 0xf8, 0x00, 0x00, 0x00, 0x03, // add qword [rdx+0xf8], 3
		0xb8, 0xff, 0xff, 0xff, 0xff, // mov eax, -1
		0xc3,       // ret
		0x31, 0xc0, // search: xor eax, eax
		0xc3, // ret
	}
)

const (
	// faultCase and fontFolder tell this program, started again by the test,
	// which case to run and where kvitui.New may keep its index of fonts.
	faultCase  = "KVIT_FAULTGUARD_CASE"
	fontFolder = "KVIT_FAULTGUARD_FONTS"
	// raised is the code of an exception a program makes up itself.
	raised = 0xe0000001
)

// The ways a case turns the guard on.
func noGuard() error { return nil }

func throughNew() error {
	_, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, FontCacheDir: os.Getenv(fontFolder)})
	return err
}

func twice() error {
	if err := faultguard.Install(); err != nil {
		return err
	}
	return faultguard.InstallAnother()
}

// The faults.
func handled() {
	kernel32("AddVectoredExceptionHandler").Call(1, codeAt(skip))
	unhandled()
}

func unhandled() { syscall.SyscallN(codeAt(read), 0) }

func stopped() { syscall.SyscallN(codeAt(breakpoint)) }

func raisesOwn() { kernel32("RaiseException").Call(raised, 0, 0, 0) }

func goesToNil() {
	defer func() { fmt.Println("recovered:", recover()) }()
	var nowhere *int
	*nowhere = 1
}

var cases = []struct {
	name  string
	guard func() error
	fault func()
	runs  bool // whether the program is still running after the fault
	says  string
}{
	// Without the guard Go ends the program. When this row fails, the
	// runtime has changed and the package may no longer be needed.
	{"handled, no guard", noGuard, handled, false, "Exception 0xc0000005"},
	{"handled", faultguard.Install, handled, true, "still running"},
	{"handled, two guards", twice, handled, true, "still running"},
	{"handled, kvitui.New", throughNew, handled, true, "still running"},
	{"unhandled", faultguard.Install, unhandled, false, "Exception 0xc0000005"},
	{"unhandled, two guards", twice, unhandled, false, "Exception 0xc0000005"},
	{"unhandled breakpoint", faultguard.Install, stopped, false, "Exception 0x80000003"},
	{"unhandled, raised by a program", faultguard.Install, raisesOwn, false, "Exception 0xe0000001"},
	{"Go's own nil pointer", faultguard.Install, goesToNil, true, "recovered: runtime error: invalid memory address"},
}

// TestMain runs one case and exits when a test asks this program to, since a
// case that fails ends its process.
func TestMain(m *testing.M) {
	name := os.Getenv(faultCase)
	if name == "" {
		os.Exit(m.Run())
	}
	for _, c := range cases {
		if c.name != name {
			continue
		}
		if err := c.guard(); err != nil {
			fmt.Println("the guard could not be turned on:", err)
			os.Exit(1)
		}
		c.fault()
		fmt.Println("still running")
		os.Exit(0)
	}
	fmt.Println("no such case:", name)
	os.Exit(1)
}

func TestAFault(t *testing.T) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0])
			cmd.Env = append(os.Environ(), faultCase+"="+c.name, fontFolder+"="+t.TempDir())
			out, err := cmd.CombinedOutput()
			if runs := err == nil; runs != c.runs || !strings.Contains(string(out), c.says) {
				t.Fatalf("ended with %v, printing:\n%s", err, out)
			}
		})
	}
}

func kernel32(name string) *windows.LazyProc {
	return windows.NewLazySystemDLL("kernel32.dll").NewProc(name)
}

// codeAt puts machine code in memory it can run from.
func codeAt(code []byte) uintptr {
	at, err := windows.VirtualAlloc(0, uintptr(len(code)), windows.MEM_COMMIT|windows.MEM_RESERVE, windows.PAGE_EXECUTE_READWRITE)
	if err != nil {
		panic(err)
	}
	var written uintptr
	if err := windows.WriteProcessMemory(windows.CurrentProcess(), at, unsafe.SliceData(code), uintptr(len(code)), &written); err != nil {
		panic(err)
	}
	return at
}
