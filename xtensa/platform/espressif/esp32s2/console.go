//go:build esp32s2

package esp32s2

import (
	"volatile"

	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2/reg/uart0"
)

// Console writes to UART0, which the ROM and the bootloader leave set up at
// 115200 baud on GPIO43 (TX) and GPIO44 (RX). Boards without a USB-to-UART
// bridge, such as the S2 Mini, reach it only through those pins; their
// board package moves standard output to USB CDC.
var Console console

type console struct{}

const (
	uartFIFODepth = 128

	// uart0FIFO is UART0's FIFO register through the AHB alias: ESP-IDF
	// accesses the S2's UART FIFOs there rather than at 0x3F40_0000.
	uart0FIFO = 0x6000_0000
)

func (c *console) writeByte(b byte) {
	u := uart0.Uart0
	for (u.Status.Load()&uart0.RegisterStatusFieldTxfifocntMask)>>uart0.RegisterStatusFieldTxfifocntShift >= uartFIFODepth-1 {
	}
	volatile.StoreUint32(reg32(uart0FIFO), uint32(b))
}

func (c *console) Write(p []byte) (int, error) {
	for _, b := range p {
		if b == '\n' {
			c.writeByte('\r')
		}
		c.writeByte(b)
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
	return len(s), nil
}

// flush waits until UART0's FIFO drains.
func (c *console) flush() {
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
		p[n] = byte(volatile.LoadUint32(reg32(uart0FIFO)))
		n++
	}
	return n, nil
}
