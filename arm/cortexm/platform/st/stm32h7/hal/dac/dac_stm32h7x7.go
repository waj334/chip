//go:build stm32h7

// Package dac drives the STM32H7x7 12-bit DAC (DAC1, outputs DAC1_OUT1 on PA4
// and DAC1_OUT2 on PA5).
package dac

import (
	"sync"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/dac"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/rcc"
	corehal "pkg.si-go.dev/chip/core/hal"
	coredac "pkg.si-go.dev/chip/core/hal/dac"
)

var (
	_ coredac.DAC     = DAC1
	_ coredac.DualDAC = DAC1
)

// DAC identifies one STM32H7x7 DAC peripheral. It implements
// core/hal/dac.DAC and core/hal/dac.DualDAC with datasheet channel numbering
// (1 and 2).
type DAC uint8

const (
	DAC1 DAC = 0
)

const (
	// Resolution is the conversion width in bits.
	Resolution = 12
	// NumChannels is the number of output channels per DAC.
	NumChannels = 2
)

// Trigger selects the conversion trigger source for a DAC channel (RM0399
// Table 216). The zero value TriggerNone leaves TEN=0 so writes to DHR take
// effect immediately.
type Trigger uint8

const (
	TriggerNone     Trigger = 0
	TriggerSoftware Trigger = 0x10
	TriggerTIM1     Trigger = 0x11
	TriggerTIM2     Trigger = 0x12
	TriggerTIM4     Trigger = 0x13
	TriggerTIM5     Trigger = 0x14
	TriggerTIM6     Trigger = 0x15
	TriggerTIM7     Trigger = 0x16
	TriggerTIM8     Trigger = 0x17
	TriggerTIM15    Trigger = 0x18
	TriggerHRTIM1   Trigger = 0x19
	TriggerHRTIM2   Trigger = 0x1A
	TriggerLPTIM1   Trigger = 0x1B
	TriggerLPTIM2   Trigger = 0x1C
	TriggerEXTI9    Trigger = 0x1D
)

// OutputMode selects the DAC_MCR.MODEx output buffer and pin connection mode.
// The zero value connects the external pin with output buffer enabled.
type OutputMode uint8

const (
	ModeNormalPinBuffer        OutputMode = 0 // external pin, buffer enabled
	ModeNormalBothBuffer       OutputMode = 1 // external pin + on-chip peripheral, buffer enabled
	ModeNormalPinNoBuffer      OutputMode = 2 // external pin, buffer disabled
	ModeNormalInternalNoBuffer OutputMode = 3 // on-chip peripheral only, buffer disabled
)

var mutex sync.Mutex

// Config configures one DAC output channel. Zero values select software-driven
// (untriggered) output on the external pin with buffer enabled.
type Config struct {
	Enable         bool
	Trigger        Trigger
	DMA            bool
	DMAUnderrunIRQ bool
	Mode           OutputMode
}

func enableClock() {
	hal.EnableAPB1LClock(rcc.RegisterApb1lenrFieldDac12enMask)
}

func channelCRBits(cfg Config) uint32 {
	if !cfg.Enable {
		return 0
	}
	v := uint32(1 << 0) // EN
	if cfg.Trigger != TriggerNone {
		v |= (1 << 1) | (uint32(cfg.Trigger&0xF) << 2) // TEN | TSEL
	}
	if cfg.DMA {
		v |= 1 << 12 // DMAEN
	}
	if cfg.DMAUnderrunIRQ {
		v |= 1 << 13 // DMAUDRIE
	}
	return v
}

// Configure applies cfg to channel (1 or 2).
func (d DAC) Configure(channel int, cfg Config) error {
	if d != DAC1 || (channel != 1 && channel != 2) {
		return corehal.ErrInvalidParameter
	}
	mutex.Lock()
	defer mutex.Unlock()
	enableClock()

	bits := channelCRBits(cfg)
	cr := dac.Dac.Cr.Load()
	mcr := dac.Dac.Mcr.Load()
	if channel == 1 {
		cr = (cr & 0xFFFF_0000) | bits
		mcr = (mcr &^ 0x7) | uint32(cfg.Mode&0x7)
	} else {
		cr = (cr & 0x0000_FFFF) | (bits << 16)
		mcr = (mcr &^ (0x7 << 16)) | (uint32(cfg.Mode&0x7) << 16)
	}
	dac.Dac.Mcr.Store(mcr)
	dac.Dac.Cr.Store(cr)
	return nil
}

