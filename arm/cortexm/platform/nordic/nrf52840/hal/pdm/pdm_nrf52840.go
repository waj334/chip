//go:build nrf52840

// Package pdm drives the nRF52840 Pulse Density Modulation (PDM) digital
// microphone interface, decimating 1-bit PDM bitstreams into signed 16-bit PCM
// audio samples via EasyDMA.
package pdm

import (
	"runtime"
	"sync"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/pdm"
	corehal "pkg.si-go.dev/chip/core/hal"
)

// ChannelMode selects Stereo or Mono sample capture.
type ChannelMode uint8

const (
	Stereo ChannelMode = 0
	Mono   ChannelMode = 1
)

// Edge selects which PDM_CLK edge the microphone drives valid data on.
type Edge uint8

const (
	EdgeLeftFalling Edge = 0 // Left (or Mono) sampled on falling CLK
	EdgeLeftRising  Edge = 1 // Left (or Mono) sampled on rising CLK
)

const (
	// DefaultGain0dB corresponds to 0.0 dB gain in GAINL/GAINR (0x00=-20dB, 0x28=0dB, 0x50=+20dB).
	DefaultGain0dB uint8 = 0x28
)

// Config configures the PDM microphone clock, pins, decimation rate, and gain.
type Config struct {
	CLK        pin.Pin
	DIN        pin.Pin
	SampleRate uint32      // Hz: 16000 (default) or 20000
	Channels   ChannelMode // Mono (default when Stereo=false? Set Mono explicitly or default Mono)
	Stereo     bool        // false = Mono (default), true = Stereo
	Edge       Edge
	GainLeft   uint8 // 0x00..0x50 (0 defaults to DefaultGain0dB = 0x28)
	GainRight  uint8 // 0x00..0x50 (0 defaults to DefaultGain0dB = 0x28)
}

// Pdm is the nRF52840 PDM microphone interface.
type Pdm struct {
	mutex      sync.Mutex
	configured bool
	streaming  bool

	bufA     []int16
	bufB     []int16
	active   uint8
	streamCB func(samples []int16)
}

var (
	pdmInstance Pdm

	// PDM is the PDM microphone interface instance.
	PDM = &pdmInstance
)

