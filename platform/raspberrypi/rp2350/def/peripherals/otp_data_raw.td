#ifndef _PERIPHERALS_OTP_DATA_RAW_TD
#define _PERIPHERALS_OTP_DATA_RAW_TD

include "base.td"

def OTP_DATA_RAWPeripheral : PeripheralType<"OTP_DATA_RAW", "Predefined OTP data layout for RP2350"> {
  let accessWidth = 32;
  let registers = [
    Register<"CHIPID0", 0x0, 32, [
      Field<"CHIPID0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of public device ID. (ECC) The CHIPID0..3 rows contain a 64-bit random identifier for this chip, which can be read from the USB bootloader PICOBOOT interface or from the get_sys_info ROM API. The number of random bits makes the occurrence of twins exceedingly unlikely: for example, a fleet of a hundred million devices has a 99.97% probability of no twinned IDs. This is estimated to be lower than the occurrence of process errors in the assignment of sequential random IDs, and for practical purposes CHIPID may be treated as unique.">,
    Register<"CHIPID1", 0x4, 32, [
      Field<"CHIPID1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of public device ID (ECC)">,
    Register<"CHIPID2", 0x8, 32, [
      Field<"CHIPID2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of public device ID (ECC)">,
    Register<"CHIPID3", 0xc, 32, [
      Field<"CHIPID3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of public device ID (ECC)">,
    Register<"RANDID0", 0x10, 32, [
      Field<"RANDID0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of private per-device random number (ECC) The RANDID0..7 rows form a 128-bit random number generated during device test. This ID is not exposed through the USB PICOBOOT GET_INFO command or the ROM `get_sys_info()` API. However note that the USB PICOBOOT OTP access point can read the entirety of page 0, so this value is not meaningfully private unless the USB PICOBOOT interface is disabled via the DISABLE_BOOTSEL_USB_PICOBOOT_IFC flag in BOOT_FLAGS0.">,
    Register<"RANDID1", 0x14, 32, [
      Field<"RANDID1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of private per-device random number (ECC)">,
    Register<"RANDID2", 0x18, 32, [
      Field<"RANDID2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of private per-device random number (ECC)">,
    Register<"RANDID3", 0x1c, 32, [
      Field<"RANDID3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of private per-device random number (ECC)">,
    Register<"RANDID4", 0x20, 32, [
      Field<"RANDID4", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 79:64 of private per-device random number (ECC)">,
    Register<"RANDID5", 0x24, 32, [
      Field<"RANDID5", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 95:80 of private per-device random number (ECC)">,
    Register<"RANDID6", 0x28, 32, [
      Field<"RANDID6", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 111:96 of private per-device random number (ECC)">,
    Register<"RANDID7", 0x2c, 32, [
      Field<"RANDID7", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 127:112 of private per-device random number (ECC)">,
    Register<"ROSC_CALIB", 0x40, 32, [
      Field<"ROSC_CALIB", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Ring oscillator frequency in kHz, measured during manufacturing (ECC) This is measured at 1.1 V, at room temperature, with the ROSC configuration registers in their reset state.">,
    Register<"LPOSC_CALIB", 0x44, 32, [
      Field<"LPOSC_CALIB", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Low-power oscillator frequency in Hz, measured during manufacturing (ECC) This is measured at 1.1V, at room temperature, with the LPOSC trim register in its reset state.">,
    Register<"NUM_GPIOS", 0x60, 32, [
      Field<"NUM_GPIOS", 0, 8, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "The number of main user GPIOs (bank 0). Should read 48 in the QFN80 package, and 30 in the QFN60 package. (ECC)">,
    Register<"INFO_CRC0", 0xd8, 32, [
      Field<"INFO_CRC0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Lower 16 bits of CRC32 of OTP addresses 0x00 through 0x6b (polynomial 0x4c11db7, input reflected, output reflected, seed all-ones, final XOR all-ones) (ECC)">,
    Register<"INFO_CRC1", 0xdc, 32, [
      Field<"INFO_CRC1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Upper 16 bits of CRC32 of OTP addresses 0x00 through 0x6b (ECC)">,
    Register<"CRIT0", 0xe0, 32, [
      Field<"ARM_DISABLE", 0, 1, Read, "Permanently disable ARM processors (Cortex-M33)">,
      Field<"RISCV_DISABLE", 1, 1, Read, "Permanently disable RISC-V processors (Hazard3)">,
    ], "Page 0 critical boot flags (RBIT-8)">,
    Register<"CRIT0_R1", 0xe4, 32, [
      Field<"CRIT0_R1", 0, 24, Read>,
    ], "Redundant copy of CRIT0">,
    Register<"CRIT0_R2", 0xe8, 32, [
      Field<"CRIT0_R2", 0, 24, Read>,
    ], "Redundant copy of CRIT0">,
    Register<"CRIT0_R3", 0xec, 32, [
      Field<"CRIT0_R3", 0, 24, Read>,
    ], "Redundant copy of CRIT0">,
    Register<"CRIT0_R4", 0xf0, 32, [
      Field<"CRIT0_R4", 0, 24, Read>,
    ], "Redundant copy of CRIT0">,
    Register<"CRIT0_R5", 0xf4, 32, [
      Field<"CRIT0_R5", 0, 24, Read>,
    ], "Redundant copy of CRIT0">,
    Register<"CRIT0_R6", 0xf8, 32, [
      Field<"CRIT0_R6", 0, 24, Read>,
    ], "Redundant copy of CRIT0">,
    Register<"CRIT0_R7", 0xfc, 32, [
      Field<"CRIT0_R7", 0, 24, Read>,
    ], "Redundant copy of CRIT0">,
    Register<"CRIT1", 0x100, 32, [
      Field<"SECURE_BOOT_ENABLE", 0, 1, Read, "Enable boot signature enforcement, and permanently disable the RISC-V cores.">,
      Field<"SECURE_DEBUG_DISABLE", 1, 1, Read, "Disable Secure debug access">,
      Field<"DEBUG_DISABLE", 2, 1, Read, "Disable all debug access">,
      Field<"BOOT_ARCH", 3, 1, Read, "Set the default boot architecture, 0=ARM 1=RISC-V. Ignored if ARM_DISABLE, RISCV_DISABLE or SECURE_BOOT_ENABLE is set.">,
      Field<"GLITCH_DETECTOR_ENABLE", 4, 1, Read, "Arm the glitch detectors to reset the system if an abnormal clock/power event is observed.">,
      Field<"GLITCH_DETECTOR_SENS", 5, 2, Read, "Increase the sensitivity of the glitch detectors from their default.">,
    ], "Page 1 critical boot flags (RBIT-8)">,
    Register<"CRIT1_R1", 0x104, 32, [
      Field<"CRIT1_R1", 0, 24, Read>,
    ], "Redundant copy of CRIT1">,
    Register<"CRIT1_R2", 0x108, 32, [
      Field<"CRIT1_R2", 0, 24, Read>,
    ], "Redundant copy of CRIT1">,
    Register<"CRIT1_R3", 0x10c, 32, [
      Field<"CRIT1_R3", 0, 24, Read>,
    ], "Redundant copy of CRIT1">,
    Register<"CRIT1_R4", 0x110, 32, [
      Field<"CRIT1_R4", 0, 24, Read>,
    ], "Redundant copy of CRIT1">,
    Register<"CRIT1_R5", 0x114, 32, [
      Field<"CRIT1_R5", 0, 24, Read>,
    ], "Redundant copy of CRIT1">,
    Register<"CRIT1_R6", 0x118, 32, [
      Field<"CRIT1_R6", 0, 24, Read>,
    ], "Redundant copy of CRIT1">,
    Register<"CRIT1_R7", 0x11c, 32, [
      Field<"CRIT1_R7", 0, 24, Read>,
    ], "Redundant copy of CRIT1">,
    Register<"BOOT_FLAGS0", 0x120, 32, [
      Field<"ENABLE_BOOTSEL_LED", 1, 1, Read, "Enable bootloader activity LED. If set, bootsel_led_cfg is assumed to be valid">,
      Field<"ENABLE_BOOTSEL_NON_DEFAULT_PLL_XOSC_CFG", 2, 1, Read, "Enable loading of the non-default XOSC and PLL configuration before entering BOOTSEL mode. Ensure that BOOTSEL_XOSC_CFG and BOOTSEL_PLL_CFG are correctly programmed before setting this bit. If this bit is set, user software may use the contents of BOOTSEL_PLL_CFG to calculated the expected XOSC frequency based on the fixed USB boot frequency of 48 MHz.">,
      Field<"FLASH_IO_VOLTAGE_1V8", 3, 1, Read, "If 1, configure the QSPI pads for 1.8 V operation when accessing flash for the first time from the bootrom, using the VOLTAGE_SELECT register for the QSPI pads bank. This slightly improves the input timing of the pads at low voltages, but does not affect their output characteristics. If 0, leave VOLTAGE_SELECT in its reset state (suitable for operation at and above 2.5 V)">,
      Field<"FAST_SIGCHECK_ROSC_DIV", 4, 1, Read, "Enable quartering of ROSC divisor during signature check, to reduce secure boot time">,
      Field<"FLASH_DEVINFO_ENABLE", 5, 1, Read, "Mark FLASH_DEVINFO as containing valid, ECC'd data which describes external flash devices.">,
      Field<"OVERRIDE_FLASH_PARTITION_SLOT_SIZE", 6, 1, Read, "Override the limit for default flash metadata scanning. The value is specified in FLASH_PARTITION_SLOT_SIZE. Make sure FLASH_PARTITION_SLOT_SIZE is valid before setting this bit">,
      Field<"SINGLE_FLASH_BINARY", 7, 1, Read, "Restrict flash boot path to use of a single binary at the start of flash">,
      Field<"DISABLE_AUTO_SWITCH_ARCH", 8, 1, Read, "Disable auto-switch of CPU architecture on boot when the (only) binary to be booted is for the other Arm/RISC-V architecture and both architectures are enabled">,
      Field<"SECURE_PARTITION_TABLE", 9, 1, Read, "Require a partition table to be signed">,
      Field<"HASHED_PARTITION_TABLE", 10, 1, Read, "Require a partition table to be hashed (if not signed)">,
      Field<"ROLLBACK_REQUIRED", 11, 1, Read, "Require binaries to have a rollback version. Set automatically the first time a binary with a rollback version is booted.">,
      Field<"DISABLE_FLASH_BOOT", 12, 1, Read>,
      Field<"DISABLE_OTP_BOOT", 13, 1, Read, "Takes precedence over ENABLE_OTP_BOOT.">,
      Field<"ENABLE_OTP_BOOT", 14, 1, Read, "Enable OTP boot. A number of OTP rows specified by OTPBOOT_LEN will be loaded, starting from OTPBOOT_SRC, into the SRAM location specified by OTPBOOT_DST1 and OTPBOOT_DST0. The loaded program image is stored with ECC, 16 bits per row, and must contain a valid IMAGE_DEF. Do not set this bit without first programming an image into OTP and configuring OTPBOOT_LEN, OTPBOOT_SRC, OTPBOOT_DST0 and OTPBOOT_DST1. Note that OTPBOOT_LEN and OTPBOOT_SRC must be even numbers of OTP rows. Equivalently, the image must be a multiple of 32 bits in size, and must start at a 32-bit-aligned address in the ECC read data address window.">,
      Field<"DISABLE_POWER_SCRATCH", 15, 1, Read>,
      Field<"DISABLE_WATCHDOG_SCRATCH", 16, 1, Read>,
      Field<"DISABLE_BOOTSEL_USB_MSD_IFC", 17, 1, Read>,
      Field<"DISABLE_BOOTSEL_USB_PICOBOOT_IFC", 18, 1, Read>,
      Field<"DISABLE_BOOTSEL_UART_BOOT", 19, 1, Read>,
      Field<"DISABLE_XIP_ACCESS_ON_SRAM_ENTRY", 20, 1, Read, "Disable all access to XIP after entering an SRAM binary. Note that this will cause bootrom APIs that access XIP to fail, including APIs that interact with the partition table.">,
      Field<"DISABLE_SRAM_WINDOW_BOOT", 21, 1, Read>,
    ], "Disable/Enable boot paths/features in the RP2350 mask ROM. Disables always supersede enables. Enables are provided where there are other configurations in OTP that must be valid. (RBIT-3)">,
    Register<"BOOT_FLAGS0_R1", 0x124, 32, [
      Field<"BOOT_FLAGS0_R1", 0, 24, Read>,
    ], "Redundant copy of BOOT_FLAGS0">,
    Register<"BOOT_FLAGS0_R2", 0x128, 32, [
      Field<"BOOT_FLAGS0_R2", 0, 24, Read>,
    ], "Redundant copy of BOOT_FLAGS0">,
    Register<"BOOT_FLAGS1", 0x12c, 32, [
      Field<"KEY_VALID", 0, 4, Read, "Mark each of the possible boot keys as valid. The bootrom will check signatures against all valid boot keys, and ignore invalid boot keys. Each bit in this field corresponds to one of the four 256-bit boot key hashes that may be stored in page 2 of the OTP. A KEY_VALID bit is ignored if the corresponding KEY_INVALID bit is set. Boot keys are considered valid only when KEY_VALID is set and KEY_INVALID is clear. Do not mark a boot key as KEY_VALID if it does not contain a valid SHA-256 hash of your secp256k1 public key. Verify keys after programming, before setting the KEY_VALID bits -- a boot key with uncorrectable ECC faults will render your device unbootable if secure boot is enabled. Do not enable secure boot without first installing a valid key. This will render your device unbootable.">,
      Field<"KEY_INVALID", 8, 4, Read, "Mark a boot key as invalid, or prevent it from ever becoming valid. The bootrom will ignore any boot key marked as invalid during secure boot signature checks. Each bit in this field corresponds to one of the four 256-bit boot key hashes that may be stored in page 2 of the OTP. When provisioning boot keys, it's recommended to mark any boot key slots you don't intend to use as KEY_INVALID, so that spurious keys can not be installed at a later time.">,
      Field<"DOUBLE_TAP_DELAY", 16, 3, Read, "Adjust how long to wait for a second reset when double tap BOOTSEL mode is enabled via DOUBLE_TAP. The minimum is 50 milliseconds, and each unit of this field adds an additional 50 milliseconds. For example, settings this field to its maximum value of 7 will cause the chip to wait for 400 milliseconds at boot to check for a second reset which requests entry to BOOTSEL mode. 200 milliseconds (DOUBLE_TAP_DELAY=3) is a good intermediate value.">,
      Field<"DOUBLE_TAP", 19, 1, Read, "Enable entering BOOTSEL mode via double-tap of the RUN/RSTn pin. Adds a significant delay to boot time, as configured by DOUBLE_TAP_DELAY. This functions by waiting at startup (i.e. following a reset) to see if a second reset is applied soon afterward. The second reset is detected by the bootrom with help of the POWMAN_CHIP_RESET_DOUBLE_TAP flag, which is not reset by the external reset pin, and the bootrom enters BOOTSEL mode (NSBOOT) to await further instruction over USB or UART.">,
    ], "Disable/Enable boot paths/features in the RP2350 mask ROM. Disables always supersede enables. Enables are provided where there are other configurations in OTP that must be valid. (RBIT-3)">,
    Register<"BOOT_FLAGS1_R1", 0x130, 32, [
      Field<"BOOT_FLAGS1_R1", 0, 24, Read>,
    ], "Redundant copy of BOOT_FLAGS1">,
    Register<"BOOT_FLAGS1_R2", 0x134, 32, [
      Field<"BOOT_FLAGS1_R2", 0, 24, Read>,
    ], "Redundant copy of BOOT_FLAGS1">,
    Register<"DEFAULT_BOOT_VERSION0", 0x138, 32, [
      Field<"DEFAULT_BOOT_VERSION0", 0, 24, Read>,
    ], "Default boot version thermometer counter, bits 23:0 (RBIT-3)">,
    Register<"DEFAULT_BOOT_VERSION0_R1", 0x13c, 32, [
      Field<"DEFAULT_BOOT_VERSION0_R1", 0, 24, Read>,
    ], "Redundant copy of DEFAULT_BOOT_VERSION0">,
    Register<"DEFAULT_BOOT_VERSION0_R2", 0x140, 32, [
      Field<"DEFAULT_BOOT_VERSION0_R2", 0, 24, Read>,
    ], "Redundant copy of DEFAULT_BOOT_VERSION0">,
    Register<"DEFAULT_BOOT_VERSION1", 0x144, 32, [
      Field<"DEFAULT_BOOT_VERSION1", 0, 24, Read>,
    ], "Default boot version thermometer counter, bits 47:24 (RBIT-3)">,
    Register<"DEFAULT_BOOT_VERSION1_R1", 0x148, 32, [
      Field<"DEFAULT_BOOT_VERSION1_R1", 0, 24, Read>,
    ], "Redundant copy of DEFAULT_BOOT_VERSION1">,
    Register<"DEFAULT_BOOT_VERSION1_R2", 0x14c, 32, [
      Field<"DEFAULT_BOOT_VERSION1_R2", 0, 24, Read>,
    ], "Redundant copy of DEFAULT_BOOT_VERSION1">,
    Register<"FLASH_DEVINFO", 0x150, 32, [
      Field<"CS1_GPIO", 0, 6, Read, "Indicate a GPIO number to be used for the secondary flash chip select (CS1), which selects the external QSPI device mapped at system addresses 0x11000000 through 0x11ffffff. There is no such configuration for CS0, as the primary chip select has a dedicated pin. On RP2350 the permissible GPIO numbers are 0, 8, 19 and 47. Ignored if CS1_size is zero. If CS1_SIZE is nonzero, the bootrom will automatically configure this GPIO as a second chip select upon entering the flash boot path, or entering any other path that may use the QSPI flash interface, such as BOOTSEL mode (nsboot).">,
      Field<"D8H_ERASE_SUPPORTED", 7, 1, Read, "If true, all attached devices are assumed to support (or ignore, in the case of PSRAM) a block erase command with a command prefix of D8h, an erase size of 64 kiB, and a 24-bit address. Almost all 25-series flash devices support this command. If set, the bootrom will use the D8h erase command where it is able, to accelerate bulk erase operations. This makes flash programming faster. When BOOT_FLAGS0_FLASH_DEVINFO_ENABLE is not set, this field defaults to false.">,
      Field<"CS0_SIZE", 8, 4, Read, "The size of the flash/PSRAM device on chip select 0 (addressable at 0x10000000 through 0x10ffffff). A value of zero is decoded as a size of zero (no device). Nonzero values are decoded as 4kiB << CS0_SIZE. For example, four megabytes is encoded with a CS0_SIZE value of 10, and 16 megabytes is encoded with a CS0_SIZE value of 12. When BOOT_FLAGS0_FLASH_DEVINFO_ENABLE is not set, a default of 12 (16 MiB) is used.", [
        Enum<"NONE", 0>,
        Enum<"8K", 1>,
        Enum<"16K", 2>,
        Enum<"32K", 3>,
        Enum<"64k", 4>,
        Enum<"128K", 5>,
        Enum<"256K", 6>,
        Enum<"512K", 7>,
        Enum<"1M", 8>,
        Enum<"2M", 9>,
        Enum<"4M", 10>,
        Enum<"8M", 11>,
        Enum<"16M", 12>,
      ]>,
      Field<"CS1_SIZE", 12, 4, Read, "The size of the flash/PSRAM device on chip select 1 (addressable at 0x11000000 through 0x11ffffff). A value of zero is decoded as a size of zero (no device). Nonzero values are decoded as 4kiB << CS1_SIZE. For example, four megabytes is encoded with a CS1_SIZE value of 10, and 16 megabytes is encoded with a CS1_SIZE value of 12. When BOOT_FLAGS0_FLASH_DEVINFO_ENABLE is not set, a default of zero is used.", [
        Enum<"NONE", 0>,
        Enum<"8K", 1>,
        Enum<"16K", 2>,
        Enum<"32K", 3>,
        Enum<"64k", 4>,
        Enum<"128K", 5>,
        Enum<"256K", 6>,
        Enum<"512K", 7>,
        Enum<"1M", 8>,
        Enum<"2M", 9>,
        Enum<"4M", 10>,
        Enum<"8M", 11>,
        Enum<"16M", 12>,
      ]>,
      Field<"ECC", 16, 8, Read>,
    ], "Stores information about external flash device(s). (ECC) Assumed to be valid if BOOT_FLAGS0_FLASH_DEVINFO_ENABLE is set.">,
    Register<"FLASH_PARTITION_SLOT_SIZE", 0x154, 32, [
      Field<"FLASH_PARTITION_SLOT_SIZE", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Gap between partition table slot 0 and slot 1 at the start of flash (the default size is 4096 bytes) (ECC) Enabled by the OVERRIDE_FLASH_PARTITION_SLOT_SIZE bit in BOOT_FLAGS, the size is 4096 * (value + 1)">,
    Register<"BOOTSEL_LED_CFG", 0x158, 32, [
      Field<"PIN", 0, 6, Read, "GPIO index to use for bootloader activity LED.">,
      Field<"ACTIVELOW", 8, 1, Read, "LED is active-low. (Default: active-high.)">,
      Field<"ECC", 16, 8, Read>,
    ], "Pin configuration for LED status, used by USB bootloader. (ECC) Must be valid if BOOT_FLAGS0_ENABLE_BOOTSEL_LED is set.">,
    Register<"BOOTSEL_PLL_CFG", 0x15c, 32, [
      Field<"FBDIV", 0, 9, Read, "PLL feedback divisor, in the range 16..320 inclusive.">,
      Field<"POSTDIV1", 9, 3, Read, "PLL post-divide 1 divisor, in the range 1..7 inclusive.">,
      Field<"POSTDIV2", 12, 3, Read, "PLL post-divide 2 divisor, in the range 1..7 inclusive.">,
      Field<"REFDIV", 15, 1, Read, "PLL reference divisor, minus one. Programming a value of 0 means a reference divisor of 1. Programming a value of 1 means a reference divisor of 2 (for exceptionally fast XIN inputs)">,
      Field<"ECC", 16, 8, Read>,
    ], "Optional PLL configuration for BOOTSEL mode. (ECC) This should be configured to produce an exact 48 MHz based on the crystal oscillator frequency. User mode software may also use this value to calculate the expected crystal frequency based on an assumed 48 MHz PLL output. If no configuration is given, the crystal is assumed to be 12 MHz. The PLL frequency can be calculated as: PLL out = (XOSC frequency / (REFDIV+1)) x FBDIV / (POSTDIV1 x POSTDIV2) Conversely the crystal frequency can be calculated as: XOSC frequency = 48 MHz x (REFDIV+1) x (POSTDIV1 x POSTDIV2) / FBDIV (Note the +1 on REFDIV is because the value stored in this OTP location is the actual divisor value minus one.) Used if and only if ENABLE_BOOTSEL_NON_DEFAULT_PLL_XOSC_CFG is set in BOOT_FLAGS0. That bit should be set only after this row and BOOTSEL_XOSC_CFG are both correctly programmed.">,
    Register<"BOOTSEL_XOSC_CFG", 0x160, 32, [
      Field<"STARTUP", 0, 14, Read, "Value of the XOSC_STARTUP register">,
      Field<"RANGE", 14, 2, Read, "Value of the XOSC_CTRL_FREQ_RANGE register.", [
        Enum<"1_15MHZ", 0>,
        Enum<"10_30MHZ", 1>,
        Enum<"25_60MHZ", 2>,
        Enum<"40_100MHZ", 3>,
      ]>,
      Field<"ECC", 16, 8, Read>,
    ], "Non-default crystal oscillator configuration for the USB bootloader. (ECC) These values may also be used by user code configuring the crystal oscillator. Used if and only if ENABLE_BOOTSEL_NON_DEFAULT_PLL_XOSC_CFG is set in BOOT_FLAGS0. That bit should be set only after this row and BOOTSEL_PLL_CFG are both correctly programmed.">,
    Register<"USB_BOOT_FLAGS", 0x164, 32, [
      Field<"WL_USB_DEVICE_VID_VALUE_VALID", 0, 1, Read, "valid flag for USB_DEVICE_VID_VALUE entry of the USB_WHITE_LABEL struct (index 0)">,
      Field<"WL_USB_DEVICE_PID_VALUE_VALID", 1, 1, Read, "valid flag for USB_DEVICE_PID_VALUE entry of the USB_WHITE_LABEL struct (index 1)">,
      Field<"WL_USB_DEVICE_SERIAL_NUMBER_VALUE_VALID", 2, 1, Read, "valid flag for USB_DEVICE_BCD_DEVICEVALUE entry of the USB_WHITE_LABEL struct (index 2)">,
      Field<"WL_USB_DEVICE_LANG_ID_VALUE_VALID", 3, 1, Read, "valid flag for USB_DEVICE_LANG_ID_VALUE entry of the USB_WHITE_LABEL struct (index 3)">,
      Field<"WL_USB_DEVICE_MANUFACTURER_STRDEF_VALID", 4, 1, Read, "valid flag for USB_DEVICE_MANUFACTURER_STRDEF entry of the USB_WHITE_LABEL struct (index 4)">,
      Field<"WL_USB_DEVICE_PRODUCT_STRDEF_VALID", 5, 1, Read, "valid flag for USB_DEVICE_PRODUCT_STRDEF entry of the USB_WHITE_LABEL struct (index 5)">,
      Field<"WL_USB_DEVICE_SERIAL_NUMBER_STRDEF_VALID", 6, 1, Read, "valid flag for USB_DEVICE_SERIAL_NUMBER_STRDEF entry of the USB_WHITE_LABEL struct (index 6)">,
      Field<"WL_USB_CONFIG_ATTRIBUTES_MAX_POWER_VALUES_VALID", 7, 1, Read, "valid flag for USB_CONFIG_ATTRIBUTES_MAX_POWER_VALUES entry of the USB_WHITE_LABEL struct (index 7)">,
      Field<"WL_VOLUME_LABEL_STRDEF_VALID", 8, 1, Read, "valid flag for VOLUME_LABEL_STRDEF entry of the USB_WHITE_LABEL struct (index 8)">,
      Field<"WL_SCSI_INQUIRY_VENDOR_STRDEF_VALID", 9, 1, Read, "valid flag for SCSI_INQUIRY_VENDOR_STRDEF entry of the USB_WHITE_LABEL struct (index 9)">,
      Field<"WL_SCSI_INQUIRY_PRODUCT_STRDEF_VALID", 10, 1, Read, "valid flag for SCSI_INQUIRY_PRODUCT_STRDEF entry of the USB_WHITE_LABEL struct (index 10)">,
      Field<"WL_SCSI_INQUIRY_VERSION_STRDEF_VALID", 11, 1, Read, "valid flag for SCSI_INQUIRY_VERSION_STRDEF entry of the USB_WHITE_LABEL struct (index 11)">,
      Field<"WL_INDEX_HTM_REDIRECT_URL_STRDEF_VALID", 12, 1, Read, "valid flag for INDEX_HTM_REDIRECT_URL_STRDEF entry of the USB_WHITE_LABEL struct (index 12)">,
      Field<"WL_INDEX_HTM_REDIRECT_NAME_STRDEF_VALID", 13, 1, Read, "valid flag for INDEX_HTM_REDIRECT_NAME_STRDEF entry of the USB_WHITE_LABEL struct (index 13)">,
      Field<"WL_INFO_UF2_TXT_MODEL_STRDEF_VALID", 14, 1, Read, "valid flag for INFO_UF2_TXT_MODEL_STRDEF entry of the USB_WHITE_LABEL struct (index 14)">,
      Field<"WL_INFO_UF2_TXT_BOARD_ID_STRDEF_VALID", 15, 1, Read, "valid flag for the USB_WHITE_LABEL_ADDR field">,
      Field<"WHITE_LABEL_ADDR_VALID", 22, 1, Read, "valid flag for INFO_UF2_TXT_BOARD_ID_STRDEF entry of the USB_WHITE_LABEL struct (index 15)">,
      Field<"DP_DM_SWAP", 23, 1, Read, "Swap DM/DP during USB boot, to support board layouts with mirrored USB routing (deliberate or accidental).">,
    ], "USB boot specific feature flags (RBIT-3)">,
    Register<"USB_BOOT_FLAGS_R1", 0x168, 32, [
      Field<"USB_BOOT_FLAGS_R1", 0, 24, Read>,
    ], "Redundant copy of USB_BOOT_FLAGS">,
    Register<"USB_BOOT_FLAGS_R2", 0x16c, 32, [
      Field<"USB_BOOT_FLAGS_R2", 0, 24, Read>,
    ], "Redundant copy of USB_BOOT_FLAGS">,
    Register<"USB_WHITE_LABEL_ADDR", 0x170, 32, [
      Field<"USB_WHITE_LABEL_ADDR", 0, 16, Read, "", [
        Enum<"INDEX_USB_DEVICE_VID_VALUE", 0>,
        Enum<"INDEX_USB_DEVICE_PID_VALUE", 1>,
        Enum<"INDEX_USB_DEVICE_BCD_DEVICE_VALUE", 2>,
        Enum<"INDEX_USB_DEVICE_LANG_ID_VALUE", 3>,
        Enum<"INDEX_USB_DEVICE_MANUFACTURER_STRDEF", 4>,
        Enum<"INDEX_USB_DEVICE_PRODUCT_STRDEF", 5>,
        Enum<"INDEX_USB_DEVICE_SERIAL_NUMBER_STRDEF", 6>,
        Enum<"INDEX_USB_CONFIG_ATTRIBUTES_MAX_POWER_VALUES", 7>,
        Enum<"INDEX_VOLUME_LABEL_STRDEF", 8>,
        Enum<"INDEX_SCSI_INQUIRY_VENDOR_STRDEF", 9>,
        Enum<"INDEX_SCSI_INQUIRY_PRODUCT_STRDEF", 10>,
        Enum<"INDEX_SCSI_INQUIRY_VERSION_STRDEF", 11>,
        Enum<"INDEX_INDEX_HTM_REDIRECT_URL_STRDEF", 12>,
        Enum<"INDEX_INDEX_HTM_REDIRECT_NAME_STRDEF", 13>,
        Enum<"INDEX_INFO_UF2_TXT_MODEL_STRDEF", 14>,
        Enum<"INDEX_INFO_UF2_TXT_BOARD_ID_STRDEF", 15>,
      ]>,
      Field<"ECC", 16, 8, Read>,
    ], "Row index of the USB_WHITE_LABEL structure within OTP (ECC) The table has 16 rows, each of which are also ECC and marked valid by the corresponding valid bit in USB_BOOT_FLAGS (ECC). The entries are either _VALUEs where the 16 bit value is used as is, or _STRDEFs which acts as a pointers to a string value. The value stored in a _STRDEF is two separate bytes: The low seven bits of the first (LSB) byte indicates the number of characters in the string, and the top bit of the first (LSB) byte if set to indicate that each character in the string is two bytes (Unicode) versus one byte if unset. The second (MSB) byte represents the location of the string data, and is encoded as the number of rows from this USB_WHITE_LABEL_ADDR; i.e. the row of the start of the string is USB_WHITE_LABEL_ADDR value + msb_byte. In each case, the corresponding valid bit enables replacing the default value for the corresponding item provided by the boot rom. Note that Unicode _STRDEFs are only supported for USB_DEVICE_PRODUCT_STRDEF, USB_DEVICE_SERIAL_NUMBER_STRDEF and USB_DEVICE_MANUFACTURER_STRDEF. Unicode values will be ignored if specified for other fields, and non-unicode values for these three items will be converted to Unicode characters by setting the upper 8 bits to zero. Note that if the USB_WHITE_LABEL structure or the corresponding strings are not readable by BOOTSEL mode based on OTP permissions, or if alignment requirements are not met, then the corresponding default values are used. The index values indicate where each field is located (row USB_WHITE_LABEL_ADDR value + index):">,
    Register<"OTPBOOT_SRC", 0x178, 32, [
      Field<"OTPBOOT_SRC", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "OTP start row for the OTP boot image. (ECC) If OTP boot is enabled, the bootrom will load from this location into SRAM and then directly enter the loaded image. Note that the image must be signed if SECURE_BOOT_ENABLE is set. The image itself is assumed to be ECC-protected. This must be an even number. Equivalently, the OTP boot image must start at a word-aligned location in the ECC read data address window.">,
    Register<"OTPBOOT_LEN", 0x17c, 32, [
      Field<"OTPBOOT_LEN", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Length in rows of the OTP boot image. (ECC) OTPBOOT_LEN must be even. The total image size must be a multiple of 4 bytes (32 bits).">,
    Register<"OTPBOOT_DST0", 0x180, 32, [
      Field<"OTPBOOT_DST0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of the OTP boot image load destination (and entry point). (ECC) This must be a location in main SRAM (main SRAM is addresses 0x20000000 through 0x20082000) and must be word-aligned.">,
    Register<"OTPBOOT_DST1", 0x184, 32, [
      Field<"OTPBOOT_DST1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of the OTP boot image load destination (and entry point). (ECC) This must be a location in main SRAM (main SRAM is addresses 0x20000000 through 0x20082000) and must be word-aligned.">,
    Register<"MAC0", 0x188, 32, [
      Field<"MAC0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bytes 0 and 1 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the aa in aa:bb:cc:dd:ee:ff, and bits 15:8 are the bb. Multiple interfaces are assigned consecutive addresses from the single MAC stored in OTP.">,
    Register<"MAC1", 0x18c, 32, [
      Field<"MAC1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bytes 2 and 3 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the cc in aa:bb:cc:dd:ee:ff, and bits 15:8 are the dd.">,
    Register<"MAC2", 0x190, 32, [
      Field<"MAC2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bytes 4 and 5 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the ee in aa:bb:cc:dd:ee:ff, and bits 15:8 are the ff.">,
    Register<"BOOTKEY0_0", 0x200, 32, [
      Field<"BOOTKEY0_0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_1", 0x204, 32, [
      Field<"BOOTKEY0_1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_2", 0x208, 32, [
      Field<"BOOTKEY0_2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_3", 0x20c, 32, [
      Field<"BOOTKEY0_3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_4", 0x210, 32, [
      Field<"BOOTKEY0_4", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 79:64 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_5", 0x214, 32, [
      Field<"BOOTKEY0_5", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 95:80 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_6", 0x218, 32, [
      Field<"BOOTKEY0_6", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 111:96 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_7", 0x21c, 32, [
      Field<"BOOTKEY0_7", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 127:112 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_8", 0x220, 32, [
      Field<"BOOTKEY0_8", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 143:128 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_9", 0x224, 32, [
      Field<"BOOTKEY0_9", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 159:144 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_10", 0x228, 32, [
      Field<"BOOTKEY0_10", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 175:160 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_11", 0x22c, 32, [
      Field<"BOOTKEY0_11", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 191:176 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_12", 0x230, 32, [
      Field<"BOOTKEY0_12", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 207:192 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_13", 0x234, 32, [
      Field<"BOOTKEY0_13", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 223:208 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_14", 0x238, 32, [
      Field<"BOOTKEY0_14", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 239:224 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_15", 0x23c, 32, [
      Field<"BOOTKEY0_15", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 255:240 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY1_0", 0x240, 32, [
      Field<"BOOTKEY1_0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_1", 0x244, 32, [
      Field<"BOOTKEY1_1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_2", 0x248, 32, [
      Field<"BOOTKEY1_2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_3", 0x24c, 32, [
      Field<"BOOTKEY1_3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_4", 0x250, 32, [
      Field<"BOOTKEY1_4", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 79:64 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_5", 0x254, 32, [
      Field<"BOOTKEY1_5", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 95:80 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_6", 0x258, 32, [
      Field<"BOOTKEY1_6", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 111:96 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_7", 0x25c, 32, [
      Field<"BOOTKEY1_7", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 127:112 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_8", 0x260, 32, [
      Field<"BOOTKEY1_8", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 143:128 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_9", 0x264, 32, [
      Field<"BOOTKEY1_9", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 159:144 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_10", 0x268, 32, [
      Field<"BOOTKEY1_10", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 175:160 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_11", 0x26c, 32, [
      Field<"BOOTKEY1_11", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 191:176 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_12", 0x270, 32, [
      Field<"BOOTKEY1_12", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 207:192 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_13", 0x274, 32, [
      Field<"BOOTKEY1_13", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 223:208 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_14", 0x278, 32, [
      Field<"BOOTKEY1_14", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 239:224 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_15", 0x27c, 32, [
      Field<"BOOTKEY1_15", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 255:240 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY2_0", 0x280, 32, [
      Field<"BOOTKEY2_0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_1", 0x284, 32, [
      Field<"BOOTKEY2_1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_2", 0x288, 32, [
      Field<"BOOTKEY2_2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_3", 0x28c, 32, [
      Field<"BOOTKEY2_3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_4", 0x290, 32, [
      Field<"BOOTKEY2_4", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 79:64 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_5", 0x294, 32, [
      Field<"BOOTKEY2_5", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 95:80 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_6", 0x298, 32, [
      Field<"BOOTKEY2_6", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 111:96 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_7", 0x29c, 32, [
      Field<"BOOTKEY2_7", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 127:112 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_8", 0x2a0, 32, [
      Field<"BOOTKEY2_8", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 143:128 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_9", 0x2a4, 32, [
      Field<"BOOTKEY2_9", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 159:144 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_10", 0x2a8, 32, [
      Field<"BOOTKEY2_10", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 175:160 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_11", 0x2ac, 32, [
      Field<"BOOTKEY2_11", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 191:176 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_12", 0x2b0, 32, [
      Field<"BOOTKEY2_12", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 207:192 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_13", 0x2b4, 32, [
      Field<"BOOTKEY2_13", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 223:208 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_14", 0x2b8, 32, [
      Field<"BOOTKEY2_14", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 239:224 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_15", 0x2bc, 32, [
      Field<"BOOTKEY2_15", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 255:240 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY3_0", 0x2c0, 32, [
      Field<"BOOTKEY3_0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_1", 0x2c4, 32, [
      Field<"BOOTKEY3_1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_2", 0x2c8, 32, [
      Field<"BOOTKEY3_2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_3", 0x2cc, 32, [
      Field<"BOOTKEY3_3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_4", 0x2d0, 32, [
      Field<"BOOTKEY3_4", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 79:64 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_5", 0x2d4, 32, [
      Field<"BOOTKEY3_5", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 95:80 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_6", 0x2d8, 32, [
      Field<"BOOTKEY3_6", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 111:96 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_7", 0x2dc, 32, [
      Field<"BOOTKEY3_7", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 127:112 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_8", 0x2e0, 32, [
      Field<"BOOTKEY3_8", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 143:128 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_9", 0x2e4, 32, [
      Field<"BOOTKEY3_9", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 159:144 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_10", 0x2e8, 32, [
      Field<"BOOTKEY3_10", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 175:160 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_11", 0x2ec, 32, [
      Field<"BOOTKEY3_11", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 191:176 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_12", 0x2f0, 32, [
      Field<"BOOTKEY3_12", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 207:192 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_13", 0x2f4, 32, [
      Field<"BOOTKEY3_13", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 223:208 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_14", 0x2f8, 32, [
      Field<"BOOTKEY3_14", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 239:224 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_15", 0x2fc, 32, [
      Field<"BOOTKEY3_15", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 255:240 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"KEY1_0", 0x3d20, 32, [
      Field<"KEY1_0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of OTP access key 1 (ECC)">,
    Register<"KEY1_1", 0x3d24, 32, [
      Field<"KEY1_1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of OTP access key 1 (ECC)">,
    Register<"KEY1_2", 0x3d28, 32, [
      Field<"KEY1_2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of OTP access key 1 (ECC)">,
    Register<"KEY1_3", 0x3d2c, 32, [
      Field<"KEY1_3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of OTP access key 1 (ECC)">,
    Register<"KEY1_4", 0x3d30, 32, [
      Field<"KEY1_4", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 79:64 of OTP access key 1 (ECC)">,
    Register<"KEY1_5", 0x3d34, 32, [
      Field<"KEY1_5", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 95:80 of OTP access key 1 (ECC)">,
    Register<"KEY1_6", 0x3d38, 32, [
      Field<"KEY1_6", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 111:96 of OTP access key 1 (ECC)">,
    Register<"KEY1_7", 0x3d3c, 32, [
      Field<"KEY1_7", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 127:112 of OTP access key 1 (ECC)">,
    Register<"KEY2_0", 0x3d40, 32, [
      Field<"KEY2_0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of OTP access key 2 (ECC)">,
    Register<"KEY2_1", 0x3d44, 32, [
      Field<"KEY2_1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of OTP access key 2 (ECC)">,
    Register<"KEY2_2", 0x3d48, 32, [
      Field<"KEY2_2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of OTP access key 2 (ECC)">,
    Register<"KEY2_3", 0x3d4c, 32, [
      Field<"KEY2_3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of OTP access key 2 (ECC)">,
    Register<"KEY2_4", 0x3d50, 32, [
      Field<"KEY2_4", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 79:64 of OTP access key 2 (ECC)">,
    Register<"KEY2_5", 0x3d54, 32, [
      Field<"KEY2_5", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 95:80 of OTP access key 2 (ECC)">,
    Register<"KEY2_6", 0x3d58, 32, [
      Field<"KEY2_6", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 111:96 of OTP access key 2 (ECC)">,
    Register<"KEY2_7", 0x3d5c, 32, [
      Field<"KEY2_7", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 127:112 of OTP access key 2 (ECC)">,
    Register<"KEY3_0", 0x3d60, 32, [
      Field<"KEY3_0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of OTP access key 3 (ECC)">,
    Register<"KEY3_1", 0x3d64, 32, [
      Field<"KEY3_1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of OTP access key 3 (ECC)">,
    Register<"KEY3_2", 0x3d68, 32, [
      Field<"KEY3_2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of OTP access key 3 (ECC)">,
    Register<"KEY3_3", 0x3d6c, 32, [
      Field<"KEY3_3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of OTP access key 3 (ECC)">,
    Register<"KEY3_4", 0x3d70, 32, [
      Field<"KEY3_4", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 79:64 of OTP access key 3 (ECC)">,
    Register<"KEY3_5", 0x3d74, 32, [
      Field<"KEY3_5", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 95:80 of OTP access key 3 (ECC)">,
    Register<"KEY3_6", 0x3d78, 32, [
      Field<"KEY3_6", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 111:96 of OTP access key 3 (ECC)">,
    Register<"KEY3_7", 0x3d7c, 32, [
      Field<"KEY3_7", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 127:112 of OTP access key 3 (ECC)">,
    Register<"KEY4_0", 0x3d80, 32, [
      Field<"KEY4_0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of OTP access key 4 (ECC)">,
    Register<"KEY4_1", 0x3d84, 32, [
      Field<"KEY4_1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of OTP access key 4 (ECC)">,
    Register<"KEY4_2", 0x3d88, 32, [
      Field<"KEY4_2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of OTP access key 4 (ECC)">,
    Register<"KEY4_3", 0x3d8c, 32, [
      Field<"KEY4_3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of OTP access key 4 (ECC)">,
    Register<"KEY4_4", 0x3d90, 32, [
      Field<"KEY4_4", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 79:64 of OTP access key 4 (ECC)">,
    Register<"KEY4_5", 0x3d94, 32, [
      Field<"KEY4_5", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 95:80 of OTP access key 4 (ECC)">,
    Register<"KEY4_6", 0x3d98, 32, [
      Field<"KEY4_6", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 111:96 of OTP access key 4 (ECC)">,
    Register<"KEY4_7", 0x3d9c, 32, [
      Field<"KEY4_7", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 127:112 of OTP access key 4 (ECC)">,
    Register<"KEY5_0", 0x3da0, 32, [
      Field<"KEY5_0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of OTP access key 5 (ECC)">,
    Register<"KEY5_1", 0x3da4, 32, [
      Field<"KEY5_1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of OTP access key 5 (ECC)">,
    Register<"KEY5_2", 0x3da8, 32, [
      Field<"KEY5_2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of OTP access key 5 (ECC)">,
    Register<"KEY5_3", 0x3dac, 32, [
      Field<"KEY5_3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of OTP access key 5 (ECC)">,
    Register<"KEY5_4", 0x3db0, 32, [
      Field<"KEY5_4", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 79:64 of OTP access key 5 (ECC)">,
    Register<"KEY5_5", 0x3db4, 32, [
      Field<"KEY5_5", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 95:80 of OTP access key 5 (ECC)">,
    Register<"KEY5_6", 0x3db8, 32, [
      Field<"KEY5_6", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 111:96 of OTP access key 5 (ECC)">,
    Register<"KEY5_7", 0x3dbc, 32, [
      Field<"KEY5_7", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 127:112 of OTP access key 5 (ECC)">,
    Register<"KEY6_0", 0x3dc0, 32, [
      Field<"KEY6_0", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 15:0 of OTP access key 6 (ECC)">,
    Register<"KEY6_1", 0x3dc4, 32, [
      Field<"KEY6_1", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 31:16 of OTP access key 6 (ECC)">,
    Register<"KEY6_2", 0x3dc8, 32, [
      Field<"KEY6_2", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 47:32 of OTP access key 6 (ECC)">,
    Register<"KEY6_3", 0x3dcc, 32, [
      Field<"KEY6_3", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 63:48 of OTP access key 6 (ECC)">,
    Register<"KEY6_4", 0x3dd0, 32, [
      Field<"KEY6_4", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 79:64 of OTP access key 6 (ECC)">,
    Register<"KEY6_5", 0x3dd4, 32, [
      Field<"KEY6_5", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 95:80 of OTP access key 6 (ECC)">,
    Register<"KEY6_6", 0x3dd8, 32, [
      Field<"KEY6_6", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 111:96 of OTP access key 6 (ECC)">,
    Register<"KEY6_7", 0x3ddc, 32, [
      Field<"KEY6_7", 0, 16, Read>,
      Field<"ECC", 16, 8, Read>,
    ], "Bits 127:112 of OTP access key 6 (ECC)">,
    Register<"KEY1_VALID", 0x3de4, 32, [
      Field<"VALID", 0, 1, Read>,
      Field<"VALID_R1", 8, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
      Field<"VALID_R2", 16, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
    ], "Valid flag for key 1. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.">,
    Register<"KEY2_VALID", 0x3de8, 32, [
      Field<"VALID", 0, 1, Read>,
      Field<"VALID_R1", 8, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
      Field<"VALID_R2", 16, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
    ], "Valid flag for key 2. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.">,
    Register<"KEY3_VALID", 0x3dec, 32, [
      Field<"VALID", 0, 1, Read>,
      Field<"VALID_R1", 8, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
      Field<"VALID_R2", 16, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
    ], "Valid flag for key 3. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.">,
    Register<"KEY4_VALID", 0x3df0, 32, [
      Field<"VALID", 0, 1, Read>,
      Field<"VALID_R1", 8, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
      Field<"VALID_R2", 16, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
    ], "Valid flag for key 4. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.">,
    Register<"KEY5_VALID", 0x3df4, 32, [
      Field<"VALID", 0, 1, Read>,
      Field<"VALID_R1", 8, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
      Field<"VALID_R2", 16, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
    ], "Valid flag for key 5. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.">,
    Register<"KEY6_VALID", 0x3df8, 32, [
      Field<"VALID", 0, 1, Read>,
      Field<"VALID_R1", 8, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
      Field<"VALID_R2", 16, 1, Read, "Redundant copy of VALID, with 3-way majority vote">,
    ], "Valid flag for key 6. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.">,
    Register<"PAGE0_LOCK0", 0x3e00, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 0 (rows 0x0 through 0x3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE0_LOCK1", 0x3e04, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 0 (rows 0x0 through 0x3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE1_LOCK0", 0x3e08, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 1 (rows 0x40 through 0x7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE1_LOCK1", 0x3e0c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 1 (rows 0x40 through 0x7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE2_LOCK0", 0x3e10, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 2 (rows 0x80 through 0xbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE2_LOCK1", 0x3e14, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 2 (rows 0x80 through 0xbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE3_LOCK0", 0x3e18, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 3 (rows 0xc0 through 0xff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE3_LOCK1", 0x3e1c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 3 (rows 0xc0 through 0xff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE4_LOCK0", 0x3e20, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 4 (rows 0x100 through 0x13f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE4_LOCK1", 0x3e24, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 4 (rows 0x100 through 0x13f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE5_LOCK0", 0x3e28, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 5 (rows 0x140 through 0x17f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE5_LOCK1", 0x3e2c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 5 (rows 0x140 through 0x17f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE6_LOCK0", 0x3e30, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 6 (rows 0x180 through 0x1bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE6_LOCK1", 0x3e34, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 6 (rows 0x180 through 0x1bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE7_LOCK0", 0x3e38, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 7 (rows 0x1c0 through 0x1ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE7_LOCK1", 0x3e3c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 7 (rows 0x1c0 through 0x1ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE8_LOCK0", 0x3e40, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 8 (rows 0x200 through 0x23f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE8_LOCK1", 0x3e44, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 8 (rows 0x200 through 0x23f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE9_LOCK0", 0x3e48, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 9 (rows 0x240 through 0x27f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE9_LOCK1", 0x3e4c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 9 (rows 0x240 through 0x27f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE10_LOCK0", 0x3e50, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 10 (rows 0x280 through 0x2bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE10_LOCK1", 0x3e54, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 10 (rows 0x280 through 0x2bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE11_LOCK0", 0x3e58, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 11 (rows 0x2c0 through 0x2ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE11_LOCK1", 0x3e5c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 11 (rows 0x2c0 through 0x2ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE12_LOCK0", 0x3e60, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 12 (rows 0x300 through 0x33f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE12_LOCK1", 0x3e64, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 12 (rows 0x300 through 0x33f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE13_LOCK0", 0x3e68, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 13 (rows 0x340 through 0x37f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE13_LOCK1", 0x3e6c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 13 (rows 0x340 through 0x37f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE14_LOCK0", 0x3e70, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 14 (rows 0x380 through 0x3bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE14_LOCK1", 0x3e74, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 14 (rows 0x380 through 0x3bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE15_LOCK0", 0x3e78, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 15 (rows 0x3c0 through 0x3ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE15_LOCK1", 0x3e7c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 15 (rows 0x3c0 through 0x3ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE16_LOCK0", 0x3e80, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 16 (rows 0x400 through 0x43f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE16_LOCK1", 0x3e84, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 16 (rows 0x400 through 0x43f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE17_LOCK0", 0x3e88, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 17 (rows 0x440 through 0x47f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE17_LOCK1", 0x3e8c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 17 (rows 0x440 through 0x47f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE18_LOCK0", 0x3e90, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 18 (rows 0x480 through 0x4bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE18_LOCK1", 0x3e94, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 18 (rows 0x480 through 0x4bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE19_LOCK0", 0x3e98, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 19 (rows 0x4c0 through 0x4ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE19_LOCK1", 0x3e9c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 19 (rows 0x4c0 through 0x4ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE20_LOCK0", 0x3ea0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 20 (rows 0x500 through 0x53f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE20_LOCK1", 0x3ea4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 20 (rows 0x500 through 0x53f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE21_LOCK0", 0x3ea8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 21 (rows 0x540 through 0x57f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE21_LOCK1", 0x3eac, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 21 (rows 0x540 through 0x57f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE22_LOCK0", 0x3eb0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 22 (rows 0x580 through 0x5bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE22_LOCK1", 0x3eb4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 22 (rows 0x580 through 0x5bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE23_LOCK0", 0x3eb8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 23 (rows 0x5c0 through 0x5ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE23_LOCK1", 0x3ebc, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 23 (rows 0x5c0 through 0x5ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE24_LOCK0", 0x3ec0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 24 (rows 0x600 through 0x63f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE24_LOCK1", 0x3ec4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 24 (rows 0x600 through 0x63f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE25_LOCK0", 0x3ec8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 25 (rows 0x640 through 0x67f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE25_LOCK1", 0x3ecc, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 25 (rows 0x640 through 0x67f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE26_LOCK0", 0x3ed0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 26 (rows 0x680 through 0x6bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE26_LOCK1", 0x3ed4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 26 (rows 0x680 through 0x6bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE27_LOCK0", 0x3ed8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 27 (rows 0x6c0 through 0x6ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE27_LOCK1", 0x3edc, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 27 (rows 0x6c0 through 0x6ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE28_LOCK0", 0x3ee0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 28 (rows 0x700 through 0x73f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE28_LOCK1", 0x3ee4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 28 (rows 0x700 through 0x73f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE29_LOCK0", 0x3ee8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 29 (rows 0x740 through 0x77f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE29_LOCK1", 0x3eec, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 29 (rows 0x740 through 0x77f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE30_LOCK0", 0x3ef0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 30 (rows 0x780 through 0x7bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE30_LOCK1", 0x3ef4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 30 (rows 0x780 through 0x7bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE31_LOCK0", 0x3ef8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 31 (rows 0x7c0 through 0x7ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE31_LOCK1", 0x3efc, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 31 (rows 0x7c0 through 0x7ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE32_LOCK0", 0x3f00, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 32 (rows 0x800 through 0x83f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE32_LOCK1", 0x3f04, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 32 (rows 0x800 through 0x83f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE33_LOCK0", 0x3f08, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 33 (rows 0x840 through 0x87f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE33_LOCK1", 0x3f0c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 33 (rows 0x840 through 0x87f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE34_LOCK0", 0x3f10, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 34 (rows 0x880 through 0x8bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE34_LOCK1", 0x3f14, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 34 (rows 0x880 through 0x8bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE35_LOCK0", 0x3f18, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 35 (rows 0x8c0 through 0x8ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE35_LOCK1", 0x3f1c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 35 (rows 0x8c0 through 0x8ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE36_LOCK0", 0x3f20, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 36 (rows 0x900 through 0x93f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE36_LOCK1", 0x3f24, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 36 (rows 0x900 through 0x93f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE37_LOCK0", 0x3f28, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 37 (rows 0x940 through 0x97f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE37_LOCK1", 0x3f2c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 37 (rows 0x940 through 0x97f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE38_LOCK0", 0x3f30, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 38 (rows 0x980 through 0x9bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE38_LOCK1", 0x3f34, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 38 (rows 0x980 through 0x9bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE39_LOCK0", 0x3f38, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 39 (rows 0x9c0 through 0x9ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE39_LOCK1", 0x3f3c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 39 (rows 0x9c0 through 0x9ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE40_LOCK0", 0x3f40, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 40 (rows 0xa00 through 0xa3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE40_LOCK1", 0x3f44, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 40 (rows 0xa00 through 0xa3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE41_LOCK0", 0x3f48, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 41 (rows 0xa40 through 0xa7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE41_LOCK1", 0x3f4c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 41 (rows 0xa40 through 0xa7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE42_LOCK0", 0x3f50, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 42 (rows 0xa80 through 0xabf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE42_LOCK1", 0x3f54, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 42 (rows 0xa80 through 0xabf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE43_LOCK0", 0x3f58, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 43 (rows 0xac0 through 0xaff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE43_LOCK1", 0x3f5c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 43 (rows 0xac0 through 0xaff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE44_LOCK0", 0x3f60, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 44 (rows 0xb00 through 0xb3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE44_LOCK1", 0x3f64, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 44 (rows 0xb00 through 0xb3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE45_LOCK0", 0x3f68, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 45 (rows 0xb40 through 0xb7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE45_LOCK1", 0x3f6c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 45 (rows 0xb40 through 0xb7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE46_LOCK0", 0x3f70, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 46 (rows 0xb80 through 0xbbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE46_LOCK1", 0x3f74, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 46 (rows 0xb80 through 0xbbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE47_LOCK0", 0x3f78, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 47 (rows 0xbc0 through 0xbff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE47_LOCK1", 0x3f7c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 47 (rows 0xbc0 through 0xbff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE48_LOCK0", 0x3f80, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 48 (rows 0xc00 through 0xc3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE48_LOCK1", 0x3f84, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 48 (rows 0xc00 through 0xc3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE49_LOCK0", 0x3f88, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 49 (rows 0xc40 through 0xc7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE49_LOCK1", 0x3f8c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 49 (rows 0xc40 through 0xc7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE50_LOCK0", 0x3f90, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 50 (rows 0xc80 through 0xcbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE50_LOCK1", 0x3f94, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 50 (rows 0xc80 through 0xcbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE51_LOCK0", 0x3f98, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 51 (rows 0xcc0 through 0xcff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE51_LOCK1", 0x3f9c, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 51 (rows 0xcc0 through 0xcff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE52_LOCK0", 0x3fa0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 52 (rows 0xd00 through 0xd3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE52_LOCK1", 0x3fa4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 52 (rows 0xd00 through 0xd3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE53_LOCK0", 0x3fa8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 53 (rows 0xd40 through 0xd7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE53_LOCK1", 0x3fac, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 53 (rows 0xd40 through 0xd7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE54_LOCK0", 0x3fb0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 54 (rows 0xd80 through 0xdbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE54_LOCK1", 0x3fb4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 54 (rows 0xd80 through 0xdbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE55_LOCK0", 0x3fb8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 55 (rows 0xdc0 through 0xdff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE55_LOCK1", 0x3fbc, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 55 (rows 0xdc0 through 0xdff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE56_LOCK0", 0x3fc0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 56 (rows 0xe00 through 0xe3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE56_LOCK1", 0x3fc4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 56 (rows 0xe00 through 0xe3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE57_LOCK0", 0x3fc8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 57 (rows 0xe40 through 0xe7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE57_LOCK1", 0x3fcc, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 57 (rows 0xe40 through 0xe7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE58_LOCK0", 0x3fd0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 58 (rows 0xe80 through 0xebf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE58_LOCK1", 0x3fd4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 58 (rows 0xe80 through 0xebf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE59_LOCK0", 0x3fd8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 59 (rows 0xec0 through 0xeff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE59_LOCK1", 0x3fdc, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 59 (rows 0xec0 through 0xeff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE60_LOCK0", 0x3fe0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 60 (rows 0xf00 through 0xf3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE60_LOCK1", 0x3fe4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 60 (rows 0xf00 through 0xf3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE61_LOCK0", 0x3fe8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 61 (rows 0xf40 through 0xf7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE61_LOCK1", 0x3fec, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 61 (rows 0xf40 through 0xf7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE62_LOCK0", 0x3ff0, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 62 (rows 0xf80 through 0xfbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE62_LOCK1", 0x3ff4, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 62 (rows 0xf80 through 0xfbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE63_LOCK0", 0x3ff8, 32, [
      Field<"KEY_W", 0, 3, Read, "Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.">,
      Field<"KEY_R", 3, 3, Read, "Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.">,
      Field<"NO_KEY_STATE", 6, 1, Read, "State when at least one key is registered for this page and no matching key has been entered.", [
        Enum<"read_only", 0>,
        Enum<"inaccessible", 1>,
      ]>,
      Field<"RMA", 7, 1, Read, "Decommission for RMA of a suspected faulty device. This re-enables the factory test JTAG interface, and makes pages 3 through 61 of the OTP permanently inaccessible.">,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration LSBs for page 63 (rows 0xfc0 through 0xfff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
    Register<"PAGE63_LOCK1", 0x3ffc, 32, [
      Field<"LOCK_S", 0, 2, Read, "Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.", [
        Enum<"read_write", 0, "Page is fully accessible by Secure software.">,
        Enum<"read_only", 1, "Page can be read by Secure software, but can not be written.">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Secure software.">,
      ]>,
      Field<"LOCK_NS", 2, 2, Read, "Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.", [
        Enum<"read_write", 0, "Page can be read by Non-secure software, and Secure software may permit Non-secure writes.">,
        Enum<"read_only", 1, "Page can be read by Non-secure software">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE.">,
        Enum<"inaccessible", 3, "Page can not be accessed by Non-secure software.">,
      ]>,
      Field<"LOCK_BL", 4, 2, Read, "Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.", [
        Enum<"read_write", 0, "Bootloader permits user reads and writes to this page">,
        Enum<"read_only", 1, "Bootloader permits user reads of this page">,
        Enum<"reserved", 2, "Do not use. Behaves the same as INACCESSIBLE">,
        Enum<"inaccessible", 3, "Bootloader does not permit user access to this page">,
      ]>,
      Field<"R1", 8, 8, Read, "Redundant copy of bits 7:0">,
      Field<"R2", 16, 8, Read, "Redundant copy of bits 7:0">,
    ], "Lock configuration MSBs for page 63 (rows 0xfc0 through 0xfff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.">,
  ];
}

class OTP_DATA_RAWInstance<string Name, int Base> : PeripheralInstance<Name, Base, OTP_DATA_RAWPeripheral>;
def OTP_DATA_RAW : OTP_DATA_RAWInstance<"OTP_DATA_RAW", 0x40134000>;

#endif // _PERIPHERALS_OTP_DATA_RAW_TD
