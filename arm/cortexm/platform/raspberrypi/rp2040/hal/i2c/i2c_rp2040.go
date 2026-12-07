//go:build rp2040

// Package i2c drives the RP2040 DW_apb_i2c controllers (I2C0, I2C1) in host mode.
package i2c

import (
	"runtime"
	"sync"
	"time"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/i2c0"
	corehal "pkg.si-go.dev/chip/core/hal"
	corei2c "pkg.si-go.dev/chip/core/hal/i2c"
)

// _error is the internal status code. Internal paths compare it as an integer
// and convert it to an error only at the public API (see asError), which keeps
// transfers free of interface comparisons and boxing.
type _error int

const (
	errOK      _error = 0
	errNACK    _error = -1
	errAbort   _error = -2
	errTimeout _error = -3

	defaultTimeout = 100 * time.Millisecond

	// spinUs is how long a wait busy-polls before it starts yielding.
	spinUs = 50
)

// asError returns e as an error without boxing a non-constant value.
func (e _error) asError() error {
	switch e {
	case errOK:
		return nil
	case errNACK:
		return errNACK
	case errAbort:
		return errAbort
	default:
		return errTimeout
	}
}

func (e _error) Error() string {
	switch e {
	case errNACK:
		return "i2c: not acknowledge received"
	case errAbort:
		return "i2c: transfer aborted"
	case errTimeout:
		return "i2c: timeout"
	default:
		return "i2c: unknown error"
	}
}

// Config configures an I2C instance in host mode. A zero ClockFrequency
// defaults to i2c.StandardMode and a zero Timeout to 100 ms per byte.
//
// The internal pad pull-ups (~50 kΩ) are enabled on SDA and SCL; fit external
// pull-ups for anything but short, slow buses.
type Config struct {
	SDA pin.Pin
	SCL pin.Pin

	ClockFrequency uint32
	Timeout        time.Duration
}

// I2C is one RP2040 I2C controller.
type I2C struct {
	index     uint8
	enabled   bool
	sda, scl  pin.Pin
	frequency uint32
	timeoutUs uint32
	mutex     sync.Mutex
}

var instances = [2]I2C{{index: 0}, {index: 1}}

var (
	I2C0 = &instances[0]
	I2C1 = &instances[1]
)

var _ corei2c.I2C = (*I2C)(nil)

const (
	conMasterMode    = i2c0.RegisterIcconFieldMastermodeMask
	conSlaveDisable  = i2c0.RegisterIcconFieldIcslavedisableMask
	conRestartEn     = i2c0.RegisterIcconFieldIcrestartenMask
	conTxEmptyCtrl   = i2c0.RegisterIcconFieldTxemptyctrlMask
	conSpeedFast     = 2 << 1
	dataCmdRead      = i2c0.RegisterIcdatacmdFieldCmdMask
	dataCmdStop      = i2c0.RegisterIcdatacmdFieldStopMask
	dataCmdRestart   = i2c0.RegisterIcdatacmdFieldRestartMask
	rawIntrTxEmpty   = i2c0.RegisterIcrawintrstatFieldTxemptyMask
	rawIntrStopDet   = i2c0.RegisterIcrawintrstatFieldStopdetMask
	abrt7bAddrNoAck  = i2c0.RegisterIctxabrtsourceFieldAbrt7baddrnoackMask
	abrtTxDataNoAck  = i2c0.RegisterIctxabrtsourceFieldAbrttxdatanoackMask
	enableStatusIcEn = i2c0.RegisterIcenablestatusFieldIcenMask
	txFifoDepth      = 16
)

func (i *I2C) resetMask() uint32 {
	if i.index == 1 {
		return rp2040.ResetBitI2C1
	}
	return rp2040.ResetBitI2C0
}

// pinOK validates a GPIO's I2C function: GPIO n is I2C (n>>1)&1, SDA when
// n is even and SCL when odd.
func (i *I2C) pinOK(p pin.Pin, scl bool) bool {
	return p < pin.NumPins && uint8((p>>1)&1) == i.index && (p&1 == 1) == scl
}

// Configure resets the controller, routes SDA/SCL and applies cfg.
func (i *I2C) Configure(cfg Config) error {
	if !i.pinOK(cfg.SDA, false) || !i.pinOK(cfg.SCL, true) {
		return corehal.ErrInvalidPinout
	}
	if cfg.ClockFrequency == 0 {
		cfg.ClockFrequency = corei2c.StandardMode
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeout
	}

	i.mutex.Lock()
	if !i.initController(cfg.ClockFrequency) {
		i.mutex.Unlock()
		return corehal.ErrInvalidConfig
	}

	i.sda, i.scl = cfg.SDA, cfg.SCL
	for _, p := range [2]pin.Pin{cfg.SDA, cfg.SCL} {
		p.SetPullMode(pin.PullUp)
		p.SetSchmitt(true)
		p.SetSpeedMode(pin.LowSpeed)
		p.SetFunction(pin.FuncI2C)
	}
	i.timeoutUs = uint32(cfg.Timeout / time.Microsecond)
	i.enabled = true
	i.mutex.Unlock()
	return nil
}

