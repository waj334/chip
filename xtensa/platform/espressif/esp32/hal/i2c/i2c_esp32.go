//go:build esp32

// Package i2c drives the ESP32 I2C controllers (I2C0, I2C1) as bus masters.
// SDA and SCL reach any pin through the GPIO matrix as open-drain lines
// with internal pull-ups enabled.
package i2c

import (
	"runtime"
	"sync"
	"time"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	corei2c "pkg.si-go.dev/chip/core/hal/i2c"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/pin"
)

// Errors.
const (
	ErrNACK            corehal.Error = "i2c: no acknowledge"
	ErrArbitrationLost corehal.Error = "i2c: arbitration lost"
	ErrBusTimeout      corehal.Error = "i2c: bus timeout"
)

// Config configures the controller. Zero ClockFrequency means 100 kHz; zero
// Timeout means 100 ms per transfer.
type Config struct {
	SDA pin.Pin
	SCL pin.Pin

	ClockFrequency uint32
	Timeout        time.Duration
}

// I2C is an ESP32 I2C controller.
type I2C struct {
	base           uintptr // AHB alias (required for FIFO DATA register)
	periph         esp32.Peripheral
	sigSCL, sigSDA pin.Signal
	mutex          sync.Mutex
	hz             uint32
	timeout        time.Duration
	sda            pin.Pin
	scl            pin.Pin
	enabled        bool
}

var (
	instances = [2]I2C{
		{base: 0x6001_3000, periph: esp32.PeriphI2C0, sigSCL: pin.SigI2C0SCL, sigSDA: pin.SigI2C0SDA},
		{base: 0x6002_7000, periph: esp32.PeriphI2C1, sigSCL: pin.SigI2C1SCL, sigSDA: pin.SigI2C1SDA},
	}

	// I2C0 is the first I2C controller.
	I2C0 = &instances[0]
	// I2C1 is the second I2C controller.
	I2C1 = &instances[1]
)

var _ corei2c.I2C = (*I2C)(nil)

const (
	regSclLow      = 0x00
	regCtr         = 0x04
	regSR          = 0x08
	regTO          = 0x0C
	regFifoConf    = 0x18
	regData        = 0x1C
	regIntRaw      = 0x20
	regIntClr      = 0x24
	regIntEna      = 0x28
	regSdaHold     = 0x30
	regSdaSample   = 0x34
	regSclHigh     = 0x38
	regStartHold   = 0x40
	regRstartSetup = 0x44
	regStopHold    = 0x48
	regStopSetup   = 0x4C
	regSclFilter   = 0x50
	regSdaFilter   = 0x54
	regComd0       = 0x58

	ctrSdaForceOut = 1 << 0
	ctrSclForceOut = 1 << 1
	ctrSampleScl   = 1 << 2
	ctrMsMode      = 1 << 4
	ctrTransStart  = 1 << 5
	ctrClkEn       = 1 << 8

	srBusBusy = 1 << 4

	fifoRxRst = 1 << 12
	fifoTxRst = 1 << 13

	intEndDetect     = 1 << 3
	intArbLost       = 1 << 5
	intTransComplete = 1 << 7
	intTimeOut       = 1 << 8
	intNack          = 1 << 10
	intDone          = intEndDetect | intTransComplete
	intErr           = intArbLost | intTimeOut | intNack

	toMaxMask = 1<<20 - 1

	// On original ESP32, filter EN is bit 3 and THRES is bits [2:0].
	filterEn = 1 << 3

	// Original ESP32 I2C command opcodes (bits [13:11]).
	opRStart = 0 << 11
	opWrite  = 1 << 11
	opRead   = 2 << 11
	opStop   = 3 << 11
	opEnd    = 4 << 11

	cmdAckCheck = 1 << 8
	cmdAckExp   = 1 << 9
	cmdAckVal   = 1 << 10

	fifoSize = 32
)

func (i *I2C) reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(i.base + off)) }
func (i *I2C) load(off uintptr) uint32     { return volatile.LoadUint32(i.reg(off)) }
func (i *I2C) store(off uintptr, v uint32) { volatile.StoreUint32(i.reg(off), v) }

func (i *I2C) configureTiming(hz uint32) error {
	if hz == 0 || hz > 1_000_000 {
		return corehal.ErrInvalidParameter
	}
	half := esp32.APBFrequency / (2 * hz)
	if half < 20 || half > 0x3FFF {
		return corehal.ErrInvalidParameter
	}
	i.store(regSclLow, half)
	i.store(regSclHigh, half)
	i.store(regStartHold, half/2)
	i.store(regRstartSetup, half/2)
	i.store(regStopHold, half/2)
	i.store(regStopSetup, half/2)
	i.store(regSdaHold, half/4)
	i.store(regSdaSample, half/4)
	// Bus timeout: 20-bit APB cycle counter (~13.1 ms max at 80 MHz).
	to := half * 20
	if to > toMaxMask {
		to = toMaxMask
	}
	i.store(regTO, to)
	i.hz = esp32.APBFrequency / (2 * half)
	return nil
}

func (i *I2C) resetFIFOs() {
	i.store(regFifoConf, fifoRxRst|fifoTxRst)
	i.store(regFifoConf, 0)
}

func (i *I2C) initController() error {
	i.periph.Reset()
	i.store(regCtr, ctrMsMode|ctrSdaForceOut|ctrSclForceOut|ctrSampleScl|ctrClkEn)
	i.store(regSclFilter, filterEn|7)
	i.store(regSdaFilter, filterEn|7)
	i.store(regIntEna, 0)
	i.store(regIntClr, 0xFFFF_FFFF)
	i.resetFIFOs()
	return i.configureTiming(i.hz)
}

