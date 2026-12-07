//go:build nrf52840

// Package i2c drives the nRF52840 EasyDMA TWI master controllers (TWIM0, TWIM1).
//
// Device addresses follow corei2c.I2C: 7-bit, without the R/W bit.
package i2c

import (
	"runtime"
	"sync"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/twim0"
	corehal "pkg.si-go.dev/chip/core/hal"
	corei2c "pkg.si-go.dev/chip/core/hal/i2c"
)

const (
	ErrNACK    corehal.Error = "i2c: NACK"
	ErrOverrun corehal.Error = "i2c: overrun"

	twimEnableVal  uint32 = 6
	twimDisableVal uint32 = 0

	// FREQUENCY constants (including nRF52840 Erratum 219 390 kHz for 400 kHz Fast Mode).
	freq100K uint32 = 0x01980000
	freq250K uint32 = 0x04000000
	freq400K uint32 = 0x06400000

	// SHORTS bits.
	shortLastTxStartRx uint32 = 1 << 7
	shortLastTxStop    uint32 = 1 << 9
	shortLastRxStop    uint32 = 1 << 12

	// ERRORSRC bits.
	errOverrunBit uint32 = 1 << 0
	errANACKBit   uint32 = 1 << 1
	errDNACKBit   uint32 = 1 << 2
)

// Config configures a TWIM instance in master mode.
type Config struct {
	SDA       pin.Pin
	SCL       pin.Pin
	Frequency uint32 // Hz; defaults to 100 kHz
}

// TWIM is an nRF52840 EasyDMA two-wire interface master (TWIM0, TWIM1). It
// implements core/hal/i2c.I2C.
type TWIM struct {
	index   uint8
	enabled bool
	sda     pin.Pin
	scl     pin.Pin
	freqHz  uint32
	mutex   sync.Mutex
	dmaBuf  [256]byte
}

var (
	i2cInstances = [2]TWIM{{index: 0, sda: pin.NoPin, scl: pin.NoPin}, {index: 1, sda: pin.NoPin, scl: pin.NoPin}}
	TWIM0        = &i2cInstances[0]
	TWIM1        = &i2cInstances[1]
)

var _ corei2c.I2C = (*TWIM)(nil)

func freqRegForHz(hz uint32) (uint32, uint32, bool) {
	switch {
	case hz == 0 || hz == 100_000:
		return freq100K, 100_000, true
	case hz == 250_000:
		return freq250K, 250_000, true
	case hz >= 390_000 && hz <= 400_000:
		return freq400K, 400_000, true
	default:
		return 0, 0, false
	}
}

func (c *TWIM) clearBus() {
	if !c.sda.Valid() || !c.scl.Valid() {
		return
	}
	c.sda.High()
	c.scl.High()
	c.sda.SetPullMode(pin.PullUp)
	c.scl.SetPullMode(pin.PullUp)
	c.sda.SetOutputMode(pin.OpenDrain)
	c.scl.SetOutputMode(pin.OpenDrain)
	c.sda.SetMode(pin.Output)
	c.scl.SetMode(pin.Output)
	nrf52840.DelayMicros(5)

	if !c.sda.Get() {
		for i := 0; i < 9 && !c.sda.Get(); i++ {
			c.scl.Low()
			nrf52840.DelayMicros(5)
			c.scl.High()
			nrf52840.DelayMicros(5)
		}
		// Generate STOP condition.
		c.sda.Low()
		nrf52840.DelayMicros(5)
		c.scl.High()
		nrf52840.DelayMicros(5)
		c.sda.High()
		nrf52840.DelayMicros(5)
	}
	c.sda.SetMode(pin.Input)
	c.scl.SetMode(pin.Input)
}