// initController resets the controller and programs host mode at baud.
func (i *I2C) initController(baud uint32) bool {
	rp2040.ResetPeripheral(i.resetMask())
	r := i2c0.Instances[i.index]
	r.Icenable.Store(0)
	r.Iccon.Store(conSpeedFast | conMasterMode | conSlaveDisable | conRestartEn | conTxEmptyCtrl)
	r.Ictxtl.Store(0)
	r.Icrxtl.Store(0)
	return i.setBaud(baud)
}

// setBaud programs the SCL counts for baud with a 40/60 high/low duty cycle
// (the controller must be disabled). It leaves the controller enabled.
func (i *I2C) setBaud(baud uint32) bool {
	const clk = rp2040.SysFrequencyHz
	if baud == 0 || baud > corei2c.FastModePlus {
		return false
	}
	period := (clk + baud/2) / baud
	lcnt := period * 3 / 5
	hcnt := period - lcnt
	// HCNT/LCNT are 16-bit; the controller needs HCNT >= 8 and LCNT >= 8.
	if hcnt > 0xFFFF || lcnt > 0xFFFF || hcnt < 8 || lcnt < 8 {
		return false
	}
	// tHD;DAT >= 300 ns (Sm/Fm) or 120 ns (Fm+).
	var hold uint32
	if baud < corei2c.FastModePlus {
		hold = clk*3/10_000_000 + 1
	} else {
		hold = clk*3/25_000_000 + 1
	}
	if hold > lcnt-2 {
		return false
	}
	spklen := uint32(1)
	if lcnt >= 16 {
		spklen = lcnt / 16
	}

	r := i2c0.Instances[i.index]
	r.Icenable.Store(0)
	r.Icfssclhcnt.Store(hcnt)
	r.Icfsscllcnt.Store(lcnt)
	r.Icfsspklen.Store(spklen)
	r.Icsdahold.Store((r.Icsdahold.Load() &^ 0xFFFF) | hold)
	r.Icenable.Store(1)
	i.frequency = clk / period
	return true
}

// SetFrequency changes the SCL frequency.
func (i *I2C) SetFrequency(hz uint32) error {
	i.mutex.Lock()
	ok := i.setBaud(hz)
	i.mutex.Unlock()
	if !ok {
		return corehal.ErrInvalidParameter
	}
	return nil
}

// Frequency returns the SCL frequency actually produced.
func (i *I2C) Frequency() uint32 {
	return i.frequency
}

// setTarget points the controller at a 7-bit address. If the controller
// will not disable (it believes a transfer is still running), it is reset.
func (i *I2C) setTarget(addr7 uint32) {
	r := i2c0.Instances[i.index]
	r.Icenable.Store(0)
	start := rp2040.Micros()
	for r.Icenablestatus.Load()&enableStatusIcEn != 0 {
		if i.expired(start) {
			i.initController(i.frequency)
			r.Icenable.Store(0)
			break
		}
	}
	r.Ictar.Store(addr7)
	r.Icenable.Store(1)
}

// abortError reads and clears a pending TX abort, returning errOK if none.
func (i *I2C) abortError() _error {
	r := i2c0.Instances[i.index]
	src := r.Ictxabrtsource.Load()
	if src == 0 {
		return errOK
	}
	_ = r.Icclrtxabrt.Load()
	if src&(abrt7bAddrNoAck|abrtTxDataNoAck) != 0 {
		return errNACK
	}
	return errAbort
}

// waitRaw spins until mask is set in IC_RAW_INTR_STAT or a TX abort occurs.
func (i *I2C) waitRaw(mask uint32) _error {
	r := i2c0.Instances[i.index]
	start := rp2040.Micros()
	for r.Icrawintrstat.Load()&mask == 0 {
		if r.Ictxabrtsource.Load() != 0 {
			return i.abortError()
		}
		if i.expired(start) {
			return errTimeout
		}
	}
	return errOK
}

// expired reports whether the per-byte timeout since start has passed. Once a
// wait runs longer than spinUs it yields, so a stuck or absent bus does not
// starve other goroutines on this core.
func (i *I2C) expired(start uint32) bool {
	elapsed := rp2040.Micros() - start
	if elapsed > i.timeoutUs {
		return true
	}
	if elapsed > spinUs {
		runtime.Gosched()
	}
	return false
}

func (i *I2C) waitStop() {
	r := i2c0.Instances[i.index]
	start := rp2040.Micros()
	for r.Icrawintrstat.Load()&rawIntrStopDet == 0 {
		if i.expired(start) {
			break
		}
	}
	_ = r.Icclrstopdet.Load()
}

