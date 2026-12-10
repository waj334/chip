//go:build esp32s3

package esp32s3

import (
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/reg/uart0"
)

// Console writes to UART0, which the ROM and the bootloader leave set up at
// 115200 baud on GPIO43 (TX) and GPIO44 (RX). On the DevKitC-1 it reaches
// the host through the board's USB-to-UART bridge. Boards without a bridge
// switch it to the USB Serial/JTAG port with UseUSBSerialJTAGConsole.
var Console console

type console struct {
	// usb selects the USB Serial/JTAG port instead of UART0.
	usb bool
	// usbStalled is set while no host collects USB output.
	usbStalled bool
}

const uartFIFODepth = 128

func (c *console) writeByte(b byte) {
	if c.usb {
		c.usjWriteByte(b)
		return
	}
	u := uart0.Uart0
	for (u.Status.Load()&uart0.RegisterStatusFieldTxfifocntMask)>>uart0.RegisterStatusFieldTxfifocntShift >= uartFIFODepth-1 {
	}
	u.Fifo.Store(uint32(b))
}

func (c *console) Write(p []byte) (int, error) {
	for _, b := range p {
		if b == '\n' {
			c.writeByte('\r')
		}
		c.writeByte(b)
	}
	if c.usb {
		usjFlush()
	}
	return len(p), nil
}

func (c *console) WriteString(s string) (int, error) {
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			c.writeByte('\r')
		}
		c.writeByte(s[i])
	}
	if c.usb {
		usjFlush()
	}
	return len(s), nil
}

// flush waits until the output has left: UART0's FIFO drains, or the USB
// packet is handed to the host.
func (c *console) flush() {
	if c.usb {
		usjFlush()
		return
	}
	u := uart0.Uart0
	for (u.Status.Load() & uart0.RegisterStatusFieldTxfifocntMask) != 0 {
	}
}

// Read returns the bytes waiting in the receive FIFO, at least one: it
// waits for the first.
func (c *console) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if c.usb {
		return usjRead(p), nil
	}
	u := uart0.Uart0
	n := 0
	for n < len(p) {
		count := (u.Status.Load() & uart0.RegisterStatusFieldRxfifocntMask) >> uart0.RegisterStatusFieldRxfifocntShift
		if count == 0 {
			if n > 0 {
				break
			}
			continue
		}
		p[n] = byte(u.Fifo.Load())
		n++
	}
	return n, nil
}
