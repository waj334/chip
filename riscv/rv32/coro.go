package rv32

import (
	"nonstandard"
	"unsafe"
)

//sigo:extern _coroStackSize runtime._coroStackSize
var _coroStackSize uintptr

// _coro mirrors the first two fields of runtime.coro: sp first, stack second.
type _coro struct {
	sp    unsafe.Pointer
	stack unsafe.Pointer
}

//sigo:extern coroEntry runtime.coroEntry
func coroEntry(c unsafe.Pointer)

// coroFrameSize matches CORO_FRAME_SIZE in coro.S: ra and s0-s11, padded to
// the 16-byte stack alignment.
const coroFrameSize = 64

// initCoro lays out a fresh coroutine's first frame so the first
// coroswitch_inner into it returns to coroEntry. a0 still holds the coro
// pointer at that point (coro.S never touches it).
//
//go:export initCoro runtime.initCoro
func initCoro(cptr unsafe.Pointer) {
	c := (*_coro)(cptr)
	top := (uintptr(c.stack) + _coroStackSize) &^ (stackAlignment - 1)
	frame := unsafe.Slice((*uintptr)(unsafe.Pointer(top-coroFrameSize)), coroFrameSize/4)
	for i := range frame {
		frame[i] = 0
	}
	frame[0] = uintptr(nonstandard.PointerOf(coroEntry)) // ra
	c.sp = unsafe.Pointer(&frame[0])
}
