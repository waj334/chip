package rv32

import (
	"asm"
	"asm/register"
	"sync"
	"unsafe"
)

var (
	Semihosting = semihosting{}
)

type semihosting struct {
	mutex sync.Mutex
}

// call issues a RISC-V semihosting request: op in a0, arg in a1, the result
// in a0. The host recognizes the uncompressed slli/ebreak/srai sequence,
// which must not straddle a page.
func (s *semihosting) call(op uint32, arg unsafe.Pointer) (ret uint32) {
	asm.Inline(`
		mv a0, {{op}}
		mv a1, {{arg}}
		.option push
		.option norvc
		.balign 16
		slli zero, zero, 0x1f
		ebreak
		srai zero, zero, 7
		.option pop
		mv {{ret}}, a0
	`, asm.In(op), asm.In(arg), asm.Out(&ret),
		asm.Clobber(register.A0), asm.Clobber(register.A1), asm.Clobber(register.Memory))
	return
}

const (
	semihostingWriteC       = 0x03
	semihostingReadC        = 0x07
	semihostingExit         = 0x18
	semihostingExitExtended = 0x20

	// ADP_Stopped_ApplicationExit: the reason code for a normal program exit.
	semihostingApplicationExit = 0x20026
)

func (s *semihosting) Read(p []byte) (n int, err error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for i := range p {
		c := byte(s.call(semihostingReadC, nil))
		if c == 0 {
			return i, nil
		}
		p[i] = c
	}
	return len(p), nil
}

func (s *semihosting) Write(p []byte) (n int, err error) {
	s.mutex.Lock()
	for i := range p {
		s.call(semihostingWriteC, unsafe.Pointer(&p[i]))
	}
	s.mutex.Unlock()
	return len(p), nil
}

func (s *semihosting) WriteString(input string) (n int, err error) {
	s.mutex.Lock()
	base := unsafe.StringData(input)
	for i := 0; i < len(input); i++ {
		s.call(semihostingWriteC, unsafe.Add(unsafe.Pointer(base), i))
	}
	s.mutex.Unlock()
	return len(input), nil
}

// exitBlock is SYS_EXIT_EXTENDED's {reason, status}.
var exitBlock [2]uint32

// Exit terminates the program under a semihosting host (debugger or emulator
// such as QEMU) with the given exit status. It does not return.
func (s *semihosting) Exit(code int) {
	// SYS_EXIT_EXTENDED takes a pointer to {reason, status} so a non-zero
	// status reaches the host.
	// The block is static: abort calls Exit, and a stack array whose
	// address escapes into call would be allocated, which aborts in a
	// fault handler.
	exitBlock = [2]uint32{semihostingApplicationExit, uint32(code)}
	s.call(semihostingExitExtended, unsafe.Pointer(&exitBlock))

	// Fall back to SYS_EXIT, which takes the reason itself on 32-bit hosts.
	s.call(semihostingExit, unsafe.Pointer(uintptr(semihostingApplicationExit)))

	for {
		WFI()
	}
}
