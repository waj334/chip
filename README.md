# SiGo Chip & Platform Support (`pkg.si-go.dev/chip`)

Architecture runtimes, peripheral register definitions, startup/linker scripts, and Hardware Abstraction Layers (HALs) for [SiGo](https://github.com/waj334/sigo). Run `sigoc targets` for the complete per-part list.

## Architecture Runtimes & Portable HAL

| Package | Description |
| --- | --- |
| [`core/hal`](core/hal) | Portable HAL interfaces shared across ARM, RISC-V, and Xtensa (`pin`, `uart`, `spi`, `i2c`, `adc`, `dac`, `pwm`, `timer`, `rtc`, `rng`, `crc`, `hash`, `can`, `sdio`, `usb`, `ipc`) |
| [`core/ringbuffer`](core/ringbuffer) | Lock-free / interrupt-safe generic ring buffer for UART, USB, and driver FIFOs |
| [`arm/cortexm`](arm/cortexm) | Bare-metal ARMv6-M, ARMv7-M/EM, and ARMv8-M runtime (vector tables, PendSV context switching, SysTick, MPU/SCB/NVIC, I-Cache/D-Cache maintenance, FPU, multicore hooks) |
| [`riscv/rv32`](riscv/rv32) | Bare-metal 32-bit RISC-V (`rv32imc`, `rv32imac`, Hazard3) runtime (trap vector & dedicated trap stack, machine-timer/software-interrupt context switching, SMP & AMP hooks, semihosting) |
| [`xtensa/lx`](xtensa/lx) | Bare-metal Xtensa LX runtime for ESP32-S2 and ESP32-S3 LX7 cores (exception vectors, register windows, interrupt context switching, single-core and dual-core SMP, semihosting) |

## Supported Microcontrollers

### Espressif

| Series | `--cpu` Targets | Core / ISA | Flash / SRAM | Platform Package | HAL Packages |
| --- | --- | --- | --- | --- | --- |
| **ESP32-C3** | `esp32c3` | 160 MHz RISC-V (`rv32imc_zicsr_zifencei`) | Up to 8 MB XIP Flash, 400 KB SRAM | [`riscv/platform/espressif/esp32c3`](riscv/platform/espressif/esp32c3) | `adc`, `dma` (GDMA), `i2c`, `pin` (IO MUX & GPIO matrix), `pwm` (LEDC), `rmt`, `rng`, `spi`, `timer`, `uart`, `usbserial`, `watchdog` |
| **ESP32-S2** | `esp32s2` | Xtensa LX7, single-core, no FPU | External flash/PSRAM, 320 KB SRAM | [`xtensa/platform/espressif/esp32s2`](xtensa/platform/espressif/esp32s2) | `adc`, `dma` (copy DMA), `i2c`, `pin` (IO MUX & GPIO matrix), `pwm` (LEDC), `rmt`, `rng`, `spi`, `timer`, `uart`, `usb` (DWC2 OTG device), `watchdog` |
| **ESP32-S3** | `esp32s3` | Dual-core Xtensa LX7, single-core & SMP | External flash/PSRAM, 512 KB SRAM | [`xtensa/platform/espressif/esp32s3`](xtensa/platform/espressif/esp32s3) | `adc`, `dma` (GDMA), `i2c`, `pin` (IO MUX & GPIO matrix), `pwm` (LEDC), `rmt`, `rng`, `spi`, `timer`, `uart`, `usbserial`, `watchdog` |

### Microchip (Atmel SAM)

| Series | `--cpu` Targets | Core / ISA | Flash / SRAM | Platform Package | HAL Packages |
| --- | --- | --- | --- | --- | --- |
| **SAM D21** | 34 parts (`atsamd21e15a`–`atsamd21j18a`, incl. `g18a`, `e18a`) | ARM Cortex-M0+ (`armv6m`) | 32–256 KB Flash, 4–32 KB SRAM | [`arm/cortexm/platform/microchip/atsamd21`](arm/cortexm/platform/microchip/atsamd21) | `i2c` (SERCOM), `pin`, `spi` (SERCOM), `uart` (SERCOM), `usb` |
| **SAM D51 / E51 / E53 / E54** | 25 parts (`atsamd51g18a`–`p20a`, `atsame51*`, `atsame53*`, `atsame54*`) | ARM Cortex-M4F (`armv7em`, `fpv4-sp-d16`) | 256 KB–1 MB Flash, 128–256 KB SRAM | [`arm/cortexm/platform/microchip/atsamx5x`](arm/cortexm/platform/microchip/atsamx5x) | `can`, `i2c` (SERCOM), `pin`, `rtc`, `spi` (SERCOM), `uart` (SERCOM) |

### Nordic Semiconductor

| Series | `--cpu` Targets | Core / ISA | Flash / SRAM | Platform Package | HAL Packages |
| --- | --- | --- | --- | --- | --- |
| **nRF52840** | `nrf52840` | 64 MHz ARM Cortex-M4F (`armv7em`, `fpv4-sp-d16`) | 1 MB Flash (+ XIP QSPI), 256 KB SRAM | [`arm/cortexm/platform/nordic/nrf52840`](arm/cortexm/platform/nordic/nrf52840) | `adc` (SAADC), `crypto` (ECB/CMAC/CCM/AAR), `i2c` (TWIM), `nfct` (13.56 MHz NFC-A), `pdm` (digital mic), `pin` (GPIO + GPIOTE), `ppi`, `pwm`, `qspi`, `radio` (2.4 GHz multi-protocol), `rng` (TRNG), `rtc`, `spi` (32 MHz SPIM), `temp`, `timer`, `uart` (UARTE), `usb` (USBD), `watchdog` |

### NXP Semiconductors

| Series | `--cpu` Targets | Core / ISA | Flash / SRAM | Platform Package | HAL Packages |
| --- | --- | --- | --- | --- | --- |
| **i.MX RT1062** | `imxrt1062` | 600 MHz ARM Cortex-M7 (`armv7em`, `fpv5-d16`) | External FlexSPI1 XIP QSPI Flash, 512 KB FlexRAM (128 KB ITCM + 384 KB DTCM) + 512 KB OCRAM2 + optional FlexSPI2 QSPI PSRAM (`-tags psram`) | [`arm/cortexm/platform/nxp/imxrt1062`](arm/cortexm/platform/nxp/imxrt1062) | `adc`, `i2c` (LPI2C), `pin` (IOMUXC + fast GPIO6–9), `pwm` (FlexPWM), `rng` (TRNG), `spi` (LPSPI), `timer` (GPT + PIT), `uart` (LPUART), `usb` (ChipIdea High-Speed 480 Mbit/s OTG device) |

### Raspberry Pi

| Series | `--cpu` Targets | Core / ISA | Flash / SRAM | Platform Package | HAL Packages |
| --- | --- | --- | --- | --- | --- |
| **RP2040** | `rp2040` | Dual-core ARM Cortex-M0+ (`armv6m`, single-core & SMP) | 2 MB QSPI XIP, 264 KB SRAM | [`arm/cortexm/platform/raspberrypi/rp2040`](arm/cortexm/platform/raspberrypi/rp2040) | `adc`, `dma`, `i2c`, `pin`, `pio` (incl. `pio/halfduplex`), `pwm`, `rng`, `rtc`, `spi`, `timer`, `uart`, `usb`, `watchdog` |
| **RP2350** | `rp2350` (ARM), `rp2350-riscv` (Hazard3) | Dual-core ARM Cortex-M33 (`armv8m.main` + `fpv5-sp-d16`) **and** dual-core Hazard3 RISC-V (`rv32imac` + `Zba`/`Zbb`/`Zbs`/`Zbkb` + `Zca`/`Zcb`/`Zcmp`); supports single-core, dual-core SMP, and mixed ARM + RISC-V AMP | 4 MB QSPI XIP, 520 KB SRAM | [`platform/raspberrypi/rp2350`](platform/raspberrypi/rp2350) | `adc`, `dma`, `hash` (SHA-256), `i2c`, `pin`, `pio` (incl. `pio/halfduplex`), `pwm`, `rng` (TRNG), `rtc` (AON), `spi`, `timer`, `uart`, `usb`, `watchdog` |

### STMicroelectronics

| Series | `--cpu` Targets | Core / ISA | Flash / SRAM | Platform Package | HAL Packages |
| --- | --- | --- | --- | --- | --- |
| **STM32H747 / STM32H757** | 42 targets (`stm32h747{ag,ai,bg,bi,ig,ii,xg,xi,zi}` & `stm32h757{ai,bi,ii,xi,zi}`, plus `-cm7` and `-cm4` AMP targets) | Dual-core ARM Cortex-M7 (`fpv5-d16`) + Cortex-M4 (`fpv4-sp-d16`) | 1–2 MB Flash, ~1 MB SRAM + external QSPI & SDRAM | [`arm/cortexm/platform/st/stm32h7x7`](arm/cortexm/platform/st/stm32h7x7) | `adc`, `crc`, `dac`, `dma2d`, `dsihost` (MIPI-DSI), `hash`, `i2c`, `ltdc`, `pin`, `pwm`, `qspi`, `rng`, `rtc`, `sdio`, `sdram`, `timer`, `uart`, `usb`, plus HSEM `ipc` doorbell |

## QEMU Virtual Platforms

Used by `sigoc test`, `sigoc flash`, and CI language-parity suites without physical hardware:

| Target (`--cpu`) | Machine | Core / ISA | Memory | Platform Package |
| --- | --- | --- | --- | --- |
| `mps2an500` | ARM MPS2+ AN500 | Cortex-M7 (`fpv5-d16`) | 4 MB Flash, 20 MB RAM | [`arm/cortexm/platform/qemu/mps2an500`](arm/cortexm/platform/qemu/mps2an500) |
| `mps2an521`, `mps2an521-cpu0`, `mps2an521-cpu1` | ARM MPS2+ AN521 | Dual Cortex-M33 (`fpv5-sp-d16`, SMP & AMP) | 4 MB Flash, 19 MB RAM | [`arm/cortexm/platform/qemu/mps2an521`](arm/cortexm/platform/qemu/mps2an521) |
| `rv32virt` | QEMU RISC-V `virt` (`-bios none`) | 32-bit RISC-V (`rv32imac`, CLINT + PLIC + semihosting) | 120 MB RAM | [`riscv/platform/qemu/rv32virt`](riscv/platform/qemu/rv32virt) |
| `esp32s3sim` | Espressif QEMU `sim` | Dual Xtensa LX7, simcall semihosting | 128 MB RAM, 64 KB ROM | [`xtensa/platform/qemu/esp32s3sim`](xtensa/platform/qemu/esp32s3sim) |
| `esp32s2sim` | Espressif QEMU `sim` (`-cpu esp32s3`) | ESP32-S2 code (Xtensa LX7, soft-float, no S32C1I) on an S3 core, simcall semihosting | 128 MB RAM, 64 KB ROM | [`xtensa/platform/qemu/esp32s2sim`](xtensa/platform/qemu/esp32s2sim) |
| `esp32s3qemu` | Espressif QEMU `esp32s3` | Whole-chip ESP32-S3, dual-core SMP | Flash boot, internal SRAM, 16 MB emulated PSRAM heap | [`xtensa/platform/espressif/esp32s3`](xtensa/platform/espressif/esp32s3) |
