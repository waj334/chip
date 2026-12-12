#ifndef _PERIPHERALS_SPI1_TD
#define _PERIPHERALS_SPI1_TD

include "base.td"

def SPI1Peripheral : PeripheralType<"SPI1", "SPI (Serial Peripheral Interface) Controller 1"> {
  let accessWidth = 32;
  let registers = [
    Register<"CMD", 0x0, 32, [
      Field<"SPI1_MST_ST", 0, 4, Read, "The current status of SPI1 master FSM.">,
      Field<"MSPI_ST", 4, 4, Read, "The current status of SPI1 slave FSM: mspi_st. 0: idle state, 1: preparation state, 2: send command state, 3: send address state, 4: wait state, 5: read data state, 6:write data state, 7: done state, 8: read data end state.">,
      Field<"FLASH_PE", 17, 1, ReadWriteOneToSet, "In user mode, it is set to indicate that program/erase operation will be triggered. The bit is combined with spi_mem_usr bit. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"USR", 18, 1, ReadWriteOneToSet, "User define command enable. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_HPM", 19, 1, ReadWriteOneToSet, "Drive Flash into high performance mode. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_RES", 20, 1, ReadWriteOneToSet, "This bit combined with reg_resandres bit releases Flash from the power-down state or high performance mode and obtains the devices ID. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_DP", 21, 1, ReadWriteOneToSet, "Drive Flash into power down. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_CE", 22, 1, ReadWriteOneToSet, "Chip erase enable. Chip erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_BE", 23, 1, ReadWriteOneToSet, "Block erase enable(32KB) . Block erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_SE", 24, 1, ReadWriteOneToSet, "Sector erase enable(4KB). Sector erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_PP", 25, 1, ReadWriteOneToSet, "Page program enable(1 byte ~256 bytes data to be programmed). Page program operation will be triggered when the bit is set. The bit will be cleared once the operation done .1: enable 0: disable.">,
      Field<"FLASH_WRSR", 26, 1, ReadWriteOneToSet, "Write status register enable. Write status operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_RDSR", 27, 1, ReadWriteOneToSet, "Read status register-1. Read status operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_RDID", 28, 1, ReadWriteOneToSet, "Read JEDEC ID . Read ID command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.">,
      Field<"FLASH_WRDI", 29, 1, ReadWriteOneToSet, "Write flash disable. Write disable command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.">,
      Field<"FLASH_WREN", 30, 1, ReadWriteOneToSet, "Write flash enable. Write enable command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.">,
      Field<"FLASH_READ", 31, 1, ReadWriteOneToSet, "Read flash enable. Read flash operation will be triggered when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.">,
    ], "SPI1 memory command register">,
    Register<"ADDR", 0x4, 32, [
      Field<"USR_ADDR_VALUE", 0, 32, ReadWrite, "In user mode, it is the memory address. other then the bit0-bit23 is the memory address, the bit24-bit31 are the byte length of a transfer.">,
    ], "SPI1 address register">,
    Register<"CTRL", 0x8, 32, [
      Field<"FDUMMY_OUT", 3, 1, ReadWrite, "In the dummy phase the signal level of spi is output by the spi controller.">,
      Field<"FCMD_DUAL", 7, 1, ReadWrite, "Apply 2 signals during command phase 1:enable 0: disable">,
      Field<"FCMD_QUAD", 8, 1, ReadWrite, "Apply 4 signals during command phase 1:enable 0: disable">,
      Field<"FCS_CRC_EN", 10, 1, ReadWrite, "For SPI1, initialize crc32 module before writing encrypted data to flash. Active low.">,
      Field<"TX_CRC_EN", 11, 1, ReadWrite, "For SPI1, enable crc32 when writing encrypted data to flash. 1: enable 0:disable">,
      Field<"FASTRD_MODE", 13, 1, ReadWrite, "This bit enable the bits: spi_mem_fread_qio, spi_mem_fread_dio, spi_mem_fread_qout and spi_mem_fread_dout. 1: enable 0: disable.">,
      Field<"FREAD_DUAL", 14, 1, ReadWrite, "In the read operations, read-data phase apply 2 signals. 1: enable 0: disable.">,
      Field<"RESANDRES", 15, 1, ReadWrite, "The Device ID is read out to SPI_MEM_RD_STATUS register, this bit combine with spi_mem_flash_res bit. 1: enable 0: disable.">,
      Field<"Q_POL", 18, 1, ReadWrite, "The bit is used to set MISO line polarity, 1: high 0, low">,
      Field<"D_POL", 19, 1, ReadWrite, "The bit is used to set MOSI line polarity, 1: high 0, low">,
      Field<"FREAD_QUAD", 20, 1, ReadWrite, "In the read operations read-data phase apply 4 signals. 1: enable 0: disable.">,
      Field<"WP", 21, 1, ReadWrite, "Write protect signal output when SPI is idle. 1: output high, 0: output low.">,
      Field<"WRSR_2B", 22, 1, ReadWrite, "two bytes data will be written to status register when it is set. 1: enable 0: disable.">,
      Field<"FREAD_DIO", 23, 1, ReadWrite, "In the read operations address phase and read-data phase apply 2 signals. 1: enable 0: disable.">,
      Field<"FREAD_QIO", 24, 1, ReadWrite, "In the read operations address phase and read-data phase apply 4 signals. 1: enable 0: disable.">,
    ], "SPI1 control register.">,
    Register<"CTRL1", 0xc, 32, [
      Field<"CLK_MODE", 0, 2, ReadWrite, "SPI clock mode bits. 0: SPI clock is off when CS inactive 1: SPI clock is delayed one cycle after CS inactive 2: SPI clock is delayed two cycles after CS inactive 3: SPI clock is alwasy on.">,
      Field<"CS_HOLD_DLY_RES", 2, 10, ReadWrite, "After RES/DP/HPM command is sent, SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 512) SPI_CLK cycles.">,
    ], "SPI1 control1 register.">,
    Register<"CTRL2", 0x10, 32, [
      Field<"SYNC_RESET", 31, 1, WriteOneToSet, "The FSM will be reset.">,
    ], "SPI1 control2 register.">,
    Register<"CLOCK", 0x14, 32, [
      Field<"CLKCNT_L", 0, 8, ReadWrite, "In the master mode it must be equal to spi_mem_clkcnt_N.">,
      Field<"CLKCNT_H", 8, 8, ReadWrite, "In the master mode it must be floor((spi_mem_clkcnt_N+1)/2-1).">,
      Field<"CLKCNT_N", 16, 8, ReadWrite, "In the master mode it is the divider of spi_mem_clk. So spi_mem_clk frequency is system/(spi_mem_clkcnt_N+1)">,
      Field<"CLK_EQU_SYSCLK", 31, 1, ReadWrite, "reserved">,
    ], "SPI1 clock division control register.">,
    Register<"USER", 0x18, 32, [
      Field<"CK_OUT_EDGE", 9, 1, ReadWrite, "the bit combined with spi_mem_mosi_delay_mode bits to set mosi signal delay mode.">,
      Field<"FWRITE_DUAL", 12, 1, ReadWrite, "In the write operations read-data phase apply 2 signals">,
      Field<"FWRITE_QUAD", 13, 1, ReadWrite, "In the write operations read-data phase apply 4 signals">,
      Field<"FWRITE_DIO", 14, 1, ReadWrite, "In the write operations address phase and read-data phase apply 2 signals.">,
      Field<"FWRITE_QIO", 15, 1, ReadWrite, "In the write operations address phase and read-data phase apply 4 signals.">,
      Field<"USR_MISO_HIGHPART", 24, 1, ReadWrite, "read-data phase only access to high-part of the buffer spi_mem_w8~spi_mem_w15. 1: enable 0: disable.">,
      Field<"USR_MOSI_HIGHPART", 25, 1, ReadWrite, "write-data phase only access to high-part of the buffer spi_mem_w8~spi_mem_w15. 1: enable 0: disable.">,
      Field<"USR_DUMMY_IDLE", 26, 1, ReadWrite, "SPI clock is disable in dummy phase when the bit is enable.">,
      Field<"USR_MOSI", 27, 1, ReadWrite, "This bit enable the write-data phase of an operation.">,
      Field<"USR_MISO", 28, 1, ReadWrite, "This bit enable the read-data phase of an operation.">,
      Field<"USR_DUMMY", 29, 1, ReadWrite, "This bit enable the dummy phase of an operation.">,
      Field<"USR_ADDR", 30, 1, ReadWrite, "This bit enable the address phase of an operation.">,
      Field<"USR_COMMAND", 31, 1, ReadWrite, "This bit enable the command phase of an operation.">,
    ], "SPI1 user register.">,
    Register<"USER1", 0x1c, 32, [
      Field<"USR_DUMMY_CYCLELEN", 0, 6, ReadWrite, "The length in spi_mem_clk cycles of dummy phase. The register value shall be (cycle_num-1).">,
      Field<"USR_ADDR_BITLEN", 26, 6, ReadWrite, "The length in bits of address phase. The register value shall be (bit_num-1).">,
    ], "SPI1 user1 register.">,
    Register<"USER2", 0x20, 32, [
      Field<"USR_COMMAND_VALUE", 0, 16, ReadWrite, "The value of command.">,
      Field<"USR_COMMAND_BITLEN", 28, 4, ReadWrite, "The length in bits of command phase. The register value shall be (bit_num-1)">,
    ], "SPI1 user2 register.">,
    Register<"MOSI_DLEN", 0x24, 32, [
      Field<"USR_MOSI_DBITLEN", 0, 10, ReadWrite, "The length in bits of write-data. The register value shall be (bit_num-1).">,
    ], "SPI1 send data bit length control register.">,
    Register<"MISO_DLEN", 0x28, 32, [
      Field<"USR_MISO_DBITLEN", 0, 10, ReadWrite, "The length in bits of read-data. The register value shall be (bit_num-1).">,
    ], "SPI1 receive data bit length control register.">,
    Register<"RD_STATUS", 0x2c, 32, [
      Field<"STATUS", 0, 16, ReadWrite, "The value is stored when set spi_mem_flash_rdsr bit and spi_mem_flash_res bit.">,
      Field<"WB_MODE", 16, 8, ReadWrite, "Mode bits in the flash fast read mode it is combined with spi_mem_fastrd_mode bit.">,
    ], "SPI1 status register.">,
    Register<"MISC", 0x34, 32, [
      Field<"CS0_DIS", 0, 1, ReadWrite, "SPI_CS0 pin enable, 1: disable SPI_CS0, 0: SPI_CS0 pin is active to select SPI device, such as flash, external RAM and so on.">,
      Field<"CS1_DIS", 1, 1, ReadWrite, "SPI_CS1 pin enable, 1: disable SPI_CS1, 0: SPI_CS1 pin is active to select SPI device, such as flash, external RAM and so on.">,
      Field<"CK_IDLE_EDGE", 9, 1, ReadWrite, "1: spi clk line is high when idle 0: spi clk line is low when idle">,
      Field<"CS_KEEP_ACTIVE", 10, 1, ReadWrite, "spi cs line keep low when the bit is set.">,
    ], "SPI1 misc register">,
    Register<"TX_CRC", 0x38, 32, [
      Field<"DATA", 0, 32, Read, "For SPI1, the value of crc32.">,
    ], "SPI1 TX CRC data register.">,
    Register<"CACHE_FCTRL", 0x3c, 32, [
      Field<"CACHE_USR_ADDR_4BYTE", 1, 1, ReadWrite, "For SPI1, cache read flash with 4 bytes address, 1: enable, 0:disable.">,
      Field<"FDIN_DUAL", 3, 1, ReadWrite, "For SPI1, din phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.">,
      Field<"FDOUT_DUAL", 4, 1, ReadWrite, "For SPI1, dout phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.">,
      Field<"FADDR_DUAL", 5, 1, ReadWrite, "For SPI1, address phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.">,
      Field<"FDIN_QUAD", 6, 1, ReadWrite, "For SPI1, din phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.">,
      Field<"FDOUT_QUAD", 7, 1, ReadWrite, "For SPI1, dout phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.">,
      Field<"FADDR_QUAD", 8, 1, ReadWrite, "For SPI1, address phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.">,
    ], "SPI1 bit mode control register.">,
    Register<"W0", 0x58, 32, [
      Field<"BUF0", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer0">,
    Register<"W1", 0x5c, 32, [
      Field<"BUF1", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer1">,
    Register<"W2", 0x60, 32, [
      Field<"BUF2", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer2">,
    Register<"W3", 0x64, 32, [
      Field<"BUF3", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer3">,
    Register<"W4", 0x68, 32, [
      Field<"BUF4", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer4">,
    Register<"W5", 0x6c, 32, [
      Field<"BUF5", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer5">,
    Register<"W6", 0x70, 32, [
      Field<"BUF6", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer6">,
    Register<"W7", 0x74, 32, [
      Field<"BUF7", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer7">,
    Register<"W8", 0x78, 32, [
      Field<"BUF8", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer8">,
    Register<"W9", 0x7c, 32, [
      Field<"BUF9", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer9">,
    Register<"W10", 0x80, 32, [
      Field<"BUF10", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer10">,
    Register<"W11", 0x84, 32, [
      Field<"BUF11", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer11">,
    Register<"W12", 0x88, 32, [
      Field<"BUF12", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer12">,
    Register<"W13", 0x8c, 32, [
      Field<"BUF13", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer13">,
    Register<"W14", 0x90, 32, [
      Field<"BUF14", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer14">,
    Register<"W15", 0x94, 32, [
      Field<"BUF15", 0, 32, ReadWrite, "data buffer">,
    ], "SPI1 memory data buffer15">,
    Register<"FLASH_WAITI_CTRL", 0x98, 32, [
      Field<"WAITI_DUMMY", 1, 1, ReadWrite, "The dummy phase enable when wait flash idle (RDSR)">,
      Field<"WAITI_CMD", 2, 8, ReadWrite, "The command to wait flash idle(RDSR).">,
      Field<"WAITI_DUMMY_CYCLELEN", 10, 6, ReadWrite, "The dummy cycle length when wait flash idle(RDSR).">,
    ], "SPI1 wait idle control register">,
    Register<"FLASH_SUS_CTRL", 0x9c, 32, [
      Field<"FLASH_PER", 0, 1, ReadWriteOneToSet, "program erase resume bit, program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_PES", 1, 1, ReadWriteOneToSet, "program erase suspend bit, program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_PER_WAIT_EN", 2, 1, ReadWrite, "1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4 or *128) SPI_CLK cycles after program erase resume command is sent. 0: SPI1 does not wait after program erase resume command is sent.">,
      Field<"FLASH_PES_WAIT_EN", 3, 1, ReadWrite, "1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4 or *128) SPI_CLK cycles after program erase suspend command is sent. 0: SPI1 does not wait after program erase suspend command is sent.">,
      Field<"PES_PER_EN", 4, 1, ReadWrite, "Set this bit to enable PES end triggers PER transfer option. If this bit is 0, application should send PER after PES is done.">,
      Field<"FLASH_PES_EN", 5, 1, ReadWrite, "Set this bit to enable Auto-suspending function.">,
      Field<"PESR_END_MSK", 6, 16, ReadWrite, "The mask value when check SUS/SUS1/SUS2 status bit. If the read status value is status_in[15:0](only status_in[7:0] is valid when only one byte of data is read out, status_in[15:0] is valid when two bytes of data are read out), SUS/SUS1/SUS2 = status_in[15:0]^ SPI_MEM_PESR_END_MSK[15:0].">,
      Field<"RD_SUS_2B", 22, 1, ReadWrite, "1: Read two bytes when check flash SUS/SUS1/SUS2 status bit. 0: Read one byte when check flash SUS/SUS1/SUS2 status bit">,
      Field<"PER_END_EN", 23, 1, ReadWrite, "1: Both WIP and SUS/SUS1/SUS2 bits should be checked to insure the resume status of flash. 0: Only need to check WIP is 0.">,
      Field<"PES_END_EN", 24, 1, ReadWrite, "1: Both WIP and SUS/SUS1/SUS2 bits should be checked to insure the suspend status of flash. 0: Only need to check WIP is 0.">,
      Field<"SUS_TIMEOUT_CNT", 25, 7, ReadWrite, "When SPI1 checks SUS/SUS1/SUS2 bits fail for SPI_MEM_SUS_TIMEOUT_CNT[6:0] times, it will be treated as check pass.">,
    ], "SPI1 flash suspend control register">,
    Register<"FLASH_SUS_CMD", 0xa0, 32, [
      Field<"FLASH_PER_COMMAND", 0, 8, ReadWrite, "Program/Erase resume command.">,
      Field<"FLASH_PES_COMMAND", 8, 8, ReadWrite, "Program/Erase suspend command.">,
      Field<"WAIT_PESR_COMMAND", 16, 16, ReadWrite, "Flash SUS/SUS1/SUS2 status bit read command. The command should be sent when SUS/SUS1/SUS2 bit should be checked to insure the suspend or resume status of flash.">,
    ], "SPI1 flash suspend command register">,
    Register<"SUS_STATUS", 0xa4, 32, [
      Field<"FLASH_SUS", 0, 1, ReadWrite, "The status of flash suspend, only used in SPI1.">,
      Field<"WAIT_PESR_CMD_2B", 1, 1, ReadWrite, "1: SPI1 sends out SPI_MEM_WAIT_PESR_COMMAND[15:0] to check SUS/SUS1/SUS2 bit. 0: SPI1 sends out SPI_MEM_WAIT_PESR_COMMAND[7:0] to check SUS/SUS1/SUS2 bit.">,
      Field<"FLASH_HPM_DLY_128", 2, 1, ReadWrite, "1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 128) SPI_CLK cycles after HPM command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after HPM command is sent.">,
      Field<"FLASH_RES_DLY_128", 3, 1, ReadWrite, "1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 128) SPI_CLK cycles after RES command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after RES command is sent.">,
      Field<"FLASH_DP_DLY_128", 4, 1, ReadWrite, "1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 128) SPI_CLK cycles after DP command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after DP command is sent.">,
      Field<"FLASH_PER_DLY_128", 5, 1, ReadWrite, "Valid when SPI_MEM_FLASH_PER_WAIT_EN is 1. 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 128) SPI_CLK cycles after PER command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after PER command is sent.">,
      Field<"FLASH_PES_DLY_128", 6, 1, ReadWrite, "Valid when SPI_MEM_FLASH_PES_WAIT_EN is 1. 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 128) SPI_CLK cycles after PES command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after PES command is sent.">,
      Field<"SPI0_LOCK_EN", 7, 1, ReadWrite, "1: Enable SPI0 lock SPI0/1 arbiter option. 0: Disable it.">,
    ], "SPI1 flash suspend status register">,
    Register<"TIMING_CALI", 0xa8, 32, [
      Field<"TIMING_CALI", 1, 1, ReadWrite, "The bit is used to enable timing auto-calibration for all reading operations.">,
      Field<"EXTRA_DUMMY_CYCLELEN", 2, 3, ReadWrite, "add extra dummy spi clock cycle length for spi clock calibration.">,
    ], "SPI1 timing control register">,
    Register<"INT_ENA", 0xc0, 32, [
      Field<"PER_END_INT_ENA", 0, 1, ReadWrite, "The enable bit for SPI_MEM_PER_END_INT interrupt.">,
      Field<"PES_END_INT_ENA", 1, 1, ReadWrite, "The enable bit for SPI_MEM_PES_END_INT interrupt.">,
      Field<"WPE_END_INT_ENA", 2, 1, ReadWrite, "The enable bit for SPI_MEM_WPE_END_INT interrupt.">,
      Field<"SLV_ST_END_INT_ENA", 3, 1, ReadWrite, "The enable bit for SPI_MEM_SLV_ST_END_INT interrupt.">,
      Field<"MST_ST_END_INT_ENA", 4, 1, ReadWrite, "The enable bit for SPI_MEM_MST_ST_END_INT interrupt.">,
    ], "SPI1 interrupt enable register">,
    Register<"INT_CLR", 0xc4, 32, [
      Field<"PER_END_INT_CLR", 0, 1, WriteOneToClear, "The clear bit for SPI_MEM_PER_END_INT interrupt.">,
      Field<"PES_END_INT_CLR", 1, 1, WriteOneToClear, "The clear bit for SPI_MEM_PES_END_INT interrupt.">,
      Field<"WPE_END_INT_CLR", 2, 1, WriteOneToClear, "The clear bit for SPI_MEM_WPE_END_INT interrupt.">,
      Field<"SLV_ST_END_INT_CLR", 3, 1, WriteOneToClear, "The clear bit for SPI_MEM_SLV_ST_END_INT interrupt.">,
      Field<"MST_ST_END_INT_CLR", 4, 1, WriteOneToClear, "The clear bit for SPI_MEM_MST_ST_END_INT interrupt.">,
    ], "SPI1 interrupt clear register">,
    Register<"INT_RAW", 0xc8, 32, [
      Field<"PER_END_INT_RAW", 0, 1, ReadWriteOneToClear, "The raw bit for SPI_MEM_PER_END_INT interrupt. 1: Triggered when Auto Resume command (0x7A) is sent and flash is resumed. 0: Others.">,
      Field<"PES_END_INT_RAW", 1, 1, ReadWriteOneToClear, "The raw bit for SPI_MEM_PES_END_INT interrupt.1: Triggered when Auto Suspend command (0x75) is sent and flash is suspended. 0: Others.">,
      Field<"WPE_END_INT_RAW", 2, 1, ReadWriteOneToClear, "The raw bit for SPI_MEM_WPE_END_INT interrupt. 1: Triggered when WRSR/PP/SE/BE/CE is sent and flash is already idle. 0: Others.">,
      Field<"SLV_ST_END_INT_RAW", 3, 1, ReadWriteOneToClear, "The raw bit for SPI_MEM_SLV_ST_END_INT interrupt. 1: Triggered when spi1_slv_st is changed from non idle state to idle state. It means that SPI_CS raises high. 0: Others">,
      Field<"MST_ST_END_INT_RAW", 4, 1, ReadWriteOneToClear, "The raw bit for SPI_MEM_MST_ST_END_INT interrupt. 1: Triggered when spi1_mst_st is changed from non idle state to idle state. 0: Others.">,
    ], "SPI1 interrupt raw register">,
    Register<"INT_ST", 0xcc, 32, [
      Field<"PER_END_INT_ST", 0, 1, Read, "The status bit for SPI_MEM_PER_END_INT interrupt.">,
      Field<"PES_END_INT_ST", 1, 1, Read, "The status bit for SPI_MEM_PES_END_INT interrupt.">,
      Field<"WPE_END_INT_ST", 2, 1, Read, "The status bit for SPI_MEM_WPE_END_INT interrupt.">,
      Field<"SLV_ST_END_INT_ST", 3, 1, Read, "The status bit for SPI_MEM_SLV_ST_END_INT interrupt.">,
      Field<"MST_ST_END_INT_ST", 4, 1, Read, "The status bit for SPI_MEM_MST_ST_END_INT interrupt.">,
    ], "SPI1 interrupt status register">,
    Register<"CLOCK_GATE", 0xdc, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "Register clock gate enable signal. 1: Enable. 0: Disable.">,
    ], "SPI1 clk_gate register">,
    Register<"DATE", 0x3fc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "Version control register">,
    ], "Version control register">,
  ];
}

class SPI1Instance<string Name, int Base> : PeripheralInstance<Name, Base, SPI1Peripheral>;
def SPI1 : SPI1Instance<"SPI1", 0x60002000>;

#endif // _PERIPHERALS_SPI1_TD