func (c *TWIM) Configure(cfg Config) error {
	if !cfg.SDA.Valid() || !cfg.SCL.Valid() || cfg.SDA == cfg.SCL {
		return corehal.ErrInvalidPinout
	}
	regVal, actualHz, ok := freqRegForHz(cfg.Frequency)
	if !ok {
		return corehal.ErrInvalidConfig
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	r := twim0.Instances[c.index]
	r.Enable.Store(twimDisableVal)
	r.Intenclr.Store(0xFFFFFFFF)
	r.Shorts.Store(0)

	c.sda = cfg.SDA
	c.scl = cfg.SCL
	c.clearBus()

	r.Psel.Scl.Store(cfg.SCL.PSEL())
	r.Psel.Sda.Store(cfg.SDA.PSEL())
	r.Frequency.Store(regVal)
	r.Errorsrc.Store(0x07)
	r.Enable.Store(twimEnableVal)

	c.freqHz = actualHz
	c.enabled = true
	return nil
}

// SetFrequency selects the TWIM preset (100, 250 or 400 kHz) for hz.
func (c *TWIM) SetFrequency(hz uint32) error {
	regVal, actualHz, ok := freqRegForHz(hz)
	if !ok {
		return corehal.ErrInvalidParameter
	}
	c.mutex.Lock()
	twim0.Instances[c.index].Frequency.Store(regVal)
	c.freqHz = actualHz
	c.mutex.Unlock()
	return nil
}

// Frequency returns the current SCL frequency in Hz.
func (c *TWIM) Frequency() uint32 {
	return c.freqHz
}

func (c *TWIM) waitStoppedOrError() error {
	r := twim0.Instances[c.index]
	start := nrf52840.Micros()
	for {
		if r.Eventserror.Load() != 0 {
			r.Eventserror.Store(0)
			errSrc := r.Errorsrc.Load()
			r.Errorsrc.Store(errSrc)
			r.Eventsstopped.Store(0)
			r.Tasksstop.Store(1)
			stopWait := nrf52840.Micros()
			for r.Eventsstopped.Load() == 0 && nrf52840.Micros()-stopWait < 5_000 {
			}
			r.Eventsstopped.Store(0)
			if errSrc&(errANACKBit|errDNACKBit) != 0 {
				return ErrNACK
			}
			return ErrOverrun
		}
		if r.Eventsstopped.Load() != 0 {
			r.Eventsstopped.Store(0)
			errSrc := r.Errorsrc.Load()
			if errSrc != 0 {
				r.Errorsrc.Store(errSrc)
				if errSrc&(errANACKBit|errDNACKBit) != 0 {
					return ErrNACK
				}
				return ErrOverrun
			}
			return nil
		}
		elapsed := nrf52840.Micros() - start
		if elapsed > 100 {
			runtime.Gosched()
		}
		if elapsed > 200_000 {
			r.Tasksstop.Store(1)
			nrf52840.DelayMicros(50)
			return corehal.ErrTimeout
		}
	}
}

// write performs START, addr+W, b, STOP. The caller holds c.mutex.
func (c *TWIM) write(addr uint16, b []byte) (int, error) {
	r := twim0.Instances[c.index]
	r.Address.Store(uint32(addr))
	r.Eventsstopped.Store(0)
	r.Eventserror.Store(0)
	r.Eventslasttx.Store(0)
	r.Eventssuspended.Store(0)
	r.Errorsrc.Store(0x07)
	r.Txd.List.Store(0)

	if len(b) == 0 {
		// Address-only probe: START + addr+W + STOP.
		r.Shorts.Store(0)
		r.Txd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&c.dmaBuf[0]))))
		r.Txd.Maxcnt.Store(0)
		cortexm.DSB()
		r.Tasksstarttx.Store(1)
		nrf52840.DelayMicros(40)
		r.Tasksstop.Store(1)
		if err := c.waitStoppedOrError(); err != nil {
			return 0, err
		}
		return 0, nil
	}

	// Single transfer when b fits in SRAM directly or within dmaBuf.
	if len(b) <= 0xFFFF && nrf52840.InDataRAM(unsafe.Pointer(&b[0])) {
		r.Shorts.Store(shortLastTxStop)
		r.Txd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&b[0]))))
		r.Txd.Maxcnt.Store(uint32(len(b)))
		cortexm.DSB()
		r.Tasksstarttx.Store(1)
		err := c.waitStoppedOrError()
		r.Shorts.Store(0)
		return int(r.Txd.Amount.Load()), err
	}

	if len(b) <= len(c.dmaBuf) {
		copy(c.dmaBuf[:len(b)], b)
		r.Shorts.Store(shortLastTxStop)
		r.Txd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&c.dmaBuf[0]))))
		r.Txd.Maxcnt.Store(uint32(len(b)))
		cortexm.DSB()
		r.Tasksstarttx.Store(1)
		err := c.waitStoppedOrError()
		r.Shorts.Store(0)
		return int(r.Txd.Amount.Load()), err
	}

	// Large Flash/rodata buffer: allocate temporary SRAM staging slice.
	stage := make([]byte, len(b))
	copy(stage, b)
	r.Shorts.Store(shortLastTxStop)
	r.Txd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&stage[0]))))
	r.Txd.Maxcnt.Store(uint32(len(stage)))
	cortexm.DSB()
	r.Tasksstarttx.Store(1)
	err := c.waitStoppedOrError()
	r.Shorts.Store(0)
	return int(r.Txd.Amount.Load()), err
}

