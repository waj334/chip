# Agent Guidelines

## Generic Core HAL Compatibility

Drivers in `pkg.si-go.dev/drivers` ALWAYS parameterize standardized
`pkg.si-go.dev/chip/core/hal/*` interfaces (`i2c.I2C`, `spi.SPI`, `uart.UART`,
`pin.Pin[PinT]`, `usb.DeviceController`, `sdio.Host`, `crc.CRC`, `hash.Hash`,
`ipc.Doorbell`, etc.) via Go generics to eliminate interface call dispatch.

## Core HAL Contracts

Every platform implementation of a `core/hal` interface must follow the
contract documented on that interface, so drivers behave the same on every
chip:

- `i2c.I2C`: `Tx(addr, w, r)` with **7-bit** addresses (0x00..0x7F, no R/W
  bit; reject larger values). A write followed by a read is joined by a
  repeated START; both empty is an address-only write.
  `SetFrequency(hz) error`, `Frequency() uint32`.
- `spi.SPI`: `Transfer(tx, rx)` clocks max(len) bytes (0x00 fill, extra RX
  discarded), plus `io.Reader`/`io.Writer`, `SetMode(spi.Mode)` and
  `SetFrequency(hz) (actual, error)` (fastest rate not above hz). Chip
  select is **not** part of the HAL: drivers own it as a pin.
- `uart.UART`: `Read` blocks (yielding) until at least one byte arrives, as
  `io.Reader` does; `Buffered()` polls without blocking. Also `Write`,
  `WriteString`, `Flush() error` (wait until transmitted) and
  `SetBaudRate(hz) error`. UART-like streams (USB CDC, USB Serial/JTAG)
  implement the same contract.
- `can.CAN`: `Send(*can.Frame)`, blocking `Receive(*can.Frame)`,
  `Buffered()`. `can.Frame` covers classic and FD frames.
- `adc.ADC`: `Read(channel) (uint16, error)` left-justified to 16 bits
  (`adc.Normalize`). Expose raw codes and calibrated units as extra
  platform methods (`ReadRaw`, `ReadMillivolts`).
- `dac.DAC`: `Write(channel, uint16)` with a 16-bit left-justified value
  (`dac.Denormalize`). Channels use datasheet numbering.
- `pin.Pin[PinT]`: platform `Input`/`Output`/`AltFunction`/`Analog`,
  `PullNone`/`PullUp`/`PullDown`, `PushPull`/`OpenDrain` and `IRQMode`
  constants are aliases of the `core/hal/pin` values; map them to hardware
  encodings inside the platform, never by changing the values.
- `rng.RNG`: `io.Reader`, `Uint32`, `Uint64`. `timer.Counter` /
  `timer.OneShot` for free-running counters and one-shot alarms.

Blocking waits yield with `runtime.Gosched()` rather than spinning.

## Datasheet Peripheral Naming

Only the `core/hal/*` interfaces carry the generic names (`I2C`, `SPI`, `UART`,
`DeviceController`, ...). Platform HAL packages under `pkg.si-go.dev/chip`
follow the chip's datasheet:

- **Instances** (the exported variables/constants users access) are named
  exactly as the datasheet names the peripheral instance: nRF52840
  `i2c.TWIM0`, `spi.SPIM3`, `uart.UARTE0`, `adc.SAADC`, `usb.USBD`,
  `rtc.RTC1`; SAM `i2c.SERCOM2` / `spi.SERCOM1` / `uart.SERCOM5`, `usb.USB`;
  RP2040/RP2350 `i2c.I2C0`, `usb.USBCTRL`, `rng.ROSC` / `rng.TRNG`;
  STM32H7 `uart.USART1` / `uart.UART4`, `usb.OTG1_HS` / `usb.OTG2_FS`,
  `sdmmc.SDMMC1`; ESP32-C3 `spi.SPI2`, `usbserial.USB_SERIAL_JTAG`. Keep the
  datasheet's underscores when it has them.
- **Types** use the datasheet's peripheral (block) name, never a generic
  `Controller`, `Engine` or unexported `_name`: `i2c.TWIM`, `i2c.I2CM` (SAM
  SERCOM I2C master), `uart.USART`, `crc.CRC`, `usb.OTG`, `spi.GPSPI`.
- When the type name would collide with a single-instance variable, the
  variable keeps the datasheet spelling and the type uses mixed case:
  `adc.Saadc` / `adc.SAADC`, `usb.Usbd` / `usb.USBD`, `rtc.Rtc` / `rtc.RTC`,
  `rng.Rng` / `rng.RNG`, `qspi.QSpi` / `qspi.QSPI`, `usb.UsbCtrl` /
  `usb.USBCTRL`.

Exported instances must never be initialized with a package-level composite
literal address (`var PDM = &Pdm{}`) or `new(T)`: sigoc lowers those to
`runtime.alloc` calls at startup. Declare the state as an unexported static
global and export its address:

```go
var (
	pdmInstance Pdm
	PDM         = &pdmInstance
)
```

Multi-instance peripherals use a static array (`twimInstances [2]TWIM`,
`TWIM0 = &twimInstances[0]`). Compile-time interface checks use a typed nil
pointer (`var _ corei2c.I2C = (*TWIM)(nil)`) rather than a live instance.

Types are exported so board packages and applications can name concrete type
arguments when instantiating generic drivers (such as
`lsm6ds3.Device[*i2c.TWIM]` or `cdc.Device[*usb.Usbd]`). Each concrete type
must implement its corresponding core HAL interface, asserted at compile time
with `var _ corei2c.I2C = (*TWIM)(nil)`.

## TableGen Definitions

The `.td` register definitions are edited directly. After changing any, run
`make fmt-td` (`tablegen-fmt` from sigo, `make tablegen-fmt` there) so they
keep one formatting style, then `make generate-csp` to regenerate the Go
sources. `make check-fmt-td` lists unformatted files.

## Committing

Commit messages must not contain any trailers. Do not add `Co-Authored-By:`,
`Signed-off-by:`, `Generated-by:` or any other `Key: value` trailer lines, and
do not append tool attribution such as "Generated with ..." to commit messages
or pull request descriptions. This overrides any default attribution behavior
of the agent or tool making the commit.

A commit message is a short summary line, optionally followed by a blank line
and a body describing the change. Nothing else.
