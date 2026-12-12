#ifndef _PERIPHERALS_EFUSE_TD
#define _PERIPHERALS_EFUSE_TD

include "base.td"

def EFUSEPeripheral : PeripheralType<"EFUSE", "eFuse Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"PGM_DATA0", 0x0, 32, [
      Field<"PGM_DATA_0", 0, 32, ReadWrite, "The content of the 0th 32-bit data to be programmed.">,
    ], "Register 0 that stores data to be programmed.">,
    Register<"PGM_DATA1", 0x4, 32, [
      Field<"PGM_DATA_1", 0, 32, ReadWrite, "The content of the 1st 32-bit data to be programmed.">,
    ], "Register 1 that stores data to be programmed.">,
    Register<"PGM_DATA2", 0x8, 32, [
      Field<"PGM_DATA_2", 0, 32, ReadWrite, "The content of the 2nd 32-bit data to be programmed.">,
    ], "Register 2 that stores data to be programmed.">,
    Register<"PGM_DATA3", 0xc, 32, [
      Field<"PGM_DATA_3", 0, 32, ReadWrite, "The content of the 3rd 32-bit data to be programmed.">,
    ], "Register 3 that stores data to be programmed.">,
    Register<"PGM_DATA4", 0x10, 32, [
      Field<"PGM_DATA_4", 0, 32, ReadWrite, "The content of the 4th 32-bit data to be programmed.">,
    ], "Register 4 that stores data to be programmed.">,
    Register<"PGM_DATA5", 0x14, 32, [
      Field<"PGM_DATA_5", 0, 32, ReadWrite, "The content of the 5th 32-bit data to be programmed.">,
    ], "Register 5 that stores data to be programmed.">,
    Register<"PGM_DATA6", 0x18, 32, [
      Field<"PGM_DATA_6", 0, 32, ReadWrite, "The content of the 6th 32-bit data to be programmed.">,
    ], "Register 6 that stores data to be programmed.">,
    Register<"PGM_DATA7", 0x1c, 32, [
      Field<"PGM_DATA_7", 0, 32, ReadWrite, "The content of the 7th 32-bit data to be programmed.">,
    ], "Register 7 that stores data to be programmed.">,
    Register<"PGM_CHECK_VALUE0", 0x20, 32, [
      Field<"PGM_RS_DATA_0", 0, 32, ReadWrite, "The content of the 0th 32-bit RS code to be programmed.">,
    ], "Register 0 that stores the RS code to be programmed.">,
    Register<"PGM_CHECK_VALUE1", 0x24, 32, [
      Field<"PGM_RS_DATA_1", 0, 32, ReadWrite, "The content of the 1st 32-bit RS code to be programmed.">,
    ], "Register 1 that stores the RS code to be programmed.">,
    Register<"PGM_CHECK_VALUE2", 0x28, 32, [
      Field<"PGM_RS_DATA_2", 0, 32, ReadWrite, "The content of the 2nd 32-bit RS code to be programmed.">,
    ], "Register 2 that stores the RS code to be programmed.">,
    Register<"RD_WR_DIS", 0x2c, 32, [
      Field<"WR_DIS", 0, 32, Read, "Disable programming of individual eFuses.">,
    ], "BLOCK0 data register 0.">,
    Register<"RD_REPEAT_DATA0", 0x30, 32, [
      Field<"RD_DIS", 0, 7, Read, "Set this bit to disable reading from BlOCK4-10.">,
      Field<"DIS_RTC_RAM_BOOT", 7, 1, Read, "Set this bit to disable boot from RTC RAM.">,
      Field<"DIS_ICACHE", 8, 1, Read, "Set this bit to disable Icache.">,
      Field<"DIS_DCACHE", 9, 1, Read, "Set this bit to disable Dcache.">,
      Field<"DIS_DOWNLOAD_ICACHE", 10, 1, Read, "Set this bit to disable Icache in download mode (boot_mode[3:0] is 0, 1, 2, 3, 6, 7).">,
      Field<"DIS_DOWNLOAD_DCACHE", 11, 1, Read, "Set this bit to disable Dcache in download mode ( boot_mode[3:0] is 0, 1, 2, 3, 6, 7).">,
      Field<"DIS_FORCE_DOWNLOAD", 12, 1, Read, "Set this bit to disable the function that forces chip into download mode.">,
      Field<"DIS_USB", 13, 1, Read, "Set this bit to disable USB function.">,
      Field<"DIS_CAN", 14, 1, Read, "Set this bit to disable CAN function.">,
      Field<"DIS_APP_CPU", 15, 1, Read, "Disable app cpu.">,
      Field<"SOFT_DIS_JTAG", 16, 3, Read, "Set these bits to disable JTAG in the soft way (odd number 1 means disable ). JTAG can be enabled in HMAC module.">,
      Field<"DIS_PAD_JTAG", 19, 1, Read, "Set this bit to disable JTAG in the hard way. JTAG is disabled permanently.">,
      Field<"DIS_DOWNLOAD_MANUAL_ENCRYPT", 20, 1, Read, "Set this bit to disable flash encryption when in download boot modes.">,
      Field<"USB_DREFH", 21, 2, Read, "Controls single-end input threshold vrefh, 1.76 V to 2 V with step of 80 mV, stored in eFuse.">,
      Field<"USB_DREFL", 23, 2, Read, "Controls single-end input threshold vrefl, 0.8 V to 1.04 V with step of 80 mV, stored in eFuse.">,
      Field<"USB_EXCHG_PINS", 25, 1, Read, "Set this bit to exchange USB D+ and D- pins.">,
      Field<"EXT_PHY_ENABLE", 26, 1, Read, "Set this bit to enable external PHY.">,
      Field<"BTLC_GPIO_ENABLE", 27, 2, Read, "Bluetooth GPIO signal output security level control.">,
      Field<"VDD_SPI_MODECURLIM", 29, 1, Read, "SPI regulator switches current limit mode.">,
      Field<"VDD_SPI_DREFH", 30, 2, Read, "SPI regulator high voltage reference.">,
    ], "BLOCK0 data register 1.">,
    Register<"RD_REPEAT_DATA1", 0x34, 32, [
      Field<"VDD_SPI_DREFM", 0, 2, Read, "SPI regulator medium voltage reference.">,
      Field<"VDD_SPI_DREFL", 2, 2, Read, "SPI regulator low voltage reference.">,
      Field<"VDD_SPI_XPD", 4, 1, Read, "SPI regulator power up signal.">,
      Field<"VDD_SPI_TIEH", 5, 1, Read, "SPI regulator output is short connected to VDD3P3_RTC_IO.">,
      Field<"VDD_SPI_FORCE", 6, 1, Read, "Set this bit and force to use the configuration of eFuse to configure VDD_SPI.">,
      Field<"VDD_SPI_EN_INIT", 7, 1, Read, "Set SPI regulator to 0 to configure init[1:0]=0.">,
      Field<"VDD_SPI_ENCURLIM", 8, 1, Read, "Set SPI regulator to 1 to enable output current limit.">,
      Field<"VDD_SPI_DCURLIM", 9, 3, Read, "Tunes the current limit threshold of SPI regulator when tieh=0, about 800 mA/(8+d).">,
      Field<"VDD_SPI_INIT", 12, 2, Read, "Adds resistor from LDO output to ground. 0: no resistance 1: 6 K 2: 4 K 3: 2 K.">,
      Field<"VDD_SPI_DCAP", 14, 2, Read, "Prevents SPI regulator from overshoot.">,
      Field<"WDT_DELAY_SEL", 16, 2, Read, "Selects RTC watchdog timeout threshold, in unit of slow clock cycle. 0: 40000. 1: 80000. 2: 160000. 3:320000.">,
      Field<"SPI_BOOT_CRYPT_CNT", 18, 3, Read, "Set this bit to enable SPI boot encrypt/decrypt. Odd number of 1: enable. even number of 1: disable.">,
      Field<"SECURE_BOOT_KEY_REVOKE0", 21, 1, Read, "Set this bit to enable revoking first secure boot key.">,
      Field<"SECURE_BOOT_KEY_REVOKE1", 22, 1, Read, "Set this bit to enable revoking second secure boot key.">,
      Field<"SECURE_BOOT_KEY_REVOKE2", 23, 1, Read, "Set this bit to enable revoking third secure boot key.">,
      Field<"KEY_PURPOSE_0", 24, 4, Read, "Purpose of Key0.">,
      Field<"KEY_PURPOSE_1", 28, 4, Read, "Purpose of Key1.">,
    ], "BLOCK0 data register 2.">,
    Register<"RD_REPEAT_DATA2", 0x38, 32, [
      Field<"KEY_PURPOSE_2", 0, 4, Read, "Purpose of Key2.">,
      Field<"KEY_PURPOSE_3", 4, 4, Read, "Purpose of Key3.">,
      Field<"KEY_PURPOSE_4", 8, 4, Read, "Purpose of Key4.">,
      Field<"KEY_PURPOSE_5", 12, 4, Read, "Purpose of Key5.">,
      Field<"RPT4_RESERVED0", 16, 4, Read, "Reserved (used for four backups method).">,
      Field<"SECURE_BOOT_EN", 20, 1, Read, "Set this bit to enable secure boot.">,
      Field<"SECURE_BOOT_AGGRESSIVE_REVOKE", 21, 1, Read, "Set this bit to enable revoking aggressive secure boot.">,
      Field<"DIS_USB_JTAG", 22, 1, Read, "Set this bit to disable function of usb switch to jtag in module of usb device.">,
      Field<"DIS_USB_DEVICE", 23, 1, Read, "Set this bit to disable usb device.">,
      Field<"STRAP_JTAG_SEL", 24, 1, Read, "Set this bit to enable selection between usb_to_jtag and pad_to_jtag through strapping gpio10 when both reg_dis_usb_jtag and reg_dis_pad_jtag are equal to 0.">,
      Field<"USB_PHY_SEL", 25, 1, Read, "This bit is used to switch internal PHY and external PHY for USB OTG and USB Device. 0: internal PHY is assigned to USB Device while external PHY is assigned to USB OTG. 1: internal PHY is assigned to USB OTG while external PHY is assigned to USB Device.">,
      Field<"POWER_GLITCH_DSENSE", 26, 2, Read, "Sample delay configuration of power glitch.">,
      Field<"FLASH_TPUW", 28, 4, Read, "Configures flash waiting time after power-up, in unit of ms. If the value is less than 15, the waiting time is the configurable value. Otherwise, the waiting time is twice the configurable value.">,
    ], "BLOCK0 data register 3.">,
    Register<"RD_REPEAT_DATA3", 0x3c, 32, [
      Field<"DIS_DOWNLOAD_MODE", 0, 1, Read, "Set this bit to disable download mode (boot_mode[3:0] = 0, 1, 2, 3, 6, 7).">,
      Field<"DIS_LEGACY_SPI_BOOT", 1, 1, Read, "Set this bit to disable Legacy SPI boot mode (boot_mode[3:0] = 4).">,
      Field<"UART_PRINT_CHANNEL", 2, 1, Read, "Selectes the default UART print channel. 0: UART0. 1: UART1.">,
      Field<"FLASH_ECC_MODE", 3, 1, Read, "Set ECC mode in ROM, 0: ROM would Enable Flash ECC 16to18 byte mode. 1:ROM would use 16to17 byte mode.">,
      Field<"DIS_USB_DOWNLOAD_MODE", 4, 1, Read, "Set this bit to disable UART download mode through USB.">,
      Field<"ENABLE_SECURITY_DOWNLOAD", 5, 1, Read, "Set this bit to enable secure UART download mode.">,
      Field<"UART_PRINT_CONTROL", 6, 2, Read, "Set the default UARTboot message output mode. 00: Enabled. 01: Enabled when GPIO8 is low at reset. 10: Enabled when GPIO8 is high at reset. 11:disabled.">,
      Field<"PIN_POWER_SELECTION", 8, 1, Read, "GPIO33-GPIO37 power supply selection in ROM code. 0: VDD3P3_CPU. 1: VDD_SPI.">,
      Field<"FLASH_TYPE", 9, 1, Read, "Set the maximum lines of SPI flash. 0: four lines. 1: eight lines.">,
      Field<"FLASH_PAGE_SIZE", 10, 2, Read, "Set Flash page size.">,
      Field<"FLASH_ECC_EN", 12, 1, Read, "Set 1 to enable ECC for flash boot.">,
      Field<"FORCE_SEND_RESUME", 13, 1, Read, "Set this bit to force ROM code to send a resume command during SPI boot.">,
      Field<"SECURE_VERSION", 14, 16, Read, "Secure version (used by ESP-IDF anti-rollback feature).">,
      Field<"POWERGLITCH_EN", 30, 1, Read, "Set this bit to enable power glitch function.">,
      Field<"RPT4_RESERVED1", 31, 1, Read, "Reserved (used for four backups method).">,
    ], "BLOCK0 data register 4.">,
    Register<"RD_REPEAT_DATA4", 0x40, 32, [
      Field<"RPT4_RESERVED2", 0, 24, Read, "Reserved (used for four backups method).">,
    ], "BLOCK0 data register 5.">,
    Register<"RD_MAC_SPI_SYS_0", 0x44, 32, [
      Field<"MAC_0", 0, 32, Read, "Stores the low 32 bits of MAC address.">,
    ], "BLOCK1 data register 0.">,
    Register<"RD_MAC_SPI_SYS_1", 0x48, 32, [
      Field<"MAC_1", 0, 16, Read, "Stores the high 16 bits of MAC address.">,
      Field<"SPI_PAD_CONF_0", 16, 16, Read, "Stores the zeroth part of SPI_PAD_CONF.">,
    ], "BLOCK1 data register 1.">,
    Register<"RD_MAC_SPI_SYS_2", 0x4c, 32, [
      Field<"SPI_PAD_CONF_1", 0, 32, Read, "Stores the first part of SPI_PAD_CONF.">,
    ], "BLOCK1 data register 2.">,
    Register<"RD_MAC_SPI_SYS_3", 0x50, 32, [
      Field<"SPI_PAD_CONF_2", 0, 18, Read, "Stores the second part of SPI_PAD_CONF.">,
      Field<"SYS_DATA_PART0_0", 18, 14, Read, "Stores the fist 14 bits of the zeroth part of system data.">,
    ], "BLOCK1 data register 3.">,
    Register<"RD_MAC_SPI_SYS_4", 0x54, 32, [
      Field<"SYS_DATA_PART0_1", 0, 32, Read, "Stores the fist 32 bits of the zeroth part of system data.">,
    ], "BLOCK1 data register 4.">,
    Register<"RD_MAC_SPI_SYS_5", 0x58, 32, [
      Field<"SYS_DATA_PART0_2", 0, 32, Read, "Stores the second 32 bits of the zeroth part of system data.">,
    ], "BLOCK1 data register 5.">,
    Register<"RD_SYS_PART1_DATA0", 0x5c, 32, [
      Field<"SYS_DATA_PART1_0", 0, 32, Read, "Stores the zeroth 32 bits of the first part of system data.">,
    ], "Register 0 of BLOCK2 (system).">,
    Register<"RD_SYS_PART1_DATA1", 0x60, 32, [
      Field<"SYS_DATA_PART1_1", 0, 32, Read, "Stores the first 32 bits of the first part of system data.">,
    ], "Register 1 of BLOCK2 (system).">,
    Register<"RD_SYS_PART1_DATA2", 0x64, 32, [
      Field<"SYS_DATA_PART1_2", 0, 32, Read, "Stores the second 32 bits of the first part of system data.">,
    ], "Register 2 of BLOCK2 (system).">,
    Register<"RD_SYS_PART1_DATA3", 0x68, 32, [
      Field<"SYS_DATA_PART1_3", 0, 32, Read, "Stores the third 32 bits of the first part of system data.">,
    ], "Register 3 of BLOCK2 (system).">,
    Register<"RD_SYS_PART1_DATA4", 0x6c, 32, [
      Field<"SYS_DATA_PART1_4", 0, 32, Read, "Stores the fourth 32 bits of the first part of system data.">,
    ], "Register 4 of BLOCK2 (system).">,
    Register<"RD_SYS_PART1_DATA5", 0x70, 32, [
      Field<"SYS_DATA_PART1_5", 0, 32, Read, "Stores the fifth 32 bits of the first part of system data.">,
    ], "Register 5 of BLOCK2 (system).">,
    Register<"RD_SYS_PART1_DATA6", 0x74, 32, [
      Field<"SYS_DATA_PART1_6", 0, 32, Read, "Stores the sixth 32 bits of the first part of system data.">,
    ], "Register 6 of BLOCK2 (system).">,
    Register<"RD_SYS_PART1_DATA7", 0x78, 32, [
      Field<"SYS_DATA_PART1_7", 0, 32, Read, "Stores the seventh 32 bits of the first part of system data.">,
    ], "Register 7 of BLOCK2 (system).">,
    Register<"RD_USR_DATA0", 0x7c, 32, [
      Field<"USR_DATA0", 0, 32, Read, "Stores the zeroth 32 bits of BLOCK3 (user).">,
    ], "Register 0 of BLOCK3 (user).">,
    Register<"RD_USR_DATA1", 0x80, 32, [
      Field<"USR_DATA1", 0, 32, Read, "Stores the first 32 bits of BLOCK3 (user).">,
    ], "Register 1 of BLOCK3 (user).">,
    Register<"RD_USR_DATA2", 0x84, 32, [
      Field<"USR_DATA2", 0, 32, Read, "Stores the second 32 bits of BLOCK3 (user).">,
    ], "Register 2 of BLOCK3 (user).">,
    Register<"RD_USR_DATA3", 0x88, 32, [
      Field<"USR_DATA3", 0, 32, Read, "Stores the third 32 bits of BLOCK3 (user).">,
    ], "Register 3 of BLOCK3 (user).">,
    Register<"RD_USR_DATA4", 0x8c, 32, [
      Field<"USR_DATA4", 0, 32, Read, "Stores the fourth 32 bits of BLOCK3 (user).">,
    ], "Register 4 of BLOCK3 (user).">,
    Register<"RD_USR_DATA5", 0x90, 32, [
      Field<"USR_DATA5", 0, 32, Read, "Stores the fifth 32 bits of BLOCK3 (user).">,
    ], "Register 5 of BLOCK3 (user).">,
    Register<"RD_USR_DATA6", 0x94, 32, [
      Field<"USR_DATA6", 0, 32, Read, "Stores the sixth 32 bits of BLOCK3 (user).">,
    ], "Register 6 of BLOCK3 (user).">,
    Register<"RD_USR_DATA7", 0x98, 32, [
      Field<"USR_DATA7", 0, 32, Read, "Stores the seventh 32 bits of BLOCK3 (user).">,
    ], "Register 7 of BLOCK3 (user).">,
    Register<"RD_KEY0_DATA0", 0x9c, 32, [
      Field<"KEY0_DATA0", 0, 32, Read, "Stores the zeroth 32 bits of KEY0.">,
    ], "Register 0 of BLOCK4 (KEY0).">,
    Register<"RD_KEY0_DATA1", 0xa0, 32, [
      Field<"KEY0_DATA1", 0, 32, Read, "Stores the first 32 bits of KEY0.">,
    ], "Register 1 of BLOCK4 (KEY0).">,
    Register<"RD_KEY0_DATA2", 0xa4, 32, [
      Field<"KEY0_DATA2", 0, 32, Read, "Stores the second 32 bits of KEY0.">,
    ], "Register 2 of BLOCK4 (KEY0).">,
    Register<"RD_KEY0_DATA3", 0xa8, 32, [
      Field<"KEY0_DATA3", 0, 32, Read, "Stores the third 32 bits of KEY0.">,
    ], "Register 3 of BLOCK4 (KEY0).">,
    Register<"RD_KEY0_DATA4", 0xac, 32, [
      Field<"KEY0_DATA4", 0, 32, Read, "Stores the fourth 32 bits of KEY0.">,
    ], "Register 4 of BLOCK4 (KEY0).">,
    Register<"RD_KEY0_DATA5", 0xb0, 32, [
      Field<"KEY0_DATA5", 0, 32, Read, "Stores the fifth 32 bits of KEY0.">,
    ], "Register 5 of BLOCK4 (KEY0).">,
    Register<"RD_KEY0_DATA6", 0xb4, 32, [
      Field<"KEY0_DATA6", 0, 32, Read, "Stores the sixth 32 bits of KEY0.">,
    ], "Register 6 of BLOCK4 (KEY0).">,
    Register<"RD_KEY0_DATA7", 0xb8, 32, [
      Field<"KEY0_DATA7", 0, 32, Read, "Stores the seventh 32 bits of KEY0.">,
    ], "Register 7 of BLOCK4 (KEY0).">,
    Register<"RD_KEY1_DATA0", 0xbc, 32, [
      Field<"KEY1_DATA0", 0, 32, Read, "Stores the zeroth 32 bits of KEY1.">,
    ], "Register 0 of BLOCK5 (KEY1).">,
    Register<"RD_KEY1_DATA1", 0xc0, 32, [
      Field<"KEY1_DATA1", 0, 32, Read, "Stores the first 32 bits of KEY1.">,
    ], "Register 1 of BLOCK5 (KEY1).">,
    Register<"RD_KEY1_DATA2", 0xc4, 32, [
      Field<"KEY1_DATA2", 0, 32, Read, "Stores the second 32 bits of KEY1.">,
    ], "Register 2 of BLOCK5 (KEY1).">,
    Register<"RD_KEY1_DATA3", 0xc8, 32, [
      Field<"KEY1_DATA3", 0, 32, Read, "Stores the third 32 bits of KEY1.">,
    ], "Register 3 of BLOCK5 (KEY1).">,
    Register<"RD_KEY1_DATA4", 0xcc, 32, [
      Field<"KEY1_DATA4", 0, 32, Read, "Stores the fourth 32 bits of KEY1.">,
    ], "Register 4 of BLOCK5 (KEY1).">,
    Register<"RD_KEY1_DATA5", 0xd0, 32, [
      Field<"KEY1_DATA5", 0, 32, Read, "Stores the fifth 32 bits of KEY1.">,
    ], "Register 5 of BLOCK5 (KEY1).">,
    Register<"RD_KEY1_DATA6", 0xd4, 32, [
      Field<"KEY1_DATA6", 0, 32, Read, "Stores the sixth 32 bits of KEY1.">,
    ], "Register 6 of BLOCK5 (KEY1).">,
    Register<"RD_KEY1_DATA7", 0xd8, 32, [
      Field<"KEY1_DATA7", 0, 32, Read, "Stores the seventh 32 bits of KEY1.">,
    ], "Register 7 of BLOCK5 (KEY1).">,
    Register<"RD_KEY2_DATA0", 0xdc, 32, [
      Field<"KEY2_DATA0", 0, 32, Read, "Stores the zeroth 32 bits of KEY2.">,
    ], "Register 0 of BLOCK6 (KEY2).">,
    Register<"RD_KEY2_DATA1", 0xe0, 32, [
      Field<"KEY2_DATA1", 0, 32, Read, "Stores the first 32 bits of KEY2.">,
    ], "Register 1 of BLOCK6 (KEY2).">,
    Register<"RD_KEY2_DATA2", 0xe4, 32, [
      Field<"KEY2_DATA2", 0, 32, Read, "Stores the second 32 bits of KEY2.">,
    ], "Register 2 of BLOCK6 (KEY2).">,
    Register<"RD_KEY2_DATA3", 0xe8, 32, [
      Field<"KEY2_DATA3", 0, 32, Read, "Stores the third 32 bits of KEY2.">,
    ], "Register 3 of BLOCK6 (KEY2).">,
    Register<"RD_KEY2_DATA4", 0xec, 32, [
      Field<"KEY2_DATA4", 0, 32, Read, "Stores the fourth 32 bits of KEY2.">,
    ], "Register 4 of BLOCK6 (KEY2).">,
    Register<"RD_KEY2_DATA5", 0xf0, 32, [
      Field<"KEY2_DATA5", 0, 32, Read, "Stores the fifth 32 bits of KEY2.">,
    ], "Register 5 of BLOCK6 (KEY2).">,
    Register<"RD_KEY2_DATA6", 0xf4, 32, [
      Field<"KEY2_DATA6", 0, 32, Read, "Stores the sixth 32 bits of KEY2.">,
    ], "Register 6 of BLOCK6 (KEY2).">,
    Register<"RD_KEY2_DATA7", 0xf8, 32, [
      Field<"KEY2_DATA7", 0, 32, Read, "Stores the seventh 32 bits of KEY2.">,
    ], "Register 7 of BLOCK6 (KEY2).">,
    Register<"RD_KEY3_DATA0", 0xfc, 32, [
      Field<"KEY3_DATA0", 0, 32, Read, "Stores the zeroth 32 bits of KEY3.">,
    ], "Register 0 of BLOCK7 (KEY3).">,
    Register<"RD_KEY3_DATA1", 0x100, 32, [
      Field<"KEY3_DATA1", 0, 32, Read, "Stores the first 32 bits of KEY3.">,
    ], "Register 1 of BLOCK7 (KEY3).">,
    Register<"RD_KEY3_DATA2", 0x104, 32, [
      Field<"KEY3_DATA2", 0, 32, Read, "Stores the second 32 bits of KEY3.">,
    ], "Register 2 of BLOCK7 (KEY3).">,
    Register<"RD_KEY3_DATA3", 0x108, 32, [
      Field<"KEY3_DATA3", 0, 32, Read, "Stores the third 32 bits of KEY3.">,
    ], "Register 3 of BLOCK7 (KEY3).">,
    Register<"RD_KEY3_DATA4", 0x10c, 32, [
      Field<"KEY3_DATA4", 0, 32, Read, "Stores the fourth 32 bits of KEY3.">,
    ], "Register 4 of BLOCK7 (KEY3).">,
    Register<"RD_KEY3_DATA5", 0x110, 32, [
      Field<"KEY3_DATA5", 0, 32, Read, "Stores the fifth 32 bits of KEY3.">,
    ], "Register 5 of BLOCK7 (KEY3).">,
    Register<"RD_KEY3_DATA6", 0x114, 32, [
      Field<"KEY3_DATA6", 0, 32, Read, "Stores the sixth 32 bits of KEY3.">,
    ], "Register 6 of BLOCK7 (KEY3).">,
    Register<"RD_KEY3_DATA7", 0x118, 32, [
      Field<"KEY3_DATA7", 0, 32, Read, "Stores the seventh 32 bits of KEY3.">,
    ], "Register 7 of BLOCK7 (KEY3).">,
    Register<"RD_KEY4_DATA0", 0x11c, 32, [
      Field<"KEY4_DATA0", 0, 32, Read, "Stores the zeroth 32 bits of KEY4.">,
    ], "Register 0 of BLOCK8 (KEY4).">,
    Register<"RD_KEY4_DATA1", 0x120, 32, [
      Field<"KEY4_DATA1", 0, 32, Read, "Stores the first 32 bits of KEY4.">,
    ], "Register 1 of BLOCK8 (KEY4).">,
    Register<"RD_KEY4_DATA2", 0x124, 32, [
      Field<"KEY4_DATA2", 0, 32, Read, "Stores the second 32 bits of KEY4.">,
    ], "Register 2 of BLOCK8 (KEY4).">,
    Register<"RD_KEY4_DATA3", 0x128, 32, [
      Field<"KEY4_DATA3", 0, 32, Read, "Stores the third 32 bits of KEY4.">,
    ], "Register 3 of BLOCK8 (KEY4).">,
    Register<"RD_KEY4_DATA4", 0x12c, 32, [
      Field<"KEY4_DATA4", 0, 32, Read, "Stores the fourth 32 bits of KEY4.">,
    ], "Register 4 of BLOCK8 (KEY4).">,
    Register<"RD_KEY4_DATA5", 0x130, 32, [
      Field<"KEY4_DATA5", 0, 32, Read, "Stores the fifth 32 bits of KEY4.">,
    ], "Register 5 of BLOCK8 (KEY4).">,
    Register<"RD_KEY4_DATA6", 0x134, 32, [
      Field<"KEY4_DATA6", 0, 32, Read, "Stores the sixth 32 bits of KEY4.">,
    ], "Register 6 of BLOCK8 (KEY4).">,
    Register<"RD_KEY4_DATA7", 0x138, 32, [
      Field<"KEY4_DATA7", 0, 32, Read, "Stores the seventh 32 bits of KEY4.">,
    ], "Register 7 of BLOCK8 (KEY4).">,
    Register<"RD_KEY5_DATA0", 0x13c, 32, [
      Field<"KEY5_DATA0", 0, 32, Read, "Stores the zeroth 32 bits of KEY5.">,
    ], "Register 0 of BLOCK9 (KEY5).">,
    Register<"RD_KEY5_DATA1", 0x140, 32, [
      Field<"KEY5_DATA1", 0, 32, Read, "Stores the first 32 bits of KEY5.">,
    ], "Register 1 of BLOCK9 (KEY5).">,
    Register<"RD_KEY5_DATA2", 0x144, 32, [
      Field<"KEY5_DATA2", 0, 32, Read, "Stores the second 32 bits of KEY5.">,
    ], "Register 2 of BLOCK9 (KEY5).">,
    Register<"RD_KEY5_DATA3", 0x148, 32, [
      Field<"KEY5_DATA3", 0, 32, Read, "Stores the third 32 bits of KEY5.">,
    ], "Register 3 of BLOCK9 (KEY5).">,
    Register<"RD_KEY5_DATA4", 0x14c, 32, [
      Field<"KEY5_DATA4", 0, 32, Read, "Stores the fourth 32 bits of KEY5.">,
    ], "Register 4 of BLOCK9 (KEY5).">,
    Register<"RD_KEY5_DATA5", 0x150, 32, [
      Field<"KEY5_DATA5", 0, 32, Read, "Stores the fifth 32 bits of KEY5.">,
    ], "Register 5 of BLOCK9 (KEY5).">,
    Register<"RD_KEY5_DATA6", 0x154, 32, [
      Field<"KEY5_DATA6", 0, 32, Read, "Stores the sixth 32 bits of KEY5.">,
    ], "Register 6 of BLOCK9 (KEY5).">,
    Register<"RD_KEY5_DATA7", 0x158, 32, [
      Field<"KEY5_DATA7", 0, 32, Read, "Stores the seventh 32 bits of KEY5.">,
    ], "Register 7 of BLOCK9 (KEY5).">,
    Register<"RD_SYS_PART2_DATA0", 0x15c, 32, [
      Field<"SYS_DATA_PART2_0", 0, 32, Read, "Stores the 0th 32 bits of the 2nd part of system data.">,
    ], "Register 0 of BLOCK10 (system).">,
    Register<"RD_SYS_PART2_DATA1", 0x160, 32, [
      Field<"SYS_DATA_PART2_1", 0, 32, Read, "Stores the 1st 32 bits of the 2nd part of system data.">,
    ], "Register 1 of BLOCK9 (KEY5).">,
    Register<"RD_SYS_PART2_DATA2", 0x164, 32, [
      Field<"SYS_DATA_PART2_2", 0, 32, Read, "Stores the 2nd 32 bits of the 2nd part of system data.">,
    ], "Register 2 of BLOCK10 (system).">,
    Register<"RD_SYS_PART2_DATA3", 0x168, 32, [
      Field<"SYS_DATA_PART2_3", 0, 32, Read, "Stores the 3rd 32 bits of the 2nd part of system data.">,
    ], "Register 3 of BLOCK10 (system).">,
    Register<"RD_SYS_PART2_DATA4", 0x16c, 32, [
      Field<"SYS_DATA_PART2_4", 0, 32, Read, "Stores the 4th 32 bits of the 2nd part of system data.">,
    ], "Register 4 of BLOCK10 (system).">,
    Register<"RD_SYS_PART2_DATA5", 0x170, 32, [
      Field<"SYS_DATA_PART2_5", 0, 32, Read, "Stores the 5th 32 bits of the 2nd part of system data.">,
    ], "Register 5 of BLOCK10 (system).">,
    Register<"RD_SYS_PART2_DATA6", 0x174, 32, [
      Field<"SYS_DATA_PART2_6", 0, 32, Read, "Stores the 6th 32 bits of the 2nd part of system data.">,
    ], "Register 6 of BLOCK10 (system).">,
    Register<"RD_SYS_PART2_DATA7", 0x178, 32, [
      Field<"SYS_DATA_PART2_7", 0, 32, Read, "Stores the 7th 32 bits of the 2nd part of system data.">,
    ], "Register 7 of BLOCK10 (system).">,
    Register<"RD_REPEAT_ERR0", 0x17c, 32, [
      Field<"RD_DIS_ERR", 0, 7, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_RTC_RAM_BOOT_ERR", 7, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_ICACHE_ERR", 8, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_DCACHE_ERR", 9, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_DOWNLOAD_ICACHE_ERR", 10, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_DOWNLOAD_DCACHE_ERR", 11, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_FORCE_DOWNLOAD_ERR", 12, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_USB_ERR", 13, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_CAN_ERR", 14, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_APP_CPU_ERR", 15, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"SOFT_DIS_JTAG_ERR", 16, 3, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_PAD_JTAG_ERR", 19, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_DOWNLOAD_MANUAL_ENCRYPT_ERR", 20, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"USB_DREFH_ERR", 21, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"USB_DREFL_ERR", 23, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"USB_EXCHG_PINS_ERR", 25, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"EXT_PHY_ENABLE_ERR", 26, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"BTLC_GPIO_ENABLE_ERR", 27, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"VDD_SPI_MODECURLIM_ERR", 29, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"VDD_SPI_DREFH_ERR", 30, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
    ], "Programming error record register 0 of BLOCK0.">,
    Register<"RD_REPEAT_ERR1", 0x180, 32, [
      Field<"VDD_SPI_DREFM_ERR", 0, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"VDD_SPI_DREFL_ERR", 2, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"VDD_SPI_XPD_ERR", 4, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"VDD_SPI_TIEH_ERR", 5, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"VDD_SPI_FORCE_ERR", 6, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"VDD_SPI_EN_INIT_ERR", 7, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"VDD_SPI_ENCURLIM_ERR", 8, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"VDD_SPI_DCURLIM_ERR", 9, 3, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"VDD_SPI_INIT_ERR", 12, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"VDD_SPI_DCAP_ERR", 14, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"WDT_DELAY_SEL_ERR", 16, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"SPI_BOOT_CRYPT_CNT_ERR", 18, 3, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"SECURE_BOOT_KEY_REVOKE0_ERR", 21, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"SECURE_BOOT_KEY_REVOKE1_ERR", 22, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"SECURE_BOOT_KEY_REVOKE2_ERR", 23, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"KEY_PURPOSE_0_ERR", 24, 4, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"KEY_PURPOSE_1_ERR", 28, 4, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
    ], "Programming error record register 1 of BLOCK0.">,
    Register<"RD_REPEAT_ERR2", 0x184, 32, [
      Field<"KEY_PURPOSE_2_ERR", 0, 4, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"KEY_PURPOSE_3_ERR", 4, 4, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"KEY_PURPOSE_4_ERR", 8, 4, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"KEY_PURPOSE_5_ERR", 12, 4, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"RPT4_RESERVED0_ERR", 16, 4, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"SECURE_BOOT_EN_ERR", 20, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"SECURE_BOOT_AGGRESSIVE_REVOKE_ERR", 21, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_USB_JTAG_ERR", 22, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_USB_DEVICE_ERR", 23, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"STRAP_JTAG_SEL_ERR", 24, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"USB_PHY_SEL_ERR", 25, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"POWER_GLITCH_DSENSE_ERR", 26, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"FLASH_TPUW_ERR", 28, 4, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
    ], "Programming error record register 2 of BLOCK0.">,
    Register<"RD_REPEAT_ERR3", 0x188, 32, [
      Field<"DIS_DOWNLOAD_MODE_ERR", 0, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_LEGACY_SPI_BOOT_ERR", 1, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"UART_PRINT_CHANNEL_ERR", 2, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"FLASH_ECC_MODE_ERR", 3, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"DIS_USB_DOWNLOAD_MODE_ERR", 4, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"ENABLE_SECURITY_DOWNLOAD_ERR", 5, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"UART_PRINT_CONTROL_ERR", 6, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"PIN_POWER_SELECTION_ERR", 8, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"FLASH_TYPE_ERR", 9, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"FLASH_PAGE_SIZE_ERR", 10, 2, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"FLASH_ECC_EN_ERR", 12, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"FORCE_SEND_RESUME_ERR", 13, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"SECURE_VERSION_ERR", 14, 16, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"POWERGLITCH_EN_ERR", 30, 1, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
      Field<"RPT4_RESERVED1_ERR", 31, 1, Read, "Reserved.">,
    ], "Programming error record register 3 of BLOCK0.">,
    Register<"RD_REPEAT_ERR4", 0x190, 32, [
      Field<"RPT4_RESERVED2_ERR", 0, 24, Read, "If any bits in this filed are 1, then it indicates a programming error.">,
    ], "Programming error record register 4 of BLOCK0.">,
    Register<"RD_RS_ERR0", 0x1c0, 32, [
      Field<"MAC_SPI_8M_ERR_NUM", 0, 3, Read, "The value of this signal means the number of error bytes.">,
      Field<"MAC_SPI_8M_FAIL", 3, 1, Read, "0: Means no failure and that the data of MAC_SPI_8M is reliable 1: Means that programming user data failed and the number of error bytes is over 6.">,
      Field<"SYS_PART1_NUM", 4, 3, Read, "The value of this signal means the number of error bytes.">,
      Field<"SYS_PART1_FAIL", 7, 1, Read, "0: Means no failure and that the data of system part1 is reliable 1: Means that programming user data failed and the number of error bytes is over 6.">,
      Field<"USR_DATA_ERR_NUM", 8, 3, Read, "The value of this signal means the number of error bytes.">,
      Field<"USR_DATA_FAIL", 11, 1, Read, "0: Means no failure and that the user data is reliable 1: Means that programming user data failed and the number of error bytes is over 6.">,
      Field<"KEY0_ERR_NUM", 12, 3, Read, "The value of this signal means the number of error bytes.">,
      Field<"KEY0_FAIL", 15, 1, Read, "0: Means no failure and that the data of key0 is reliable 1: Means that programming key0 failed and the number of error bytes is over 6.">,
      Field<"KEY1_ERR_NUM", 16, 3, Read, "The value of this signal means the number of error bytes.">,
      Field<"KEY1_FAIL", 19, 1, Read, "0: Means no failure and that the data of key1 is reliable 1: Means that programming key1 failed and the number of error bytes is over 6.">,
      Field<"KEY2_ERR_NUM", 20, 3, Read, "The value of this signal means the number of error bytes.">,
      Field<"KEY2_FAIL", 23, 1, Read, "0: Means no failure and that the data of key2 is reliable 1: Means that programming key2 failed and the number of error bytes is over 6.">,
      Field<"KEY3_ERR_NUM", 24, 3, Read, "The value of this signal means the number of error bytes.">,
      Field<"KEY3_FAIL", 27, 1, Read, "0: Means no failure and that the data of key3 is reliable 1: Means that programming key3 failed and the number of error bytes is over 6.">,
      Field<"KEY4_ERR_NUM", 28, 3, Read, "The value of this signal means the number of error bytes.">,
      Field<"KEY4_FAIL", 31, 1, Read, "0: Means no failure and that the data of key4 is reliable 1: Means that programming key4 failed and the number of error bytes is over 6.">,
    ], "Programming error record register 0 of BLOCK1-10.">,
    Register<"RD_RS_ERR1", 0x1c4, 32, [
      Field<"KEY5_ERR_NUM", 0, 3, Read, "The value of this signal means the number of error bytes.">,
      Field<"KEY5_FAIL", 3, 1, Read, "0: Means no failure and that the data of KEY5 is reliable 1: Means that programming user data failed and the number of error bytes is over 6.">,
      Field<"SYS_PART2_ERR_NUM", 4, 3, Read, "The value of this signal means the number of error bytes.">,
      Field<"SYS_PART2_FAIL", 7, 1, Read, "0: Means no failure and that the data of system part2 is reliable 1: Means that programming user data failed and the number of error bytes is over 6.">,
    ], "Programming error record register 1 of BLOCK1-10.">,
    Register<"CLK", 0x1c8, 32, [
      Field<"EFUSE_MEM_FORCE_PD", 0, 1, ReadWrite, "Set this bit to force eFuse SRAM into power-saving mode.">,
      Field<"MEM_CLK_FORCE_ON", 1, 1, ReadWrite, "Set this bit and force to activate clock signal of eFuse SRAM.">,
      Field<"EFUSE_MEM_FORCE_PU", 2, 1, ReadWrite, "Set this bit to force eFuse SRAM into working mode.">,
      Field<"EN", 16, 1, ReadWrite, "Set this bit and force to enable clock signal of eFuse memory.">,
    ], "eFuse clcok configuration register.">,
    Register<"CONF", 0x1cc, 32, [
      Field<"OP_CODE", 0, 16, ReadWrite, "0x5A5A: Operate programming command 0x5AA5: Operate read command.">,
    ], "eFuse operation mode configuraiton register">,
    Register<"STATUS", 0x1d0, 32, [
      Field<"STATE", 0, 4, Read, "Indicates the state of the eFuse state machine.">,
      Field<"OTP_LOAD_SW", 4, 1, Read, "The value of OTP_LOAD_SW.">,
      Field<"OTP_VDDQ_C_SYNC2", 5, 1, Read, "The value of OTP_VDDQ_C_SYNC2.">,
      Field<"OTP_STROBE_SW", 6, 1, Read, "The value of OTP_STROBE_SW.">,
      Field<"OTP_CSB_SW", 7, 1, Read, "The value of OTP_CSB_SW.">,
      Field<"OTP_PGENB_SW", 8, 1, Read, "The value of OTP_PGENB_SW.">,
      Field<"OTP_VDDQ_IS_SW", 9, 1, Read, "The value of OTP_VDDQ_IS_SW.">,
      Field<"REPEAT_ERR_CNT", 10, 8, Read, "Indicates the number of error bits during programming BLOCK0.">,
    ], "eFuse status register.">,
    Register<"CMD", 0x1d4, 32, [
      Field<"READ_CMD", 0, 1, ReadWriteOneToSet, "Set this bit to send read command.">,
      Field<"PGM_CMD", 1, 1, ReadWriteOneToSet, "Set this bit to send programming command.">,
      Field<"BLK_NUM", 2, 4, ReadWrite, "The serial number of the block to be programmed. Value 0-10 corresponds to block number 0-10, respectively.">,
    ], "eFuse command register.">,
    Register<"INT_RAW", 0x1d8, 32, [
      Field<"READ_DONE_INT_RAW", 0, 1, ReadWriteOneToClear, "The raw bit signal for read_done interrupt.">,
      Field<"PGM_DONE_INT_RAW", 1, 1, ReadWriteOneToClear, "The raw bit signal for pgm_done interrupt.">,
    ], "eFuse raw interrupt register.">,
    Register<"INT_ST", 0x1dc, 32, [
      Field<"READ_DONE_INT_ST", 0, 1, Read, "The status signal for read_done interrupt.">,
      Field<"PGM_DONE_INT_ST", 1, 1, Read, "The status signal for pgm_done interrupt.">,
    ], "eFuse interrupt status register.">,
    Register<"INT_ENA", 0x1e0, 32, [
      Field<"READ_DONE_INT_ENA", 0, 1, ReadWrite, "The enable signal for read_done interrupt.">,
      Field<"PGM_DONE_INT_ENA", 1, 1, ReadWrite, "The enable signal for pgm_done interrupt.">,
    ], "eFuse interrupt enable register.">,
    Register<"INT_CLR", 0x1e4, 32, [
      Field<"READ_DONE_INT_CLR", 0, 1, Write, "The clear signal for read_done interrupt.">,
      Field<"PGM_DONE_INT_CLR", 1, 1, Write, "The clear signal for pgm_done interrupt.">,
    ], "eFuse interrupt clear register.">,
    Register<"DAC_CONF", 0x1e8, 32, [
      Field<"DAC_CLK_DIV", 0, 8, ReadWrite, "Controls the division factor of the rising clock of the programming voltage.">,
      Field<"DAC_CLK_PAD_SEL", 8, 1, ReadWrite, "Don't care.">,
      Field<"DAC_NUM", 9, 8, ReadWrite, "Controls the rising period of the programming voltage.">,
      Field<"OE_CLR", 17, 1, ReadWrite, "Reduces the power supply of the programming voltage.">,
    ], "Controls the eFuse programming voltage.">,
    Register<"RD_TIM_CONF", 0x1ec, 32, [
      Field<"READ_INIT_NUM", 24, 8, ReadWrite, "Configures the initial read time of eFuse.">,
    ], "Configures read timing parameters.">,
    Register<"WR_TIM_CONF1", 0x1f4, 32, [
      Field<"PWR_ON_NUM", 8, 16, ReadWrite, "Configures the power up time for VDDQ.">,
    ], "Configurarion register 1 of eFuse programming timing parameters.">,
    Register<"WR_TIM_CONF2", 0x1f8, 32, [
      Field<"PWR_OFF_NUM", 0, 16, ReadWrite, "Configures the power outage time for VDDQ.">,
    ], "Configurarion register 2 of eFuse programming timing parameters.">,
    Register<"DATE", 0x1fc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "Stores eFuse version.">,
    ], "eFuse version register.">,
  ];
}

class EFUSEInstance<string Name, int Base> : PeripheralInstance<Name, Base, EFUSEPeripheral>;
def EFUSE : EFUSEInstance<"EFUSE", 0x60007000>;

#endif // _PERIPHERALS_EFUSE_TD
