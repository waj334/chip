//go:build !smp

package cortexm

const smpEnabled = false

var (
	mallocLockNest    uint32
	mallocLockPrimask uint32
)

func CoreID() uint32 {
	return 0
}

func startSecondaryCores() {}

//sigo:export archWaitForEvent runtime.archWaitForEvent
func archWaitForEvent() {
	DSB()
	WFE()
}

//sigo:export archIdleWait runtime.archIdleWait
func archIdleWait(savedState uint32) {
	DSB()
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
