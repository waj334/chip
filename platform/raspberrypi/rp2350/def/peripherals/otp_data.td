#ifndef _PERIPHERALS_OTP_DATA_TD
#define _PERIPHERALS_OTP_DATA_TD

include "base.td"

def OTP_DATAPeripheral : PeripheralType<"OTP_DATA", "Predefined OTP data layout for RP2350"> {
  let accessWidth = 32;
  let registers = [
    Register<"CHIPID0", 0x0, 16, [
      Field<"CHIPID0", 0, 16, Read>,
    ], "Bits 15:0 of public device ID. (ECC) The CHIPID0..3 rows contain a 64-bit random identifier for this chip, which can be read from the USB bootloader PICOBOOT interface or from the get_sys_info ROM API. The number of random bits makes the occurrence of twins exceedingly unlikely: for example, a fleet of a hundred million devices has a 99.97% probability of no twinned IDs. This is estimated to be lower than the occurrence of process errors in the assignment of sequential random IDs, and for practical purposes CHIPID may be treated as unique.">,
    Register<"CHIPID1", 0x2, 16, [
      Field<"CHIPID1", 0, 16, Read>,
    ], "Bits 31:16 of public device ID (ECC)">,
    Register<"CHIPID2", 0x4, 16, [
      Field<"CHIPID2", 0, 16, Read>,
    ], "Bits 47:32 of public device ID (ECC)">,
    Register<"CHIPID3", 0x6, 16, [
      Field<"CHIPID3", 0, 16, Read>,
    ], "Bits 63:48 of public device ID (ECC)">,
    Register<"RANDID0", 0x8, 16, [
      Field<"RANDID0", 0, 16, Read>,
    ], "Bits 15:0 of private per-device random number (ECC) The RANDID0..7 rows form a 128-bit random number generated during device test. This ID is not exposed through the USB PICOBOOT GET_INFO command or the ROM `get_sys_info()` API. However note that the USB PICOBOOT OTP access point can read the entirety of page 0, so this value is not meaningfully private unless the USB PICOBOOT interface is disabled via the DISABLE_BOOTSEL_USB_PICOBOOT_IFC flag in BOOT_FLAGS0.">,
    Register<"RANDID1", 0xa, 16, [
      Field<"RANDID1", 0, 16, Read>,
    ], "Bits 31:16 of private per-device random number (ECC)">,
    Register<"RANDID2", 0xc, 16, [
      Field<"RANDID2", 0, 16, Read>,
    ], "Bits 47:32 of private per-device random number (ECC)">,
    Register<"RANDID3", 0xe, 16, [
      Field<"RANDID3", 0, 16, Read>,
    ], "Bits 63:48 of private per-device random number (ECC)">,
    Register<"RANDID4", 0x10, 16, [
      Field<"RANDID4", 0, 16, Read>,
    ], "Bits 79:64 of private per-device random number (ECC)">,
    Register<"RANDID5", 0x12, 16, [
      Field<"RANDID5", 0, 16, Read>,
    ], "Bits 95:80 of private per-device random number (ECC)">,
    Register<"RANDID6", 0x14, 16, [
      Field<"RANDID6", 0, 16, Read>,
    ], "Bits 111:96 of private per-device random number (ECC)">,
    Register<"RANDID7", 0x16, 16, [
      Field<"RANDID7", 0, 16, Read>,
    ], "Bits 127:112 of private per-device random number (ECC)">,
    Register<"ROSC_CALIB", 0x20, 16, [
      Field<"ROSC_CALIB", 0, 16, Read>,
    ], "Ring oscillator frequency in kHz, measured during manufacturing (ECC) This is measured at 1.1 V, at room temperature, with the ROSC configuration registers in their reset state.">,
    Register<"LPOSC_CALIB", 0x22, 16, [
      Field<"LPOSC_CALIB", 0, 16, Read>,
    ], "Low-power oscillator frequency in Hz, measured during manufacturing (ECC) This is measured at 1.1V, at room temperature, with the LPOSC trim register in its reset state.">,
    Register<"NUM_GPIOS", 0x30, 16, [
      Field<"NUM_GPIOS", 0, 8, Read>,
    ], "The number of main user GPIOs (bank 0). Should read 48 in the QFN80 package, and 30 in the QFN60 package. (ECC)">,
    Register<"INFO_CRC0", 0x6c, 16, [
      Field<"INFO_CRC0", 0, 16, Read>,
    ], "Lower 16 bits of CRC32 of OTP addresses 0x00 through 0x6b (polynomial 0x4c11db7, input reflected, output reflected, seed all-ones, final XOR all-ones) (ECC)">,
    Register<"INFO_CRC1", 0x6e, 16, [
      Field<"INFO_CRC1", 0, 16, Read>,
    ], "Upper 16 bits of CRC32 of OTP addresses 0x00 through 0x6b (ECC)">,
    Register<"FLASH_DEVINFO", 0xa8, 16, [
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
    ], "Stores information about external flash device(s). (ECC) Assumed to be valid if BOOT_FLAGS0_FLASH_DEVINFO_ENABLE is set.">,
    Register<"FLASH_PARTITION_SLOT_SIZE", 0xaa, 16, [
      Field<"FLASH_PARTITION_SLOT_SIZE", 0, 16, Read>,
    ], "Gap between partition table slot 0 and slot 1 at the start of flash (the default size is 4096 bytes) (ECC) Enabled by the OVERRIDE_FLASH_PARTITION_SLOT_SIZE bit in BOOT_FLAGS, the size is 4096 * (value + 1)">,
    Register<"BOOTSEL_LED_CFG", 0xac, 16, [
      Field<"PIN", 0, 6, Read, "GPIO index to use for bootloader activity LED.">,
      Field<"ACTIVELOW", 8, 1, Read, "LED is active-low. (Default: active-high.)">,
    ], "Pin configuration for LED status, used by USB bootloader. (ECC) Must be valid if BOOT_FLAGS0_ENABLE_BOOTSEL_LED is set.">,
    Register<"BOOTSEL_PLL_CFG", 0xae, 16, [
      Field<"FBDIV", 0, 9, Read, "PLL feedback divisor, in the range 16..320 inclusive.">,
      Field<"POSTDIV1", 9, 3, Read, "PLL post-divide 1 divisor, in the range 1..7 inclusive.">,
      Field<"POSTDIV2", 12, 3, Read, "PLL post-divide 2 divisor, in the range 1..7 inclusive.">,
      Field<"REFDIV", 15, 1, Read, "PLL reference divisor, minus one. Programming a value of 0 means a reference divisor of 1. Programming a value of 1 means a reference divisor of 2 (for exceptionally fast XIN inputs)">,
    ], "Optional PLL configuration for BOOTSEL mode. (ECC) This should be configured to produce an exact 48 MHz based on the crystal oscillator frequency. User mode software may also use this value to calculate the expected crystal frequency based on an assumed 48 MHz PLL output. If no configuration is given, the crystal is assumed to be 12 MHz. The PLL frequency can be calculated as: PLL out = (XOSC frequency / (REFDIV+1)) x FBDIV / (POSTDIV1 x POSTDIV2) Conversely the crystal frequency can be calculated as: XOSC frequency = 48 MHz x (REFDIV+1) x (POSTDIV1 x POSTDIV2) / FBDIV (Note the +1 on REFDIV is because the value stored in this OTP location is the actual divisor value minus one.) Used if and only if ENABLE_BOOTSEL_NON_DEFAULT_PLL_XOSC_CFG is set in BOOT_FLAGS0. That bit should be set only after this row and BOOTSEL_XOSC_CFG are both correctly programmed.">,
    Register<"BOOTSEL_XOSC_CFG", 0xb0, 16, [
      Field<"STARTUP", 0, 14, Read, "Value of the XOSC_STARTUP register">,
      Field<"RANGE", 14, 2, Read, "Value of the XOSC_CTRL_FREQ_RANGE register.", [
        Enum<"1_15MHZ", 0>,
        Enum<"10_30MHZ", 1>,
        Enum<"25_60MHZ", 2>,
        Enum<"40_100MHZ", 3>,
      ]>,
    ], "Non-default crystal oscillator configuration for the USB bootloader. (ECC) These values may also be used by user code configuring the crystal oscillator. Used if and only if ENABLE_BOOTSEL_NON_DEFAULT_PLL_XOSC_CFG is set in BOOT_FLAGS0. That bit should be set only after this row and BOOTSEL_PLL_CFG are both correctly programmed.">,
    Register<"USB_WHITE_LABEL_ADDR", 0xb8, 16, [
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
    ], "Row index of the USB_WHITE_LABEL structure within OTP (ECC) The table has 16 rows, each of which are also ECC and marked valid by the corresponding valid bit in USB_BOOT_FLAGS (ECC). The entries are either _VALUEs where the 16 bit value is used as is, or _STRDEFs which acts as a pointers to a string value. The value stored in a _STRDEF is two separate bytes: The low seven bits of the first (LSB) byte indicates the number of characters in the string, and the top bit of the first (LSB) byte if set to indicate that each character in the string is two bytes (Unicode) versus one byte if unset. The second (MSB) byte represents the location of the string data, and is encoded as the number of rows from this USB_WHITE_LABEL_ADDR; i.e. the row of the start of the string is USB_WHITE_LABEL_ADDR value + msb_byte. In each case, the corresponding valid bit enables replacing the default value for the corresponding item provided by the boot rom. Note that Unicode _STRDEFs are only supported for USB_DEVICE_PRODUCT_STRDEF, USB_DEVICE_SERIAL_NUMBER_STRDEF and USB_DEVICE_MANUFACTURER_STRDEF. Unicode values will be ignored if specified for other fields, and non-unicode values for these three items will be converted to Unicode characters by setting the upper 8 bits to zero. Note that if the USB_WHITE_LABEL structure or the corresponding strings are not readable by BOOTSEL mode based on OTP permissions, or if alignment requirements are not met, then the corresponding default values are used. The index values indicate where each field is located (row USB_WHITE_LABEL_ADDR value + index):">,
    Register<"OTPBOOT_SRC", 0xbc, 16, [
      Field<"OTPBOOT_SRC", 0, 16, Read>,
    ], "OTP start row for the OTP boot image. (ECC) If OTP boot is enabled, the bootrom will load from this location into SRAM and then directly enter the loaded image. Note that the image must be signed if SECURE_BOOT_ENABLE is set. The image itself is assumed to be ECC-protected. This must be an even number. Equivalently, the OTP boot image must start at a word-aligned location in the ECC read data address window.">,
    Register<"OTPBOOT_LEN", 0xbe, 16, [
      Field<"OTPBOOT_LEN", 0, 16, Read>,
    ], "Length in rows of the OTP boot image. (ECC) OTPBOOT_LEN must be even. The total image size must be a multiple of 4 bytes (32 bits).">,
    Register<"OTPBOOT_DST0", 0xc0, 16, [
      Field<"OTPBOOT_DST0", 0, 16, Read>,
    ], "Bits 15:0 of the OTP boot image load destination (and entry point). (ECC) This must be a location in main SRAM (main SRAM is addresses 0x20000000 through 0x20082000) and must be word-aligned.">,
    Register<"OTPBOOT_DST1", 0xc2, 16, [
      Field<"OTPBOOT_DST1", 0, 16, Read>,
    ], "Bits 31:16 of the OTP boot image load destination (and entry point). (ECC) This must be a location in main SRAM (main SRAM is addresses 0x20000000 through 0x20082000) and must be word-aligned.">,
    Register<"MAC0", 0xc4, 16, [
      Field<"MAC0", 0, 16, Read>,
    ], "Bytes 0 and 1 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the aa in aa:bb:cc:dd:ee:ff, and bits 15:8 are the bb. Multiple interfaces are assigned consecutive addresses from the single MAC stored in OTP.">,
    Register<"MAC1", 0xc6, 16, [
      Field<"MAC1", 0, 16, Read>,
    ], "Bytes 2 and 3 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the cc in aa:bb:cc:dd:ee:ff, and bits 15:8 are the dd.">,
    Register<"MAC2", 0xc8, 16, [
      Field<"MAC2", 0, 16, Read>,
    ], "Bytes 4 and 5 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the ee in aa:bb:cc:dd:ee:ff, and bits 15:8 are the ff.">,
    Register<"BOOTKEY0_0", 0x100, 16, [
      Field<"BOOTKEY0_0", 0, 16, Read>,
    ], "Bits 15:0 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_1", 0x102, 16, [
      Field<"BOOTKEY0_1", 0, 16, Read>,
    ], "Bits 31:16 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_2", 0x104, 16, [
      Field<"BOOTKEY0_2", 0, 16, Read>,
    ], "Bits 47:32 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_3", 0x106, 16, [
      Field<"BOOTKEY0_3", 0, 16, Read>,
    ], "Bits 63:48 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_4", 0x108, 16, [
      Field<"BOOTKEY0_4", 0, 16, Read>,
    ], "Bits 79:64 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_5", 0x10a, 16, [
      Field<"BOOTKEY0_5", 0, 16, Read>,
    ], "Bits 95:80 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_6", 0x10c, 16, [
      Field<"BOOTKEY0_6", 0, 16, Read>,
    ], "Bits 111:96 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_7", 0x10e, 16, [
      Field<"BOOTKEY0_7", 0, 16, Read>,
    ], "Bits 127:112 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_8", 0x110, 16, [
      Field<"BOOTKEY0_8", 0, 16, Read>,
    ], "Bits 143:128 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_9", 0x112, 16, [
      Field<"BOOTKEY0_9", 0, 16, Read>,
    ], "Bits 159:144 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_10", 0x114, 16, [
      Field<"BOOTKEY0_10", 0, 16, Read>,
    ], "Bits 175:160 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_11", 0x116, 16, [
      Field<"BOOTKEY0_11", 0, 16, Read>,
    ], "Bits 191:176 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_12", 0x118, 16, [
      Field<"BOOTKEY0_12", 0, 16, Read>,
    ], "Bits 207:192 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_13", 0x11a, 16, [
      Field<"BOOTKEY0_13", 0, 16, Read>,
    ], "Bits 223:208 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_14", 0x11c, 16, [
      Field<"BOOTKEY0_14", 0, 16, Read>,
    ], "Bits 239:224 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY0_15", 0x11e, 16, [
      Field<"BOOTKEY0_15", 0, 16, Read>,
    ], "Bits 255:240 of SHA-256 hash of boot key 0 (ECC)">,
    Register<"BOOTKEY1_0", 0x120, 16, [
      Field<"BOOTKEY1_0", 0, 16, Read>,
    ], "Bits 15:0 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_1", 0x122, 16, [
      Field<"BOOTKEY1_1", 0, 16, Read>,
    ], "Bits 31:16 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_2", 0x124, 16, [
      Field<"BOOTKEY1_2", 0, 16, Read>,
    ], "Bits 47:32 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_3", 0x126, 16, [
      Field<"BOOTKEY1_3", 0, 16, Read>,
    ], "Bits 63:48 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_4", 0x128, 16, [
      Field<"BOOTKEY1_4", 0, 16, Read>,
    ], "Bits 79:64 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_5", 0x12a, 16, [
      Field<"BOOTKEY1_5", 0, 16, Read>,
    ], "Bits 95:80 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_6", 0x12c, 16, [
      Field<"BOOTKEY1_6", 0, 16, Read>,
    ], "Bits 111:96 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_7", 0x12e, 16, [
      Field<"BOOTKEY1_7", 0, 16, Read>,
    ], "Bits 127:112 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_8", 0x130, 16, [
      Field<"BOOTKEY1_8", 0, 16, Read>,
    ], "Bits 143:128 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_9", 0x132, 16, [
      Field<"BOOTKEY1_9", 0, 16, Read>,
    ], "Bits 159:144 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_10", 0x134, 16, [
      Field<"BOOTKEY1_10", 0, 16, Read>,
    ], "Bits 175:160 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_11", 0x136, 16, [
      Field<"BOOTKEY1_11", 0, 16, Read>,
    ], "Bits 191:176 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_12", 0x138, 16, [
      Field<"BOOTKEY1_12", 0, 16, Read>,
    ], "Bits 207:192 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_13", 0x13a, 16, [
      Field<"BOOTKEY1_13", 0, 16, Read>,
    ], "Bits 223:208 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_14", 0x13c, 16, [
      Field<"BOOTKEY1_14", 0, 16, Read>,
    ], "Bits 239:224 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY1_15", 0x13e, 16, [
      Field<"BOOTKEY1_15", 0, 16, Read>,
    ], "Bits 255:240 of SHA-256 hash of boot key 1 (ECC)">,
    Register<"BOOTKEY2_0", 0x140, 16, [
      Field<"BOOTKEY2_0", 0, 16, Read>,
    ], "Bits 15:0 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_1", 0x142, 16, [
      Field<"BOOTKEY2_1", 0, 16, Read>,
    ], "Bits 31:16 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_2", 0x144, 16, [
      Field<"BOOTKEY2_2", 0, 16, Read>,
    ], "Bits 47:32 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_3", 0x146, 16, [
      Field<"BOOTKEY2_3", 0, 16, Read>,
    ], "Bits 63:48 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_4", 0x148, 16, [
      Field<"BOOTKEY2_4", 0, 16, Read>,
    ], "Bits 79:64 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_5", 0x14a, 16, [
      Field<"BOOTKEY2_5", 0, 16, Read>,
    ], "Bits 95:80 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_6", 0x14c, 16, [
      Field<"BOOTKEY2_6", 0, 16, Read>,
    ], "Bits 111:96 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_7", 0x14e, 16, [
      Field<"BOOTKEY2_7", 0, 16, Read>,
    ], "Bits 127:112 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_8", 0x150, 16, [
      Field<"BOOTKEY2_8", 0, 16, Read>,
    ], "Bits 143:128 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_9", 0x152, 16, [
      Field<"BOOTKEY2_9", 0, 16, Read>,
    ], "Bits 159:144 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_10", 0x154, 16, [
      Field<"BOOTKEY2_10", 0, 16, Read>,
    ], "Bits 175:160 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_11", 0x156, 16, [
      Field<"BOOTKEY2_11", 0, 16, Read>,
    ], "Bits 191:176 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_12", 0x158, 16, [
      Field<"BOOTKEY2_12", 0, 16, Read>,
    ], "Bits 207:192 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_13", 0x15a, 16, [
      Field<"BOOTKEY2_13", 0, 16, Read>,
    ], "Bits 223:208 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_14", 0x15c, 16, [
      Field<"BOOTKEY2_14", 0, 16, Read>,
    ], "Bits 239:224 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY2_15", 0x15e, 16, [
      Field<"BOOTKEY2_15", 0, 16, Read>,
    ], "Bits 255:240 of SHA-256 hash of boot key 2 (ECC)">,
    Register<"BOOTKEY3_0", 0x160, 16, [
      Field<"BOOTKEY3_0", 0, 16, Read>,
    ], "Bits 15:0 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_1", 0x162, 16, [
      Field<"BOOTKEY3_1", 0, 16, Read>,
    ], "Bits 31:16 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_2", 0x164, 16, [
      Field<"BOOTKEY3_2", 0, 16, Read>,
    ], "Bits 47:32 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_3", 0x166, 16, [
      Field<"BOOTKEY3_3", 0, 16, Read>,
    ], "Bits 63:48 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_4", 0x168, 16, [
      Field<"BOOTKEY3_4", 0, 16, Read>,
    ], "Bits 79:64 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_5", 0x16a, 16, [
      Field<"BOOTKEY3_5", 0, 16, Read>,
    ], "Bits 95:80 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_6", 0x16c, 16, [
      Field<"BOOTKEY3_6", 0, 16, Read>,
    ], "Bits 111:96 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_7", 0x16e, 16, [
      Field<"BOOTKEY3_7", 0, 16, Read>,
    ], "Bits 127:112 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_8", 0x170, 16, [
      Field<"BOOTKEY3_8", 0, 16, Read>,
    ], "Bits 143:128 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_9", 0x172, 16, [
      Field<"BOOTKEY3_9", 0, 16, Read>,
    ], "Bits 159:144 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_10", 0x174, 16, [
      Field<"BOOTKEY3_10", 0, 16, Read>,
    ], "Bits 175:160 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_11", 0x176, 16, [
      Field<"BOOTKEY3_11", 0, 16, Read>,
    ], "Bits 191:176 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_12", 0x178, 16, [
      Field<"BOOTKEY3_12", 0, 16, Read>,
    ], "Bits 207:192 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_13", 0x17a, 16, [
      Field<"BOOTKEY3_13", 0, 16, Read>,
    ], "Bits 223:208 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_14", 0x17c, 16, [
      Field<"BOOTKEY3_14", 0, 16, Read>,
    ], "Bits 239:224 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"BOOTKEY3_15", 0x17e, 16, [
      Field<"BOOTKEY3_15", 0, 16, Read>,
    ], "Bits 255:240 of SHA-256 hash of boot key 3 (ECC)">,
    Register<"KEY1_0", 0x1e90, 16, [
      Field<"KEY1_0", 0, 16, Read>,
    ], "Bits 15:0 of OTP access key 1 (ECC)">,
    Register<"KEY1_1", 0x1e92, 16, [
      Field<"KEY1_1", 0, 16, Read>,
    ], "Bits 31:16 of OTP access key 1 (ECC)">,
    Register<"KEY1_2", 0x1e94, 16, [
      Field<"KEY1_2", 0, 16, Read>,
    ], "Bits 47:32 of OTP access key 1 (ECC)">,
    Register<"KEY1_3", 0x1e96, 16, [
      Field<"KEY1_3", 0, 16, Read>,
    ], "Bits 63:48 of OTP access key 1 (ECC)">,
    Register<"KEY1_4", 0x1e98, 16, [
      Field<"KEY1_4", 0, 16, Read>,
    ], "Bits 79:64 of OTP access key 1 (ECC)">,
    Register<"KEY1_5", 0x1e9a, 16, [
      Field<"KEY1_5", 0, 16, Read>,
    ], "Bits 95:80 of OTP access key 1 (ECC)">,
    Register<"KEY1_6", 0x1e9c, 16, [
      Field<"KEY1_6", 0, 16, Read>,
    ], "Bits 111:96 of OTP access key 1 (ECC)">,
    Register<"KEY1_7", 0x1e9e, 16, [
      Field<"KEY1_7", 0, 16, Read>,
    ], "Bits 127:112 of OTP access key 1 (ECC)">,
    Register<"KEY2_0", 0x1ea0, 16, [
      Field<"KEY2_0", 0, 16, Read>,
    ], "Bits 15:0 of OTP access key 2 (ECC)">,
    Register<"KEY2_1", 0x1ea2, 16, [
      Field<"KEY2_1", 0, 16, Read>,
    ], "Bits 31:16 of OTP access key 2 (ECC)">,
    Register<"KEY2_2", 0x1ea4, 16, [
      Field<"KEY2_2", 0, 16, Read>,
    ], "Bits 47:32 of OTP access key 2 (ECC)">,
    Register<"KEY2_3", 0x1ea6, 16, [
      Field<"KEY2_3", 0, 16, Read>,
    ], "Bits 63:48 of OTP access key 2 (ECC)">,
    Register<"KEY2_4", 0x1ea8, 16, [
      Field<"KEY2_4", 0, 16, Read>,
    ], "Bits 79:64 of OTP access key 2 (ECC)">,
    Register<"KEY2_5", 0x1eaa, 16, [
      Field<"KEY2_5", 0, 16, Read>,
    ], "Bits 95:80 of OTP access key 2 (ECC)">,
    Register<"KEY2_6", 0x1eac, 16, [
      Field<"KEY2_6", 0, 16, Read>,
    ], "Bits 111:96 of OTP access key 2 (ECC)">,
    Register<"KEY2_7", 0x1eae, 16, [
      Field<"KEY2_7", 0, 16, Read>,
    ], "Bits 127:112 of OTP access key 2 (ECC)">,
    Register<"KEY3_0", 0x1eb0, 16, [
      Field<"KEY3_0", 0, 16, Read>,
    ], "Bits 15:0 of OTP access key 3 (ECC)">,
    Register<"KEY3_1", 0x1eb2, 16, [
      Field<"KEY3_1", 0, 16, Read>,
    ], "Bits 31:16 of OTP access key 3 (ECC)">,
    Register<"KEY3_2", 0x1eb4, 16, [
      Field<"KEY3_2", 0, 16, Read>,
    ], "Bits 47:32 of OTP access key 3 (ECC)">,
    Register<"KEY3_3", 0x1eb6, 16, [
      Field<"KEY3_3", 0, 16, Read>,
    ], "Bits 63:48 of OTP access key 3 (ECC)">,
    Register<"KEY3_4", 0x1eb8, 16, [
      Field<"KEY3_4", 0, 16, Read>,
    ], "Bits 79:64 of OTP access key 3 (ECC)">,
    Register<"KEY3_5", 0x1eba, 16, [
      Field<"KEY3_5", 0, 16, Read>,
    ], "Bits 95:80 of OTP access key 3 (ECC)">,
    Register<"KEY3_6", 0x1ebc, 16, [
      Field<"KEY3_6", 0, 16, Read>,
    ], "Bits 111:96 of OTP access key 3 (ECC)">,
    Register<"KEY3_7", 0x1ebe, 16, [
      Field<"KEY3_7", 0, 16, Read>,
    ], "Bits 127:112 of OTP access key 3 (ECC)">,
    Register<"KEY4_0", 0x1ec0, 16, [
      Field<"KEY4_0", 0, 16, Read>,
    ], "Bits 15:0 of OTP access key 4 (ECC)">,
    Register<"KEY4_1", 0x1ec2, 16, [
      Field<"KEY4_1", 0, 16, Read>,
    ], "Bits 31:16 of OTP access key 4 (ECC)">,
    Register<"KEY4_2", 0x1ec4, 16, [
      Field<"KEY4_2", 0, 16, Read>,
    ], "Bits 47:32 of OTP access key 4 (ECC)">,
    Register<"KEY4_3", 0x1ec6, 16, [
      Field<"KEY4_3", 0, 16, Read>,
    ], "Bits 63:48 of OTP access key 4 (ECC)">,
    Register<"KEY4_4", 0x1ec8, 16, [
      Field<"KEY4_4", 0, 16, Read>,
    ], "Bits 79:64 of OTP access key 4 (ECC)">,
    Register<"KEY4_5", 0x1eca, 16, [
      Field<"KEY4_5", 0, 16, Read>,
    ], "Bits 95:80 of OTP access key 4 (ECC)">,
    Register<"KEY4_6", 0x1ecc, 16, [
      Field<"KEY4_6", 0, 16, Read>,
    ], "Bits 111:96 of OTP access key 4 (ECC)">,
    Register<"KEY4_7", 0x1ece, 16, [
      Field<"KEY4_7", 0, 16, Read>,
    ], "Bits 127:112 of OTP access key 4 (ECC)">,
    Register<"KEY5_0", 0x1ed0, 16, [
      Field<"KEY5_0", 0, 16, Read>,
    ], "Bits 15:0 of OTP access key 5 (ECC)">,
    Register<"KEY5_1", 0x1ed2, 16, [
      Field<"KEY5_1", 0, 16, Read>,
    ], "Bits 31:16 of OTP access key 5 (ECC)">,
    Register<"KEY5_2", 0x1ed4, 16, [
      Field<"KEY5_2", 0, 16, Read>,
    ], "Bits 47:32 of OTP access key 5 (ECC)">,
    Register<"KEY5_3", 0x1ed6, 16, [
      Field<"KEY5_3", 0, 16, Read>,
    ], "Bits 63:48 of OTP access key 5 (ECC)">,
    Register<"KEY5_4", 0x1ed8, 16, [
      Field<"KEY5_4", 0, 16, Read>,
    ], "Bits 79:64 of OTP access key 5 (ECC)">,
    Register<"KEY5_5", 0x1eda, 16, [
      Field<"KEY5_5", 0, 16, Read>,
    ], "Bits 95:80 of OTP access key 5 (ECC)">,
    Register<"KEY5_6", 0x1edc, 16, [
      Field<"KEY5_6", 0, 16, Read>,
    ], "Bits 111:96 of OTP access key 5 (ECC)">,
    Register<"KEY5_7", 0x1ede, 16, [
      Field<"KEY5_7", 0, 16, Read>,
    ], "Bits 127:112 of OTP access key 5 (ECC)">,
    Register<"KEY6_0", 0x1ee0, 16, [
      Field<"KEY6_0", 0, 16, Read>,
    ], "Bits 15:0 of OTP access key 6 (ECC)">,
    Register<"KEY6_1", 0x1ee2, 16, [
      Field<"KEY6_1", 0, 16, Read>,
    ], "Bits 31:16 of OTP access key 6 (ECC)">,
    Register<"KEY6_2", 0x1ee4, 16, [
      Field<"KEY6_2", 0, 16, Read>,
    ], "Bits 47:32 of OTP access key 6 (ECC)">,
    Register<"KEY6_3", 0x1ee6, 16, [
      Field<"KEY6_3", 0, 16, Read>,
    ], "Bits 63:48 of OTP access key 6 (ECC)">,
    Register<"KEY6_4", 0x1ee8, 16, [
      Field<"KEY6_4", 0, 16, Read>,
    ], "Bits 79:64 of OTP access key 6 (ECC)">,
    Register<"KEY6_5", 0x1eea, 16, [
      Field<"KEY6_5", 0, 16, Read>,
    ], "Bits 95:80 of OTP access key 6 (ECC)">,
    Register<"KEY6_6", 0x1eec, 16, [
      Field<"KEY6_6", 0, 16, Read>,
    ], "Bits 111:96 of OTP access key 6 (ECC)">,
    Register<"KEY6_7", 0x1eee, 16, [
      Field<"KEY6_7", 0, 16, Read>,
    ], "Bits 127:112 of OTP access key 6 (ECC)">,
  ];
}

class OTP_DATAInstance<string Name, int Base> : PeripheralInstance<Name, Base, OTP_DATAPeripheral>;
def OTP_DATA : OTP_DATAInstance<"OTP_DATA", 0x40130000>;

#endif // _PERIPHERALS_OTP_DATA_TD