func (c *Pdm) Configure(cfg Config) error {
	if !cfg.CLK.Valid() || !cfg.DIN.Valid() || cfg.CLK == cfg.DIN {
		return corehal.ErrInvalidPinout
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	nrf52840.IrqPdm.Disable()
	hw := pdm.Pdm
	hw.Intenclr.Store(0xFFFFFFFF)
	hw.Tasksstop.Store(1)
	hw.Enable.Store(0)

	cfg.CLK.Low()
	cfg.CLK.SetMode(pin.Output)
	cfg.DIN.SetPullMode(pin.PullNone)
	cfg.DIN.SetMode(pin.Input)

	hw.Psel.Clk.Store(cfg.CLK.PSEL())
	hw.Psel.Din.Store(cfg.DIN.PSEL())

	// Exact 16.000 kHz using 1.280 MHz PDM clock / 80x decimation (RATIO=1),
	// or ~20.000 kHz using 1.280 MHz / 64x decimation (RATIO=0).
	if cfg.SampleRate >= 19_000 {
		hw.Pdmclkctrl.Store(0x0A000000) // 1.280 MHz
		hw.Ratio.Store(0)               // Ratio64 -> 20 kHz
	} else {
		hw.Pdmclkctrl.Store(0x0A000000) // 1.280 MHz
		hw.Ratio.Store(1)               // Ratio80 -> 16 kHz
	}

	var mode uint32
	if !cfg.Stereo {
		mode |= 1 << 0 // OPERATION = Mono
	}
	if cfg.Edge == EdgeLeftRising {
		mode |= 1 << 1 // EDGE = LeftRising
	}
	hw.Mode.Store(mode)

	gl := cfg.GainLeft
	if gl == 0 {
		gl = DefaultGain0dB
	}
	gr := cfg.GainRight
	if gr == 0 {
		gr = DefaultGain0dB
	}
	hw.Gainl.Store(uint32(gl))
	hw.Gainr.Store(uint32(gr))

	c.streaming = false
	c.configured = true
	return nil
}

// ReadSamples captures len(dst) signed 16-bit PCM samples synchronously into dst.
func (c *Pdm) ReadSamples(dst []int16) error {
	if !c.configured {
		return corehal.ErrInvalidConfig
	}
	if len(dst) == 0 {
		return nil
	}
	if len(dst) > 0x7FFF || !nrf52840.InDataRAM(unsafe.Pointer(&dst[0])) {
		return corehal.ErrInvalidParameter
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.streaming {
		return corehal.ErrBusy
	}

	hw := pdm.Pdm
	hw.Intenclr.Store(0xFFFFFFFF)
	hw.Enable.Store(1)
	hw.Sample.Ptr.Store(uint32(uintptr(unsafe.Pointer(&dst[0]))))
	hw.Sample.Maxcnt.Store(uint32(len(dst)))
	hw.Eventsstarted.Store(0)
	hw.Eventsend.Store(0)
	hw.Eventsstopped.Store(0)
	cortexm.DSB()

	hw.Tasksstart.Store(1)
	start := nrf52840.Micros()
	for hw.Eventsend.Load() == 0 {
		if nrf52840.Micros()-start > 200 {
			runtime.Gosched()
		}
		if nrf52840.Micros()-start > 2_000_000 {
			hw.Tasksstop.Store(1)
			hw.Enable.Store(0)
			return corehal.ErrTimeout
		}
	}
	hw.Eventsend.Store(0)
	hw.Tasksstop.Store(1)
	stopWait := nrf52840.Micros()
	for hw.Eventsstopped.Load() == 0 && nrf52840.Micros()-stopWait < 10_000 {
	}
	hw.Eventsstopped.Store(0)
	hw.Enable.Store(0)
	return nil
}

// StartStream starts continuous gapless double-buffered PDM capture between
// bufA and bufB (both in Data RAM, equal non-zero length), invoking cb from
// interrupt context each time a buffer fills.
func (c *Pdm) StartStream(bufA, bufB []int16, cb func(samples []int16)) error {
	if !c.configured {
		return corehal.ErrInvalidConfig
	}
	if len(bufA) == 0 || len(bufA) != len(bufB) || len(bufA) > 0x7FFF || cb == nil {
		return corehal.ErrInvalidParameter
	}
	if !nrf52840.InDataRAM(unsafe.Pointer(&bufA[0])) || !nrf52840.InDataRAM(unsafe.Pointer(&bufB[0])) {
		return corehal.ErrInvalidParameter
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.streaming {
		return corehal.ErrBusy
	}

	c.bufA = bufA
	c.bufB = bufB
	c.active = 0
	c.streamCB = cb
	c.streaming = true

	hw := pdm.Pdm
	hw.Enable.Store(1)
	hw.Eventsstarted.Store(0)
	hw.Eventsend.Store(0)
	hw.Eventsstopped.Store(0)
	hw.Sample.Ptr.Store(uint32(uintptr(unsafe.Pointer(&c.bufA[0]))))
	hw.Sample.Maxcnt.Store(uint32(len(c.bufA)))
	// INTENSET: STARTED (bit 0), END (bit 2).
	hw.Intenset.Store((1 << 0) | (1 << 2))
	nrf52840.IrqPdm.SetPriority(0x60)
	nrf52840.IrqPdm.Enable()
	cortexm.DSB()
	hw.Tasksstart.Store(1)
	return nil
}

// StopStream halts continuous double-buffered PDM capture.
func (c *Pdm) StopStream() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if !c.streaming {
		return
	}
	nrf52840.IrqPdm.Disable()
	hw := pdm.Pdm
	hw.Intenclr.Store(0xFFFFFFFF)
	hw.Eventsstopped.Store(0)
	hw.Tasksstop.Store(1)
	start := nrf52840.Micros()
	for hw.Eventsstopped.Load() == 0 && nrf52840.Micros()-start < 10_000 {
	}
	hw.Eventsstopped.Store(0)
	hw.Enable.Store(0)
	c.streaming = false
	c.streamCB = nil
}

func (c *Pdm) handleIRQ() {
	hw := pdm.Pdm
	if hw.Eventsstarted.Load() != 0 {
		hw.Eventsstarted.Store(0)
		// Preload the alternate buffer pointer for the next automatic EasyDMA rollover.
		if c.active == 0 {
			hw.Sample.Ptr.Store(uint32(uintptr(unsafe.Pointer(&c.bufB[0]))))
		} else {
			hw.Sample.Ptr.Store(uint32(uintptr(unsafe.Pointer(&c.bufA[0]))))
		}
	}
	if hw.Eventsend.Load() != 0 {
		hw.Eventsend.Store(0)
		doneSlot := c.active
		c.active ^= 1
		if c.streamCB != nil {
			if doneSlot == 0 {
				c.streamCB(c.bufA)
			} else {
				c.streamCB(c.bufB)
			}
		}
	}
}

//sigo:interrupt pdmHandler PdmHandler
func pdmHandler() {
	PDM.handleIRQ()
}
