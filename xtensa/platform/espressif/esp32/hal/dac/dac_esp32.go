//go:build esp32

// Package dac drives the ESP32's two 8-bit digital-to-analog converters:
// channel 1 (DAC1) on GPIO25 and channel 2 (DAC2) on GPIO26.
package dac

import (
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	coredac "pkg.si-go.dev/chip/core/hal/dac"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/pin"
)

const (
	// Resolution is the conversion width in bits.
	Resolution = 8
	// NumChannels is the number of DAC outputs (channel 1 = GPIO25, channel 2 = GPIO26).
	NumChannels = 2

	rtcIOBase   = 0x3FF4_8400
	regPadDAC1  = rtcIOBase + 0x84
	regPadDAC2  = rtcIOBase + 0x88
	padXPDForce = 1 << 10
	padFunIE    = 1 << 11
	padMuxSel   = 1 << 17
	padXPDDAC   = 1 << 18
	padDACShift = 19
	padDACMask  = 0xFF << padDACShift
	padRUE      = 1 << 27
	padRDE      = 1 << 28

	sensBase       = 0x3FF4_8800
	regSarDACCtrl1 = sensBase + 0x98
	regSarDACCtrl2 = sensBase + 0x9C
	ctrl1SWToneEn  = 1 << 16
	ctrl1DACDigFrc = 1 << 22
	ctrl2CWEn1     = 1 << 24
	ctrl2CWEn2     = 1 << 25
)

// Dac is the ESP32 2-channel 8-bit DAC controller. It implements
// core/hal/dac.DAC with datasheet channel numbering (1 = GPIO25, 2 = GPIO26).
type Dac struct {
	mu      sync.Mutex
	enabled [2]bool
}

var (
	dacInstance Dac

	// DAC is the ESP32 2-channel 8-bit DAC peripheral.
	DAC = &dacInstance
)

var _ coredac.DAC = (*Dac)(nil)

// Config enables or disables a DAC output channel.
type Config struct {
	Enable bool
}

func reg32(addr uintptr) *uint32 { return (*uint32)(unsafe.Pointer(addr)) }

// Configure enables or disables channel (1 = GPIO25, 2 = GPIO26).
func (d *Dac) Configure(channel int, cfg Config) error {
	if channel != 1 && channel != 2 {
		return corehal.ErrInvalidParameter
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	var p pin.Pin
	var padAddr uintptr
	var cwBit uint32
	if channel == 1 {
		p = pin.GPIO25
		padAddr = regPadDAC1
		cwBit = ctrl2CWEn1
	} else {
		p = pin.GPIO26
		padAddr = regPadDAC2
		cwBit = ctrl2CWEn2
	}

	if !cfg.Enable {
		r := reg32(padAddr)
		volatile.StoreUint32(r, volatile.LoadUint32(r)&^(padXPDDAC|padXPDForce|padDACMask))
		d.enabled[channel-1] = false
		return nil
	}

	// Disconnect digital GPIO driver and pulls; route pad to RTC domain.
	p.SetMode(pin.Analog)

	// Disable cosine-wave generator and DMA mode so PDAC_DAC controls output.
	c1 := reg32(regSarDACCtrl1)
	volatile.StoreUint32(c1, volatile.LoadUint32(c1)&^(ctrl1SWToneEn|ctrl1DACDigFrc))
	c2 := reg32(regSarDACCtrl2)
	volatile.StoreUint32(c2, volatile.LoadUint32(c2)&^cwBit)

	// Power on DAC output driver in RTC_IO_PAD_DACn.
	r := reg32(padAddr)
	v := volatile.LoadUint32(r) &^ (padFunIE | padRUE | padRDE | padDACMask)
	v |= padMuxSel | padXPDDAC | padXPDForce
	volatile.StoreUint32(r, v)

	d.enabled[channel-1] = true
	return nil
}

// Write implements core/hal/dac.DAC: sets channel (1 or 2) from a 16-bit
// left-justified value (its top 8 bits drive the DAC).
func (d *Dac) Write(channel int, value uint16) error {
	if channel != 1 && channel != 2 {
		return corehal.ErrInvalidParameter
	}
	code := coredac.Denormalize(value, Resolution) & 0xFF
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.enabled[channel-1] {
		return corehal.ErrInvalidState
	}
	padAddr := uintptr(regPadDAC1)
	if channel == 2 {
		padAddr = regPadDAC2
	}
	r := reg32(padAddr)
	v := (volatile.LoadUint32(r) &^ padDACMask) | (code << padDACShift)
	volatile.StoreUint32(r, v)
	return nil
}
