//go:build stm32h7x7 && cm4

package stm32h7x7

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm4/reg/rcc"
	"pkg.si-go.dev/chip/core/hal/ipc"
)

func init() {
	// With option byte BCM4=1 the Cortex-M4 boots straight out of reset, possibly
	// while Cortex-M7 is still halted or initializing shared SRAM4. RCC_GCR.BOOT_C2
	// is cleared by every system reset and only set by Cortex-M7 in BootCM4() once
	// shared memory is ready, so wait for it before touching any shared state.
	gcr := (*uint32)(unsafe.Pointer(stm32h7x7.RCCBase + 0x0A0))
	for volatile.LoadUint32(gcr)&(1<<3) == 0 {
		cortexm.DSB()
	}
	cortexm.DMB()

	// Cortex-M4 runs on HCLK2 (240 MHz under default STM32H7x7 clock tree).
	cortexm.SysTickFrequency = 240_000_000
	rcc.Rcc.Ahb2enr.SetSram1en(true)
	rcc.Rcc.Ahb2enr.SetSram2en(true)
	rcc.Rcc.Ahb2enr.SetSram3en(true)
	rcc.Rcc.Ahb4enr.SetHsemen(true)
}

type cm4BellSlot struct {
	fn  ipc.HandlerFunc
	ctx unsafe.Pointer
}

var (
	cm4BellSlots [4]cm4BellSlot
	cm4RxSemMask uint32
)

// Doorbell implements hal/ipc.Doorbell on Cortex-M4 using HSEM release interrupts.
type Doorbell struct {
	TxSemID uint8 // HSEM semaphore pulsed to notify CM7
	RxSemID uint8 // HSEM semaphore monitored from CM7 (Hsem1Handler IRQ 126)
}

func (d *Doorbell) Notify() {
	stm32h7x7.PulseHSEM(d.TxSemID)
}

func (d *Doorbell) SetHandler(fn ipc.HandlerFunc, ctx unsafe.Pointer) {
	stm32h7x7.EnableHSEMClock()
	placed := false
	for i := range cm4BellSlots {
		if cm4BellSlots[i].ctx == ctx || cm4BellSlots[i].fn == nil {
			cm4BellSlots[i] = cm4BellSlot{fn: fn, ctx: ctx}
			placed = true
			break
		}
	}
	if !placed {
		cm4BellSlots[len(cm4BellSlots)-1] = cm4BellSlot{fn: fn, ctx: ctx}
	}
	mask := uint32(1) << (d.RxSemID & 31)
	cm4RxSemMask |= mask

	icr := (*uint32)(unsafe.Pointer(stm32h7x7.HSEMBase + 0x114))
	ier := (*uint32)(unsafe.Pointer(stm32h7x7.HSEMBase + 0x110))
	volatile.StoreUint32(icr, mask)
	volatile.StoreUint32(ier, volatile.LoadUint32(ier)|mask)

	IrqHsem1.SetPriority(0x80)
	IrqHsem1.Enable()
}

//sigo:interrupt hsem1Handler Hsem1Handler
func hsem1Handler() {
	misr := (*uint32)(unsafe.Pointer(stm32h7x7.HSEMBase + 0x11C))
	icr := (*uint32)(unsafe.Pointer(stm32h7x7.HSEMBase + 0x114))
	pending := volatile.LoadUint32(misr)
	if pending != 0 {
		volatile.StoreUint32(icr, pending)
	}
	if (pending & cm4RxSemMask) != 0 {
		for i := range cm4BellSlots {
			if cm4BellSlots[i].fn != nil {
				cm4BellSlots[i].fn(cm4BellSlots[i].ctx)
			}
		}
	}
}
