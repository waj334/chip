//go:build esp32c3

// Package i2c drives the ESP32-C3 I2C controller (I2C0) as a bus master.
// SDA and SCL reach any pin through the GPIO matrix as open-drain lines
// with the internal pull-ups on (add external 2.2-4.7 kΩ pull-ups for
// anything beyond short wires).
//
// The controller runs a list of commands (start, write, read, stop) out of
// a 32-byte FIFO; longer transfers are split, holding the bus between
// parts.
package i2c

import (
	"sync"
	"time"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	corei2c "pkg.si-go.dev/chip/core/hal/i2c"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/hal/pin"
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

// I2C is the controller.
type I2C struct {
	mutex   sync.Mutex
	hz      uint32
	timeout time.Duration
	sda     pin.Pin
	scl     pin.Pin
	enabled bool
}

var (
	i2c0Instance I2C

	// I2C0 is the ESP32-C3's I2C controller.
	I2C0 = &i2c0Instance
)

var _ corei2c.I2C = (*I2C)(nil)

const (
	base = 0x6001_3000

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
	regFilter      = 0x50
	regClkConf     = 0x54
	regComd0       = 0x58

	ctrSdaForceOut = 1 << 0
	ctrSclForceOut = 1 << 1
	ctrMsMode      = 1 << 4
	ctrTransStart  = 1 << 5
	ctrClkEn       = 1 << 8
	ctrFsmRst      = 1 << 10
	ctrConfUpgate  = 1 << 11

	srRxCntShift = 8
	srRxCntMask  = 0x3F << srRxCntShift
	srBusBusy    = 1 << 4

	fifoRxRst = 1 << 12
	fifoTxRst = 1 << 13

	intEndDetect     = 1 << 3
	intArbLost       = 1 << 5
	intTransComplete = 1 << 7
	intTimeOut       = 1 << 8
	intNack          = 1 << 10
	intDone          = intEndDetect | intTransComplete
	intErr           = intArbLost | intTimeOut | intNack

	toEn = 1 << 5

	clkSclkActive = 1 << 21 // SCLK_SEL 0: crystal

	opWrite  = 1
	opStop   = 2
	opRead   = 3
	opEnd    = 4
	opRstart = 6

	cmdAckCheck = 1 << 8
	cmdAckVal   = 1 << 10 // NACK the byte (last read)

	fifoSize = 32

	sourceHz = esp32c3.XTALFrequency
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(uintptr(base) + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }

func cmd(i int, op uint32, n int, flags uint32) {
	store(regComd0+uintptr(i)*4, op<<11|flags|uint32(n&0xFF))
}

// Configure sets up the controller and connects SDA and SCL.
func (i *I2C) Configure(cfg Config) error {
	if cfg.SDA == pin.NoPin || cfg.SCL == pin.NoPin {
		return corehal.ErrInvalidPinout
	}
	if cfg.ClockFrequency == 0 {
		cfg.ClockFrequency = corei2c.StandardMode
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 100 * time.Millisecond
	}
	i.mutex.Lock()
	defer i.mutex.Unlock()

	esp32c3.PeriphI2C0.Reset()
	i.sda, i.scl, i.timeout = cfg.SDA, cfg.SCL, cfg.Timeout
	for _, p := range [2]pin.Pin{cfg.SDA, cfg.SCL} {
		p.High()
		p.SetOutputMode(pin.OpenDrain)
		p.SetPullMode(pin.PullUp)
	}
	cfg.SCL.ConnectOutput(pin.SigI2C0SCL, false)
	cfg.SCL.ConnectInput(pin.SigI2C0SCL, false)
	cfg.SDA.ConnectOutput(pin.SigI2C0SDA, false)
	cfg.SDA.ConnectInput(pin.SigI2C0SDA, false)

	store(regCtr, ctrMsMode|ctrClkEn|ctrSdaForceOut|ctrSclForceOut)
	store(regFifoConf, fifoRxRst|fifoTxRst)
	store(regFifoConf, 0)
	store(regFilter, 7|7<<4|1<<8|1<<9)
	store(regIntEna, 0)
	store(regIntClr, 0xFFFF_FFFF)
	if !i.setClockLocked(cfg.ClockFrequency) {
		return corehal.ErrInvalidConfig
	}
	i.enabled = true
	return nil
}

func (i *I2C) setClockLocked(hz uint32) bool {
	if hz < 1000 || hz > corei2c.FastModePlus {
		return false
	}
	// From ESP-IDF's i2c_ll_master_cal_bus_clk.
	div := sourceHz/(hz*1024) + 1
	sclk := sourceHz / div
	half := sclk / hz / 2
	waitHigh := half / 4
	if hz >= 80_000 {
		waitHigh = half/2 - 2
	}
	high := half - waitHigh

	store(regClkConf, clkSclkActive|(div-1))
	store(regSclLow, half-1)
	store(regSclHigh, high|waitHigh<<9)
	store(regSdaHold, half/4)
	store(regSdaSample, half/2)
	store(regRstartSetup, half)
	store(regStopSetup, half)
	store(regStartHold, half)
	store(regStopHold, half)
	// Bus timeout: 2^value source cycles, about 10 SCL periods.
	tout := sclk / hz * 10
	exp := uint32(0)
	for (uint32(1)<<exp) < tout && exp < 22 {
		exp++
	}
	store(regTO, exp|toEn)
	store(regCtr, load(regCtr)|ctrConfUpgate)
	i.hz = sclk / (2 * half)
	return true
}

// SetFrequency changes the bus clock.
func (i *I2C) SetFrequency(hz uint32) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()
	if !i.setClockLocked(hz) {
		return corehal.ErrInvalidParameter
	}
	return nil
}

// Frequency returns the bus clock.
func (i *I2C) Frequency() uint32 { return i.hz }

// Tx implements core/hal/i2c.I2C. A write followed by a read ends the write
// command list with END instead of STOP, so the read's RSTART is a repeated
// START.
func (i *I2C) Tx(addr uint16, w, r []byte) error {
	if !i.enabled {
		return corehal.ErrNotReady
	}
	if addr > corei2c.MaxAddress {
		return corehal.ErrInvalidParameter
	}
	i.mutex.Lock()
	defer i.mutex.Unlock()
	if len(r) == 0 {
		_, err := i.write(addr, w, true)
		return err
	}
	if len(w) > 0 {
		if _, err := i.write(addr, w, false); err != nil {
			return err
		}
	}
	_, err := i.read(addr, r)
	return err
}

// recover resets the controller's state machine and FIFOs after an error.
func (i *I2C) recover() {
	store(regCtr, load(regCtr)|ctrFsmRst)
	store(regCtr, load(regCtr)&^ctrFsmRst)
	store(regFifoConf, fifoRxRst|fifoTxRst)
	store(regFifoConf, 0)
	store(regIntClr, 0xFFFF_FFFF)
}

// run starts the loaded command list and waits for it to reach END or STOP.
func (i *I2C) run() error {
	store(regIntClr, 0xFFFF_FFFF)
	store(regCtr, load(regCtr)|ctrConfUpgate)
	store(regCtr, load(regCtr)|ctrTransStart)
	start := esp32c3.Micros()
	limit := uint64(i.timeout / time.Microsecond)
	for {
		raw := load(regIntRaw)
		switch {
		case raw&intNack != 0:
			i.recover()
			return ErrNACK
		case raw&intArbLost != 0:
			i.recover()
			return ErrArbitrationLost
		case raw&intTimeOut != 0:
			i.recover()
			return ErrBusTimeout
		case raw&intDone != 0:
			store(regIntClr, raw&intDone)
			return nil
		}
		if esp32c3.Micros()-start > limit {
			i.recover()
			return corehal.ErrTimeout
		}
	}
}

// write sends b to the 7-bit addr after a (repeated) START. stop ends the
// transfer with STOP; otherwise the bus is held for a repeated START. The
// caller holds i.mutex.
func (i *I2C) write(addr uint16, b []byte, stop bool) (int, error) {
	sent := 0
	first := true
	for {
		store(regFifoConf, fifoTxRst)
		store(regFifoConf, 0)
		c := 0
		room := fifoSize
		if first {
			cmd(c, opRstart, 0, 0)
			c++
			store(regData, uint32(addr)<<1)
			room--
		}
		n := len(b) - sent
		if n > room {
			n = room
		}
		for k := 0; k < n; k++ {
			store(regData, uint32(b[sent+k]))
		}
		count := n
		if first {
			count++
		}
		if count > 0 {
			cmd(c, opWrite, count, cmdAckCheck)
			c++
		}
		last := sent+n == len(b)
		if last && stop {
			cmd(c, opStop, 0, 0)
		} else {
			cmd(c, opEnd, 0, 0)
		}
		if err := i.run(); err != nil {
			return sent, err
		}
		sent += n
		first = false
		if last {
			return sent, nil
		}
	}
}

// read reads len(b) bytes from the 7-bit addr after a (repeated) START and
// ends with STOP. The caller holds i.mutex.
func (i *I2C) read(addr uint16, b []byte) (int, error) {
	got := 0
	first := true
	for got < len(b) {
		store(regFifoConf, fifoRxRst|fifoTxRst)
		store(regFifoConf, 0)
		c := 0
		if first {
			cmd(c, opRstart, 0, 0)
			c++
			store(regData, uint32(addr)<<1|1)
			cmd(c, opWrite, 1, cmdAckCheck)
			c++
		}
		n := len(b) - got
		if n > fifoSize {
			n = fifoSize
		}
		last := got+n == len(b)
		if last {
			if n > 1 {
				cmd(c, opRead, n-1, 0)
				c++
			}
			cmd(c, opRead, 1, cmdAckVal)
			c++
			cmd(c, opStop, 0, 0)
		} else {
			cmd(c, opRead, n, 0)
			c++
			cmd(c, opEnd, 0, 0)
		}
		if err := i.run(); err != nil {
			return got, err
		}
		for k := 0; k < n; k++ {
			b[got+k] = byte(load(regData))
		}
		got += n
		first = false
	}
	return got, nil
}

// Probe reports whether a device acknowledges the 7-bit addr.
func (i *I2C) Probe(addr uint16) bool {
	return i.Tx(addr, nil, nil) == nil
}
