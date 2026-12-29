//go:build !smp

package rv32

const smpEnabled = false

var (
	mallocLockNest    uint32
	mallocLockPrimask uint32
)

func CoreID() uint32 {
	return 0
}

func coreSlotIndex() uint32 {
	return 0
}

func startSecondaryCores() {}

//sigo:export waitForEvent runtime.archWaitForEvent
func waitForEvent() {
	WFI()
}

//sigo:export archIdleWait runtime.archIdleWait
func archIdleWait(savedState uint32) {
	WFI()
	EnableInterrupts(savedState)
}

func libcLockAcquire() {
	state := DisableInterrupts()
	if mallocLockNest == 0 {
		mallocLockPrimask = state
	}
	mallocLockNest++
}

func libcLockRelease() {
	mallocLockNest--
	if mallocLockNest == 0 {
		EnableInterrupts(mallocLockPrimask)
	}
}
