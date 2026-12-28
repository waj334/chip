//go:build !smp

package lx

const smpEnabled = false

var (
	mallocLockNest  uint32
	mallocLockState uint32
)

func CoreID() uint32 {
	return 0
}

func coreIndex() uint32 {
	return 0
}

func startSecondaryCores() {}

//sigo:export waitForEvent runtime.archWaitForEvent
func waitForEvent() {
	WaitForInterrupt()
}

func libcLockAcquire() {
	state := DisableInterrupts()
	if mallocLockNest == 0 {
		mallocLockState = state
	}
	mallocLockNest++
}

func libcLockRelease() {
	mallocLockNest--
	if mallocLockNest == 0 {
		EnableInterrupts(mallocLockState)
	}
}
