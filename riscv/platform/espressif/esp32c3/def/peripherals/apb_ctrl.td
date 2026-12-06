#ifndef _PERIPHERALS_APB_CTRL_TD
#define _PERIPHERALS_APB_CTRL_TD

include "base.td"

def APB_CTRLPeripheral : PeripheralType<"APB_CTRL", "APB (Advanced Peripheral Bus) Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"SYSCLK_CONF", 0x0, 32, [
      Field<"PRE_DIV_CNT", 0, 10, ReadWrite, "reg_pre_div_cnt">,
      Field<"CLK_320M_EN", 10, 1, ReadWrite, "reg_clk_320m_en">,
      Field<"CLK_EN", 11, 1, ReadWrite, "reg_clk_en">,
      Field<"RST_TICK_CNT", 12, 1, ReadWrite, "reg_rst_tick_cnt">,
    ], "APB_CTRL_SYSCLK_CONF_REG">,
    Register<"TICK_CONF", 0x4, 32, [
      Field<"XTAL_TICK_NUM", 0, 8, ReadWrite, "reg_xtal_tick_num">,
      Field<"CK8M_TICK_NUM", 8, 8, ReadWrite, "reg_ck8m_tick_num">,
      Field<"TICK_ENABLE", 16, 1, ReadWrite, "reg_tick_enable">,
    ], "APB_CTRL_TICK_CONF_REG">,
    Register<"CLK_OUT_EN", 0x8, 32, [
      Field<"CLK20_OEN", 0, 1, ReadWrite, "reg_clk20_oen">,
      Field<"CLK22_OEN", 1, 1, ReadWrite, "reg_clk22_oen">,
      Field<"CLK44_OEN", 2, 1, ReadWrite, "reg_clk44_oen">,
      Field<"CLK_BB_OEN", 3, 1, ReadWrite, "reg_clk_bb_oen">,
      Field<"CLK80_OEN", 4, 1, ReadWrite, "reg_clk80_oen">,
      Field<"CLK160_OEN", 5, 1, ReadWrite, "reg_clk160_oen">,
      Field<"CLK_320M_OEN", 6, 1, ReadWrite, "reg_clk_320m_oen">,
      Field<"CLK_ADC_INF_OEN", 7, 1, ReadWrite, "reg_clk_adc_inf_oen">,
      Field<"CLK_DAC_CPU_OEN", 8, 1, ReadWrite, "reg_clk_dac_cpu_oen">,
      Field<"CLK40X_BB_OEN", 9, 1, ReadWrite, "reg_clk40x_bb_oen">,
      Field<"CLK_XTAL_OEN", 10, 1, ReadWrite, "reg_clk_xtal_oen">,
    ], "APB_CTRL_CLK_OUT_EN_REG">,
    Register<"WIFI_BB_CFG", 0xc, 32, [
      Field<"WIFI_BB_CFG", 0, 32, ReadWrite, "reg_wifi_bb_cfg">,
    ], "APB_CTRL_WIFI_BB_CFG_REG">,
    Register<"WIFI_BB_CFG_2", 0x10, 32, [
      Field<"WIFI_BB_CFG_2", 0, 32, ReadWrite, "reg_wifi_bb_cfg_2">,
    ], "APB_CTRL_WIFI_BB_CFG_2_REG">,
    Register<"WIFI_CLK_EN", 0x14, 32, [
      Field<"WIFI_CLK_EN", 0, 32, ReadWrite, "reg_wifi_clk_en">,
    ], "APB_CTRL_WIFI_CLK_EN_REG">,
    Register<"WIFI_RST_EN", 0x18, 32, [
      Field<"WIFI_RST", 0, 32, ReadWrite, "reg_wifi_rst">,
    ], "APB_CTRL_WIFI_RST_EN_REG">,
    Register<"HOST_INF_SEL", 0x1c, 32, [
      Field<"PERI_IO_SWAP", 0, 8, ReadWrite, "reg_peri_io_swap">,
    ], "APB_CTRL_HOST_INF_SEL_REG">,
    Register<"EXT_MEM_PMS_LOCK", 0x20, 32, [
      Field<"EXT_MEM_PMS_LOCK", 0, 1, ReadWrite, "reg_ext_mem_pms_lock">,
    ], "APB_CTRL_EXT_MEM_PMS_LOCK_REG">,
    Register<"FLASH_ACE0_ATTR", 0x28, 32, [
      Field<"FLASH_ACE0_ATTR", 0, 2, ReadWrite, "reg_flash_ace0_attr">,
    ], "APB_CTRL_FLASH_ACE0_ATTR_REG">,
    Register<"FLASH_ACE1_ATTR", 0x2c, 32, [
      Field<"FLASH_ACE1_ATTR", 0, 2, ReadWrite, "reg_flash_ace1_attr">,
    ], "APB_CTRL_FLASH_ACE1_ATTR_REG">,
    Register<"FLASH_ACE2_ATTR", 0x30, 32, [
      Field<"FLASH_ACE2_ATTR", 0, 2, ReadWrite, "reg_flash_ace2_attr">,
    ], "APB_CTRL_FLASH_ACE2_ATTR_REG">,
    Register<"FLASH_ACE3_ATTR", 0x34, 32, [
      Field<"FLASH_ACE3_ATTR", 0, 2, ReadWrite, "reg_flash_ace3_attr">,
    ], "APB_CTRL_FLASH_ACE3_ATTR_REG">,
    Register<"FLASH_ACE0_ADDR", 0x38, 32, [
      Field<"S", 0, 32, ReadWrite, "reg_flash_ace0_addr_s">,
    ], "APB_CTRL_FLASH_ACE0_ADDR_REG">,
    Register<"FLASH_ACE1_ADDR", 0x3c, 32, [
      Field<"S", 0, 32, ReadWrite, "reg_flash_ace1_addr_s">,
    ], "APB_CTRL_FLASH_ACE1_ADDR_REG">,
    Register<"FLASH_ACE2_ADDR", 0x40, 32, [
      Field<"S", 0, 32, ReadWrite, "reg_flash_ace2_addr_s">,
    ], "APB_CTRL_FLASH_ACE2_ADDR_REG">,
    Register<"FLASH_ACE3_ADDR", 0x44, 32, [
      Field<"S", 0, 32, ReadWrite, "reg_flash_ace3_addr_s">,
    ], "APB_CTRL_FLASH_ACE3_ADDR_REG">,
    Register<"FLASH_ACE0_SIZE", 0x48, 32, [
      Field<"FLASH_ACE0_SIZE", 0, 13, ReadWrite, "reg_flash_ace0_size">,
    ], "APB_CTRL_FLASH_ACE0_SIZE_REG">,
    Register<"FLASH_ACE1_SIZE", 0x4c, 32, [
      Field<"FLASH_ACE1_SIZE", 0, 13, ReadWrite, "reg_flash_ace1_size">,
    ], "APB_CTRL_FLASH_ACE1_SIZE_REG">,
    Register<"FLASH_ACE2_SIZE", 0x50, 32, [
      Field<"FLASH_ACE2_SIZE", 0, 13, ReadWrite, "reg_flash_ace2_size">,
    ], "APB_CTRL_FLASH_ACE2_SIZE_REG">,
    Register<"FLASH_ACE3_SIZE", 0x54, 32, [
      Field<"FLASH_ACE3_SIZE", 0, 13, ReadWrite, "reg_flash_ace3_size">,
    ], "APB_CTRL_FLASH_ACE3_SIZE_REG">,
    Register<"SPI_MEM_PMS_CTRL", 0x88, 32, [
      Field<"SPI_MEM_REJECT_INT", 0, 1, Read, "reg_spi_mem_reject_int">,
      Field<"SPI_MEM_REJECT_CLR", 1, 1, Write, "reg_spi_mem_reject_clr">,
      Field<"SPI_MEM_REJECT_CDE", 2, 5, Read, "reg_spi_mem_reject_cde">,
    ], "APB_CTRL_SPI_MEM_PMS_CTRL_REG">,
    Register<"SPI_MEM_REJECT_ADDR", 0x8c, 32, [
      Field<"SPI_MEM_REJECT_ADDR", 0, 32, Read, "reg_spi_mem_reject_addr">,
    ], "APB_CTRL_SPI_MEM_REJECT_ADDR_REG">,
    Register<"SDIO_CTRL", 0x90, 32, [
      Field<"SDIO_WIN_ACCESS_EN", 0, 1, ReadWrite, "reg_sdio_win_access_en">,
    ], "APB_CTRL_SDIO_CTRL_REG">,
    Register<"REDCY_SIG0", 0x94, 32, [
      Field<"REDCY_SIG0", 0, 31, ReadWrite, "reg_redcy_sig0">,
      Field<"REDCY_ANDOR", 31, 1, Read, "reg_redcy_andor">,
    ], "APB_CTRL_REDCY_SIG0_REG_REG">,
    Register<"REDCY_SIG1", 0x98, 32, [
      Field<"REDCY_SIG1", 0, 31, ReadWrite, "reg_redcy_sig1">,
      Field<"REDCY_NANDOR", 31, 1, Read, "reg_redcy_nandor">,
    ], "APB_CTRL_REDCY_SIG1_REG_REG">,
    Register<"FRONT_END_MEM_PD", 0x9c, 32, [
      Field<"AGC_MEM_FORCE_PU", 0, 1, ReadWrite, "reg_agc_mem_force_pu">,
      Field<"AGC_MEM_FORCE_PD", 1, 1, ReadWrite, "reg_agc_mem_force_pd">,
      Field<"PBUS_MEM_FORCE_PU", 2, 1, ReadWrite, "reg_pbus_mem_force_pu">,
      Field<"PBUS_MEM_FORCE_PD", 3, 1, ReadWrite, "reg_pbus_mem_force_pd">,
      Field<"DC_MEM_FORCE_PU", 4, 1, ReadWrite, "reg_dc_mem_force_pu">,
      Field<"DC_MEM_FORCE_PD", 5, 1, ReadWrite, "reg_dc_mem_force_pd">,
    ], "APB_CTRL_FRONT_END_MEM_PD_REG">,
    Register<"RETENTION_CTRL", 0xa0, 32, [
      Field<"RETENTION_LINK_ADDR", 0, 27, ReadWrite, "reg_retention_link_addr">,
      Field<"NOBYPASS_CPU_ISO_RST", 27, 1, ReadWrite, "reg_nobypass_cpu_iso_rst">,
    ], "APB_CTRL_RETENTION_CTRL_REG">,
    Register<"CLKGATE_FORCE_ON", 0xa4, 32, [
      Field<"ROM_CLKGATE_FORCE_ON", 0, 2, ReadWrite, "reg_rom_clkgate_force_on">,
      Field<"SRAM_CLKGATE_FORCE_ON", 2, 4, ReadWrite, "reg_sram_clkgate_force_on">,
    ], "APB_CTRL_CLKGATE_FORCE_ON_REG">,
    Register<"MEM_POWER_DOWN", 0xa8, 32, [
      Field<"ROM_POWER_DOWN", 0, 2, ReadWrite, "reg_rom_power_down">,
      Field<"SRAM_POWER_DOWN", 2, 4, ReadWrite, "reg_sram_power_down">,
    ], "APB_CTRL_MEM_POWER_DOWN_REG">,
    Register<"MEM_POWER_UP", 0xac, 32, [
      Field<"ROM_POWER_UP", 0, 2, ReadWrite, "reg_rom_power_up">,
      Field<"SRAM_POWER_UP", 2, 4, ReadWrite, "reg_sram_power_up">,
    ], "APB_CTRL_MEM_POWER_UP_REG">,
    Register<"RND_DATA", 0xb0, 32, [
      Field<"RND_DATA", 0, 32, Read, "reg_rnd_data">,
    ], "APB_CTRL_RND_DATA_REG">,
    Register<"PERI_BACKUP_CONFIG", 0xb4, 32, [
      Field<"PERI_BACKUP_FLOW_ERR", 1, 2, Read, "reg_peri_backup_flow_err">,
      Field<"PERI_BACKUP_BURST_LIMIT", 4, 5, ReadWrite, "reg_peri_backup_burst_limit">,
      Field<"PERI_BACKUP_TOUT_THRES", 9, 10, ReadWrite, "reg_peri_backup_tout_thres">,
      Field<"PERI_BACKUP_SIZE", 19, 10, ReadWrite, "reg_peri_backup_size">,
      Field<"PERI_BACKUP_START", 29, 1, Write, "reg_peri_backup_start">,
      Field<"PERI_BACKUP_TO_MEM", 30, 1, ReadWrite, "reg_peri_backup_to_mem">,
      Field<"PERI_BACKUP_ENA", 31, 1, ReadWrite, "reg_peri_backup_ena">,
    ], "APB_CTRL_PERI_BACKUP_CONFIG_REG_REG">,
    Register<"PERI_BACKUP_APB_ADDR", 0xb8, 32, [
      Field<"BACKUP_APB_START_ADDR", 0, 32, ReadWrite, "reg_backup_apb_start_addr">,
    ], "APB_CTRL_PERI_BACKUP_APB_ADDR_REG_REG">,
    Register<"PERI_BACKUP_MEM_ADDR", 0xbc, 32, [
      Field<"BACKUP_MEM_START_ADDR", 0, 32, ReadWrite, "reg_backup_mem_start_addr">,
    ], "APB_CTRL_PERI_BACKUP_MEM_ADDR_REG_REG">,
    Register<"PERI_BACKUP_INT_RAW", 0xc0, 32, [
      Field<"PERI_BACKUP_DONE_INT_RAW", 0, 1, Read, "reg_peri_backup_done_int_raw">,
      Field<"PERI_BACKUP_ERR_INT_RAW", 1, 1, Read, "reg_peri_backup_err_int_raw">,
    ], "APB_CTRL_PERI_BACKUP_INT_RAW_REG">,
    Register<"PERI_BACKUP_INT_ST", 0xc4, 32, [
      Field<"PERI_BACKUP_DONE_INT_ST", 0, 1, Read, "reg_peri_backup_done_int_st">,
      Field<"PERI_BACKUP_ERR_INT_ST", 1, 1, Read, "reg_peri_backup_err_int_st">,
    ], "APB_CTRL_PERI_BACKUP_INT_ST_REG">,
    Register<"PERI_BACKUP_INT_ENA", 0xc8, 32, [
      Field<"PERI_BACKUP_DONE_INT_ENA", 0, 1, ReadWrite, "reg_peri_backup_done_int_ena">,
      Field<"PERI_BACKUP_ERR_INT_ENA", 1, 1, ReadWrite, "reg_peri_backup_err_int_ena">,
    ], "APB_CTRL_PERI_BACKUP_INT_ENA_REG">,
    Register<"PERI_BACKUP_INT_CLR", 0xd0, 32, [
      Field<"PERI_BACKUP_DONE_INT_CLR", 0, 1, Write, "reg_peri_backup_done_int_clr">,
      Field<"PERI_BACKUP_ERR_INT_CLR", 1, 1, Write, "reg_peri_backup_err_int_clr">,
    ], "APB_CTRL_PERI_BACKUP_INT_CLR_REG">,
    Register<"DATE", 0x3fc, 32, [
      Field<"DATE", 0, 32, ReadWrite, "reg_dateVersion control">,
    ], "APB_CTRL_DATE_REG">,
  ];
}

class APB_CTRLInstance<string Name, int Base> : PeripheralInstance<Name, Base, APB_CTRLPeripheral>;
def APB_CTRL : APB_CTRLInstance<"APB_CTRL", 0x60026000>;

#endif // _PERIPHERALS_APB_CTRL_TD
