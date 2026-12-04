//go:build stm32h7x7 && cm7

package stm32h7x7

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/flash"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/rcc"
	"pkg.si-go.dev/chip/core/hal/ipc"
)

const (
	mpuBase    uintptr = 0xE000ED90
	mpuCtrlOff uintptr = 0x04
	mpuRnrOff  uintptr = 0x08
	mpuRbarOff uintptr = 0x0C
	mpuRasrOff uintptr = 0x10
)

type cm7BellSlot struct {
	fn  ipc.HandlerFunc
	ctx unsafe.Pointer
}

var (
	cm7BellSlots [4]cm7BellSlot
	cm7RxSemMask uint32
)

// ConfigureSharedSRAM4MPU configures Cortex-M7 MPU Region 7 so D3 SRAM4
// (0x38000000, 64 KB) is Normal, Non-Cacheable (TEX=001, C=0, B=0, S=0),
// bypassing Cortex-M7 L1 D-Cache for coherent shared-memory IPC with Cortex-M4
// without triggering AXI-to-AHB4 exclusive-access SLVERR faults (S=1).
func ConfigureSharedSRAM4MPU() {
	cortexm.DMB()
	volatile.StoreUint32((*uint32)(unsafe.Pointer(mpuBase+mpuCtrlOff)), 0)
	volatile.StoreUint32((*uint32)(unsafe.Pointer(mpuBase+mpuRnrOff)), 7)
	volatile.StoreUint32((*uint32)(unsafe.Pointer(mpuBase+mpuRbarOff)), uint32(stm32h7x7.SharedSRAM4Addr))

	// XN=1 (bit 28), AP=011 Full Access (bits 26:24), TEX=001 (bits 21:19),
	// S=0 (bit 18), C=0 (bit 17), B=0 (bit 16), SIZE=15 (2^(15+1) = 64 KB, bits 5:1), ENABLE=1 (bit 0).
	const rasr = (1 << 28) | (0x3 << 24) | (0x1 << 19) | (15 << 1) | 1
	volatile.StoreUint32((*uint32)(unsafe.Pointer(mpuBase+mpuRasrOff)), rasr)

	// Enable MPU with PRIVDEFENA (bit 2) + ENABLE (bit 0) so default memory map remains active elsewhere.
	volatile.StoreUint32((*uint32)(unsafe.Pointer(mpuBase+mpuCtrlOff)), (1<<2)|1)
	cortexm.DSB()
	cortexm.ISB()
}

// BootCM4 prepares Flash Bank 2 wait states, enables D2 SRAM1..SRAM3 + D3 SRAM4 + HSEM
// clocks for both CPU domains, releases Cortex-M4 via RCC.GCR.BOOT_C2 (when option byte
// BCM4=0), and pulses HSEM channel 0 (waking CM4 if it entered D2 STOP under BCM4=1).
func BootCM4() {
	// Match Flash Bank 2 wait states to Flash Bank 1 (e.g. 240 MHz AXI/HCLK in VOS0).
	b0Latency := flash.Flash.Bank[0].Acr.GetLatency()
	b0Wrhf := flash.Flash.Bank[0].Acr.GetWrhighfreq()
	flash.Flash.Bank[1].Acr.SetLatency(b0Latency)
	flash.Flash.Bank[1].Acr.SetWrhighfreq(b0Wrhf)

	// Enable D2 SRAM1..3 (0x10000000 / 0x30000000), D3 SRAM4 autonomous access, and HSEM
	// for both Cortex-M7 (C1) and Cortex-M4 (C2: RCC_C2_AHB2ENR +0x19C, RCC_C2_AHB4ENR +0x1A0).
	rcc.Rcc.Ahb2enr.SetSram1en(true)
	rcc.Rcc.Ahb2enr.SetSram2en(true)
	rcc.Rcc.Ahb2enr.SetSram3en(true)
	rcc.Rcc.Ahb4enr.SetHsemen(true)
	rcc.Rcc.D3amr.SetSram4amen(true)

	const sram123Bits uint32 = (1 << 29) | (1 << 30) | (1 << 31)
	const hsemAndSram4Bits uint32 = (1 << 25) | (1 << 29)
	c2Ahb2Enr := (*uint32)(unsafe.Pointer(stm32h7x7.RCCBase + 0x19C))
	c2Ahb4Enr := (*uint32)(unsafe.Pointer(stm32h7x7.RCCBase + 0x1A0))
	volatile.StoreUint32(c2Ahb2Enr, volatile.LoadUint32(c2Ahb2Enr)|sram123Bits)
	volatile.StoreUint32(c2Ahb4Enr, volatile.LoadUint32(c2Ahb4Enr)|hsemAndSram4Bits)
	cortexm.DSB()

	// Release Cortex-M4 boot hold in RCC.GCR (offset 0x0A0, bit 3 BOOT_C2).
	rcc.Rcc.Gcr.SetBootc2(true)
	cortexm.DSB()
	stm32h7x7.PulseHSEM(0)
}

// Doorbell implements hal/ipc.Doorbell on Cortex-M7 using HSEM release interrupts.
type Doorbell struct {
	TxSemID uint8 // HSEM semaphore pulsed to notify CM4
	RxSemID uint8 // HSEM semaphore monitored from CM4 (Hsem0Handler IRQ 125)
}

func (d *Doorbell) Notify() {
	stm32h7x7.PulseHSEM(d.TxSemID)
}

func (d *Doorbell) SetHandler(fn ipc.HandlerFunc, ctx unsafe.Pointer) {
	stm32h7x7.EnableHSEMClock()
	placed := false
	for i := range cm7BellSlots {
		if cm7BellSlots[i].ctx == ctx || cm7BellSlots[i].fn == nil {
			cm7BellSlots[i] = cm7BellSlot{fn: fn, ctx: ctx}
			placed = true
			break
		}
	}
	if !placed {
		cm7BellSlots[len(cm7BellSlots)-1] = cm7BellSlot{fn: fn, ctx: ctx}
	}
	mask := uint32(1) << (d.RxSemID & 31)
	cm7RxSemMask |= mask

	icr := (*uint32)(unsafe.Pointer(stm32h7x7.HSEMBase + 0x104))
	ier := (*uint32)(unsafe.Pointer(stm32h7x7.HSEMBase + 0x100))
	volatile.StoreUint32(icr, mask)
	volatile.StoreUint32(ier, volatile.LoadUint32(ier)|mask)

	IrqHsem0.SetPriority(0x80)
	IrqHsem0.Enable()
}

//sigo:interrupt hsem0Handler Hsem0Handler
func hsem0Handler() {
	misr := (*uint32)(unsafe.Pointer(stm32h7x7.HSEMBase + 0x10C))
	icr := (*uint32)(unsafe.Pointer(stm32h7x7.HSEMBase + 0x104))
	pending := volatile.LoadUint32(misr)
	if pending != 0 {
		volatile.StoreUint32(icr, pending)
	}
	if (pending & cm7RxSemMask) != 0 {
		for i := range cm7BellSlots {
			if cm7BellSlots[i].fn != nil {
				cm7BellSlots[i].fn(cm7BellSlots[i].ctx)
			}
		}
	}
}
