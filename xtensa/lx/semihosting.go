package lx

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

// QEMU's Xtensa simcall interface (enabled with -semihosting): the call
// number in a2, arguments in a3-a6, the result in a2 and errno in a3.
const (
	simcallExit  = 1
	simcallRead  = 3
	simcallWrite = 4
)

func (s *semihosting) call(op, a, b, c uint32) (ret uint32) {
	asm.Inline(`
		mov a2, {{op}}
		mov a3, {{a}}
		mov a4, {{b}}
		mov a5, {{c}}
		simcall
		mov {{ret}}, a2
	`, asm.In(op), asm.In(a), asm.In(b), asm.In(c), asm.Out(&ret),
		asm.Clobber(register.A2), asm.Clobber(register.A3), asm.Clobber(register.A4),
		asm.Clobber(register.A5), asm.Clobber(register.Memory))
	return
}

func (s *semihosting) Read(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.mutex.Lock()
	r := int32(s.call(simcallRead, 0, uint32(uintptr(unsafe.Pointer(&p[0]))), uint32(len(p))))
	s.mutex.Unlock()
	if r < 0 {
		return 0, nil
	}
	return int(r), nil
}

func (s *semihosting) write(p unsafe.Pointer, n int) {
	s.mutex.Lock()
	for n > 0 {
		r := int32(s.call(simcallWrite, 1, uint32(uintptr(p)), uint32(n)))
		if r <= 0 {
			break
		}
		p = unsafe.Add(p, r)
		n -= int(r)
	}
	s.mutex.Unlock()
}

func (s *semihosting) Write(p []byte) (n int, err error) {
	if len(p) > 0 {
		s.write(unsafe.Pointer(&p[0]), len(p))
	}
	return len(p), nil
}

func (s *semihosting) WriteString(input string) (n int, err error) {
	if len(input) > 0 {
		s.write(unsafe.Pointer(unsafe.StringData(input)), len(input))
	}
	return len(input), nil
}

// Exit terminates the program under QEMU with the given exit status. It does
// not return.
func (s *semihosting) Exit(code int) {
	s.call(simcallExit, uint32(code), 0, 0)
	halt()
}
