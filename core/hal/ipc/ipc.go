package ipc

import "unsafe"

// HandlerFunc is invoked in interrupt context when a cross-core Doorbell fires.
// Accepting an explicit unsafe.Pointer context avoids allocating bound closures.
type HandlerFunc = func(ctx unsafe.Pointer)

// Doorbell abstracts a hardware cross-core interrupt notification channel
// (such as STM32 HSEM interrupts, Arm SSE-200 MHU channels, or RP2040/RP2350
// SIO FIFO/doorbell interrupts).
type Doorbell interface {
	// Notify triggers the doorbell interrupt on the remote core.
	Notify()

	// SetHandler registers the callback invoked when the remote core rings
	// this core's doorbell.
	SetHandler(fn HandlerFunc, ctx unsafe.Pointer)
}

// HardwareSemaphore abstracts a hardware spinlock or semaphore peripheral
// (such as STM32 HSEM or RP2040/RP2350 SIO.SPINLOCK).
type HardwareSemaphore interface {
	TryLock() bool
	Lock()
	Unlock()
}