// read performs START, addr+R, b, STOP. The caller holds c.mutex.
func (c *TWIM) read(addr uint16, b []byte) (int, error) {
	r := twim0.Instances[c.index]
	r.Address.Store(uint32(addr))
	r.Eventsstopped.Store(0)
	r.Eventserror.Store(0)
	r.Eventslastrx.Store(0)
	r.Errorsrc.Store(0x07)
	r.Rxd.List.Store(0)
	r.Shorts.Store(shortLastRxStop)

	if nrf52840.InDataRAM(unsafe.Pointer(&b[0])) {
		r.Rxd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&b[0]))))
	} else if len(b) <= len(c.dmaBuf) {
		r.Rxd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&c.dmaBuf[0]))))
	} else {
		return 0, corehal.ErrInvalidParameter
	}
	r.Rxd.Maxcnt.Store(uint32(len(b)))
	cortexm.DSB()
	r.Tasksstartrx.Store(1)
	err := c.waitStoppedOrError()
	r.Shorts.Store(0)
	n := int(r.Rxd.Amount.Load())
	if !nrf52840.InDataRAM(unsafe.Pointer(&b[0])) && n > 0 {
		copy(b[:n], c.dmaBuf[:n])
	}
	return n, err
}

// Tx implements core/hal/i2c.I2C.
func (c *TWIM) Tx(addr uint16, w, r []byte) error {
	if !c.enabled {
		return corehal.ErrInvalidConfig
	}
	if addr > corei2c.MaxAddress {
		return corehal.ErrInvalidParameter
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	var err error
	switch {
	case len(r) == 0:
		_, err = c.write(addr, w)
	case len(w) == 0:
		_, err = c.read(addr, r)
	default:
		err = c.writeRead(addr, w, r)
	}
	return err
}

// writeRead performs a combined write + repeated-START + read transaction
// using the LASTTX_STARTRX and LASTRX_STOP shortcuts. The caller holds
// c.mutex; tx and rx are non-empty.
func (c *TWIM) writeRead(addr uint16, tx, rx []byte) error {
	r := twim0.Instances[c.index]
	r.Address.Store(uint32(addr))
	r.Eventsstopped.Store(0)
	r.Eventserror.Store(0)
	r.Eventslasttx.Store(0)
	r.Eventslastrx.Store(0)
	r.Errorsrc.Store(0x07)
	r.Txd.List.Store(0)
	r.Rxd.List.Store(0)

	var txPtr unsafe.Pointer
	if nrf52840.InDataRAM(unsafe.Pointer(&tx[0])) {
		txPtr = unsafe.Pointer(&tx[0])
	} else if len(tx) <= len(c.dmaBuf) {
		copy(c.dmaBuf[:len(tx)], tx)
		txPtr = unsafe.Pointer(&c.dmaBuf[0])
	} else {
		stage := make([]byte, len(tx))
		copy(stage, tx)
		txPtr = unsafe.Pointer(&stage[0])
	}

	r.Txd.Ptr.Store(uint32(uintptr(txPtr)))
	r.Txd.Maxcnt.Store(uint32(len(tx)))
	r.Rxd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&rx[0]))))
	r.Rxd.Maxcnt.Store(uint32(len(rx)))
	r.Shorts.Store(shortLastTxStartRx | shortLastRxStop)
	cortexm.DSB()
	r.Tasksstarttx.Store(1)

	err := c.waitStoppedOrError()
	r.Shorts.Store(0)
	return err
}