// ConfigureDual atomically configures channels 1 and 2 together in DAC_MCR and
// DAC_CR. Useful for synchronized stereo/dual-channel triggered DMA output.
func (d DAC) ConfigureDual(ch1, ch2 Config) error {
	if d != DAC1 {
		return corehal.ErrInvalidParameter
	}
	mutex.Lock()
	defer mutex.Unlock()
	enableClock()

	mcr := uint32(ch1.Mode&0x7) | (uint32(ch2.Mode&0x7) << 16)
	cr := channelCRBits(ch1) | (channelCRBits(ch2) << 16)
	dac.Dac.Mcr.Store(mcr)
	dac.Dac.Cr.Store(cr)
	return nil
}

// Disable turns off both DAC channels and clears triggers and DMA requests.
func (d DAC) Disable() {
	if d != DAC1 {
		return
	}
	mutex.Lock()
	defer mutex.Unlock()
	enableClock()
	dac.Dac.Cr.Store(0)
}

// Write implements core/hal/dac.DAC. value is 16-bit left-justified; the DAC
// outputs its top 12 bits.
func (d DAC) Write(channel int, value uint16) error {
	if d != DAC1 {
		return corehal.ErrInvalidParameter
	}
	return d.WriteRaw(channel, uint16(coredac.Denormalize(value, Resolution)))
}

// WriteRaw writes a raw 12-bit code (0..4095) to channel (1 or 2).
func (d DAC) WriteRaw(channel int, code uint16) error {
	if d != DAC1 {
		return corehal.ErrInvalidParameter
	}
	code &= 0x0FFF
	mutex.Lock()
	defer mutex.Unlock()
	switch channel {
	case 1:
		if !dac.Dac.Cr.GetEn1() {
			return corehal.ErrInvalidState
		}
		dac.Dac.Dhr12r1.SetDacc1dhr(code)
	case 2:
		if !dac.Dac.Cr.GetEn2() {
			return corehal.ErrInvalidState
		}
		dac.Dac.Dhr12r2.SetDacc2dhr(code)
	default:
		return corehal.ErrInvalidParameter
	}
	return nil
}

// WriteDual implements core/hal/dac.DualDAC, updating channels 1 and 2
// simultaneously from 16-bit left-justified values.
func (d DAC) WriteDual(ch1, ch2 uint16) error {
	if d != DAC1 {
		return corehal.ErrInvalidParameter
	}
	c1 := uint16(coredac.Denormalize(ch1, Resolution))
	c2 := uint16(coredac.Denormalize(ch2, Resolution))
	mutex.Lock()
	defer mutex.Unlock()
	if !dac.Dac.Cr.GetEn1() || !dac.Dac.Cr.GetEn2() {
		return corehal.ErrInvalidState
	}
	dac.Dac.Dhr12rd.Store(uint32(c1&0x0FFF) | (uint32(c2&0x0FFF) << 16))
	return nil
}

// WriteDualRaw writes raw 12-bit codes (0..4095) to channels 1 and 2
// simultaneously via DHR12RD without locking (hot-path safe for audio ramps).
func (d DAC) WriteDualRaw(ch1, ch2 uint16) {
	dac.Dac.Dhr12rd.Store(uint32(ch1&0x0FFF) | (uint32(ch2&0x0FFF) << 16))
}

// DualDataRegAddr returns the physical address of DHR12RD (12-bit
// right-aligned dual data register) for DMA transfers.
func (d DAC) DualDataRegAddr() uintptr {
	return uintptr(unsafe.Pointer(&dac.Dac.Dhr12rd))
}

// DualDataLeftRegAddr returns the physical address of DHR12LD (12-bit
// left-aligned dual data register) for DMA transfers.
func (d DAC) DualDataLeftRegAddr() uintptr {
	return uintptr(unsafe.Pointer(&dac.Dac.Dhr12ld))
}

// OutputRaw returns the current 12-bit data output register (DOR1 or DOR2).
func (d DAC) OutputRaw(channel int) uint16 {
	if channel == 1 {
		return dac.Dac.Dor1.GetDacc1dor()
	}
	if channel == 2 {
		return dac.Dac.Dor2.GetDacc2dor()
	}
	return 0
}

// DMAUnderrun reports whether channel 1 or channel 2 latched a DMA underrun
// flag in DAC_SR.
func (d DAC) DMAUnderrun() (ch1, ch2 bool) {
	sr := dac.Dac.Sr.Load()
	return sr&dac.RegisterSrFieldDmaudr1Mask != 0, sr&dac.RegisterSrFieldDmaudr2Mask != 0
}

// ClearDMAUnderrun clears the DMA underrun flags for both channels in DAC_SR.
func (d DAC) ClearDMAUnderrun() {
	dac.Dac.Sr.Store(dac.RegisterSrFieldDmaudr1Mask | dac.RegisterSrFieldDmaudr2Mask)
}
