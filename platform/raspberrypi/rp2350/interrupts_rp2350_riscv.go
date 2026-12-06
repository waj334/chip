//go:build riscv && rp2350 && rp2350_riscv

package rp2350

import "pkg.si-go.dev/chip/riscv/rv32"

const (
	IrqTimer0Irq0 rv32.Interrupt = 0

	IrqTimer0Irq1 rv32.Interrupt = 1

	IrqTimer0Irq2 rv32.Interrupt = 2

	IrqTimer0Irq3 rv32.Interrupt = 3

	IrqTimer1Irq0 rv32.Interrupt = 4

	IrqTimer1Irq1 rv32.Interrupt = 5

	IrqTimer1Irq2 rv32.Interrupt = 6

	IrqTimer1Irq3 rv32.Interrupt = 7

	IrqPwmIrqWrap0 rv32.Interrupt = 8

	IrqPwmIrqWrap1 rv32.Interrupt = 9

	IrqDmaIrq0 rv32.Interrupt = 10

	IrqDmaIrq1 rv32.Interrupt = 11

	IrqDmaIrq2 rv32.Interrupt = 12

	IrqDmaIrq3 rv32.Interrupt = 13

	IrqUsbctrlIrq rv32.Interrupt = 14

	IrqPio0Irq0 rv32.Interrupt = 15

	IrqPio0Irq1 rv32.Interrupt = 16

	IrqPio1Irq0 rv32.Interrupt = 17

	IrqPio1Irq1 rv32.Interrupt = 18

	IrqPio2Irq0 rv32.Interrupt = 19

	IrqPio2Irq1 rv32.Interrupt = 20

	IrqIoIrqBank0 rv32.Interrupt = 21

	IrqIoIrqBank0Ns rv32.Interrupt = 22

	IrqIoIrqQspi rv32.Interrupt = 23

	IrqIoIrqQspiNs rv32.Interrupt = 24

	IrqSioIrqFifo rv32.Interrupt = 25

	IrqSioIrqBell rv32.Interrupt = 26

	IrqSioIrqFifoNs rv32.Interrupt = 27

	IrqSioIrqBellNs rv32.Interrupt = 28

	IrqSioIrqMtimecmp rv32.Interrupt = 29

	IrqClocksIrq rv32.Interrupt = 30

	IrqSpi0Irq rv32.Interrupt = 31

	IrqSpi1Irq rv32.Interrupt = 32

	IrqUart0Irq rv32.Interrupt = 33

	IrqUart1Irq rv32.Interrupt = 34

	IrqAdcIrqFifo rv32.Interrupt = 35

	IrqI2c0Irq rv32.Interrupt = 36

	IrqI2c1Irq rv32.Interrupt = 37

	IrqOtpIrq rv32.Interrupt = 38

	IrqTrngIrq rv32.Interrupt = 39

	IrqProc0IrqCti rv32.Interrupt = 40

	IrqProc1IrqCti rv32.Interrupt = 41

	IrqPllSysIrq rv32.Interrupt = 42

	IrqPllUsbIrq rv32.Interrupt = 43

	IrqPowmanIrqPow rv32.Interrupt = 44

	IrqPowmanIrqTimer rv32.Interrupt = 45

	IrqSpareIrq0 rv32.Interrupt = 46

	IrqSpareIrq1 rv32.Interrupt = 47

	IrqSpareIrq2 rv32.Interrupt = 48

	IrqSpareIrq3 rv32.Interrupt = 49

	IrqSpareIrq4 rv32.Interrupt = 50

	IrqSpareIrq5 rv32.Interrupt = 51
)