// Configure enables the I2C controller on cfg.SDA and cfg.SCL.
func (i *I2C) Configure(cfg Config) error {
	if cfg.SDA == pin.NoPin || cfg.SCL == pin.NoPin || cfg.SDA == cfg.SCL {
		return corehal.ErrInvalidParameter
	}
	if cfg.ClockFrequency == 0 {
		cfg.ClockFrequency = 100_000
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 100 * time.Millisecond
	}

	i.mutex.Lock()
	defer i.mutex.Unlock()

	i.sda, i.scl = cfg.SDA, cfg.SCL
	i.hz = cfg.ClockFrequency
	i.timeout = cfg.Timeout

	for _, p := range [2]pin.Pin{cfg.SDA, cfg.SCL} {
		p.SetMode(pin.Output)
		p.SetOutputMode(pin.OpenDrain)
		p.SetPullMode(pin.PullUp)
		p.High()
	}
	cfg.SDA.ConnectOutput(i.sigSDA, false)
	cfg.SDA.ConnectInput(i.sigSDA, false)
	cfg.SCL.ConnectOutput(i.sigSCL, false)
	cfg.SCL.ConnectInput(i.sigSCL, false)

	if err := i.initController(); err != nil {
		return err
	}
	i.enabled = true
	return nil
}

func (i *I2C) SetFrequency(hz uint32) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()
	if !i.enabled {
		return corehal.ErrInvalidState
	}
	return i.configureTiming(hz)
}

func (i *I2C) Frequency() uint32 { return i.hz }

func (i *I2C) runCommands(cmds []uint32) error {
	for idx, c := range cmds {
		i.store(regComd0+uintptr(idx)*4, c)
	}
	i.store(regIntClr, 0xFFFF_FFFF)
	i.store(regCtr, i.load(regCtr)|ctrTransStart)

	deadline := esp32.Micros() + uint64(i.timeout/time.Microsecond)
	for {
		raw := i.load(regIntRaw)
		if raw&intErr != 0 {
			i.store(regIntClr, 0xFFFF_FFFF)
			_ = i.initController()
			switch {
			case raw&intNack != 0:
				return ErrNACK
			case raw&intArbLost != 0:
				return ErrArbitrationLost
			default:
				return ErrBusTimeout
			}
		}
		if raw&intDone != 0 {
			i.store(regIntClr, 0xFFFF_FFFF)
			return nil
		}
		if esp32.Micros() >= deadline {
			_ = i.initController()
			return ErrBusTimeout
		}
		runtime.Gosched()
	}
}

// Tx performs an I2C transaction with 7-bit address addr (0x00..0x7F).
func (i *I2C) Tx(addr uint16, w, r []byte) error {
	if addr > 0x7F {
		return corehal.ErrInvalidParameter
	}
	i.mutex.Lock()
	defer i.mutex.Unlock()
	if !i.enabled {
		return corehal.ErrInvalidState
	}

	// Write phase (or address-only probe when both w and r are empty).
	if len(w) > 0 || len(r) == 0 {
		addrByte := byte(addr << 1)
		off := 0
		first := true
		for first || off < len(w) {
			i.resetFIFOs()
			n := 0
			if first {
				i.store(regData, uint32(addrByte))
				n = 1
			}
			chunk := len(w) - off
			if chunk > fifoSize-n {
				chunk = fifoSize - n
			}
			for k := 0; k < chunk; k++ {
				i.store(regData, uint32(w[off+k]))
			}
			off += chunk
			total := n + chunk
			lastWrite := off == len(w)

			var cmds [4]uint32
			nc := 0
			if first {
				cmds[nc] = opRStart
				nc++
			}
			cmds[nc] = opWrite | cmdAckCheck | uint32(total)
			nc++
			if lastWrite && len(r) == 0 {
				cmds[nc] = opStop
				nc++
			} else {
				cmds[nc] = opEnd
				nc++
			}
			if err := i.runCommands(cmds[:nc]); err != nil {
				return err
			}
			first = false
		}
	}

	// Read phase (with repeated START if preceded by a write).
	if len(r) > 0 {
		addrByte := byte(addr<<1) | 1
		off := 0
		first := true
		for off < len(r) {
			i.resetFIFOs()
			if first {
				i.store(regData, uint32(addrByte))
			}
			chunk := len(r) - off
			if chunk > fifoSize {
				chunk = fifoSize
			}
			last := off+chunk == len(r)

			var cmds [5]uint32
			nc := 0
			if first {
				cmds[nc] = opRStart
				nc++
				cmds[nc] = opWrite | cmdAckCheck | 1
				nc++
			}
			if last {
				if chunk > 1 {
					cmds[nc] = opRead | uint32(chunk-1)
					nc++
				}
				cmds[nc] = opRead | cmdAckVal | 1 // NACK final byte
				nc++
				cmds[nc] = opStop
				nc++
			} else {
				cmds[nc] = opRead | uint32(chunk)
				nc++
				cmds[nc] = opEnd
				nc++
			}
			if err := i.runCommands(cmds[:nc]); err != nil {
				return err
			}
			for k := 0; k < chunk; k++ {
				r[off+k] = byte(i.load(regData))
			}
			off += chunk
			first = false
		}
	}

	return nil
}
