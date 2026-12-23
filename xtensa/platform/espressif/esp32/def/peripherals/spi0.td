#ifndef _PERIPHERALS_SPI0_TD
#define _PERIPHERALS_SPI0_TD

include "base.td"

def SPI0Peripheral : PeripheralType<"SPI0", "SPI (Serial Peripheral Interface) Controller 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"CMD", 0x0, 32, [
      Field<"FLASH_PER", 16, 1, ReadWrite, "program erase resume bit program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_PES", 17, 1, ReadWrite, "program erase suspend bit program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"USR", 18, 1, ReadWrite, "User define command enable. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_HPM", 19, 1, ReadWrite, "Drive Flash into high performance mode. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_RES", 20, 1, ReadWrite, "This bit combined with reg_resandres bit releases Flash from the power-down state or high performance mode and obtains the devices ID. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_DP", 21, 1, ReadWrite, "Drive Flash into power down. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_CE", 22, 1, ReadWrite, "Chip erase enable. Chip erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_BE", 23, 1, ReadWrite, "Block erase enable. A 64KB block is erased via SPI command D8H. Block erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_SE", 24, 1, ReadWrite, "Sector erase enable. A 4KB sector is erased via SPI command 20H. Sector erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_PP", 25, 1, ReadWrite, "Page program enable(1 byte ~256 bytes data to be programmed). Page program operation will be triggered when the bit is set. The bit will be cleared once the operation done .1: enable 0: disable.">,
      Field<"FLASH_WRSR", 26, 1, ReadWrite, "Write status register enable. Write status operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_RDSR", 27, 1, ReadWrite, "Read status register-1. Read status operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.">,
      Field<"FLASH_RDID", 28, 1, ReadWrite, "Read JEDEC ID . Read ID command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.">,
      Field<"FLASH_WRDI", 29, 1, ReadWrite, "Write flash disable. Write disable command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.">,
      Field<"FLASH_WREN", 30, 1, ReadWrite, "Write flash enable. Write enable command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.">,
      Field<"FLASH_READ", 31, 1, ReadWrite, "Read flash enable. Read flash operation will be triggered when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.">,
    ], "">,
    Register<"ADDR", 0x4, 32, [], "">,
    Register<"CTRL", 0x8, 32, [
      Field<"FCS_CRC_EN", 10, 1, ReadWrite, "For SPI1 initialize crc32 module before writing encrypted data to flash. Active low.">,
      Field<"TX_CRC_EN", 11, 1, ReadWrite, "For SPI1 enable crc32 when writing encrypted data to flash. 1: enable 0:disable">,
      Field<"WAIT_FLASH_IDLE_EN", 12, 1, ReadWrite, "wait flash idle when program flash or erase flash. 1: enable 0: disable.">,
      Field<"FASTRD_MODE", 13, 1, ReadWrite, "This bit enable the bits: spi_fread_qio spi_fread_dio spi_fread_qout and spi_fread_dout. 1: enable 0: disable.">,
      Field<"FREAD_DUAL", 14, 1, ReadWrite, "In the read operations read-data phase apply 2 signals. 1: enable 0: disable.">,
      Field<"RESANDRES", 15, 1, ReadWrite, "The Device ID is read out to SPI_RD_STATUS register, this bit combine with spi_flash_res bit. 1: enable 0: disable.">,
      Field<"FREAD_QUAD", 20, 1, ReadWrite, "In the read operations read-data phase apply 4 signals. 1: enable 0: disable.">,
      Field<"WP", 21, 1, ReadWrite, "Write protect signal output when SPI is idle. 1: output high 0: output low.">,
      Field<"WRSR_2B", 22, 1, ReadWrite, "two bytes data will be written to status register when it is set. 1: enable 0: disable.">,
      Field<"FREAD_DIO", 23, 1, ReadWrite, "In the read operations address phase and read-data phase apply 2 signals. 1: enable 0: disable.">,
      Field<"FREAD_QIO", 24, 1, ReadWrite, "In the read operations address phase and read-data phase apply 4 signals. 1: enable 0: disable.">,
      Field<"RD_BIT_ORDER", 25, 1, ReadWrite, "In read-data (MISO) phase 1: LSB first 0: MSB first">,
      Field<"WR_BIT_ORDER", 26, 1, ReadWrite, "In command address write-data (MOSI) phases 1: LSB firs 0: MSB first">,
    ], "">,
    Register<"CTRL1", 0xc, 32, [
      Field<"CS_HOLD_DELAY_RES", 16, 12, ReadWrite, "Delay cycles of resume Flash when resume Flash is enable by spi clock.">,
      Field<"CS_HOLD_DELAY", 28, 4, ReadWrite, "SPI cs signal is delayed by spi clock cycles">,
    ], "">,
    Register<"RD_STATUS", 0x10, 32, [
      Field<"STATUS", 0, 16, ReadWrite, "In the slave mode, it is the status for master to read out.">,
      Field<"WB_MODE", 16, 8, ReadWrite, "Mode bits in the flash fast read mode, it is combined with spi_fastrd_mode bit.">,
      Field<"STATUS_EXT", 24, 8, ReadWrite, "In the slave mode,it is the status for master to read out.">,
    ], "">,
    Register<"CTRL2", 0x14, 32, [
      Field<"SETUP_TIME", 0, 4, ReadWrite, "(cycles-1) of ¡°prepare¡± phase by spi clock, this bits combined with spi_cs_setup bit.">,
      Field<"HOLD_TIME", 4, 4, ReadWrite, "delay cycles of cs pin by spi clock, this bits combined with spi_cs_hold bit.">,
      Field<"CK_OUT_LOW_MODE", 8, 4, ReadWrite, "modify spi clock duty ratio when the value is lager than 8, the bits are combined with spi_clkcnt_N bits and spi_clkcnt_L bits.">,
      Field<"CK_OUT_HIGH_MODE", 12, 4, ReadWrite, "modify spi clock duty ratio when the value is lager than 8, the bits are combined with spi_clkcnt_N bits and spi_clkcnt_H bits.">,
      Field<"MISO_DELAY_MODE", 16, 2, ReadWrite, "MISO signals are delayed by spi_clk. 0: zero 1: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by half cycle else delayed by one cycle 2: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by one cycle else delayed by half cycle 3: delayed one cycle">,
      Field<"MISO_DELAY_NUM", 18, 3, ReadWrite, "MISO signals are delayed by system clock cycles">,
      Field<"MOSI_DELAY_MODE", 21, 2, ReadWrite, "MOSI signals are delayed by spi_clk. 0: zero 1: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by half cycle else delayed by one cycle 2: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by one cycle else delayed by half cycle 3: delayed one cycle">,
      Field<"MOSI_DELAY_NUM", 23, 3, ReadWrite, "MOSI signals are delayed by system clock cycles">,
      Field<"CS_DELAY_MODE", 26, 2, ReadWrite, "spi_cs signal is delayed by spi_clk . 0: zero 1: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by half cycle else delayed by one cycle 2: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by one cycle else delayed by half cycle 3: delayed one cycle">,
      Field<"CS_DELAY_NUM", 28, 4, ReadWrite, "spi_cs signal is delayed by system clock cycles">,
    ], "">,
    Register<"CLOCK", 0x18, 32, [
      Field<"CLKCNT_L", 0, 6, ReadWrite, "In the master mode it must be equal to spi_clkcnt_N. In the slave mode it must be 0.">,
      Field<"CLKCNT_H", 6, 6, ReadWrite, "In the master mode it must be floor((spi_clkcnt_N+1)/2-1). In the slave mode it must be 0.">,
      Field<"CLKCNT_N", 12, 6, ReadWrite, "In the master mode it is the divider of spi_clk. So spi_clk frequency is system/(spi_clkdiv_pre+1)/(spi_clkcnt_N+1)">,
      Field<"CLKDIV_PRE", 18, 13, ReadWrite, "In the master mode it is pre-divider of spi_clk.">,
      Field<"CLK_EQU_SYSCLK", 31, 1, ReadWrite, "In the master mode 1: spi_clk is eqaul to system 0: spi_clk is divided from system clock.">,
    ], "">,
    Register<"USER", 0x1c, 32, [
      Field<"DOUTDIN", 0, 1, ReadWrite, "Set the bit to enable full duplex communication. 1: enable 0: disable.">,
      Field<"CS_HOLD", 4, 1, ReadWrite, "spi cs keep low when spi is in ¡°done¡± phase. 1: enable 0: disable.">,
      Field<"CS_SETUP", 5, 1, ReadWrite, "spi cs is enable when spi is in ¡°prepare¡± phase. 1: enable 0: disable.">,
      Field<"CK_I_EDGE", 6, 1, ReadWrite, "In the slave mode the bit is same as spi_ck_out_edge in master mode. It is combined with spi_miso_delay_mode bits.">,
      Field<"CK_OUT_EDGE", 7, 1, ReadWrite, "the bit combined with spi_mosi_delay_mode bits to set mosi signal delay mode.">,
      Field<"RD_BYTE_ORDER", 10, 1, ReadWrite, "In read-data (MISO) phase 1: big-endian 0: little_endian">,
      Field<"WR_BYTE_ORDER", 11, 1, ReadWrite, "In command address write-data (MOSI) phases 1: big-endian 0: litte_endian">,
      Field<"FWRITE_DUAL", 12, 1, ReadWrite, "In the write operations read-data phase apply 2 signals">,
      Field<"FWRITE_QUAD", 13, 1, ReadWrite, "In the write operations read-data phase apply 4 signals">,
      Field<"FWRITE_DIO", 14, 1, ReadWrite, "In the write operations address phase and read-data phase apply 2 signals.">,
      Field<"FWRITE_QIO", 15, 1, ReadWrite, "In the write operations address phase and read-data phase apply 4 signals.">,
      Field<"SIO", 16, 1, ReadWrite, "Set the bit to enable 3-line half duplex communication mosi and miso signals share the same pin. 1: enable 0: disable.">,
      Field<"USR_HOLD_POL", 17, 1, ReadWrite, "It is combined with hold bits to set the polarity of spi hold line 1: spi will be held when spi hold line is high 0: spi will be held when spi hold line is low">,
      Field<"USR_DOUT_HOLD", 18, 1, ReadWrite, "spi is hold at data out state the bit combined with spi_usr_hold_pol bit.">,
      Field<"USR_DIN_HOLD", 19, 1, ReadWrite, "spi is hold at data in state the bit combined with spi_usr_hold_pol bit.">,
      Field<"USR_DUMMY_HOLD", 20, 1, ReadWrite, "spi is hold at dummy state the bit combined with spi_usr_hold_pol bit.">,
      Field<"USR_ADDR_HOLD", 21, 1, ReadWrite, "spi is hold at address state the bit combined with spi_usr_hold_pol bit.">,
      Field<"USR_CMD_HOLD", 22, 1, ReadWrite, "spi is hold at command state the bit combined with spi_usr_hold_pol bit.">,
      Field<"USR_PREP_HOLD", 23, 1, ReadWrite, "spi is hold at prepare state the bit combined with spi_usr_hold_pol bit.">,
      Field<"USR_MISO_HIGHPART", 24, 1, ReadWrite, "read-data phase only access to high-part of the buffer spi_w8~spi_w15. 1: enable 0: disable.">,
      Field<"USR_MOSI_HIGHPART", 25, 1, ReadWrite, "write-data phase only access to high-part of the buffer spi_w8~spi_w15. 1: enable 0: disable.">,
      Field<"USR_DUMMY_IDLE", 26, 1, ReadWrite, "spi clock is disable in dummy phase when the bit is enable.">,
      Field<"USR_MOSI", 27, 1, ReadWrite, "This bit enable the write-data phase of an operation.">,
      Field<"USR_MISO", 28, 1, ReadWrite, "This bit enable the read-data phase of an operation.">,
      Field<"USR_DUMMY", 29, 1, ReadWrite, "This bit enable the dummy phase of an operation.">,
      Field<"USR_ADDR", 30, 1, ReadWrite, "This bit enable the address phase of an operation.">,
      Field<"USR_COMMAND", 31, 1, ReadWrite, "This bit enable the command phase of an operation.">,
    ], "">,
    Register<"USER1", 0x20, 32, [
      Field<"USR_DUMMY_CYCLELEN", 0, 8, ReadWrite, "The length in spi_clk cycles of dummy phase. The register value shall be (cycle_num-1).">,
      Field<"USR_ADDR_BITLEN", 26, 6, Read, "The length in bits of address phase. The register value shall be (bit_num-1).">,
    ], "">,
    Register<"USER2", 0x24, 32, [
      Field<"USR_COMMAND_VALUE", 0, 16, ReadWrite, "The value of command.">,
      Field<"USR_COMMAND_BITLEN", 28, 4, ReadWrite, "The length in bits of command phase. The register value shall be (bit_num-1)">,
    ], "">,
    Register<"MOSI_DLEN", 0x28, 32, [
      Field<"USR_MOSI_DBITLEN", 0, 24, ReadWrite, "The length in bits of write-data. The register value shall be (bit_num-1).">,
    ], "">,
    Register<"MISO_DLEN", 0x2c, 32, [
      Field<"USR_MISO_DBITLEN", 0, 24, ReadWrite, "The length in bits of read-data. The register value shall be (bit_num-1).">,
    ], "">,
    Register<"SLV_WR_STATUS", 0x30, 32, [
      Field<"SLV_WR_ST", 0, 32, ReadWrite, "In the slave mode this register are the status register for the master to write into. In the master mode this register are the higher 32bits in the 64 bits address condition.">,
    ], "">,
    Register<"PIN", 0x34, 32, [
      Field<"CS0_DIS", 0, 1, ReadWrite, "SPI CS0 pin enable, 1: disable CS0, 0: spi_cs0 signal is from/to CS0 pin">,
      Field<"CS1_DIS", 1, 1, ReadWrite, "SPI CS1 pin enable, 1: disable CS1, 0: spi_cs1 signal is from/to CS1 pin">,
      Field<"CS2_DIS", 2, 1, ReadWrite, "SPI CS2 pin enable, 1: disable CS2, 0: spi_cs2 signal is from/to CS2 pin">,
      Field<"CK_DIS", 5, 1, ReadWrite, "1: spi clk out disable 0: spi clk out enable">,
      Field<"MASTER_CS_POL", 6, 3, ReadWrite, "In the master mode the bits are the polarity of spi cs line the value is equivalent to spi_cs ^ spi_master_cs_pol.">,
      Field<"MASTER_CK_SEL", 11, 3, ReadWrite, "In the master mode spi cs line is enable as spi clk it is combined with spi_cs0_dis spi_cs1_dis spi_cs2_dis.">,
      Field<"CK_IDLE_EDGE", 29, 1, ReadWrite, "1: spi clk line is high when idle 0: spi clk line is low when idle">,
      Field<"CS_KEEP_ACTIVE", 30, 1, ReadWrite, "spi cs line keep low when the bit is set.">,
    ], "">,
    Register<"SLAVE", 0x38, 32, [
      Field<"SLV_RD_BUF_DONE", 0, 1, ReadWrite, "The interrupt raw bit for the completion of read-buffer operation in the slave mode.">,
      Field<"SLV_WR_BUF_DONE", 1, 1, ReadWrite, "The interrupt raw bit for the completion of write-buffer operation in the slave mode.">,
      Field<"SLV_RD_STA_DONE", 2, 1, ReadWrite, "The interrupt raw bit for the completion of read-status operation in the slave mode.">,
      Field<"SLV_WR_STA_DONE", 3, 1, ReadWrite, "The interrupt raw bit for the completion of write-status operation in the slave mode.">,
      Field<"TRANS_DONE", 4, 1, ReadWrite, "The interrupt raw bit for the completion of any operation in both the master mode and the slave mode.">,
      Field<"INT_EN", 5, 5, ReadWrite, "Interrupt enable bits for the below 5 sources">,
      Field<"CS_I_MODE", 10, 2, ReadWrite, "In the slave mode this bits used to synchronize the input spi cs signal and eliminate spi cs jitter.">,
      Field<"SLV_LAST_COMMAND", 17, 3, Read, "In the slave mode it is the value of command.">,
      Field<"SLV_LAST_STATE", 20, 3, Read, "In the slave mode it is the state of spi state machine.">,
      Field<"TRANS_CNT", 23, 4, Read, "The operations counter in both the master mode and the slave mode. 4: read-status">,
      Field<"SLV_CMD_DEFINE", 27, 1, ReadWrite, "1: slave mode commands are defined in SPI_SLAVE3. 0: slave mode commands are fixed as: 1: write-status 2: write-buffer and 3: read-buffer.">,
      Field<"SLV_WR_RD_STA_EN", 28, 1, ReadWrite, "write and read status enable in the slave mode">,
      Field<"SLV_WR_RD_BUF_EN", 29, 1, ReadWrite, "write and read buffer enable in the slave mode">,
      Field<"MODE", 30, 1, ReadWrite, "1: slave mode 0: master mode.">,
      Field<"SYNC_RESET", 31, 1, ReadWrite, "Software reset enable, reset the spi clock line cs line and data lines.">,
    ], "">,
    Register<"SLAVE1", 0x3c, 32, [
      Field<"SLV_RDBUF_DUMMY_EN", 0, 1, ReadWrite, "In the slave mode it is the enable bit of dummy phase for read-buffer operations.">,
      Field<"SLV_WRBUF_DUMMY_EN", 1, 1, ReadWrite, "In the slave mode it is the enable bit of dummy phase for write-buffer operations.">,
      Field<"SLV_RDSTA_DUMMY_EN", 2, 1, ReadWrite, "In the slave mode it is the enable bit of dummy phase for read-status operations.">,
      Field<"SLV_WRSTA_DUMMY_EN", 3, 1, ReadWrite, "In the slave mode it is the enable bit of dummy phase for write-status operations.">,
      Field<"SLV_WR_ADDR_BITLEN", 4, 6, ReadWrite, "In the slave mode it is the address length in bits for write-buffer operation. The register value shall be (bit_num-1).">,
      Field<"SLV_RD_ADDR_BITLEN", 10, 6, ReadWrite, "In the slave mode it is the address length in bits for read-buffer operation. The register value shall be (bit_num-1).">,
      Field<"SLV_STATUS_READBACK", 25, 1, ReadWrite, "In the slave mode 1:read register of SPI_SLV_WR_STATUS 0: read register of SPI_RD_STATUS.">,
      Field<"SLV_STATUS_FAST_EN", 26, 1, ReadWrite, "In the slave mode enable fast read status.">,
      Field<"SLV_STATUS_BITLEN", 27, 5, ReadWrite, "In the slave mode it is the length of status bit.">,
    ], "">,
    Register<"SLAVE2", 0x40, 32, [
      Field<"SLV_RDSTA_DUMMY_CYCLELEN", 0, 8, ReadWrite, "In the slave mode it is the length in spi_clk cycles of dummy phase for read-status operations. The register value shall be (cycle_num-1).">,
      Field<"SLV_WRSTA_DUMMY_CYCLELEN", 8, 8, ReadWrite, "In the slave mode it is the length in spi_clk cycles of dummy phase for write-status operations. The register value shall be (cycle_num-1).">,
      Field<"SLV_RDBUF_DUMMY_CYCLELEN", 16, 8, ReadWrite, "In the slave mode it is the length in spi_clk cycles of dummy phase for read-buffer operations. The register value shall be (cycle_num-1).">,
      Field<"SLV_WRBUF_DUMMY_CYCLELEN", 24, 8, ReadWrite, "In the slave mode it is the length in spi_clk cycles of dummy phase for write-buffer operations. The register value shall be (cycle_num-1).">,
    ], "">,
    Register<"SLAVE3", 0x44, 32, [
      Field<"SLV_RDBUF_CMD_VALUE", 0, 8, ReadWrite, "In the slave mode it is the value of read-buffer command.">,
      Field<"SLV_WRBUF_CMD_VALUE", 8, 8, ReadWrite, "In the slave mode it is the value of write-buffer command.">,
      Field<"SLV_RDSTA_CMD_VALUE", 16, 8, ReadWrite, "In the slave mode it is the value of read-status command.">,
      Field<"SLV_WRSTA_CMD_VALUE", 24, 8, ReadWrite, "In the slave mode it is the value of write-status command.">,
    ], "">,
    Register<"SLV_WRBUF_DLEN", 0x48, 32, [
      Field<"SLV_WRBUF_DBITLEN", 0, 24, ReadWrite, "In the slave mode it is the length in bits for write-buffer operations. The register value shall be (bit_num-1).">,
    ], "">,
    Register<"SLV_RDBUF_DLEN", 0x4c, 32, [
      Field<"SLV_RDBUF_DBITLEN", 0, 24, ReadWrite, "In the slave mode it is the length in bits for read-buffer operations. The register value shall be (bit_num-1).">,
    ], "">,
    Register<"CACHE_FCTRL", 0x50, 32, [
      Field<"CACHE_REQ_EN", 0, 1, ReadWrite, "For SPI0 Cache access enable 1: enable 0:disable.">,
      Field<"CACHE_USR_CMD_4BYTE", 1, 1, ReadWrite, "For SPI0 cache read flash with 4 bytes command 1: enable 0:disable.">,
      Field<"CACHE_FLASH_USR_CMD", 2, 1, ReadWrite, "For SPI0 cache read flash for user define command 1: enable 0:disable.">,
      Field<"CACHE_FLASH_PES_EN", 3, 1, ReadWrite, "For SPI0 spi1 send suspend command before cache read flash 1: enable 0:disable.">,
    ], "">,
    Register<"CACHE_SCTRL", 0x54, 32, [
      Field<"USR_SRAM_DIO", 1, 1, ReadWrite, "For SPI0 In the spi sram mode spi dual I/O mode enable 1: enable 0:disable">,
      Field<"USR_SRAM_QIO", 2, 1, ReadWrite, "For SPI0 In the spi sram mode spi quad I/O mode enable 1: enable 0:disable">,
      Field<"USR_WR_SRAM_DUMMY", 3, 1, ReadWrite, "For SPI0 In the spi sram mode it is the enable bit of dummy phase for write operations.">,
      Field<"USR_RD_SRAM_DUMMY", 4, 1, ReadWrite, "For SPI0 In the spi sram mode it is the enable bit of dummy phase for read operations.">,
      Field<"CACHE_SRAM_USR_RCMD", 5, 1, ReadWrite, "For SPI0 In the spi sram mode cache read sram for user define command.">,
      Field<"SRAM_BYTES_LEN", 6, 8, ReadWrite, "For SPI0 In the sram mode it is the byte length of spi read sram data.">,
      Field<"SRAM_DUMMY_CYCLELEN", 14, 8, ReadWrite, "For SPI0 In the sram mode it is the length in bits of address phase. The register value shall be (bit_num-1).">,
      Field<"SRAM_ADDR_BITLEN", 22, 6, ReadWrite, "For SPI0 In the sram mode it is the length in bits of address phase. The register value shall be (bit_num-1).">,
      Field<"CACHE_SRAM_USR_WCMD", 28, 1, ReadWrite, "For SPI0 In the spi sram mode cache write sram for user define command">,
    ], "">,
    Register<"SRAM_CMD", 0x58, 32, [
      Field<"SRAM_DIO", 0, 1, ReadWrite, "For SPI0 SRAM DIO mode enable . SRAM DIO enable command will be send when the bit is set. The bit will be cleared once the operation done.">,
      Field<"SRAM_QIO", 1, 1, ReadWrite, "For SPI0 SRAM QIO mode enable . SRAM QIO enable command will be send when the bit is set. The bit will be cleared once the operation done.">,
      Field<"SRAM_RSTIO", 4, 1, ReadWrite, "For SPI0 SRAM IO mode reset enable. SRAM IO mode reset operation will be triggered when the bit is set. The bit will be cleared once the operation done">,
    ], "">,
    Register<"SRAM_DRD_CMD", 0x5c, 32, [
      Field<"CACHE_SRAM_USR_RD_CMD_VALUE", 0, 16, ReadWrite, "For SPI0 When cache mode is enable it is the read command value of command phase for SRAM.">,
      Field<"CACHE_SRAM_USR_RD_CMD_BITLEN", 28, 4, ReadWrite, "For SPI0 When cache mode is enable it is the length in bits of command phase for SRAM. The register value shall be (bit_num-1).">,
    ], "">,
    Register<"SRAM_DWR_CMD", 0x60, 32, [
      Field<"CACHE_SRAM_USR_WR_CMD_VALUE", 0, 16, ReadWrite, "For SPI0 When cache mode is enable it is the write command value of command phase for SRAM.">,
      Field<"CACHE_SRAM_USR_WR_CMD_BITLEN", 28, 4, ReadWrite, "For SPI0 When cache mode is enable it is the in bits of command phase for SRAM. The register value shall be (bit_num-1).">,
    ], "">,
    Register<"SLV_RD_BIT", 0x64, 32, [
      Field<"SLV_RDATA_BIT", 0, 24, ReadWrite, "In the slave mode it is the bit length of read data. The value is the length - 1.">,
    ], "">,
    Register<"W0", 0x80, 32, [
      Field<"BUF0", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W1", 0x84, 32, [
      Field<"BUF1", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W2", 0x88, 32, [
      Field<"BUF2", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W3", 0x8c, 32, [
      Field<"BUF3", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W4", 0x90, 32, [
      Field<"BUF4", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W5", 0x94, 32, [
      Field<"BUF5", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W6", 0x98, 32, [
      Field<"BUF6", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W7", 0x9c, 32, [
      Field<"BUF7", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W8", 0xa0, 32, [
      Field<"BUF8", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W9", 0xa4, 32, [
      Field<"BUF9", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W10", 0xa8, 32, [
      Field<"BUF10", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W11", 0xac, 32, [
      Field<"BUF11", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W12", 0xb0, 32, [
      Field<"BUF12", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W13", 0xb4, 32, [
      Field<"BUF13", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W14", 0xb8, 32, [
      Field<"BUF14", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"W15", 0xbc, 32, [
      Field<"BUF15", 0, 32, ReadWrite, "data buffer">,
    ], "">,
    Register<"TX_CRC", 0xc0, 32, [
      Field<"DATA", 0, 32, ReadWrite, "For SPI1 the value of crc32 for 256 bits data.">,
    ], "">,
    Register<"EXT0", 0xf0, 32, [
      Field<"T_PP_TIME", 0, 12, ReadWrite, "page program delay time by system clock.">,
      Field<"T_PP_SHIFT", 16, 4, ReadWrite, "page program delay time shift .">,
      Field<"T_PP_ENA", 31, 1, ReadWrite, "page program delay enable.">,
    ], "">,
    Register<"EXT1", 0xf4, 32, [
      Field<"T_ERASE_TIME", 0, 12, ReadWrite, "erase flash delay time by system clock.">,
      Field<"T_ERASE_SHIFT", 16, 4, ReadWrite, "erase flash delay time shift.">,
      Field<"T_ERASE_ENA", 31, 1, ReadWrite, "erase flash delay enable.">,
    ], "">,
    Register<"EXT2", 0xf8, 32, [
      Field<"ST", 0, 3, Read, "The status of spi state machine .">,
    ], "">,
    Register<"EXT3", 0xfc, 32, [
      Field<"INT_HOLD_ENA", 0, 2, ReadWrite, "This register is for two SPI masters to share the same cs clock and data signals. The bits of one SPI are set if the other SPI is busy the SPI will be hold. 1(3): hold at ¡°idle¡± phase 2: hold at ¡°prepare¡± phase.">,
    ], "">,
    Register<"DMA_CONF", 0x100, 32, [
      Field<"IN_RST", 2, 1, ReadWrite, "The bit is used to reset in dma fsm and in data fifo pointer.">,
      Field<"OUT_RST", 3, 1, ReadWrite, "The bit is used to reset out dma fsm and out data fifo pointer.">,
      Field<"AHBM_FIFO_RST", 4, 1, ReadWrite, "reset spi dma ahb master fifo pointer.">,
      Field<"AHBM_RST", 5, 1, ReadWrite, "reset spi dma ahb master.">,
      Field<"IN_LOOP_TEST", 6, 1, ReadWrite, "Set bit to test in link.">,
      Field<"OUT_LOOP_TEST", 7, 1, ReadWrite, "Set bit to test out link.">,
      Field<"OUT_AUTO_WRBACK", 8, 1, ReadWrite, "when the link is empty jump to next automatically.">,
      Field<"OUT_EOF_MODE", 9, 1, ReadWrite, "out eof flag generation mode . 1: when dma pop all data from fifo 0:when ahb push all data to fifo.">,
      Field<"OUTDSCR_BURST_EN", 10, 1, ReadWrite, "read descriptor use burst mode when read data for memory.">,
      Field<"INDSCR_BURST_EN", 11, 1, ReadWrite, "read descriptor use burst mode when write data to memory.">,
      Field<"OUT_DATA_BURST_EN", 12, 1, ReadWrite, "spi dma read data from memory in burst mode.">,
      Field<"DMA_RX_STOP", 14, 1, ReadWrite, "spi dma read data stop when in continue tx/rx mode.">,
      Field<"DMA_TX_STOP", 15, 1, ReadWrite, "spi dma write data stop when in continue tx/rx mode.">,
      Field<"DMA_CONTINUE", 16, 1, ReadWrite, "spi dma continue tx/rx data.">,
    ], "">,
    Register<"DMA_OUT_LINK", 0x104, 32, [
      Field<"OUTLINK_ADDR", 0, 20, ReadWrite, "The address of the first outlink descriptor.">,
      Field<"OUTLINK_STOP", 28, 1, ReadWrite, "Set the bit to stop to use outlink descriptor.">,
      Field<"OUTLINK_START", 29, 1, ReadWrite, "Set the bit to start to use outlink descriptor.">,
      Field<"OUTLINK_RESTART", 30, 1, ReadWrite, "Set the bit to mount on new outlink descriptors.">,
    ], "">,
    Register<"DMA_IN_LINK", 0x108, 32, [
      Field<"INLINK_ADDR", 0, 20, ReadWrite, "The address of the first inlink descriptor.">,
      Field<"INLINK_AUTO_RET", 20, 1, ReadWrite, "when the bit is set inlink descriptor returns to the next descriptor while a packet is wrong">,
      Field<"INLINK_STOP", 28, 1, ReadWrite, "Set the bit to stop to use inlink descriptor.">,
      Field<"INLINK_START", 29, 1, ReadWrite, "Set the bit to start to use inlink descriptor.">,
      Field<"INLINK_RESTART", 30, 1, ReadWrite, "Set the bit to mount on new inlink descriptors.">,
    ], "">,
    Register<"DMA_STATUS", 0x10c, 32, [
      Field<"DMA_RX_EN", 0, 1, Read, "spi dma read data status bit.">,
      Field<"DMA_TX_EN", 1, 1, Read, "spi dma write data status bit.">,
    ], "">,
    Register<"DMA_INT_ENA", 0x110, 32, [
      Field<"INLINK_DSCR_EMPTY_INT_ENA", 0, 1, ReadWrite, "The enable bit for lack of enough inlink descriptors.">,
      Field<"OUTLINK_DSCR_ERROR_INT_ENA", 1, 1, ReadWrite, "The enable bit for outlink descriptor error.">,
      Field<"INLINK_DSCR_ERROR_INT_ENA", 2, 1, ReadWrite, "The enable bit for inlink descriptor error.">,
      Field<"IN_DONE_INT_ENA", 3, 1, ReadWrite, "The enable bit for completing usage of a inlink descriptor.">,
      Field<"IN_ERR_EOF_INT_ENA", 4, 1, ReadWrite, "The enable bit for receiving error.">,
      Field<"IN_SUC_EOF_INT_ENA", 5, 1, ReadWrite, "The enable bit for completing receiving all the packets from host.">,
      Field<"OUT_DONE_INT_ENA", 6, 1, ReadWrite, "The enable bit for completing usage of a outlink descriptor .">,
      Field<"OUT_EOF_INT_ENA", 7, 1, ReadWrite, "The enable bit for sending a packet to host done.">,
      Field<"OUT_TOTAL_EOF_INT_ENA", 8, 1, ReadWrite, "The enable bit for sending all the packets to host done.">,
    ], "">,
    Register<"DMA_INT_RAW", 0x114, 32, [
      Field<"INLINK_DSCR_EMPTY_INT_RAW", 0, 1, Read, "The raw bit for lack of enough inlink descriptors.">,
      Field<"OUTLINK_DSCR_ERROR_INT_RAW", 1, 1, Read, "The raw bit for outlink descriptor error.">,
      Field<"INLINK_DSCR_ERROR_INT_RAW", 2, 1, Read, "The raw bit for inlink descriptor error.">,
      Field<"IN_DONE_INT_RAW", 3, 1, Read, "The raw bit for completing usage of a inlink descriptor.">,
      Field<"IN_ERR_EOF_INT_RAW", 4, 1, Read, "The raw bit for receiving error.">,
      Field<"IN_SUC_EOF_INT_RAW", 5, 1, Read, "The raw bit for completing receiving all the packets from host.">,
      Field<"OUT_DONE_INT_RAW", 6, 1, Read, "The raw bit for completing usage of a outlink descriptor.">,
      Field<"OUT_EOF_INT_RAW", 7, 1, Read, "The raw bit for sending a packet to host done.">,
      Field<"OUT_TOTAL_EOF_INT_RAW", 8, 1, Read, "The raw bit for sending all the packets to host done.">,
    ], "">,
    Register<"DMA_INT_ST", 0x118, 32, [
      Field<"INLINK_DSCR_EMPTY_INT_ST", 0, 1, Read, "The status bit for lack of enough inlink descriptors.">,
      Field<"OUTLINK_DSCR_ERROR_INT_ST", 1, 1, Read, "The status bit for outlink descriptor error.">,
      Field<"INLINK_DSCR_ERROR_INT_ST", 2, 1, Read, "The status bit for inlink descriptor error.">,
      Field<"IN_DONE_INT_ST", 3, 1, Read, "The status bit for completing usage of a inlink descriptor.">,
      Field<"IN_ERR_EOF_INT_ST", 4, 1, Read, "The status bit for receiving error.">,
      Field<"IN_SUC_EOF_INT_ST", 5, 1, Read, "The status bit for completing receiving all the packets from host.">,
      Field<"OUT_DONE_INT_ST", 6, 1, Read, "The status bit for completing usage of a outlink descriptor.">,
      Field<"OUT_EOF_INT_ST", 7, 1, Read, "The status bit for sending a packet to host done.">,
      Field<"OUT_TOTAL_EOF_INT_ST", 8, 1, Read, "The status bit for sending all the packets to host done.">,
    ], "">,
    Register<"DMA_INT_CLR", 0x11c, 32, [
      Field<"INLINK_DSCR_EMPTY_INT_CLR", 0, 1, ReadWrite, "The clear bit for lack of enough inlink descriptors.">,
      Field<"OUTLINK_DSCR_ERROR_INT_CLR", 1, 1, ReadWrite, "The clear bit for outlink descriptor error.">,
      Field<"INLINK_DSCR_ERROR_INT_CLR", 2, 1, ReadWrite, "The clear bit for inlink descriptor error.">,
      Field<"IN_DONE_INT_CLR", 3, 1, ReadWrite, "The clear bit for completing usage of a inlink descriptor.">,
      Field<"IN_ERR_EOF_INT_CLR", 4, 1, ReadWrite, "The clear bit for receiving error.">,
      Field<"IN_SUC_EOF_INT_CLR", 5, 1, ReadWrite, "The clear bit for completing receiving all the packets from host.">,
      Field<"OUT_DONE_INT_CLR", 6, 1, ReadWrite, "The clear bit for completing usage of a outlink descriptor.">,
      Field<"OUT_EOF_INT_CLR", 7, 1, ReadWrite, "The clear bit for sending a packet to host done.">,
      Field<"OUT_TOTAL_EOF_INT_CLR", 8, 1, ReadWrite, "The clear bit for sending all the packets to host done.">,
    ], "">,
    Register<"IN_ERR_EOF_DES_ADDR", 0x120, 32, [
      Field<"DMA_IN_ERR_EOF_DES_ADDR", 0, 32, Read, "The inlink descriptor address when spi dma produce receiving error.">,
    ], "">,
    Register<"IN_SUC_EOF_DES_ADDR", 0x124, 32, [
      Field<"DMA_IN_SUC_EOF_DES_ADDR", 0, 32, Read, "The last inlink descriptor address when spi dma produce from_suc_eof.">,
    ], "">,
    Register<"INLINK_DSCR", 0x128, 32, [
      Field<"DMA_INLINK_DSCR", 0, 32, Read, "The content of current in descriptor pointer.">,
    ], "">,
    Register<"INLINK_DSCR_BF0", 0x12c, 32, [
      Field<"DMA_INLINK_DSCR_BF0", 0, 32, Read, "The content of next in descriptor pointer.">,
    ], "">,
    Register<"INLINK_DSCR_BF1", 0x130, 32, [
      Field<"DMA_INLINK_DSCR_BF1", 0, 32, Read, "The content of current in descriptor data buffer pointer.">,
    ], "">,
    Register<"OUT_EOF_BFR_DES_ADDR", 0x134, 32, [
      Field<"DMA_OUT_EOF_BFR_DES_ADDR", 0, 32, Read, "The address of buffer relative to the outlink descriptor that produce eof.">,
    ], "">,
    Register<"OUT_EOF_DES_ADDR", 0x138, 32, [
      Field<"DMA_OUT_EOF_DES_ADDR", 0, 32, Read, "The last outlink descriptor address when spi dma produce to_eof.">,
    ], "">,
    Register<"OUTLINK_DSCR", 0x13c, 32, [
      Field<"DMA_OUTLINK_DSCR", 0, 32, Read, "The content of current out descriptor pointer.">,
    ], "">,
    Register<"OUTLINK_DSCR_BF0", 0x140, 32, [
      Field<"DMA_OUTLINK_DSCR_BF0", 0, 32, Read, "The content of next out descriptor pointer.">,
    ], "">,
    Register<"OUTLINK_DSCR_BF1", 0x144, 32, [
      Field<"DMA_OUTLINK_DSCR_BF1", 0, 32, Read, "The content of current out descriptor data buffer pointer.">,
    ], "">,
    Register<"DMA_RSTATUS", 0x148, 32, [
      Field<"DMA_OUT_STATUS", 0, 32, Read, "spi dma read data from memory status.">,
    ], "">,
    Register<"DMA_TSTATUS", 0x14c, 32, [
      Field<"DMA_IN_STATUS", 0, 32, Read, "spi dma write data to memory status.">,
    ], "">,
    Register<"DATE", 0x3fc, 32, [
      Field<"DATE", 0, 28, Read, "SPI register version.">,
    ], "">,
  ];
}

class SPI0Instance<string Name, int Base> : PeripheralInstance<Name, Base, SPI0Peripheral>;
def SPI1 : SPI0Instance<"SPI1", 0x3ff42000>;
def SPI0 : SPI0Instance<"SPI0", 0x3ff43000>;
def SPI2 : SPI0Instance<"SPI2", 0x3ff64000>;
def SPI3 : SPI0Instance<"SPI3", 0x3ff65000>;

#endif // _PERIPHERALS_SPI0_TD