// Tx implements core/hal/i2c.I2C. The controller has IC_RESTART_EN set, and
// the first read command carries RESTART, so a write followed by a read is
// joined by a repeated START.
func (i *I2C) Tx(addr uint16, w, rd []byte) error {
	if !i.enabled {
		return corehal.ErrInvalidState
	}
	if addr > corei2c.MaxAddress {
		return corehal.ErrInvalidParameter
	}
	i.mutex.Lock()
	defer i.mutex.Unlock()
	addr7 := uint32(addr)
	if len(w) == 0 && len(rd) == 0 {
		return i.addressOnly(addr7).asError()
	}

	r := i2c0.Instances[i.index]
	i.setTarget(addr7)
	e := errOK
	for n := 0; n < len(w); n++ {
		cmd := uint32(w[n])
		if n == len(w)-1 && len(rd) == 0 {
			cmd |= dataCmdStop
		}
		r.Icdatacmd.Store(cmd)
		// TX_EMPTY (with TX_EMPTY_CTRL) fires once the byte has left the
		// FIFO and its transfer finished, so a NACK is visible right after.
		if e = i.waitRaw(rawIntrTxEmpty); e == errOK {
			e = i.abortError()
		}
		if e != errOK {
			break
		}
	}
	if e == errOK && len(rd) > 0 {
		e = i.read(rd, len(w) > 0)
	}
	i.waitStop()
	return e.asError()
}

// read issues len(b) read commands (the last with STOP) and collects the
// bytes. restart requests a repeated START before the first one.
func (i *I2C) read(b []byte, restart bool) _error {
	r := i2c0.Instances[i.index]
	n, queued := 0, 0
	start := rp2040.Micros()
	for n < len(b) {
		// Keep the TX FIFO stocked with read commands.
		for queued < len(b) && queued-n < txFifoDepth && r.Ictxflr.Load() < txFifoDepth {
			cmd := uint32(dataCmdRead)
			if queued == 0 && restart {
				cmd |= dataCmdRestart
			}
			if queued == len(b)-1 {
				cmd |= dataCmdStop
			}
			r.Icdatacmd.Store(cmd)
			queued++
		}
		if e := i.abortError(); e != errOK {
			return e
		}
		if r.Icrxflr.Load() > 0 {
			b[n] = byte(r.Icdatacmd.Load())
			n++
			start = rp2040.Micros()
			continue
		}
		if i.expired(start) {
			return errTimeout
		}
	}
	return errOK
}

// addressOnly bit-bangs START, address+W, STOP on the bus pins, since the
// DW_apb_i2c controller cannot issue a transfer without data. It reports a
// NACK of the address as errNACK.
func (i *I2C) addressOnly(addr7 uint32) _error {
	half := 500_000 / i.frequency
	if half == 0 {
		half = 1
	}

	i.sda.SetMode(pin.Input) // released: pulled high
	i.scl.SetMode(pin.Input)
	delayUs(half)

	// START: SDA falls while SCL is high.
	i.sda.SetMode(pin.Output) // driven low
	delayUs(half)
	i.scl.SetMode(pin.Output)
	delayUs(half)

	e := errOK
	byteOut := addr7 << 1
	for bit := 7; bit >= 0 && e == errOK; bit-- {
		if byteOut&(1<<bit) != 0 {
			i.sda.SetMode(pin.Input)
		} else {
			i.sda.SetMode(pin.Output)
		}
		delayUs(half)
		e = i.sclRelease(half)
		i.scl.SetMode(pin.Output)
	}
	if e == errOK {
		i.sda.SetMode(pin.Input)
		delayUs(half)
		if e = i.sclRelease(half); e == errOK && i.sda.Get() {
			e = errNACK
		}
		i.scl.SetMode(pin.Output)
	}

	// STOP: SDA rises while SCL is high.
	i.sda.SetMode(pin.Output)
	delayUs(half)
	i.scl.SetMode(pin.Input)
	delayUs(half)
	i.sda.SetMode(pin.Input)
	delayUs(half)

	// The controller watched the bus change under it; start it afresh before
	// handing the pins back.
	i.initController(i.frequency)
	i.sda.SetFunction(pin.FuncI2C)
	i.scl.SetFunction(pin.FuncI2C)
	return e
}

// sclRelease lets SCL float high, waits out any clock stretching, then holds
// for half a bit period.
func (i *I2C) sclRelease(half uint32) _error {
	i.scl.SetMode(pin.Input)
	start := rp2040.Micros()
	for !i.scl.Get() {
		if i.expired(start) {
			return errTimeout
		}
	}
	delayUs(half)
	return errOK
}

func delayUs(us uint32) {
	start := rp2040.Micros()
	for rp2040.Micros()-start < us {
	}
}
