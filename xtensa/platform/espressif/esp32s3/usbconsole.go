//go:build esp32s3

package esp32s3

import (
	"os"
	"volatile"
)

// USB Serial/JTAG controller registers (the hal/usbserial package drives
// it fully; the console needs only these).
const (
	usjBase        = 0x6003_8000
	usjEP1         = usjBase + 0x00
	usjEP1Conf     = usjBase + 0x04
	usjConf0       = usjBase + 0x18
	usjWrDone      = 1 << 0
	usjInFree      = 1 << 1
	usjOutAvail    = 1 << 2
	usjPhySel      = 1 << 0
	usjDPPullup    = 1 << 9
	usjPadEnable   = 1 << 14
	rtcUSBConf     = 0x6000_8000 + 0x120
	rtcUSBPhyToOTG = 1<<19 | 1<<20 // SW_USB_PHY_SEL, SW_HW_USB_PHY_SEL
	rtcUSBPadEn    = 1 << 12

	// usjConsoleTimeout bounds how long the console waits for a host to
	// collect output before it drops it, in system timer ticks (20 ms).
	usjConsoleTimeout = SystimerFrequency / 50
)

// ClaimUSBSerialJTAG connects the USB PHY (GPIO19 D-, GPIO20 D+) to the
// USB Serial/JTAG controller and turns its pad and D+ pull-up on. If the
// RTC override gave the PHY to USB-OTG, as an Arduino sketch leaves it, OTG
// is stopped and the pad dropped for 10 ms first, so the host sees a
// disconnect and enumerates the serial port.
func ClaimUSBSerialJTAG() {
	if !PeriphUSBDevice.Enabled() {
		PeriphUSBDevice.Enable()
	}
	conf := reg32(rtcUSBConf)
	// Only the RTC override hands the PHY to OTG: USB-OTG's clock is on
	// after reset whether or not it owns the PHY.
	if volatile.LoadUint32(conf)&rtcUSBPhyToOTG != 0 {
		PeriphUSB.Disable()
		volatile.StoreUint32(conf, volatile.LoadUint32(conf)&^(rtcUSBPhyToOTG|rtcUSBPadEn))
		volatile.StoreUint32(reg32(usjConf0), volatile.LoadUint32(reg32(usjConf0))&^(usjPhySel|usjPadEnable))
		DelayMicros(10_000)
	}
	c0 := reg32(usjConf0)
	volatile.StoreUint32(c0, volatile.LoadUint32(c0)&^usjPhySel|usjPadEnable|usjDPPullup)
}

// UseUSBSerialJTAGConsole moves standard output, standard error and Console
// from UART0 to the USB Serial/JTAG port. Boards whose only USB connector
// is the chip's own (the Arduino Nano ESP32) call it from their package
// initialization. Output is dropped while no host reads the port.
func UseUSBSerialJTAGConsole() {
	ClaimUSBSerialJTAG()
	Console.usb = true
	os.Stdout = &Console
	os.Stderr = &Console
}

// usjWriteByte queues c for the host. It gives up after
// usjConsoleTimeout, and while the host stays away, drops output at once.
func (c *console) usjWriteByte(b byte) {
	if volatile.LoadUint32(reg32(usjEP1Conf))&usjInFree == 0 {
		if c.usbStalled {
			return
		}
		volatile.StoreUint32(reg32(usjEP1Conf), usjWrDone)
		deadline := Ticks() + usjConsoleTimeout
		for volatile.LoadUint32(reg32(usjEP1Conf))&usjInFree == 0 {
			if Ticks() > deadline {
				c.usbStalled = true
				return
			}
		}
	}
	c.usbStalled = false
	volatile.StoreUint32(reg32(usjEP1), uint32(b))
}

// usjFlush hands what is queued to the host.
func usjFlush() {
	volatile.StoreUint32(reg32(usjEP1Conf), usjWrDone)
}

// usjRead returns bytes the host sent, waiting for the first.
func usjRead(p []byte) int {
	n := 0
	for n < len(p) {
		if volatile.LoadUint32(reg32(usjEP1Conf))&usjOutAvail == 0 {
			if n > 0 {
				break
			}
			continue
		}
		p[n] = byte(volatile.LoadUint32(reg32(usjEP1)))
		n++
	}
	return n
}
