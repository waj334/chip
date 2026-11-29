package cortexm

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

func (s *semihosting) Read(p []byte) (n int, err error) {
	s.mutex.Lock()
	for i := range p {
		var c byte
		asm.Inline(`
			mov r0, #0x07
			bkpt 0xAB
		`, asm.Out(&c))
		if c == '\000' {
			s.mutex.Unlock()
			return i, nil
		}
		p[i] = c
	}
	s.mutex.Unlock()
	return len(p), nil
}

func (s *semihosting) Write(p []byte) (n int, err error) {
	s.mutex.Lock()
	basePtr := unsafe.SliceData(p)
	for i := 0; i < len(p); i++ {
		ptr := unsafe.Add(unsafe.Pointer(basePtr), i)
		asm.Inline(`
			mov r0, #0x03
			mov r1, {{ptr}}
			bkpt 0xAB
		`, asm.In(ptr), asm.Clobber(register.R0), asm.Clobber(register.R1))
	}
	s.mutex.Unlock()
	return len(p), nil
}

func (s *semihosting) WriteString(input string) (n int, err error) {
	s.mutex.Lock()
	basePtr := unsafe.StringData(input)
	for i := 0; i < len(input); i++ {
		ptr := unsafe.Add(unsafe.Pointer(basePtr), i)
		asm.Inline(`
			mov r0, #0x03
			mov r1, {{ptr}}
			bkpt 0xAB
		`, asm.In(ptr), asm.Clobber(register.R0), asm.Clobber(register.R1))
	}
	s.mutex.Unlock()
	return len(input), nil
}

// ADP_Stopped_ApplicationExit: the reason code for a normal program exit.
const semihostingApplicationExit = 0x20026

// Exit terminates the program under a semihosting host (debugger or emulator
// such as QEMU) with the given exit status. It does not return.
func (s *semihosting) Exit(code int) {
	// SYS_EXIT_EXTENDED (0x20) takes a pointer to {reason, status} so a
	// non-zero status reaches the host.
	block := [2]uint32{semihostingApplicationExit, uint32(code)}
	ptr := unsafe.Pointer(&block)
	asm.Inline(`
		mov r0, #0x20
		mov r1, {{ptr}}
		bkpt 0xAB
	`, asm.In(ptr), asm.Clobber(register.R0), asm.Clobber(register.R1))

	// Fall back to SYS_EXIT (0x18) for hosts without the extended call.
	asm.Inline(`
		mov r0, #0x18
		movw r1, #0x0026
		movt r1, #0x0002
		bkpt 0xAB
	`, asm.Clobber(register.R0), asm.Clobber(register.R1))

	for {
		asm.Inline(`wfi`)
	}
}
