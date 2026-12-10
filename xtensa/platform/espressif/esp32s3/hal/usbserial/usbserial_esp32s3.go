//go:build esp32s3

// Package usbserial drives the ESP32-S3's built-in USB serial/JTAG
// controller (GPIO19 D-, GPIO20 D+): a fixed CDC-ACM serial port next to
// the JTAG debug interface, with no USB stack in software. Each direction
// moves through a 64-byte endpoint FIFO.
//
// The controller shares the USB PHY with the USB-OTG controller. Configure
// takes the PHY back if OTG has it (as an Arduino sketch leaves it), which
// makes the host see the device reconnect.
//
// With no host attached (or no terminal open) writes cannot drain;
// Write gives up after the timeout and drops the rest.
package usbserial

import (
	"runtime"
	"sync"
	"time"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/core/ringbuffer"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3"

	coreuart "pkg.si-go.dev/chip/core/hal/uart"
)

var _ coreuart.UART = (*USBSerialJTAG)(nil)

const (
	base = 0x6003_8000

	regEP1     = 0x00
	regEP1Conf = 0x04
	regIntRaw  = 0x08
	regConf0   = 0x18
	regFrame   = 0x24

	confWrDone   = 1 << 0
	confInFree   = 1 << 1
	confOutAvail = 1 << 2

	packetSize = 64
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(uintptr(base) + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }

// USBSerialJTAG is the ESP32-S3 USB Serial/JTAG controller. It implements
// core/hal/uart.UART.
type USBSerialJTAG struct {
	timeout time.Duration
	stalled bool

	// rxRing holds bytes drained from the 64-byte OUT endpoint FIFO so
	// Buffered can report an exact count (the FIFO only reports "not empty").
	rxMutex sync.Mutex
	rxRing  ringbuffer.RingBuffer
	rxStore [128]byte
}

var (
	usbSerialJTAGInstance = USBSerialJTAG{timeout: 50 * time.Millisecond}

	// USB_SERIAL_JTAG is the USB Serial/JTAG controller instance.
	USB_SERIAL_JTAG = &usbSerialJTAGInstance
)

// Configure enables the controller and connects it to the USB PHY (see
// esp32s3.ClaimUSBSerialJTAG). timeout bounds how long Write waits for the host; zero
// keeps 50 ms.
func (u *USBSerialJTAG) Configure(timeout time.Duration) error {
	if timeout > 0 {
		u.timeout = timeout
	}
	esp32s3.ClaimUSBSerialJTAG()
	return nil
}

// Connected reports whether a host is sending start-of-frame packets.
func (u *USBSerialJTAG) Connected() bool {
	f := load(regFrame) & 0x7FF
	esp32s3.DelayMicros(1100)
	return load(regFrame)&0x7FF != f
}

// Buffered returns the number of received bytes waiting to be read.
func (u *USBSerialJTAG) Buffered() int {
	u.rxMutex.Lock()
	u.drainRX()
	n := u.rxRing.Len()
	u.rxMutex.Unlock()
	return n
}

// Read implements core/hal/uart.UART. It waits (yielding to other goroutines)
// until the host has sent at least one byte, then returns what is buffered.
func (u *USBSerialJTAG) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	u.rxMutex.Lock()
	defer u.rxMutex.Unlock()
	for {
		u.drainRX()
		if n := u.rxRing.Read(p); n > 0 {
			return n, nil
		}
		runtime.Gosched()
	}
}

// drainRX moves bytes from the OUT endpoint FIFO into rxRing. The caller
// holds rxMutex.
func (u *USBSerialJTAG) drainRX() {
	if u.rxRing.Cap() == 0 {
		u.rxRing = ringbuffer.FromBytes(u.rxStore[:])
	}
	for u.rxRing.Free() > 0 && load(regEP1Conf)&confOutAvail != 0 {
		u.rxRing.WriteByte(byte(load(regEP1)))
	}
}

// SetBaudRate is accepted and ignored: the USB Serial/JTAG controller is a
// fixed USB CDC-ACM device whose throughput does not depend on a baud rate.
func (u *USBSerialJTAG) SetBaudRate(hz uint32) error {
	if hz == 0 {
		return corehal.ErrInvalidParameter
	}
	return nil
}

func (u *USBSerialJTAG) Write(p []byte) (int, error) {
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

func (u *USBSerialJTAG) WriteString(s string) (int, error) {
	return u.Write(unsafe.Slice(unsafe.StringData(s), len(s)))
}

func (u *USBSerialJTAG) waitFree() bool {
	if load(regEP1Conf)&confInFree != 0 {
		u.stalled = false
		return true
	}
	if u.stalled {
		return false
	}
	start := esp32s3.Micros()
	limit := uint64(u.timeout / time.Microsecond)
	for load(regEP1Conf)&confInFree == 0 {
		if esp32s3.Micros()-start > limit {
			u.stalled = true
			return false
		}
	}
	return true
}

// Flush sends whatever is queued and waits (up to the configured timeout)
// until the host has collected it.
func (u *USBSerialJTAG) Flush() error {
	store(regEP1Conf, confWrDone)
	if !u.waitFree() {
		return corehal.ErrTimeout
	}
	return nil
}
