#ifndef _PERIPHERALS_SPI1_TD
#define _PERIPHERALS_SPI1_TD

include "base.td"

def SPI1Peripheral : PeripheralType<"SPI1", "SPI (Serial Peripheral Interface) Controller 1"> {
  let accessWidth = 32;
  let registers = [
    Register<"CMD", 0x0, 32, [
      Field<"FLASH_PE", 17, 1, ReadWriteOneToSet, "In user mode, it is set to indicate that program/erase operation will be triggered. The bit is combined with SPI_MEM_USR bit. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"USR", 18, 1, ReadWriteOneToSet, "User define command enable. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_HPM", 19, 1, ReadWriteOneToSet, "Drive Flash into high performance mode. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_RES", 20, 1, ReadWriteOneToSet, "This bit combined with SPI_MEM_RESANDRES bit releases Flash from the power-down state or high performance mode and obtains the devices ID. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_DP", 21, 1, ReadWriteOneToSet, "Drive Flash into power down. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_CE", 22, 1, ReadWriteOneToSet, "Chip erase enable. Chip erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_BE", 23, 1, ReadWriteOneToSet, "Block erase enable(32KB) . Block erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_SE", 24, 1, ReadWriteOneToSet, "Sector erase enable(4KB). Sector erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_PP", 25, 1, ReadWriteOneToSet, "Page program enable(1 byte ~64 bytes data to be programmed). Page program operation will be triggered when the bit is set. The bit will be cleared once the operation done .1: enable 0: disable.">,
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
      Field<"FDUMMY_OUT", 3, 1, ReadWrite, "In the DUMMY phase the signal level of SPI bus is output by the SPI0 controller.">,
      Field<"FDOUT_OCT", 4, 1, ReadWrite, "Set this bit to enable 8-bit-mode(8-bm) in DOUT phase.">,
      Field<"FDIN_OCT", 5, 1, ReadWrite, "Set this bit to enable 8-bit-mode(8-bm) in DIN phase.">,
      Field<"FADDR_OCT", 6, 1, ReadWrite, "Set this bit to enable 8-bit-mode(8-bm) in ADDR phase.">,
      Field<"FCMD_DUAL", 7, 1, ReadWrite, "Set this bit to enable 2-bit-mode(2-bm) in CMD phase.">,
      Field<"FCMD_QUAD", 8, 1, ReadWrite, "Set this bit to enable 4-bit-mode(4-bm) in CMD phase.">,
      Field<"FCMD_OCT", 9, 1, ReadWrite, "Set this bit to enable 8-bit-mode(8-bm) in CMD phase.">,
      Field<"FCS_CRC_EN", 10, 1, ReadWrite, "For SPI1, initialize crc32 module before writing encrypted data to flash. Active low.">,
      Field<"TX_CRC_EN", 11, 1, ReadWrite, "For SPI1, enable crc32 when writing encrypted data to flash. 1: enable 0:disable">,
      Field<"FASTRD_MODE", 13, 1, ReadWrite, "This bit should be set when SPI_MEM_FREAD_QIO, SPI_MEM_FREAD_DIO, SPI_MEM_FREAD_QUAD or SPI_MEM_FREAD_DUAL is set.">,
      Field<"FREAD_DUAL", 14, 1, ReadWrite, "In hardware 0x3B read operation, DIN phase apply 2 signals. 1: enable 0: disable.">,
      Field<"RESANDRES", 15, 1, ReadWrite, "The Device ID is read out to SPI_MEM_RD_STATUS register, this bit combine with spi_mem_flash_res bit. 1: enable 0: disable.">,
      Field<"Q_POL", 18, 1, ReadWrite, "The bit is used to set MISO line polarity, 1: high 0, low">,
      Field<"D_POL", 19, 1, ReadWrite, "The bit is used to set MOSI line polarity, 1: high 0, low">,
      Field<"FREAD_QUAD", 20, 1, ReadWrite, "In hardware 0x6B read operation, DIN phase apply 4 signals(4-bit-mode). 1: enable 0: disable.">,
      Field<"WP", 21, 1, ReadWrite, "Write protect signal output when SPI is idle. 1: output high, 0: output low.">,
      Field<"WRSR_2B", 22, 1, ReadWrite, "Two bytes data will be written to status register when it is set. 1: enable 0: disable.">,
      Field<"FREAD_DIO", 23, 1, ReadWrite, "In hardware 0xBB read operation, ADDR phase and DIN phase apply 2 signals(2-bit-mode). 1: enable 0: disable.">,
      Field<"FREAD_QIO", 24, 1, ReadWrite, "In hardware 0xEB read operation, ADDR phase and DIN phase apply 4 signals(4-bit-mode). 1: enable 0: disable.">,
    ], "SPI1 control register">,
    Register<"CTRL1", 0xc, 32, [
      Field<"CLK_MODE", 0, 2, ReadWrite, "SPI Bus clock (SPI_CLK) mode bits. 0: SPI Bus clock (SPI_CLK) is off when CS inactive 1: SPI_CLK is delayed one cycle after SPI_CS inactive 2: SPI_CLK is delayed two cycles after SPI_CS inactive 3: SPI_CLK is always on.">,
      Field<"CS_HOLD_DLY_RES", 2, 10, ReadWrite, "After RES/DP/HPM/PES/PER command is sent, SPI1 may waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4 or * 256) SPI_CLK cycles.">,
    ], "SPI1 control1 register">,
    Register<"CTRL2", 0x10, 32, [
      Field<"SYNC_RESET", 31, 1, ReadWriteOneToSet, "The FSM will be reset.">,
    ], "SPI1 control2 register">,
    Register<"CLOCK", 0x14, 32, [
      Field<"CLKCNT_L", 0, 8, ReadWrite, "It must equal to the value of SPI_MEM_CLKCNT_N.">,
      Field<"CLKCNT_H", 8, 8, ReadWrite, "It must be a floor value of ((SPI_MEM_CLKCNT_N+1)/2-1).">,
      Field<"CLKCNT_N", 16, 8, ReadWrite, "When SPI1 accesses to flash or Ext_RAM, f_SPI_CLK = f_MSPI_CORE_CLK/(SPI_MEM_CLKCNT_N+1)">,
      Field<"CLK_EQU_SYSCLK", 31, 1, ReadWrite, "When SPI1 access to flash or Ext_RAM, set this bit in 1-division mode, f_SPI_CLK = f_MSPI_CORE_CLK.">,
    ], "SPI_CLK clock division register when SPI1 accesses to flash or Ext_RAM.">,
    Register<"USER", 0x18, 32, [
      Field<"CK_OUT_EDGE", 9, 1, ReadWrite, "This bit, combined with SPI_MEM_CK_IDLE_EDGE bit, is used to change the clock mode 0~3 of SPI_CLK.">,
      Field<"FWRITE_DUAL", 12, 1, ReadWrite, "Set this bit to enable 2-bm in DOUT phase in SPI1 write operation.">,
      Field<"FWRITE_QUAD", 13, 1, ReadWrite, "Set this bit to enable 4-bm in DOUT phase in SPI1 write operation.">,
      Field<"FWRITE_DIO", 14, 1, ReadWrite, "Set this bit to enable 2-bm in ADDR and DOUT phase in SPI1 write operation.">,
      Field<"FWRITE_QIO", 15, 1, ReadWrite, "Set this bit to enable 4-bit-mode(4-bm) in ADDR and DOUT phase in SPI1 write operation.">,
      Field<"USR_MISO_HIGHPART", 24, 1, ReadWrite, "DIN phase only access to high-part of the buffer SPI_MEM_W8_REG~SPI_MEM_W15_REG. 1: enable 0: disable.">,
      Field<"USR_MOSI_HIGHPART", 25, 1, ReadWrite, "DOUT phase only access to high-part of the buffer SPI_MEM_W8_REG~SPI_MEM_W15_REG. 1: enable 0: disable.">,
      Field<"USR_DUMMY_IDLE", 26, 1, ReadWrite, "SPI_CLK is disabled(No clock edges) in DUMMY phase when the bit is enable.">,
      Field<"USR_MOSI", 27, 1, ReadWrite, "Set this bit to enable the DOUT phase of an write-data operation.">,
      Field<"USR_MISO", 28, 1, ReadWrite, "Set this bit to enable enable the DIN phase of a read-data operation.">,
      Field<"USR_DUMMY", 29, 1, ReadWrite, "Set this bit to enable enable the DUMMY phase of an operation.">,
      Field<"USR_ADDR", 30, 1, ReadWrite, "Set this bit to enable enable the ADDR phase of an operation.">,
      Field<"USR_COMMAND", 31, 1, ReadWrite, "Set this bit to enable enable the CMD phase of an operation.">,
    ], "SPI1 user register.">,
    Register<"USER1", 0x1c, 32, [
      Field<"USR_DUMMY_CYCLELEN", 0, 6, ReadWrite, "The SPI_CLK cycle length minus 1 of DUMMY phase.">,
      Field<"USR_ADDR_BITLEN", 26, 6, ReadWrite, "The length in bits of ADDR phase. The register value shall be (bit_num-1).">,
    ], "SPI1 user1 register.">,
    Register<"USER2", 0x20, 32, [
      Field<"USR_COMMAND_VALUE", 0, 16, ReadWrite, "The value of user defined(USR) command.">,
      Field<"USR_COMMAND_BITLEN", 28, 4, ReadWrite, "The length in bits of CMD phase. The register value shall be (bit_num-1)">,
    ], "SPI1 user2 register.">,
    Register<"MOSI_DLEN", 0x24, 32, [
      Field<"USR_MOSI_DBITLEN", 0, 10, ReadWrite, "The length in bits of DOUT phase. The register value shall be (bit_num-1).">,
    ], "SPI1 write-data bit length register.">,
    Register<"MISO_DLEN", 0x28, 32, [
      Field<"USR_MISO_DBITLEN", 0, 10, ReadWrite, "The length in bits of DIN phase. The register value shall be (bit_num-1).">,
    ], "SPI1 read-data bit length register.">,
    Register<"RD_STATUS", 0x2c, 32, [
      Field<"STATUS", 0, 16, ReadWrite, "The value is stored when set SPI_MEM_FLASH_RDSR bit and SPI_MEM_FLASH_RES bit.">,
      Field<"WB_MODE", 16, 8, ReadWrite, "Mode bits in the flash fast read mode it is combined with SPI_MEM_FASTRD_MODE bit.">,
    ], "SPI1 read control register.">,
    Register<"EXT_ADDR", 0x30, 32, [
      Field<"EXT_ADDR", 0, 32, ReadWrite, "The register are the higher 32bits in the 64 bits address mode.">,
    ], "SPI1 extended address register.">,
    Register<"MISC", 0x34, 32, [
      Field<"CS0_DIS", 0, 1, ReadWrite, "Set this bit to raise high SPI_CS pin, which means that the SPI device(flash) connected to SPI_CS is in low level when SPI1 transfer starts.">,
      Field<"CS1_DIS", 1, 1, ReadWrite, "Set this bit to raise high SPI_CS1 pin, which means that the SPI device(Ext_RAM) connected to SPI_CS1 is in low level when SPI1 transfer starts.">,
      Field<"CK_IDLE_EDGE", 9, 1, ReadWrite, "1: SPI_CLK line is high when MSPI is idle. 0: SPI_CLK line is low when MSPI is idle.">,
      Field<"CS_KEEP_ACTIVE", 10, 1, ReadWrite, "SPI_CS line keep low when the bit is set.">,
      Field<"AUTO_PER", 11, 1, ReadWrite, "Set this bit to enable auto PER function. Hardware will sent out PER command if PES command is sent.">,
    ], "SPI1 misc register.">,
    Register<"TX_CRC", 0x38, 32, [
      Field<"DATA", 0, 32, Read, "For SPI1, the value of crc32.">,
    ], "SPI1 CRC data register.">,
    Register<"CACHE_FCTRL", 0x3c, 32, [
      Field<"CACHE_USR_CMD_4BYTE", 1, 1, ReadWrite, "Set this bit to enable SPI1 transfer with 32 bits address. The value of SPI_MEM_USR_ADDR_BITLEN should be 31.">,
      Field<"FDIN_DUAL", 3, 1, ReadWrite, "When SPI1 accesses to flash or Ext_RAM, set this bit to enable 2-bm in DIN phase.">,
      Field<"FDOUT_DUAL", 4, 1, ReadWrite, "When SPI1 accesses to flash or Ext_RAM, set this bit to enable 2-bm in DOUT phase.">,
      Field<"FADDR_DUAL", 5, 1, ReadWrite, "When SPI1 accesses to flash or Ext_RAM, set this bit to enable 2-bm in ADDR phase.">,
      Field<"FDIN_QUAD", 6, 1, ReadWrite, "When SPI1 accesses to flash or Ext_RAM, set this bit to enable 4-bm in DIN phase.">,
      Field<"FDOUT_QUAD", 7, 1, ReadWrite, "When SPI1 accesses to flash or Ext_RAM, set this bit to enable 4-bm in DOUT phase.">,
      Field<"FADDR_QUAD", 8, 1, ReadWrite, "When SPI1 accesses to flash or Ext_RAM, set this bit to enable 4-bm in ADDR phase.">,
    ], "SPI1 bit mode control register.">,
    Register<"FSM", 0x54, 32, [
      Field<"ST", 0, 3, Read, "The status of SPI1 state machine. 0: idle state(IDLE), 1: preparation state(PREP), 2: send command state(CMD), 3: send address state(ADDR), 4: red data state(DIN), 5:write data state(DOUT), 6: wait state(DUMMY), 7: done state(DONE).">,
    ], "SPI1 state machine(FSM) status register.">,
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
      Field<"WAITI_EN", 0, 1, ReadWrite, "Set this bit to enable auto-waiting flash idle operation when PP/SE/BE/CE/WRSR/PES command is sent.">,
      Field<"WAITI_DUMMY", 1, 1, ReadWrite, "Set this bit to enable DUMMY phase in auto wait flash idle transfer(RDSR).">,
      Field<"WAITI_CMD", 2, 8, ReadWrite, "The command value of auto wait flash idle transfer(RDSR).">,
      Field<"WAITI_DUMMY_CYCLELEN", 10, 6, ReadWrite, "The dummy cycle length when wait flash idle(RDSR).">,
    ], "SPI1 wait idle control register">,
    Register<"FLASH_SUS_CMD", 0x9c, 32, [
      Field<"FLASH_PER", 0, 1, ReadWrite, "program erase resume bit, program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_PES", 1, 1, ReadWrite, "program erase suspend bit, program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_PER_WAIT_EN", 2, 1, ReadWrite, "Set this bit to add delay time after program erase resume(PER) is sent.">,
      Field<"FLASH_PES_WAIT_EN", 3, 1, ReadWrite, "Set this bit to add delay time after program erase suspend(PES) command is sent.">,
      Field<"PES_PER_EN", 4, 1, ReadWrite, "Set this bit to enable PES transfer trigger PES transfer option.">,
      Field<"PESR_IDLE_EN", 5, 1, ReadWrite, "1: Separate PER flash wait idle and PES flash wait idle. 0: Not separate.">,
    ], "SPI1 flash suspend control register">,
    Register<"FLASH_SUS_CTRL", 0xa0, 32, [
      Field<"FLASH_PES_EN", 0, 1, ReadWrite, "Set this bit to enable auto-suspend function.">,
      Field<"FLASH_PER_COMMAND", 1, 8, ReadWrite, "Program/Erase resume command value.">,
      Field<"FLASH_PES_COMMAND", 9, 8, ReadWrite, "Program/Erase suspend command value.">,
    ], "SPI1 flash suspend command register">,
    Register<"SUS_STATUS", 0xa4, 32, [
      Field<"FLASH_SUS", 0, 1, ReadWrite, "The status of flash suspend. This bit is set when PES command is sent, and cleared when PER is sent. Only used in SPI1.">,
      Field<"FLASH_HPM_DLY_256", 2, 1, ReadWrite, "1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after HPM command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after HPM command is sent.">,
      Field<"FLASH_RES_DLY_256", 3, 1, ReadWrite, "1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after RES command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after RES command is sent.">,
      Field<"FLASH_DP_DLY_256", 4, 1, ReadWrite, "1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after DP command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after DP command is sent.">,
      Field<"FLASH_PER_DLY_256", 5, 1, ReadWrite, "Valid when SPI_MEM_FLASH_PER_WAIT_EN is 1. 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after PER command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after PER command is sent.">,
      Field<"FLASH_PES_DLY_256", 6, 1, ReadWrite, "Valid when SPI_MEM_FLASH_PES_WAIT_EN is 1. 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after PES command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after PES command is sent.">,
    ], "SPI1 flash suspend status register">,
    Register<"TIMING_CALI", 0xa8, 32, [
      Field<"TIMING_CALI", 1, 1, ReadWrite, "Set this bit to add extra SPI_CLK cycles in DUMMY phase for all reading operations.">,
      Field<"EXTRA_DUMMY_CYCLELEN", 2, 3, ReadWrite, "Extra SPI_CLK cycles added in DUMMY phase for timing compensation. Active when SPI_MEM_TIMING_CALI bit is set.">,
    ], "SPI1 timing compensation register when accesses to flash or Ext_RAM.">,
    Register<"DDR", 0xe0, 32, [
      Field<"SPI_FMEM_DDR_EN", 0, 1, ReadWrite, "1: in DDR mode, 0: in SDR mode.">,
      Field<"SPI_FMEM_VAR_DUMMY", 1, 1, ReadWrite, "Set the bit to enable variable dummy cycle in DDRmode.">,
      Field<"SPI_FMEM_DDR_RDAT_SWP", 2, 1, ReadWrite, "Set the bit to reorder RX data of the word in DDR mode.">,
      Field<"SPI_FMEM_DDR_WDAT_SWP", 3, 1, ReadWrite, "Set the bit to reorder TX data of the word in DDR mode.">,
      Field<"SPI_FMEM_DDR_CMD_DIS", 4, 1, ReadWrite, "the bit is used to disable dual edge in command phase when DDR mode.">,
      Field<"SPI_FMEM_OUTMINBYTELEN", 5, 7, ReadWrite, "It is the minimum output data length in the panda device.">,
      Field<"SPI_FMEM_USR_DDR_DQS_THD", 14, 7, ReadWrite, "The delay number of data strobe which from memory based on SPI_CLK.">,
      Field<"SPI_FMEM_DDR_DQS_LOOP", 21, 1, ReadWrite, "1: Use internal signal as data strobe, the strobe can not be delayed by input timing module. 0: Use input SPI_DQS signal from PAD as data strobe, the strobe can be delayed by input timing module">,
      Field<"SPI_FMEM_DDR_DQS_LOOP_MODE", 22, 1, ReadWrite, "When SPI_FMEM_DDR_DQS_LOOP and SPI_FMEM_DDR_EN are set, 1: Use internal SPI_CLK as data strobe. 0: Use internal ~SPI_CLK as data strobe. Otherwise this bit is not active.">,
      Field<"SPI_FMEM_CLK_DIFF_EN", 24, 1, ReadWrite, "Set this bit to enable the differential SPI_CLK#.">,
      Field<"SPI_FMEM_HYPERBUS_MODE", 25, 1, ReadWrite, "Set this bit to enable the SPI HyperBus mode.">,
      Field<"SPI_FMEM_DQS_CA_IN", 26, 1, ReadWrite, "Set this bit to enable the input of SPI_DQS signal in SPI phases of CMD and ADDR.">,
      Field<"SPI_FMEM_HYPERBUS_DUMMY_2X", 27, 1, ReadWrite, "Set this bit to enable the vary dummy function in SPI HyperBus mode, when SPI0 accesses flash or SPI1 accesses flash or sram.">,
      Field<"SPI_FMEM_CLK_DIFF_INV", 28, 1, ReadWrite, "Set this bit to invert SPI_DIFF when accesses to flash. .">,
      Field<"SPI_FMEM_OCTA_RAM_ADDR", 29, 1, ReadWrite, "Set this bit to enable octa_ram address out when accesses to flash, which means ADDR_OUT[31:0] = {spi_usr_addr_value[25:4], 6'd0, spi_usr_addr_value[3:1], 1'b0}.">,
      Field<"SPI_FMEM_HYPERBUS_CA", 30, 1, ReadWrite, "Set this bit to enable HyperRAM address out when accesses to flash, which means ADDR_OUT[31:0] = {spi_usr_addr_value[19:4], 13'd0, spi_usr_addr_value[3:1]}.">,
    ], "SPI1 DDR control register">,
    Register<"CLOCK_GATE", 0xe8, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "Register clock gate enable signal. 1: Enable. 0: Disable.">,
    ], "SPI1 clk_gate register">,
    Register<"INT_ENA", 0xf0, 32, [
      Field<"PER_END_INT_ENA", 0, 1, ReadWrite, "The enable bit for SPI_MEM_PER_END_INT interrupt.">,
      Field<"PES_END_INT_ENA", 1, 1, ReadWrite, "The enable bit for SPI_MEM_PES_END_INT interrupt.">,
      Field<"TOTAL_TRANS_END_INT_ENA", 2, 1, ReadWrite, "The enable bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt.">,
      Field<"BROWN_OUT_INT_ENA", 3, 1, ReadWrite, "The enable bit for SPI_MEM_BROWN_OUT_INT interrupt.">,
    ], "SPI1 interrupt enable register">,
    Register<"INT_CLR", 0xf4, 32, [
      Field<"PER_END_INT_CLR", 0, 1, WriteOneToClear, "The clear bit for SPI_MEM_PER_END_INT interrupt.">,
      Field<"PES_END_INT_CLR", 1, 1, WriteOneToClear, "The clear bit for SPI_MEM_PES_END_INT interrupt.">,
      Field<"TOTAL_TRANS_END_INT_CLR", 2, 1, WriteOneToClear, "The clear bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt.">,
      Field<"BROWN_OUT_INT_CLR", 3, 1, WriteOneToClear, "The status bit for SPI_MEM_BROWN_OUT_INT interrupt.">,
    ], "SPI1 interrupt clear register">,
    Register<"INT_RAW", 0xf8, 32, [
      Field<"PER_END_INT_RAW", 0, 1, ReadWriteOneToClear, "The raw bit for SPI_MEM_PER_END_INT interrupt. 1: Triggered when Auto Resume command (0x7A) is sent and flash is resumed successfully. 0: Others.">,
      Field<"PES_END_INT_RAW", 1, 1, ReadWriteOneToClear, "The raw bit for SPI_MEM_PES_END_INT interrupt.1: Triggered when Auto Suspend command (0x75) is sent and flash is suspended successfully. 0: Others.">,
      Field<"TOTAL_TRANS_END_INT_RAW", 2, 1, ReadWriteOneToClear, "The raw bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt. 1: Triggered when SPI1 transfer is done and flash is already idle. When WRSR/PP/SE/BE/CE is sent and PES/PER command is sent, this bit is set when WRSR/PP/SE/BE/CE is success. 0: Others.">,
      Field<"BROWN_OUT_INT_RAW", 3, 1, ReadWriteOneToClear, "The raw bit for SPI_MEM_BROWN_OUT_INT interrupt. 1: Triggered condition is that chip is loosing power and RTC module sends out brown out close flash request to SPI1. After SPI1 sends out suspend command to flash, this interrupt is triggered and MSPI returns to idle state. 0: Others.">,
    ], "SPI1 interrupt raw register">,
    Register<"INT_ST", 0xfc, 32, [
      Field<"PER_END_INT_ST", 0, 1, Read, "The status bit for SPI_MEM_PER_END_INT interrupt.">,
      Field<"PES_END_INT_ST", 1, 1, Read, "The status bit for SPI_MEM_PES_END_INT interrupt.">,
      Field<"TOTAL_TRANS_END_INT_ST", 2, 1, Read, "The status bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt.">,
      Field<"BROWN_OUT_INT_ST", 3, 1, Read, "The status bit for SPI_MEM_BROWN_OUT_INT interrupt.">,
    ], "SPI1 interrupt status register">,
    Register<"DATE", 0x3fc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "SPI register version.">,
    ], "SPI0 version control register">,
  ];
}

class SPI1Instance<string Name, int Base> : PeripheralInstance<Name, Base, SPI1Peripheral>;
def SPI1 : SPI1Instance<"SPI1", 0x60002000>;

#endif // _PERIPHERALS_SPI1_TD
