//go:build esp32c3

// Package usbserial drives the ESP32-C3's built-in USB serial/JTAG
// controller (GPIO18 D-, GPIO19 D+): a fixed CDC-ACM serial port next to
// the JTAG debug interface, with no USB stack in software. Each direction
// moves through a 64-byte endpoint FIFO.
//
// With no host attached (or no terminal open) writes cannot drain;
// Write gives up after the timeout and drops the rest.
package usbserial

import (
	"time"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3"
)

const (
	base = 0x6004_3000

	regEP1     = 0x00
	regEP1Conf = 0x04
	regIntRaw  = 0x08
	regConf0   = 0x18
	regFrame   = 0x24

	confWrDone   = 1 << 0
	confInFree   = 1 << 1
	confOutAvail = 1 << 2

	conf0PadEnable = 1 << 14
	conf0DPPullup  = 1 << 9

	packetSize = 64
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(uintptr(base) + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }

type _usb struct {
	timeout time.Duration
	stalled bool
}

// Serial is the USB serial port.
var Serial = &_usb{timeout: 50 * time.Millisecond}

// Configure enables the controller (it is on after reset unless the eFuse
// disables it). timeout bounds how long Write waits for the host; zero
// keeps 50 ms.
func (u *_usb) Configure(timeout time.Duration) error {
	if timeout > 0 {
		u.timeout = timeout
	}
	if !esp32c3.PeriphUSBDevice.Enabled() {
		esp32c3.PeriphUSBDevice.Enable()
	}
	store(regConf0, load(regConf0)|conf0PadEnable|conf0DPPullup)
	return nil
}

// Connected reports whether a host is sending start-of-frame packets.
func (u *_usb) Connected() bool {
	f := load(regFrame) & 0x7FF
	esp32c3.DelayMicros(1100)
	return load(regFrame)&0x7FF != f
}

// Buffered returns 1 if at least one byte is waiting (the FIFO does not
// report a count).
func (u *_usb) Buffered() int {
	if load(regEP1Conf)&confOutAvail != 0 {
		return 1
	}
	return 0
}

// Read returns the bytes waiting, without blocking.
func (u *_usb) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) && load(regEP1Conf)&confOutAvail != 0 {
		p[n] = byte(load(regEP1))
		n++
	}
	return n, nil
}

// Write queues p for the host, flushing each full packet. Once a write has
// timed out (no host), later writes fail fast until the host drains a
// packet again.
func (u *_usb) Write(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		if !u.waitFree() {
			return n, corehal.ErrTimeout
		}
		for n < len(p) && load(regEP1Conf)&confInFree != 0 {
			store(regEP1, uint32(p[n]))
			n++
		}
		store(regEP1Conf, confWrDone)
	}
	return n, nil
}

func (u *_usb) WriteString(s string) (int, error) {
	return u.Write(unsafe.Slice(unsafe.StringData(s), len(s)))
}

func (u *_usb) waitFree() bool {
	if load(regEP1Conf)&confInFree != 0 {
		u.stalled = false
		return true
	}
	if u.stalled {
		return false
	}
	start := esp32c3.Micros()
	limit := uint64(u.timeout / time.Microsecond)
	for load(regEP1Conf)&confInFree == 0 {
		if esp32c3.Micros()-start > limit {
			u.stalled = true
			return false
		}
	}
	return true
}

// Flush sends whatever is queued.
func (u *_usb) Flush() error {
	store(regEP1Conf, confWrDone)
	return nil
}
