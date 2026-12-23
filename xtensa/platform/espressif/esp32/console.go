//go:build esp32

package esp32

import "volatile"

// Console writes to UART0, which the ROM and the bootloader leave set up at
// 115200 baud on GPIO1 (TX) and GPIO3 (RX).
var Console console

type console struct{}

const (
	uart0Base      = 0x3FF4_0000
	uart0FIFO      = uart0Base + 0x00
	uart0Status    = uart0Base + 0x1C
	uartFIFODepth  = 128
	uartRxCntMask  = 0xFF
	uartTxCntShift = 16
	uartTxCntMask  = 0xFF << uartTxCntShift
)

func (c *console) writeByte(b byte) {
	for (volatile.LoadUint32(reg32(uart0Status))&uartTxCntMask)>>uartTxCntShift >= uartFIFODepth-1 {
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

func (c *console) flush() {
	for volatile.LoadUint32(reg32(uart0Status))&uartTxCntMask != 0 {
	}
}

// Read returns the bytes waiting in the receive FIFO, at least one: it
// waits for the first.
func (c *console) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	n := 0
	for n < len(p) {
		count := volatile.LoadUint32(reg32(uart0Status)) & uartRxCntMask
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
