#ifndef _PERIPHERALS_PWM1_TD
#define _PERIPHERALS_PWM1_TD

include "base.td"

def PWM1Peripheral : PeripheralType<"PWM1", "PWM"> {
  let accessWidth = 32;
  let registers = [
    Register<"SM0CNT", 0x0, 16, [
      Field<"CNT", 0, 16, Read, "Counter Register Bits">,
    ], "Counter Register">,
    Register<"SM0INIT", 0x2, 16, [
      Field<"INIT", 0, 16, ReadWrite, "Initial Count Register Bits">,
    ], "Initial Count Register">,
    Register<"SM0CTRL2", 0x4, 16, [
      Field<"CLK_SEL", 0, 2, ReadWrite, "Clock Source Select", [
        Enum<"CLK_SEL_0", 0, "The IPBus clock is used as the clock for the local prescaler and counter.">,
        Enum<"CLK_SEL_1", 1, "EXT_CLK is used as the clock for the local prescaler and counter.">,
        Enum<"CLK_SEL_2", 2, "Submodule 0's clock (AUX_CLK) is used as the source clock for the local prescaler and counter. This setting should not be used in submodule 0 as it will force the clock to logic 0.">,
      ]>,
      Field<"RELOAD_SEL", 2, 1, ReadWrite, "Reload Source Select", [
        Enum<"RELOAD_SEL_0", 0, "The local RELOAD signal is used to reload registers.">,
        Enum<"RELOAD_SEL_1", 1, "The master RELOAD signal (from submodule 0) is used to reload registers. This setting should not be used in submodule 0 as it will force the RELOAD signal to logic 0.">,
      ]>,
      Field<"FORCE_SEL", 3, 3, ReadWrite, "This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.", [
        Enum<"FORCE_SEL_0", 0, "The local force signal, CTRL2[FORCE], from this submodule is used to force updates.">,
        Enum<"FORCE_SEL_1", 1, "The master force signal from submodule 0 is used to force updates. This setting should not be used in submodule 0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_2", 2, "The local reload signal from this submodule is used to force updates without regard to the state of LDOK.">,
        Enum<"FORCE_SEL_3", 3, "The master reload signal from submodule0 is used to force updates if LDOK is set. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_4", 4, "The local sync signal from this submodule is used to force updates.">,
        Enum<"FORCE_SEL_5", 5, "The master sync signal from submodule0 is used to force updates. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_6", 6, "The external force signal, EXT_FORCE, from outside the PWM module causes updates.">,
        Enum<"FORCE_SEL_7", 7, "The external sync signal, EXT_SYNC, from outside the PWM module causes updates.">,
      ]>,
      Field<"FORCE", 6, 1, ReadWrite, "Force Initialization">,
      Field<"FRCEN", 7, 1, ReadWrite, "FRCEN", [
        Enum<"FRCEN_0", 0, "Initialization from a FORCE_OUT is disabled.">,
        Enum<"FRCEN_1", 1, "Initialization from a FORCE_OUT is enabled.">,
      ]>,
      Field<"INIT_SEL", 8, 2, ReadWrite, "Initialization Control Select", [
        Enum<"INIT_SEL_0", 0, "Local sync (PWM_X) causes initialization.">,
        Enum<"INIT_SEL_1", 1, "Master reload from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0. The submodule counter will only reinitialize when a master reload occurs.">,
        Enum<"INIT_SEL_2", 2, "Master sync from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0.">,
        Enum<"INIT_SEL_3", 3, "EXT_SYNC causes initialization.">,
      ]>,
      Field<"PWMX_INIT", 10, 1, ReadWrite, "PWM_X Initial Value">,
      Field<"PWM45_INIT", 11, 1, ReadWrite, "PWM45 Initial Value">,
      Field<"PWM23_INIT", 12, 1, ReadWrite, "PWM23 Initial Value">,
      Field<"INDEP", 13, 1, ReadWrite, "Independent or Complementary Pair Operation", [
        Enum<"INDEP_0", 0, "PWM_A and PWM_B form a complementary PWM pair.">,
        Enum<"INDEP_1", 1, "PWM_A and PWM_B outputs are independent PWMs.">,
      ]>,
      Field<"WAITEN", 14, 1, ReadWrite, "WAIT Enable">,
      Field<"DBGEN", 15, 1, ReadWrite, "Debug Enable">,
    ], "Control 2 Register">,
    Register<"SM0CTRL", 0x6, 16, [
      Field<"DBLEN", 0, 1, ReadWrite, "Double Switching Enable", [
        Enum<"DBLEN_0", 0, "Double switching disabled.">,
        Enum<"DBLEN_1", 1, "Double switching enabled.">,
      ]>,
      Field<"DBLX", 1, 1, ReadWrite, "PWMX Double Switching Enable", [
        Enum<"DBLX_0", 0, "PWMX double pulse disabled.">,
        Enum<"DBLX_1", 1, "PWMX double pulse enabled.">,
      ]>,
      Field<"LDMOD", 2, 1, ReadWrite, "Load Mode Select", [
        Enum<"LDMOD_0", 0, "Buffered registers of this submodule are loaded and take effect at the next PWM reload if MCTRL[LDOK] is set.">,
        Enum<"LDMOD_1", 1, "Buffered registers of this submodule are loaded and take effect immediately upon MCTRL[LDOK] being set. In this case it is not necessary to set CTRL[FULL] or CTRL[HALF].">,
      ]>,
      Field<"SPLIT", 3, 1, ReadWrite, "Split the DBLPWM signal to PWMA and PWMB", [
        Enum<"SPLIT_0", 0, "DBLPWM is not split. PWMA and PWMB each have double pulses.">,
        Enum<"SPLIT_1", 1, "DBLPWM is split to PWMA and PWMB.">,
      ]>,
      Field<"PRSC", 4, 3, ReadWrite, "Prescaler", [
        Enum<"PRSC_0", 0, "PWM clock frequency = fclk">,
        Enum<"PRSC_1", 1, "PWM clock frequency = fclk/2">,
        Enum<"PRSC_2", 2, "PWM clock frequency = fclk/4">,
        Enum<"PRSC_3", 3, "PWM clock frequency = fclk/8">,
        Enum<"PRSC_4", 4, "PWM clock frequency = fclk/16">,
        Enum<"PRSC_5", 5, "PWM clock frequency = fclk/32">,
        Enum<"PRSC_6", 6, "PWM clock frequency = fclk/64">,
        Enum<"PRSC_7", 7, "PWM clock frequency = fclk/128">,
      ]>,
      Field<"COMPMODE", 7, 1, ReadWrite, "Compare Mode", [
        Enum<"COMPMODE_0", 0, "The VAL* registers and the PWM counter are compared using an \"equal to\" method. This means that PWM edges are only produced when the counter is equal to one of the VAL* register values. This implies that a PWMA output that is high at the end of a period will maintain this state until a match with VAL3 clears the output in the following period.">,
        Enum<"COMPMODE_1", 1, "The VAL* registers and the PWM counter are compared using an \"equal to or greater than\" method. This means that PWM edges are produced when the counter is equal to or greater than one of the VAL* register values. This implies that a PWMA output that is high at the end of a period could go low at the start of the next period if the starting counter value is greater than (but not necessarily equal to) the new VAL3 value.">,
      ]>,
      Field<"DT", 8, 2, Read, "Deadtime">,
      Field<"FULL", 10, 1, ReadWrite, "Full Cycle Reload", [
        Enum<"FULL_0", 0, "Full-cycle reloads disabled.">,
        Enum<"FULL_1", 1, "Full-cycle reloads enabled.">,
      ]>,
      Field<"HALF", 11, 1, ReadWrite, "Half Cycle Reload", [
        Enum<"HALF_0", 0, "Half-cycle reloads disabled.">,
        Enum<"HALF_1", 1, "Half-cycle reloads enabled.">,
      ]>,
      Field<"LDFQ", 12, 4, ReadWrite, "Load Frequency", [
        Enum<"LDFQ_0", 0, "Every PWM opportunity">,
        Enum<"LDFQ_1", 1, "Every 2 PWM opportunities">,
        Enum<"LDFQ_2", 2, "Every 3 PWM opportunities">,
        Enum<"LDFQ_3", 3, "Every 4 PWM opportunities">,
        Enum<"LDFQ_4", 4, "Every 5 PWM opportunities">,
        Enum<"LDFQ_5", 5, "Every 6 PWM opportunities">,
        Enum<"LDFQ_6", 6, "Every 7 PWM opportunities">,
        Enum<"LDFQ_7", 7, "Every 8 PWM opportunities">,
        Enum<"LDFQ_8", 8, "Every 9 PWM opportunities">,
        Enum<"LDFQ_9", 9, "Every 10 PWM opportunities">,
        Enum<"LDFQ_10", 10, "Every 11 PWM opportunities">,
        Enum<"LDFQ_11", 11, "Every 12 PWM opportunities">,
        Enum<"LDFQ_12", 12, "Every 13 PWM opportunities">,
        Enum<"LDFQ_13", 13, "Every 14 PWM opportunities">,
        Enum<"LDFQ_14", 14, "Every 15 PWM opportunities">,
        Enum<"LDFQ_15", 15, "Every 16 PWM opportunities">,
      ]>,
    ], "Control Register">,
    Register<"SM0VAL0", 0xa, 16, [
      Field<"VAL0", 0, 16, ReadWrite, "Value Register 0">,
    ], "Value Register 0">,
    Register<"SM0FRACVAL1", 0xc, 16, [
      Field<"FRACVAL1", 11, 5, ReadWrite, "Fractional Value 1 Register">,
    ], "Fractional Value Register 1">,
    Register<"SM0VAL1", 0xe, 16, [
      Field<"VAL1", 0, 16, ReadWrite, "Value Register 1">,
    ], "Value Register 1">,
    Register<"SM0FRACVAL2", 0x10, 16, [
      Field<"FRACVAL2", 11, 5, ReadWrite, "Fractional Value 2">,
    ], "Fractional Value Register 2">,
    Register<"SM0VAL2", 0x12, 16, [
      Field<"VAL2", 0, 16, ReadWrite, "Value Register 2">,
    ], "Value Register 2">,
    Register<"SM0FRACVAL3", 0x14, 16, [
      Field<"FRACVAL3", 11, 5, ReadWrite, "Fractional Value 3">,
    ], "Fractional Value Register 3">,
    Register<"SM0VAL3", 0x16, 16, [
      Field<"VAL3", 0, 16, ReadWrite, "Value Register 3">,
    ], "Value Register 3">,
    Register<"SM0FRACVAL4", 0x18, 16, [
      Field<"FRACVAL4", 11, 5, ReadWrite, "Fractional Value 4">,
    ], "Fractional Value Register 4">,
    Register<"SM0VAL4", 0x1a, 16, [
      Field<"VAL4", 0, 16, ReadWrite, "Value Register 4">,
    ], "Value Register 4">,
    Register<"SM0FRACVAL5", 0x1c, 16, [
      Field<"FRACVAL5", 11, 5, ReadWrite, "Fractional Value 5">,
    ], "Fractional Value Register 5">,
    Register<"SM0VAL5", 0x1e, 16, [
      Field<"VAL5", 0, 16, ReadWrite, "Value Register 5">,
    ], "Value Register 5">,
    Register<"SM0FRCTRL", 0x20, 16, [
      Field<"FRAC1_EN", 1, 1, ReadWrite, "Fractional Cycle PWM Period Enable", [
        Enum<"FRAC1_EN_0", 0, "Disable fractional cycle length for the PWM period.">,
        Enum<"FRAC1_EN_1", 1, "Enable fractional cycle length for the PWM period.">,
      ]>,
      Field<"FRAC23_EN", 2, 1, ReadWrite, "Fractional Cycle Placement Enable for PWM_A", [
        Enum<"FRAC23_EN_0", 0, "Disable fractional cycle placement for PWM_A.">,
        Enum<"FRAC23_EN_1", 1, "Enable fractional cycle placement for PWM_A.">,
      ]>,
      Field<"FRAC45_EN", 4, 1, ReadWrite, "Fractional Cycle Placement Enable for PWM_B", [
        Enum<"FRAC45_EN_0", 0, "Disable fractional cycle placement for PWM_B.">,
        Enum<"FRAC45_EN_1", 1, "Enable fractional cycle placement for PWM_B.">,
      ]>,
      Field<"FRAC_PU", 8, 1, ReadWrite, "Fractional Delay Circuit Power Up", [
        Enum<"FRAC_PU_0", 0, "Turn off fractional delay logic.">,
        Enum<"FRAC_PU_1", 1, "Power up fractional delay logic.">,
      ]>,
      Field<"TEST", 15, 1, Read, "Test Status Bit">,
    ], "Fractional Control Register">,
    Register<"SM0OCTRL", 0x22, 16, [
      Field<"PWMXFS", 0, 2, ReadWrite, "PWM_X Fault State", [
        Enum<"PWMXFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMXFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMXFS_2", 2, "Output is tristated.">,
        Enum<"PWMXFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"PWMBFS", 2, 2, ReadWrite, "PWM_B Fault State", [
        Enum<"PWMBFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMBFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMBFS_2", 2, "Output is tristated.">,
        Enum<"PWMBFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"PWMAFS", 4, 2, ReadWrite, "PWM_A Fault State", [
        Enum<"PWMAFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMAFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMAFS_2", 2, "Output is tristated.">,
        Enum<"PWMAFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"POLX", 8, 1, ReadWrite, "PWM_X Output Polarity", [
        Enum<"POLX_0", 0, "PWM_X output not inverted. A high level on the PWM_X pin represents the \"on\" or \"active\" state.">,
        Enum<"POLX_1", 1, "PWM_X output inverted. A low level on the PWM_X pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"POLB", 9, 1, ReadWrite, "PWM_B Output Polarity", [
        Enum<"POLB_0", 0, "PWM_B output not inverted. A high level on the PWM_B pin represents the \"on\" or \"active\" state.">,
        Enum<"POLB_1", 1, "PWM_B output inverted. A low level on the PWM_B pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"POLA", 10, 1, ReadWrite, "PWM_A Output Polarity", [
        Enum<"POLA_0", 0, "PWM_A output not inverted. A high level on the PWM_A pin represents the \"on\" or \"active\" state.">,
        Enum<"POLA_1", 1, "PWM_A output inverted. A low level on the PWM_A pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"PWMX_IN", 13, 1, Read, "PWM_X Input">,
      Field<"PWMB_IN", 14, 1, Read, "PWM_B Input">,
      Field<"PWMA_IN", 15, 1, Read, "PWM_A Input">,
    ], "Output Control Register">,
    Register<"SM0STS", 0x24, 16, [
      Field<"CMPF", 0, 6, ReadWriteOneToClear, "Compare Flags", [
        Enum<"CMPF_0", 0, "No compare event has occurred for a particular VALx value.">,
        Enum<"CMPF_1", 1, "A compare event has occurred for a particular VALx value.">,
      ]>,
      Field<"CFX0", 6, 1, ReadWriteOneToClear, "Capture Flag X0">,
      Field<"CFX1", 7, 1, ReadWriteOneToClear, "Capture Flag X1">,
      Field<"CFB0", 8, 1, ReadWriteOneToClear, "Capture Flag B0">,
      Field<"CFB1", 9, 1, ReadWriteOneToClear, "Capture Flag B1">,
      Field<"CFA0", 10, 1, ReadWriteOneToClear, "Capture Flag A0">,
      Field<"CFA1", 11, 1, ReadWriteOneToClear, "Capture Flag A1">,
      Field<"RF", 12, 1, ReadWriteOneToClear, "Reload Flag", [
        Enum<"RF_0", 0, "No new reload cycle since last STS[RF] clearing">,
        Enum<"RF_1", 1, "New reload cycle since last STS[RF] clearing">,
      ]>,
      Field<"REF", 13, 1, ReadWriteOneToClear, "Reload Error Flag", [
        Enum<"REF_0", 0, "No reload error occurred.">,
        Enum<"REF_1", 1, "Reload signal occurred with non-coherent data and MCTRL[LDOK] = 0.">,
      ]>,
      Field<"RUF", 14, 1, Read, "Registers Updated Flag", [
        Enum<"RUF_0", 0, "No register update has occurred since last reload.">,
        Enum<"RUF_1", 1, "At least one of the double buffered registers has been updated since the last reload.">,
      ]>,
    ], "Status Register">,
    Register<"SM0INTEN", 0x26, 16, [
      Field<"CMPIE", 0, 6, ReadWrite, "Compare Interrupt Enables", [
        Enum<"CMPIE_0", 0, "The corresponding STS[CMPF] bit will not cause an interrupt request.">,
        Enum<"CMPIE_1", 1, "The corresponding STS[CMPF] bit will cause an interrupt request.">,
      ]>,
      Field<"CX0IE", 6, 1, ReadWrite, "Capture X 0 Interrupt Enable", [
        Enum<"CX0IE_0", 0, "Interrupt request disabled for STS[CFX0].">,
        Enum<"CX0IE_1", 1, "Interrupt request enabled for STS[CFX0].">,
      ]>,
      Field<"CX1IE", 7, 1, ReadWrite, "Capture X 1 Interrupt Enable", [
        Enum<"CX1IE_0", 0, "Interrupt request disabled for STS[CFX1].">,
        Enum<"CX1IE_1", 1, "Interrupt request enabled for STS[CFX1].">,
      ]>,
      Field<"CB0IE", 8, 1, ReadWrite, "Capture B 0 Interrupt Enable", [
        Enum<"CB0IE_0", 0, "Interrupt request disabled for STS[CFB0].">,
        Enum<"CB0IE_1", 1, "Interrupt request enabled for STS[CFB0].">,
      ]>,
      Field<"CB1IE", 9, 1, ReadWrite, "Capture B 1 Interrupt Enable", [
        Enum<"CB1IE_0", 0, "Interrupt request disabled for STS[CFB1].">,
        Enum<"CB1IE_1", 1, "Interrupt request enabled for STS[CFB1].">,
      ]>,
      Field<"CA0IE", 10, 1, ReadWrite, "Capture A 0 Interrupt Enable", [
        Enum<"CA0IE_0", 0, "Interrupt request disabled for STS[CFA0].">,
        Enum<"CA0IE_1", 1, "Interrupt request enabled for STS[CFA0].">,
      ]>,
      Field<"CA1IE", 11, 1, ReadWrite, "Capture A 1 Interrupt Enable", [
        Enum<"CA1IE_0", 0, "Interrupt request disabled for STS[CFA1].">,
        Enum<"CA1IE_1", 1, "Interrupt request enabled for STS[CFA1].">,
      ]>,
      Field<"RIE", 12, 1, ReadWrite, "Reload Interrupt Enable", [
        Enum<"RIE_0", 0, "STS[RF] CPU interrupt requests disabled">,
        Enum<"RIE_1", 1, "STS[RF] CPU interrupt requests enabled">,
      ]>,
      Field<"REIE", 13, 1, ReadWrite, "Reload Error Interrupt Enable", [
        Enum<"REIE_0", 0, "STS[REF] CPU interrupt requests disabled">,
        Enum<"REIE_1", 1, "STS[REF] CPU interrupt requests enabled">,
      ]>,
    ], "Interrupt Enable Register">,
    Register<"SM0DMAEN", 0x28, 16, [
      Field<"CX0DE", 0, 1, ReadWrite, "Capture X0 FIFO DMA Enable">,
      Field<"CX1DE", 1, 1, ReadWrite, "Capture X1 FIFO DMA Enable">,
      Field<"CB0DE", 2, 1, ReadWrite, "Capture B0 FIFO DMA Enable">,
      Field<"CB1DE", 3, 1, ReadWrite, "Capture B1 FIFO DMA Enable">,
      Field<"CA0DE", 4, 1, ReadWrite, "Capture A0 FIFO DMA Enable">,
      Field<"CA1DE", 5, 1, ReadWrite, "Capture A1 FIFO DMA Enable">,
      Field<"CAPTDE", 6, 2, ReadWrite, "Capture DMA Enable Source Select", [
        Enum<"CAPTDE_0", 0, "Read DMA requests disabled.">,
        Enum<"CAPTDE_1", 1, "Exceeding a FIFO watermark sets the DMA read request. This requires at least one of DMAEN[CA1DE], DMAEN[CA0DE], DMAEN[CB1DE], DMAEN[CB0DE], DMAEN[CX1DE], or DMAEN[CX0DE] to also be set in order to determine to which watermark(s) the DMA request is sensitive.">,
        Enum<"CAPTDE_2", 2, "A local sync (VAL1 matches counter) sets the read DMA request.">,
        Enum<"CAPTDE_3", 3, "A local reload (STS[RF] being set) sets the read DMA request.">,
      ]>,
      Field<"FAND", 8, 1, ReadWrite, "FIFO Watermark AND Control", [
        Enum<"FAND_0", 0, "Selected FIFO watermarks are OR'ed together.">,
        Enum<"FAND_1", 1, "Selected FIFO watermarks are AND'ed together.">,
      ]>,
      Field<"VALDE", 9, 1, ReadWrite, "Value Registers DMA Enable", [
        Enum<"VALDE_0", 0, "DMA write requests disabled">,
        Enum<"VALDE_1", 1, "DMA write requests for the VALx and FRACVALx registers enabled">,
      ]>,
    ], "DMA Enable Register">,
    Register<"SM0TCTRL", 0x2a, 16, [
      Field<"OUT_TRIG_EN", 0, 6, ReadWrite, "Output Trigger Enables", [
        Enum<"OUT_TRIG_EN_0", 0, "PWM_OUT_TRIGx will not set when the counter value matches the VALx value.">,
        Enum<"OUT_TRIG_EN_1", 1, "PWM_OUT_TRIGx will set when the counter value matches the VALx value.">,
      ]>,
      Field<"TRGFRQ", 12, 1, ReadWrite, "Trigger frequency", [
        Enum<"TRGFRQ_0", 0, "Trigger outputs are generated during every PWM period even if the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.">,
        Enum<"TRGFRQ_1", 1, "Trigger outputs are generated only during the final PWM period prior to a reload opportunity when the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.">,
      ]>,
      Field<"PWBOT1", 14, 1, ReadWrite, "Output Trigger 1 Source Select", [
        Enum<"PWBOT1_0", 0, "Route the PWM_OUT_TRIG1 signal to PWM_OUT_TRIG1 port.">,
        Enum<"PWBOT1_1", 1, "Route the PWMB output to the PWM_OUT_TRIG1 port.">,
      ]>,
      Field<"PWAOT0", 15, 1, ReadWrite, "Output Trigger 0 Source Select", [
        Enum<"PWAOT0_0", 0, "Route the PWM_OUT_TRIG0 signal to PWM_OUT_TRIG0 port.">,
        Enum<"PWAOT0_1", 1, "Route the PWMA output to the PWM_OUT_TRIG0 port.">,
      ]>,
    ], "Output Trigger Control Register">,
    Register<"SM0DISMAP0", 0x2c, 16, [
      Field<"DIS0A", 0, 4, ReadWrite, "PWM_A Fault Disable Mask 0">,
      Field<"DIS0B", 4, 4, ReadWrite, "PWM_B Fault Disable Mask 0">,
      Field<"DIS0X", 8, 4, ReadWrite, "PWM_X Fault Disable Mask 0">,
    ], "Fault Disable Mapping Register 0">,
    Register<"SM0DISMAP1", 0x2e, 16, [
      Field<"DIS1A", 0, 4, ReadWrite, "PWM_A Fault Disable Mask 1">,
      Field<"DIS1B", 4, 4, ReadWrite, "PWM_B Fault Disable Mask 1">,
      Field<"DIS1X", 8, 4, ReadWrite, "PWM_X Fault Disable Mask 1">,
    ], "Fault Disable Mapping Register 1">,
    Register<"SM0DTCNT0", 0x30, 16, [
      Field<"DTCNT0", 0, 16, ReadWrite, "DTCNT0">,
    ], "Deadtime Count Register 0">,
    Register<"SM0DTCNT1", 0x32, 16, [
      Field<"DTCNT1", 0, 16, ReadWrite, "DTCNT1">,
    ], "Deadtime Count Register 1">,
    Register<"SM0CAPTCTRLA", 0x34, 16, [
      Field<"ARMA", 0, 1, ReadWrite, "Arm A", [
        Enum<"ARMA_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMA_1", 1, "Input capture operation as specified by CAPTCTRLA[EDGAx] is enabled.">,
      ]>,
      Field<"ONESHOTA", 1, 1, ReadWrite, "One Shot Mode A", [
        Enum<"ONESHOTA_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTA_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLA[ARMA] is cleared. No further captures will be performed until CAPTCTRLA[ARMA] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLA[ARMA] is then cleared.">,
      ]>,
      Field<"EDGA0", 2, 2, ReadWrite, "Edge A 0", [
        Enum<"EDGA0_0", 0, "Disabled">,
        Enum<"EDGA0_1", 1, "Capture falling edges">,
        Enum<"EDGA0_2", 2, "Capture rising edges">,
        Enum<"EDGA0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGA1", 4, 2, ReadWrite, "Edge A 1", [
        Enum<"EDGA1_0", 0, "Disabled">,
        Enum<"EDGA1_1", 1, "Capture falling edges">,
        Enum<"EDGA1_2", 2, "Capture rising edges">,
        Enum<"EDGA1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELA", 6, 1, ReadWrite, "Input Select A", [
        Enum<"INP_SELA_0", 0, "Raw PWM_A input signal selected as source.">,
        Enum<"INP_SELA_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLA[EDGA0] and CAPTCTRLA[EDGA1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRA[EDGA0] and/or CAPTCTRLA[EDGA1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTA_EN", 7, 1, ReadWrite, "Edge Counter A Enable", [
        Enum<"EDGCNTA_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTA_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFAWM", 8, 2, ReadWrite, "Capture A FIFOs Water Mark">,
      Field<"CA0CNT", 10, 3, Read, "Capture A0 FIFO Word Count">,
      Field<"CA1CNT", 13, 3, Read, "Capture A1 FIFO Word Count">,
    ], "Capture Control A Register">,
    Register<"SM0CAPTCOMPA", 0x36, 16, [
      Field<"EDGCMPA", 0, 8, ReadWrite, "Edge Compare A">,
      Field<"EDGCNTA", 8, 8, Read, "Edge Counter A">,
    ], "Capture Compare A Register">,
    Register<"SM0CAPTCTRLB", 0x38, 16, [
      Field<"ARMB", 0, 1, ReadWrite, "Arm B", [
        Enum<"ARMB_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMB_1", 1, "Input capture operation as specified by CAPTCTRLB[EDGBx] is enabled.">,
      ]>,
      Field<"ONESHOTB", 1, 1, ReadWrite, "One Shot Mode B", [
        Enum<"ONESHOTB_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTB_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLB[ARMB] is cleared. No further captures will be performed until CAPTCTRLB[ARMB] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLB[ARMB] is then cleared.">,
      ]>,
      Field<"EDGB0", 2, 2, ReadWrite, "Edge B 0", [
        Enum<"EDGB0_0", 0, "Disabled">,
        Enum<"EDGB0_1", 1, "Capture falling edges">,
        Enum<"EDGB0_2", 2, "Capture rising edges">,
        Enum<"EDGB0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGB1", 4, 2, ReadWrite, "Edge B 1", [
        Enum<"EDGB1_0", 0, "Disabled">,
        Enum<"EDGB1_1", 1, "Capture falling edges">,
        Enum<"EDGB1_2", 2, "Capture rising edges">,
        Enum<"EDGB1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELB", 6, 1, ReadWrite, "Input Select B", [
        Enum<"INP_SELB_0", 0, "Raw PWM_B input signal selected as source.">,
        Enum<"INP_SELB_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLB[EDGB0] and CAPTCTRLB[EDGB1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRB[EDGB0] and/or CAPTCTRLB[EDGB1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTB_EN", 7, 1, ReadWrite, "Edge Counter B Enable", [
        Enum<"EDGCNTB_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTB_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFBWM", 8, 2, ReadWrite, "Capture B FIFOs Water Mark">,
      Field<"CB0CNT", 10, 3, Read, "Capture B0 FIFO Word Count">,
      Field<"CB1CNT", 13, 3, Read, "Capture B1 FIFO Word Count">,
    ], "Capture Control B Register">,
    Register<"SM0CAPTCOMPB", 0x3a, 16, [
      Field<"EDGCMPB", 0, 8, ReadWrite, "Edge Compare B">,
      Field<"EDGCNTB", 8, 8, Read, "Edge Counter B">,
    ], "Capture Compare B Register">,
    Register<"SM0CAPTCTRLX", 0x3c, 16, [
      Field<"ARMX", 0, 1, ReadWrite, "Arm X", [
        Enum<"ARMX_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMX_1", 1, "Input capture operation as specified by CAPTCTRLX[EDGXx] is enabled.">,
      ]>,
      Field<"ONESHOTX", 1, 1, ReadWrite, "One Shot Mode Aux", [
        Enum<"ONESHOTX_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTX_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and the ARMX bit is cleared. No further captures will be performed until the ARMX bit is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and the ARMX bit is then cleared.">,
      ]>,
      Field<"EDGX0", 2, 2, ReadWrite, "Edge X 0", [
        Enum<"EDGX0_0", 0, "Disabled">,
        Enum<"EDGX0_1", 1, "Capture falling edges">,
        Enum<"EDGX0_2", 2, "Capture rising edges">,
        Enum<"EDGX0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGX1", 4, 2, ReadWrite, "Edge X 1", [
        Enum<"EDGX1_0", 0, "Disabled">,
        Enum<"EDGX1_1", 1, "Capture falling edges">,
        Enum<"EDGX1_2", 2, "Capture rising edges">,
        Enum<"EDGX1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELX", 6, 1, ReadWrite, "Input Select X", [
        Enum<"INP_SELX_0", 0, "Raw PWM_X input signal selected as source.">,
        Enum<"INP_SELX_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLX[EDGX0] and CAPTCTRLX[EDGX1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRX[EDGX0] and/or CAPTCTRLX[EDGX1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTX_EN", 7, 1, ReadWrite, "Edge Counter X Enable", [
        Enum<"EDGCNTX_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTX_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFXWM", 8, 2, ReadWrite, "Capture X FIFOs Water Mark">,
      Field<"CX0CNT", 10, 3, Read, "Capture X0 FIFO Word Count">,
      Field<"CX1CNT", 13, 3, Read, "Capture X1 FIFO Word Count">,
    ], "Capture Control X Register">,
    Register<"SM0CAPTCOMPX", 0x3e, 16, [
      Field<"EDGCMPX", 0, 8, ReadWrite, "Edge Compare X">,
      Field<"EDGCNTX", 8, 8, Read, "Edge Counter X">,
    ], "Capture Compare X Register">,
    Register<"SM0CVAL0", 0x40, 16, [
      Field<"CAPTVAL0", 0, 16, Read, "CAPTVAL0">,
    ], "Capture Value 0 Register">,
    Register<"SM0CVAL0CYC", 0x42, 16, [
      Field<"CVAL0CYC", 0, 4, Read, "CVAL0CYC">,
    ], "Capture Value 0 Cycle Register">,
    Register<"SM0CVAL1", 0x44, 16, [
      Field<"CAPTVAL1", 0, 16, Read, "CAPTVAL1">,
    ], "Capture Value 1 Register">,
    Register<"SM0CVAL1CYC", 0x46, 16, [
      Field<"CVAL1CYC", 0, 4, Read, "CVAL1CYC">,
    ], "Capture Value 1 Cycle Register">,
    Register<"SM0CVAL2", 0x48, 16, [
      Field<"CAPTVAL2", 0, 16, Read, "CAPTVAL2">,
    ], "Capture Value 2 Register">,
    Register<"SM0CVAL2CYC", 0x4a, 16, [
      Field<"CVAL2CYC", 0, 4, Read, "CVAL2CYC">,
    ], "Capture Value 2 Cycle Register">,
    Register<"SM0CVAL3", 0x4c, 16, [
      Field<"CAPTVAL3", 0, 16, Read, "CAPTVAL3">,
    ], "Capture Value 3 Register">,
    Register<"SM0CVAL3CYC", 0x4e, 16, [
      Field<"CVAL3CYC", 0, 4, Read, "CVAL3CYC">,
    ], "Capture Value 3 Cycle Register">,
    Register<"SM0CVAL4", 0x50, 16, [
      Field<"CAPTVAL4", 0, 16, Read, "CAPTVAL4">,
    ], "Capture Value 4 Register">,
    Register<"SM0CVAL4CYC", 0x52, 16, [
      Field<"CVAL4CYC", 0, 4, Read, "CVAL4CYC">,
    ], "Capture Value 4 Cycle Register">,
    Register<"SM0CVAL5", 0x54, 16, [
      Field<"CAPTVAL5", 0, 16, Read, "CAPTVAL5">,
    ], "Capture Value 5 Register">,
    Register<"SM0CVAL5CYC", 0x56, 16, [
      Field<"CVAL5CYC", 0, 4, Read, "CVAL5CYC">,
    ], "Capture Value 5 Cycle Register">,
    Register<"SM1CNT", 0x60, 16, [
      Field<"CNT", 0, 16, Read, "Counter Register Bits">,
    ], "Counter Register">,
    Register<"SM1INIT", 0x62, 16, [
      Field<"INIT", 0, 16, ReadWrite, "Initial Count Register Bits">,
    ], "Initial Count Register">,
    Register<"SM1CTRL2", 0x64, 16, [
      Field<"CLK_SEL", 0, 2, ReadWrite, "Clock Source Select", [
        Enum<"CLK_SEL_0", 0, "The IPBus clock is used as the clock for the local prescaler and counter.">,
        Enum<"CLK_SEL_1", 1, "EXT_CLK is used as the clock for the local prescaler and counter.">,
        Enum<"CLK_SEL_2", 2, "Submodule 0's clock (AUX_CLK) is used as the source clock for the local prescaler and counter. This setting should not be used in submodule 0 as it will force the clock to logic 0.">,
      ]>,
      Field<"RELOAD_SEL", 2, 1, ReadWrite, "Reload Source Select", [
        Enum<"RELOAD_SEL_0", 0, "The local RELOAD signal is used to reload registers.">,
        Enum<"RELOAD_SEL_1", 1, "The master RELOAD signal (from submodule 0) is used to reload registers. This setting should not be used in submodule 0 as it will force the RELOAD signal to logic 0.">,
      ]>,
      Field<"FORCE_SEL", 3, 3, ReadWrite, "This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.", [
        Enum<"FORCE_SEL_0", 0, "The local force signal, CTRL2[FORCE], from this submodule is used to force updates.">,
        Enum<"FORCE_SEL_1", 1, "The master force signal from submodule 0 is used to force updates. This setting should not be used in submodule 0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_2", 2, "The local reload signal from this submodule is used to force updates without regard to the state of LDOK.">,
        Enum<"FORCE_SEL_3", 3, "The master reload signal from submodule0 is used to force updates if LDOK is set. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_4", 4, "The local sync signal from this submodule is used to force updates.">,
        Enum<"FORCE_SEL_5", 5, "The master sync signal from submodule0 is used to force updates. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_6", 6, "The external force signal, EXT_FORCE, from outside the PWM module causes updates.">,
        Enum<"FORCE_SEL_7", 7, "The external sync signal, EXT_SYNC, from outside the PWM module causes updates.">,
      ]>,
      Field<"FORCE", 6, 1, ReadWrite, "Force Initialization">,
      Field<"FRCEN", 7, 1, ReadWrite, "FRCEN", [
        Enum<"FRCEN_0", 0, "Initialization from a FORCE_OUT is disabled.">,
        Enum<"FRCEN_1", 1, "Initialization from a FORCE_OUT is enabled.">,
      ]>,
      Field<"INIT_SEL", 8, 2, ReadWrite, "Initialization Control Select", [
        Enum<"INIT_SEL_0", 0, "Local sync (PWM_X) causes initialization.">,
        Enum<"INIT_SEL_1", 1, "Master reload from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0. The submodule counter will only reinitialize when a master reload occurs.">,
        Enum<"INIT_SEL_2", 2, "Master sync from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0.">,
        Enum<"INIT_SEL_3", 3, "EXT_SYNC causes initialization.">,
      ]>,
      Field<"PWMX_INIT", 10, 1, ReadWrite, "PWM_X Initial Value">,
      Field<"PWM45_INIT", 11, 1, ReadWrite, "PWM45 Initial Value">,
      Field<"PWM23_INIT", 12, 1, ReadWrite, "PWM23 Initial Value">,
      Field<"INDEP", 13, 1, ReadWrite, "Independent or Complementary Pair Operation", [
        Enum<"INDEP_0", 0, "PWM_A and PWM_B form a complementary PWM pair.">,
        Enum<"INDEP_1", 1, "PWM_A and PWM_B outputs are independent PWMs.">,
      ]>,
      Field<"WAITEN", 14, 1, ReadWrite, "WAIT Enable">,
      Field<"DBGEN", 15, 1, ReadWrite, "Debug Enable">,
    ], "Control 2 Register">,
    Register<"SM1CTRL", 0x66, 16, [
      Field<"DBLEN", 0, 1, ReadWrite, "Double Switching Enable", [
        Enum<"DBLEN_0", 0, "Double switching disabled.">,
        Enum<"DBLEN_1", 1, "Double switching enabled.">,
      ]>,
      Field<"DBLX", 1, 1, ReadWrite, "PWMX Double Switching Enable", [
        Enum<"DBLX_0", 0, "PWMX double pulse disabled.">,
        Enum<"DBLX_1", 1, "PWMX double pulse enabled.">,
      ]>,
      Field<"LDMOD", 2, 1, ReadWrite, "Load Mode Select", [
        Enum<"LDMOD_0", 0, "Buffered registers of this submodule are loaded and take effect at the next PWM reload if MCTRL[LDOK] is set.">,
        Enum<"LDMOD_1", 1, "Buffered registers of this submodule are loaded and take effect immediately upon MCTRL[LDOK] being set. In this case it is not necessary to set CTRL[FULL] or CTRL[HALF].">,
      ]>,
      Field<"SPLIT", 3, 1, ReadWrite, "Split the DBLPWM signal to PWMA and PWMB", [
        Enum<"SPLIT_0", 0, "DBLPWM is not split. PWMA and PWMB each have double pulses.">,
        Enum<"SPLIT_1", 1, "DBLPWM is split to PWMA and PWMB.">,
      ]>,
      Field<"PRSC", 4, 3, ReadWrite, "Prescaler", [
        Enum<"PRSC_0", 0, "PWM clock frequency = fclk">,
        Enum<"PRSC_1", 1, "PWM clock frequency = fclk/2">,
        Enum<"PRSC_2", 2, "PWM clock frequency = fclk/4">,
        Enum<"PRSC_3", 3, "PWM clock frequency = fclk/8">,
        Enum<"PRSC_4", 4, "PWM clock frequency = fclk/16">,
        Enum<"PRSC_5", 5, "PWM clock frequency = fclk/32">,
        Enum<"PRSC_6", 6, "PWM clock frequency = fclk/64">,
        Enum<"PRSC_7", 7, "PWM clock frequency = fclk/128">,
      ]>,
      Field<"COMPMODE", 7, 1, ReadWrite, "Compare Mode", [
        Enum<"COMPMODE_0", 0, "The VAL* registers and the PWM counter are compared using an \"equal to\" method. This means that PWM edges are only produced when the counter is equal to one of the VAL* register values. This implies that a PWMA output that is high at the end of a period will maintain this state until a match with VAL3 clears the output in the following period.">,
        Enum<"COMPMODE_1", 1, "The VAL* registers and the PWM counter are compared using an \"equal to or greater than\" method. This means that PWM edges are produced when the counter is equal to or greater than one of the VAL* register values. This implies that a PWMA output that is high at the end of a period could go low at the start of the next period if the starting counter value is greater than (but not necessarily equal to) the new VAL3 value.">,
      ]>,
      Field<"DT", 8, 2, Read, "Deadtime">,
      Field<"FULL", 10, 1, ReadWrite, "Full Cycle Reload", [
        Enum<"FULL_0", 0, "Full-cycle reloads disabled.">,
        Enum<"FULL_1", 1, "Full-cycle reloads enabled.">,
      ]>,
      Field<"HALF", 11, 1, ReadWrite, "Half Cycle Reload", [
        Enum<"HALF_0", 0, "Half-cycle reloads disabled.">,
        Enum<"HALF_1", 1, "Half-cycle reloads enabled.">,
      ]>,
      Field<"LDFQ", 12, 4, ReadWrite, "Load Frequency", [
        Enum<"LDFQ_0", 0, "Every PWM opportunity">,
        Enum<"LDFQ_1", 1, "Every 2 PWM opportunities">,
        Enum<"LDFQ_2", 2, "Every 3 PWM opportunities">,
        Enum<"LDFQ_3", 3, "Every 4 PWM opportunities">,
        Enum<"LDFQ_4", 4, "Every 5 PWM opportunities">,
        Enum<"LDFQ_5", 5, "Every 6 PWM opportunities">,
        Enum<"LDFQ_6", 6, "Every 7 PWM opportunities">,
        Enum<"LDFQ_7", 7, "Every 8 PWM opportunities">,
        Enum<"LDFQ_8", 8, "Every 9 PWM opportunities">,
        Enum<"LDFQ_9", 9, "Every 10 PWM opportunities">,
        Enum<"LDFQ_10", 10, "Every 11 PWM opportunities">,
        Enum<"LDFQ_11", 11, "Every 12 PWM opportunities">,
        Enum<"LDFQ_12", 12, "Every 13 PWM opportunities">,
        Enum<"LDFQ_13", 13, "Every 14 PWM opportunities">,
        Enum<"LDFQ_14", 14, "Every 15 PWM opportunities">,
        Enum<"LDFQ_15", 15, "Every 16 PWM opportunities">,
      ]>,
    ], "Control Register">,
    Register<"SM1VAL0", 0x6a, 16, [
      Field<"VAL0", 0, 16, ReadWrite, "Value Register 0">,
    ], "Value Register 0">,
    Register<"SM1FRACVAL1", 0x6c, 16, [
      Field<"FRACVAL1", 11, 5, ReadWrite, "Fractional Value 1 Register">,
    ], "Fractional Value Register 1">,
    Register<"SM1VAL1", 0x6e, 16, [
      Field<"VAL1", 0, 16, ReadWrite, "Value Register 1">,
    ], "Value Register 1">,
    Register<"SM1FRACVAL2", 0x70, 16, [
      Field<"FRACVAL2", 11, 5, ReadWrite, "Fractional Value 2">,
    ], "Fractional Value Register 2">,
    Register<"SM1VAL2", 0x72, 16, [
      Field<"VAL2", 0, 16, ReadWrite, "Value Register 2">,
    ], "Value Register 2">,
    Register<"SM1FRACVAL3", 0x74, 16, [
      Field<"FRACVAL3", 11, 5, ReadWrite, "Fractional Value 3">,
    ], "Fractional Value Register 3">,
    Register<"SM1VAL3", 0x76, 16, [
      Field<"VAL3", 0, 16, ReadWrite, "Value Register 3">,
    ], "Value Register 3">,
    Register<"SM1FRACVAL4", 0x78, 16, [
      Field<"FRACVAL4", 11, 5, ReadWrite, "Fractional Value 4">,
    ], "Fractional Value Register 4">,
    Register<"SM1VAL4", 0x7a, 16, [
      Field<"VAL4", 0, 16, ReadWrite, "Value Register 4">,
    ], "Value Register 4">,
    Register<"SM1FRACVAL5", 0x7c, 16, [
      Field<"FRACVAL5", 11, 5, ReadWrite, "Fractional Value 5">,
    ], "Fractional Value Register 5">,
    Register<"SM1VAL5", 0x7e, 16, [
      Field<"VAL5", 0, 16, ReadWrite, "Value Register 5">,
    ], "Value Register 5">,
    Register<"SM1FRCTRL", 0x80, 16, [
      Field<"FRAC1_EN", 1, 1, ReadWrite, "Fractional Cycle PWM Period Enable", [
        Enum<"FRAC1_EN_0", 0, "Disable fractional cycle length for the PWM period.">,
        Enum<"FRAC1_EN_1", 1, "Enable fractional cycle length for the PWM period.">,
      ]>,
      Field<"FRAC23_EN", 2, 1, ReadWrite, "Fractional Cycle Placement Enable for PWM_A", [
        Enum<"FRAC23_EN_0", 0, "Disable fractional cycle placement for PWM_A.">,
        Enum<"FRAC23_EN_1", 1, "Enable fractional cycle placement for PWM_A.">,
      ]>,
      Field<"FRAC45_EN", 4, 1, ReadWrite, "Fractional Cycle Placement Enable for PWM_B", [
        Enum<"FRAC45_EN_0", 0, "Disable fractional cycle placement for PWM_B.">,
        Enum<"FRAC45_EN_1", 1, "Enable fractional cycle placement for PWM_B.">,
      ]>,
      Field<"FRAC_PU", 8, 1, ReadWrite, "Fractional Delay Circuit Power Up", [
        Enum<"FRAC_PU_0", 0, "Turn off fractional delay logic.">,
        Enum<"FRAC_PU_1", 1, "Power up fractional delay logic.">,
      ]>,
      Field<"TEST", 15, 1, Read, "Test Status Bit">,
    ], "Fractional Control Register">,
    Register<"SM1OCTRL", 0x82, 16, [
      Field<"PWMXFS", 0, 2, ReadWrite, "PWM_X Fault State", [
        Enum<"PWMXFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMXFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMXFS_2", 2, "Output is tristated.">,
        Enum<"PWMXFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"PWMBFS", 2, 2, ReadWrite, "PWM_B Fault State", [
        Enum<"PWMBFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMBFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMBFS_2", 2, "Output is tristated.">,
        Enum<"PWMBFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"PWMAFS", 4, 2, ReadWrite, "PWM_A Fault State", [
        Enum<"PWMAFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMAFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMAFS_2", 2, "Output is tristated.">,
        Enum<"PWMAFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"POLX", 8, 1, ReadWrite, "PWM_X Output Polarity", [
        Enum<"POLX_0", 0, "PWM_X output not inverted. A high level on the PWM_X pin represents the \"on\" or \"active\" state.">,
        Enum<"POLX_1", 1, "PWM_X output inverted. A low level on the PWM_X pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"POLB", 9, 1, ReadWrite, "PWM_B Output Polarity", [
        Enum<"POLB_0", 0, "PWM_B output not inverted. A high level on the PWM_B pin represents the \"on\" or \"active\" state.">,
        Enum<"POLB_1", 1, "PWM_B output inverted. A low level on the PWM_B pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"POLA", 10, 1, ReadWrite, "PWM_A Output Polarity", [
        Enum<"POLA_0", 0, "PWM_A output not inverted. A high level on the PWM_A pin represents the \"on\" or \"active\" state.">,
        Enum<"POLA_1", 1, "PWM_A output inverted. A low level on the PWM_A pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"PWMX_IN", 13, 1, Read, "PWM_X Input">,
      Field<"PWMB_IN", 14, 1, Read, "PWM_B Input">,
      Field<"PWMA_IN", 15, 1, Read, "PWM_A Input">,
    ], "Output Control Register">,
    Register<"SM1STS", 0x84, 16, [
      Field<"CMPF", 0, 6, ReadWriteOneToClear, "Compare Flags", [
        Enum<"CMPF_0", 0, "No compare event has occurred for a particular VALx value.">,
        Enum<"CMPF_1", 1, "A compare event has occurred for a particular VALx value.">,
      ]>,
      Field<"CFX0", 6, 1, ReadWriteOneToClear, "Capture Flag X0">,
      Field<"CFX1", 7, 1, ReadWriteOneToClear, "Capture Flag X1">,
      Field<"CFB0", 8, 1, ReadWriteOneToClear, "Capture Flag B0">,
      Field<"CFB1", 9, 1, ReadWriteOneToClear, "Capture Flag B1">,
      Field<"CFA0", 10, 1, ReadWriteOneToClear, "Capture Flag A0">,
      Field<"CFA1", 11, 1, ReadWriteOneToClear, "Capture Flag A1">,
      Field<"RF", 12, 1, ReadWriteOneToClear, "Reload Flag", [
        Enum<"RF_0", 0, "No new reload cycle since last STS[RF] clearing">,
        Enum<"RF_1", 1, "New reload cycle since last STS[RF] clearing">,
      ]>,
      Field<"REF", 13, 1, ReadWriteOneToClear, "Reload Error Flag", [
        Enum<"REF_0", 0, "No reload error occurred.">,
        Enum<"REF_1", 1, "Reload signal occurred with non-coherent data and MCTRL[LDOK] = 0.">,
      ]>,
      Field<"RUF", 14, 1, Read, "Registers Updated Flag", [
        Enum<"RUF_0", 0, "No register update has occurred since last reload.">,
        Enum<"RUF_1", 1, "At least one of the double buffered registers has been updated since the last reload.">,
      ]>,
    ], "Status Register">,
    Register<"SM1INTEN", 0x86, 16, [
      Field<"CMPIE", 0, 6, ReadWrite, "Compare Interrupt Enables", [
        Enum<"CMPIE_0", 0, "The corresponding STS[CMPF] bit will not cause an interrupt request.">,
        Enum<"CMPIE_1", 1, "The corresponding STS[CMPF] bit will cause an interrupt request.">,
      ]>,
      Field<"CX0IE", 6, 1, ReadWrite, "Capture X 0 Interrupt Enable", [
        Enum<"CX0IE_0", 0, "Interrupt request disabled for STS[CFX0].">,
        Enum<"CX0IE_1", 1, "Interrupt request enabled for STS[CFX0].">,
      ]>,
      Field<"CX1IE", 7, 1, ReadWrite, "Capture X 1 Interrupt Enable", [
        Enum<"CX1IE_0", 0, "Interrupt request disabled for STS[CFX1].">,
        Enum<"CX1IE_1", 1, "Interrupt request enabled for STS[CFX1].">,
      ]>,
      Field<"CB0IE", 8, 1, ReadWrite, "Capture B 0 Interrupt Enable", [
        Enum<"CB0IE_0", 0, "Interrupt request disabled for STS[CFB0].">,
        Enum<"CB0IE_1", 1, "Interrupt request enabled for STS[CFB0].">,
      ]>,
      Field<"CB1IE", 9, 1, ReadWrite, "Capture B 1 Interrupt Enable", [
        Enum<"CB1IE_0", 0, "Interrupt request disabled for STS[CFB1].">,
        Enum<"CB1IE_1", 1, "Interrupt request enabled for STS[CFB1].">,
      ]>,
      Field<"CA0IE", 10, 1, ReadWrite, "Capture A 0 Interrupt Enable", [
        Enum<"CA0IE_0", 0, "Interrupt request disabled for STS[CFA0].">,
        Enum<"CA0IE_1", 1, "Interrupt request enabled for STS[CFA0].">,
      ]>,
      Field<"CA1IE", 11, 1, ReadWrite, "Capture A 1 Interrupt Enable", [
        Enum<"CA1IE_0", 0, "Interrupt request disabled for STS[CFA1].">,
        Enum<"CA1IE_1", 1, "Interrupt request enabled for STS[CFA1].">,
      ]>,
      Field<"RIE", 12, 1, ReadWrite, "Reload Interrupt Enable", [
        Enum<"RIE_0", 0, "STS[RF] CPU interrupt requests disabled">,
        Enum<"RIE_1", 1, "STS[RF] CPU interrupt requests enabled">,
      ]>,
      Field<"REIE", 13, 1, ReadWrite, "Reload Error Interrupt Enable", [
        Enum<"REIE_0", 0, "STS[REF] CPU interrupt requests disabled">,
        Enum<"REIE_1", 1, "STS[REF] CPU interrupt requests enabled">,
      ]>,
    ], "Interrupt Enable Register">,
    Register<"SM1DMAEN", 0x88, 16, [
      Field<"CX0DE", 0, 1, ReadWrite, "Capture X0 FIFO DMA Enable">,
      Field<"CX1DE", 1, 1, ReadWrite, "Capture X1 FIFO DMA Enable">,
      Field<"CB0DE", 2, 1, ReadWrite, "Capture B0 FIFO DMA Enable">,
      Field<"CB1DE", 3, 1, ReadWrite, "Capture B1 FIFO DMA Enable">,
      Field<"CA0DE", 4, 1, ReadWrite, "Capture A0 FIFO DMA Enable">,
      Field<"CA1DE", 5, 1, ReadWrite, "Capture A1 FIFO DMA Enable">,
      Field<"CAPTDE", 6, 2, ReadWrite, "Capture DMA Enable Source Select", [
        Enum<"CAPTDE_0", 0, "Read DMA requests disabled.">,
        Enum<"CAPTDE_1", 1, "Exceeding a FIFO watermark sets the DMA read request. This requires at least one of DMAEN[CA1DE], DMAEN[CA0DE], DMAEN[CB1DE], DMAEN[CB0DE], DMAEN[CX1DE], or DMAEN[CX0DE] to also be set in order to determine to which watermark(s) the DMA request is sensitive.">,
        Enum<"CAPTDE_2", 2, "A local sync (VAL1 matches counter) sets the read DMA request.">,
        Enum<"CAPTDE_3", 3, "A local reload (STS[RF] being set) sets the read DMA request.">,
      ]>,
      Field<"FAND", 8, 1, ReadWrite, "FIFO Watermark AND Control", [
        Enum<"FAND_0", 0, "Selected FIFO watermarks are OR'ed together.">,
        Enum<"FAND_1", 1, "Selected FIFO watermarks are AND'ed together.">,
      ]>,
      Field<"VALDE", 9, 1, ReadWrite, "Value Registers DMA Enable", [
        Enum<"VALDE_0", 0, "DMA write requests disabled">,
        Enum<"VALDE_1", 1, "DMA write requests for the VALx and FRACVALx registers enabled">,
      ]>,
    ], "DMA Enable Register">,
    Register<"SM1TCTRL", 0x8a, 16, [
      Field<"OUT_TRIG_EN", 0, 6, ReadWrite, "Output Trigger Enables", [
        Enum<"OUT_TRIG_EN_0", 0, "PWM_OUT_TRIGx will not set when the counter value matches the VALx value.">,
        Enum<"OUT_TRIG_EN_1", 1, "PWM_OUT_TRIGx will set when the counter value matches the VALx value.">,
      ]>,
      Field<"TRGFRQ", 12, 1, ReadWrite, "Trigger frequency", [
        Enum<"TRGFRQ_0", 0, "Trigger outputs are generated during every PWM period even if the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.">,
        Enum<"TRGFRQ_1", 1, "Trigger outputs are generated only during the final PWM period prior to a reload opportunity when the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.">,
      ]>,
      Field<"PWBOT1", 14, 1, ReadWrite, "Output Trigger 1 Source Select", [
        Enum<"PWBOT1_0", 0, "Route the PWM_OUT_TRIG1 signal to PWM_OUT_TRIG1 port.">,
        Enum<"PWBOT1_1", 1, "Route the PWMB output to the PWM_OUT_TRIG1 port.">,
      ]>,
      Field<"PWAOT0", 15, 1, ReadWrite, "Output Trigger 0 Source Select", [
        Enum<"PWAOT0_0", 0, "Route the PWM_OUT_TRIG0 signal to PWM_OUT_TRIG0 port.">,
        Enum<"PWAOT0_1", 1, "Route the PWMA output to the PWM_OUT_TRIG0 port.">,
      ]>,
    ], "Output Trigger Control Register">,
    Register<"SM1DISMAP0", 0x8c, 16, [
      Field<"DIS0A", 0, 4, ReadWrite, "PWM_A Fault Disable Mask 0">,
      Field<"DIS0B", 4, 4, ReadWrite, "PWM_B Fault Disable Mask 0">,
      Field<"DIS0X", 8, 4, ReadWrite, "PWM_X Fault Disable Mask 0">,
    ], "Fault Disable Mapping Register 0">,
    Register<"SM1DISMAP1", 0x8e, 16, [
      Field<"DIS1A", 0, 4, ReadWrite, "PWM_A Fault Disable Mask 1">,
      Field<"DIS1B", 4, 4, ReadWrite, "PWM_B Fault Disable Mask 1">,
      Field<"DIS1X", 8, 4, ReadWrite, "PWM_X Fault Disable Mask 1">,
    ], "Fault Disable Mapping Register 1">,
    Register<"SM1DTCNT0", 0x90, 16, [
      Field<"DTCNT0", 0, 16, ReadWrite, "DTCNT0">,
    ], "Deadtime Count Register 0">,
    Register<"SM1DTCNT1", 0x92, 16, [
      Field<"DTCNT1", 0, 16, ReadWrite, "DTCNT1">,
    ], "Deadtime Count Register 1">,
    Register<"SM1CAPTCTRLA", 0x94, 16, [
      Field<"ARMA", 0, 1, ReadWrite, "Arm A", [
        Enum<"ARMA_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMA_1", 1, "Input capture operation as specified by CAPTCTRLA[EDGAx] is enabled.">,
      ]>,
      Field<"ONESHOTA", 1, 1, ReadWrite, "One Shot Mode A", [
        Enum<"ONESHOTA_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTA_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLA[ARMA] is cleared. No further captures will be performed until CAPTCTRLA[ARMA] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLA[ARMA] is then cleared.">,
      ]>,
      Field<"EDGA0", 2, 2, ReadWrite, "Edge A 0", [
        Enum<"EDGA0_0", 0, "Disabled">,
        Enum<"EDGA0_1", 1, "Capture falling edges">,
        Enum<"EDGA0_2", 2, "Capture rising edges">,
        Enum<"EDGA0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGA1", 4, 2, ReadWrite, "Edge A 1", [
        Enum<"EDGA1_0", 0, "Disabled">,
        Enum<"EDGA1_1", 1, "Capture falling edges">,
        Enum<"EDGA1_2", 2, "Capture rising edges">,
        Enum<"EDGA1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELA", 6, 1, ReadWrite, "Input Select A", [
        Enum<"INP_SELA_0", 0, "Raw PWM_A input signal selected as source.">,
        Enum<"INP_SELA_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLA[EDGA0] and CAPTCTRLA[EDGA1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRA[EDGA0] and/or CAPTCTRLA[EDGA1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTA_EN", 7, 1, ReadWrite, "Edge Counter A Enable", [
        Enum<"EDGCNTA_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTA_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFAWM", 8, 2, ReadWrite, "Capture A FIFOs Water Mark">,
      Field<"CA0CNT", 10, 3, Read, "Capture A0 FIFO Word Count">,
      Field<"CA1CNT", 13, 3, Read, "Capture A1 FIFO Word Count">,
    ], "Capture Control A Register">,
    Register<"SM1CAPTCOMPA", 0x96, 16, [
      Field<"EDGCMPA", 0, 8, ReadWrite, "Edge Compare A">,
      Field<"EDGCNTA", 8, 8, Read, "Edge Counter A">,
    ], "Capture Compare A Register">,
    Register<"SM1CAPTCTRLB", 0x98, 16, [
      Field<"ARMB", 0, 1, ReadWrite, "Arm B", [
        Enum<"ARMB_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMB_1", 1, "Input capture operation as specified by CAPTCTRLB[EDGBx] is enabled.">,
      ]>,
      Field<"ONESHOTB", 1, 1, ReadWrite, "One Shot Mode B", [
        Enum<"ONESHOTB_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTB_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLB[ARMB] is cleared. No further captures will be performed until CAPTCTRLB[ARMB] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLB[ARMB] is then cleared.">,
      ]>,
      Field<"EDGB0", 2, 2, ReadWrite, "Edge B 0", [
        Enum<"EDGB0_0", 0, "Disabled">,
        Enum<"EDGB0_1", 1, "Capture falling edges">,
        Enum<"EDGB0_2", 2, "Capture rising edges">,
        Enum<"EDGB0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGB1", 4, 2, ReadWrite, "Edge B 1", [
        Enum<"EDGB1_0", 0, "Disabled">,
        Enum<"EDGB1_1", 1, "Capture falling edges">,
        Enum<"EDGB1_2", 2, "Capture rising edges">,
        Enum<"EDGB1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELB", 6, 1, ReadWrite, "Input Select B", [
        Enum<"INP_SELB_0", 0, "Raw PWM_B input signal selected as source.">,
        Enum<"INP_SELB_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLB[EDGB0] and CAPTCTRLB[EDGB1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRB[EDGB0] and/or CAPTCTRLB[EDGB1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTB_EN", 7, 1, ReadWrite, "Edge Counter B Enable", [
        Enum<"EDGCNTB_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTB_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFBWM", 8, 2, ReadWrite, "Capture B FIFOs Water Mark">,
      Field<"CB0CNT", 10, 3, Read, "Capture B0 FIFO Word Count">,
      Field<"CB1CNT", 13, 3, Read, "Capture B1 FIFO Word Count">,
    ], "Capture Control B Register">,
    Register<"SM1CAPTCOMPB", 0x9a, 16, [
      Field<"EDGCMPB", 0, 8, ReadWrite, "Edge Compare B">,
      Field<"EDGCNTB", 8, 8, Read, "Edge Counter B">,
    ], "Capture Compare B Register">,
    Register<"SM1CAPTCTRLX", 0x9c, 16, [
      Field<"ARMX", 0, 1, ReadWrite, "Arm X", [
        Enum<"ARMX_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMX_1", 1, "Input capture operation as specified by CAPTCTRLX[EDGXx] is enabled.">,
      ]>,
      Field<"ONESHOTX", 1, 1, ReadWrite, "One Shot Mode Aux", [
        Enum<"ONESHOTX_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTX_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and the ARMX bit is cleared. No further captures will be performed until the ARMX bit is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and the ARMX bit is then cleared.">,
      ]>,
      Field<"EDGX0", 2, 2, ReadWrite, "Edge X 0", [
        Enum<"EDGX0_0", 0, "Disabled">,
        Enum<"EDGX0_1", 1, "Capture falling edges">,
        Enum<"EDGX0_2", 2, "Capture rising edges">,
        Enum<"EDGX0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGX1", 4, 2, ReadWrite, "Edge X 1", [
        Enum<"EDGX1_0", 0, "Disabled">,
        Enum<"EDGX1_1", 1, "Capture falling edges">,
        Enum<"EDGX1_2", 2, "Capture rising edges">,
        Enum<"EDGX1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELX", 6, 1, ReadWrite, "Input Select X", [
        Enum<"INP_SELX_0", 0, "Raw PWM_X input signal selected as source.">,
        Enum<"INP_SELX_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLX[EDGX0] and CAPTCTRLX[EDGX1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRX[EDGX0] and/or CAPTCTRLX[EDGX1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTX_EN", 7, 1, ReadWrite, "Edge Counter X Enable", [
        Enum<"EDGCNTX_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTX_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFXWM", 8, 2, ReadWrite, "Capture X FIFOs Water Mark">,
      Field<"CX0CNT", 10, 3, Read, "Capture X0 FIFO Word Count">,
      Field<"CX1CNT", 13, 3, Read, "Capture X1 FIFO Word Count">,
    ], "Capture Control X Register">,
    Register<"SM1CAPTCOMPX", 0x9e, 16, [
      Field<"EDGCMPX", 0, 8, ReadWrite, "Edge Compare X">,
      Field<"EDGCNTX", 8, 8, Read, "Edge Counter X">,
    ], "Capture Compare X Register">,
    Register<"SM1CVAL0", 0xa0, 16, [
      Field<"CAPTVAL0", 0, 16, Read, "CAPTVAL0">,
    ], "Capture Value 0 Register">,
    Register<"SM1CVAL0CYC", 0xa2, 16, [
      Field<"CVAL0CYC", 0, 4, Read, "CVAL0CYC">,
    ], "Capture Value 0 Cycle Register">,
    Register<"SM1CVAL1", 0xa4, 16, [
      Field<"CAPTVAL1", 0, 16, Read, "CAPTVAL1">,
    ], "Capture Value 1 Register">,
    Register<"SM1CVAL1CYC", 0xa6, 16, [
      Field<"CVAL1CYC", 0, 4, Read, "CVAL1CYC">,
    ], "Capture Value 1 Cycle Register">,
    Register<"SM1CVAL2", 0xa8, 16, [
      Field<"CAPTVAL2", 0, 16, Read, "CAPTVAL2">,
    ], "Capture Value 2 Register">,
    Register<"SM1CVAL2CYC", 0xaa, 16, [
      Field<"CVAL2CYC", 0, 4, Read, "CVAL2CYC">,
    ], "Capture Value 2 Cycle Register">,
    Register<"SM1CVAL3", 0xac, 16, [
      Field<"CAPTVAL3", 0, 16, Read, "CAPTVAL3">,
    ], "Capture Value 3 Register">,
    Register<"SM1CVAL3CYC", 0xae, 16, [
      Field<"CVAL3CYC", 0, 4, Read, "CVAL3CYC">,
    ], "Capture Value 3 Cycle Register">,
    Register<"SM1CVAL4", 0xb0, 16, [
      Field<"CAPTVAL4", 0, 16, Read, "CAPTVAL4">,
    ], "Capture Value 4 Register">,
    Register<"SM1CVAL4CYC", 0xb2, 16, [
      Field<"CVAL4CYC", 0, 4, Read, "CVAL4CYC">,
    ], "Capture Value 4 Cycle Register">,
    Register<"SM1CVAL5", 0xb4, 16, [
      Field<"CAPTVAL5", 0, 16, Read, "CAPTVAL5">,
    ], "Capture Value 5 Register">,
    Register<"SM1CVAL5CYC", 0xb6, 16, [
      Field<"CVAL5CYC", 0, 4, Read, "CVAL5CYC">,
    ], "Capture Value 5 Cycle Register">,
    Register<"SM2CNT", 0xc0, 16, [
      Field<"CNT", 0, 16, Read, "Counter Register Bits">,
    ], "Counter Register">,
    Register<"SM2INIT", 0xc2, 16, [
      Field<"INIT", 0, 16, ReadWrite, "Initial Count Register Bits">,
    ], "Initial Count Register">,
    Register<"SM2CTRL2", 0xc4, 16, [
      Field<"CLK_SEL", 0, 2, ReadWrite, "Clock Source Select", [
        Enum<"CLK_SEL_0", 0, "The IPBus clock is used as the clock for the local prescaler and counter.">,
        Enum<"CLK_SEL_1", 1, "EXT_CLK is used as the clock for the local prescaler and counter.">,
        Enum<"CLK_SEL_2", 2, "Submodule 0's clock (AUX_CLK) is used as the source clock for the local prescaler and counter. This setting should not be used in submodule 0 as it will force the clock to logic 0.">,
      ]>,
      Field<"RELOAD_SEL", 2, 1, ReadWrite, "Reload Source Select", [
        Enum<"RELOAD_SEL_0", 0, "The local RELOAD signal is used to reload registers.">,
        Enum<"RELOAD_SEL_1", 1, "The master RELOAD signal (from submodule 0) is used to reload registers. This setting should not be used in submodule 0 as it will force the RELOAD signal to logic 0.">,
      ]>,
      Field<"FORCE_SEL", 3, 3, ReadWrite, "This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.", [
        Enum<"FORCE_SEL_0", 0, "The local force signal, CTRL2[FORCE], from this submodule is used to force updates.">,
        Enum<"FORCE_SEL_1", 1, "The master force signal from submodule 0 is used to force updates. This setting should not be used in submodule 0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_2", 2, "The local reload signal from this submodule is used to force updates without regard to the state of LDOK.">,
        Enum<"FORCE_SEL_3", 3, "The master reload signal from submodule0 is used to force updates if LDOK is set. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_4", 4, "The local sync signal from this submodule is used to force updates.">,
        Enum<"FORCE_SEL_5", 5, "The master sync signal from submodule0 is used to force updates. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_6", 6, "The external force signal, EXT_FORCE, from outside the PWM module causes updates.">,
        Enum<"FORCE_SEL_7", 7, "The external sync signal, EXT_SYNC, from outside the PWM module causes updates.">,
      ]>,
      Field<"FORCE", 6, 1, ReadWrite, "Force Initialization">,
      Field<"FRCEN", 7, 1, ReadWrite, "FRCEN", [
        Enum<"FRCEN_0", 0, "Initialization from a FORCE_OUT is disabled.">,
        Enum<"FRCEN_1", 1, "Initialization from a FORCE_OUT is enabled.">,
      ]>,
      Field<"INIT_SEL", 8, 2, ReadWrite, "Initialization Control Select", [
        Enum<"INIT_SEL_0", 0, "Local sync (PWM_X) causes initialization.">,
        Enum<"INIT_SEL_1", 1, "Master reload from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0. The submodule counter will only reinitialize when a master reload occurs.">,
        Enum<"INIT_SEL_2", 2, "Master sync from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0.">,
        Enum<"INIT_SEL_3", 3, "EXT_SYNC causes initialization.">,
      ]>,
      Field<"PWMX_INIT", 10, 1, ReadWrite, "PWM_X Initial Value">,
      Field<"PWM45_INIT", 11, 1, ReadWrite, "PWM45 Initial Value">,
      Field<"PWM23_INIT", 12, 1, ReadWrite, "PWM23 Initial Value">,
      Field<"INDEP", 13, 1, ReadWrite, "Independent or Complementary Pair Operation", [
        Enum<"INDEP_0", 0, "PWM_A and PWM_B form a complementary PWM pair.">,
        Enum<"INDEP_1", 1, "PWM_A and PWM_B outputs are independent PWMs.">,
      ]>,
      Field<"WAITEN", 14, 1, ReadWrite, "WAIT Enable">,
      Field<"DBGEN", 15, 1, ReadWrite, "Debug Enable">,
    ], "Control 2 Register">,
    Register<"SM2CTRL", 0xc6, 16, [
      Field<"DBLEN", 0, 1, ReadWrite, "Double Switching Enable", [
        Enum<"DBLEN_0", 0, "Double switching disabled.">,
        Enum<"DBLEN_1", 1, "Double switching enabled.">,
      ]>,
      Field<"DBLX", 1, 1, ReadWrite, "PWMX Double Switching Enable", [
        Enum<"DBLX_0", 0, "PWMX double pulse disabled.">,
        Enum<"DBLX_1", 1, "PWMX double pulse enabled.">,
      ]>,
      Field<"LDMOD", 2, 1, ReadWrite, "Load Mode Select", [
        Enum<"LDMOD_0", 0, "Buffered registers of this submodule are loaded and take effect at the next PWM reload if MCTRL[LDOK] is set.">,
        Enum<"LDMOD_1", 1, "Buffered registers of this submodule are loaded and take effect immediately upon MCTRL[LDOK] being set. In this case it is not necessary to set CTRL[FULL] or CTRL[HALF].">,
      ]>,
      Field<"SPLIT", 3, 1, ReadWrite, "Split the DBLPWM signal to PWMA and PWMB", [
        Enum<"SPLIT_0", 0, "DBLPWM is not split. PWMA and PWMB each have double pulses.">,
        Enum<"SPLIT_1", 1, "DBLPWM is split to PWMA and PWMB.">,
      ]>,
      Field<"PRSC", 4, 3, ReadWrite, "Prescaler", [
        Enum<"PRSC_0", 0, "PWM clock frequency = fclk">,
        Enum<"PRSC_1", 1, "PWM clock frequency = fclk/2">,
        Enum<"PRSC_2", 2, "PWM clock frequency = fclk/4">,
        Enum<"PRSC_3", 3, "PWM clock frequency = fclk/8">,
        Enum<"PRSC_4", 4, "PWM clock frequency = fclk/16">,
        Enum<"PRSC_5", 5, "PWM clock frequency = fclk/32">,
        Enum<"PRSC_6", 6, "PWM clock frequency = fclk/64">,
        Enum<"PRSC_7", 7, "PWM clock frequency = fclk/128">,
      ]>,
      Field<"COMPMODE", 7, 1, ReadWrite, "Compare Mode", [
        Enum<"COMPMODE_0", 0, "The VAL* registers and the PWM counter are compared using an \"equal to\" method. This means that PWM edges are only produced when the counter is equal to one of the VAL* register values. This implies that a PWMA output that is high at the end of a period will maintain this state until a match with VAL3 clears the output in the following period.">,
        Enum<"COMPMODE_1", 1, "The VAL* registers and the PWM counter are compared using an \"equal to or greater than\" method. This means that PWM edges are produced when the counter is equal to or greater than one of the VAL* register values. This implies that a PWMA output that is high at the end of a period could go low at the start of the next period if the starting counter value is greater than (but not necessarily equal to) the new VAL3 value.">,
      ]>,
      Field<"DT", 8, 2, Read, "Deadtime">,
      Field<"FULL", 10, 1, ReadWrite, "Full Cycle Reload", [
        Enum<"FULL_0", 0, "Full-cycle reloads disabled.">,
        Enum<"FULL_1", 1, "Full-cycle reloads enabled.">,
      ]>,
      Field<"HALF", 11, 1, ReadWrite, "Half Cycle Reload", [
        Enum<"HALF_0", 0, "Half-cycle reloads disabled.">,
        Enum<"HALF_1", 1, "Half-cycle reloads enabled.">,
      ]>,
      Field<"LDFQ", 12, 4, ReadWrite, "Load Frequency", [
        Enum<"LDFQ_0", 0, "Every PWM opportunity">,
        Enum<"LDFQ_1", 1, "Every 2 PWM opportunities">,
        Enum<"LDFQ_2", 2, "Every 3 PWM opportunities">,
        Enum<"LDFQ_3", 3, "Every 4 PWM opportunities">,
        Enum<"LDFQ_4", 4, "Every 5 PWM opportunities">,
        Enum<"LDFQ_5", 5, "Every 6 PWM opportunities">,
        Enum<"LDFQ_6", 6, "Every 7 PWM opportunities">,
        Enum<"LDFQ_7", 7, "Every 8 PWM opportunities">,
        Enum<"LDFQ_8", 8, "Every 9 PWM opportunities">,
        Enum<"LDFQ_9", 9, "Every 10 PWM opportunities">,
        Enum<"LDFQ_10", 10, "Every 11 PWM opportunities">,
        Enum<"LDFQ_11", 11, "Every 12 PWM opportunities">,
        Enum<"LDFQ_12", 12, "Every 13 PWM opportunities">,
        Enum<"LDFQ_13", 13, "Every 14 PWM opportunities">,
        Enum<"LDFQ_14", 14, "Every 15 PWM opportunities">,
        Enum<"LDFQ_15", 15, "Every 16 PWM opportunities">,
      ]>,
    ], "Control Register">,
    Register<"SM2VAL0", 0xca, 16, [
      Field<"VAL0", 0, 16, ReadWrite, "Value Register 0">,
    ], "Value Register 0">,
    Register<"SM2FRACVAL1", 0xcc, 16, [
      Field<"FRACVAL1", 11, 5, ReadWrite, "Fractional Value 1 Register">,
    ], "Fractional Value Register 1">,
    Register<"SM2VAL1", 0xce, 16, [
      Field<"VAL1", 0, 16, ReadWrite, "Value Register 1">,
    ], "Value Register 1">,
    Register<"SM2FRACVAL2", 0xd0, 16, [
      Field<"FRACVAL2", 11, 5, ReadWrite, "Fractional Value 2">,
    ], "Fractional Value Register 2">,
    Register<"SM2VAL2", 0xd2, 16, [
      Field<"VAL2", 0, 16, ReadWrite, "Value Register 2">,
    ], "Value Register 2">,
    Register<"SM2FRACVAL3", 0xd4, 16, [
      Field<"FRACVAL3", 11, 5, ReadWrite, "Fractional Value 3">,
    ], "Fractional Value Register 3">,
    Register<"SM2VAL3", 0xd6, 16, [
      Field<"VAL3", 0, 16, ReadWrite, "Value Register 3">,
    ], "Value Register 3">,
    Register<"SM2FRACVAL4", 0xd8, 16, [
      Field<"FRACVAL4", 11, 5, ReadWrite, "Fractional Value 4">,
    ], "Fractional Value Register 4">,
    Register<"SM2VAL4", 0xda, 16, [
      Field<"VAL4", 0, 16, ReadWrite, "Value Register 4">,
    ], "Value Register 4">,
    Register<"SM2FRACVAL5", 0xdc, 16, [
      Field<"FRACVAL5", 11, 5, ReadWrite, "Fractional Value 5">,
    ], "Fractional Value Register 5">,
    Register<"SM2VAL5", 0xde, 16, [
      Field<"VAL5", 0, 16, ReadWrite, "Value Register 5">,
    ], "Value Register 5">,
    Register<"SM2FRCTRL", 0xe0, 16, [
      Field<"FRAC1_EN", 1, 1, ReadWrite, "Fractional Cycle PWM Period Enable", [
        Enum<"FRAC1_EN_0", 0, "Disable fractional cycle length for the PWM period.">,
        Enum<"FRAC1_EN_1", 1, "Enable fractional cycle length for the PWM period.">,
      ]>,
      Field<"FRAC23_EN", 2, 1, ReadWrite, "Fractional Cycle Placement Enable for PWM_A", [
        Enum<"FRAC23_EN_0", 0, "Disable fractional cycle placement for PWM_A.">,
        Enum<"FRAC23_EN_1", 1, "Enable fractional cycle placement for PWM_A.">,
      ]>,
      Field<"FRAC45_EN", 4, 1, ReadWrite, "Fractional Cycle Placement Enable for PWM_B", [
        Enum<"FRAC45_EN_0", 0, "Disable fractional cycle placement for PWM_B.">,
        Enum<"FRAC45_EN_1", 1, "Enable fractional cycle placement for PWM_B.">,
      ]>,
      Field<"FRAC_PU", 8, 1, ReadWrite, "Fractional Delay Circuit Power Up", [
        Enum<"FRAC_PU_0", 0, "Turn off fractional delay logic.">,
        Enum<"FRAC_PU_1", 1, "Power up fractional delay logic.">,
      ]>,
      Field<"TEST", 15, 1, Read, "Test Status Bit">,
    ], "Fractional Control Register">,
    Register<"SM2OCTRL", 0xe2, 16, [
      Field<"PWMXFS", 0, 2, ReadWrite, "PWM_X Fault State", [
        Enum<"PWMXFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMXFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMXFS_2", 2, "Output is tristated.">,
        Enum<"PWMXFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"PWMBFS", 2, 2, ReadWrite, "PWM_B Fault State", [
        Enum<"PWMBFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMBFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMBFS_2", 2, "Output is tristated.">,
        Enum<"PWMBFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"PWMAFS", 4, 2, ReadWrite, "PWM_A Fault State", [
        Enum<"PWMAFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMAFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMAFS_2", 2, "Output is tristated.">,
        Enum<"PWMAFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"POLX", 8, 1, ReadWrite, "PWM_X Output Polarity", [
        Enum<"POLX_0", 0, "PWM_X output not inverted. A high level on the PWM_X pin represents the \"on\" or \"active\" state.">,
        Enum<"POLX_1", 1, "PWM_X output inverted. A low level on the PWM_X pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"POLB", 9, 1, ReadWrite, "PWM_B Output Polarity", [
        Enum<"POLB_0", 0, "PWM_B output not inverted. A high level on the PWM_B pin represents the \"on\" or \"active\" state.">,
        Enum<"POLB_1", 1, "PWM_B output inverted. A low level on the PWM_B pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"POLA", 10, 1, ReadWrite, "PWM_A Output Polarity", [
        Enum<"POLA_0", 0, "PWM_A output not inverted. A high level on the PWM_A pin represents the \"on\" or \"active\" state.">,
        Enum<"POLA_1", 1, "PWM_A output inverted. A low level on the PWM_A pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"PWMX_IN", 13, 1, Read, "PWM_X Input">,
      Field<"PWMB_IN", 14, 1, Read, "PWM_B Input">,
      Field<"PWMA_IN", 15, 1, Read, "PWM_A Input">,
    ], "Output Control Register">,
    Register<"SM2STS", 0xe4, 16, [
      Field<"CMPF", 0, 6, ReadWriteOneToClear, "Compare Flags", [
        Enum<"CMPF_0", 0, "No compare event has occurred for a particular VALx value.">,
        Enum<"CMPF_1", 1, "A compare event has occurred for a particular VALx value.">,
      ]>,
      Field<"CFX0", 6, 1, ReadWriteOneToClear, "Capture Flag X0">,
      Field<"CFX1", 7, 1, ReadWriteOneToClear, "Capture Flag X1">,
      Field<"CFB0", 8, 1, ReadWriteOneToClear, "Capture Flag B0">,
      Field<"CFB1", 9, 1, ReadWriteOneToClear, "Capture Flag B1">,
      Field<"CFA0", 10, 1, ReadWriteOneToClear, "Capture Flag A0">,
      Field<"CFA1", 11, 1, ReadWriteOneToClear, "Capture Flag A1">,
      Field<"RF", 12, 1, ReadWriteOneToClear, "Reload Flag", [
        Enum<"RF_0", 0, "No new reload cycle since last STS[RF] clearing">,
        Enum<"RF_1", 1, "New reload cycle since last STS[RF] clearing">,
      ]>,
      Field<"REF", 13, 1, ReadWriteOneToClear, "Reload Error Flag", [
        Enum<"REF_0", 0, "No reload error occurred.">,
        Enum<"REF_1", 1, "Reload signal occurred with non-coherent data and MCTRL[LDOK] = 0.">,
      ]>,
      Field<"RUF", 14, 1, Read, "Registers Updated Flag", [
        Enum<"RUF_0", 0, "No register update has occurred since last reload.">,
        Enum<"RUF_1", 1, "At least one of the double buffered registers has been updated since the last reload.">,
      ]>,
    ], "Status Register">,
    Register<"SM2INTEN", 0xe6, 16, [
      Field<"CMPIE", 0, 6, ReadWrite, "Compare Interrupt Enables", [
        Enum<"CMPIE_0", 0, "The corresponding STS[CMPF] bit will not cause an interrupt request.">,
        Enum<"CMPIE_1", 1, "The corresponding STS[CMPF] bit will cause an interrupt request.">,
      ]>,
      Field<"CX0IE", 6, 1, ReadWrite, "Capture X 0 Interrupt Enable", [
        Enum<"CX0IE_0", 0, "Interrupt request disabled for STS[CFX0].">,
        Enum<"CX0IE_1", 1, "Interrupt request enabled for STS[CFX0].">,
      ]>,
      Field<"CX1IE", 7, 1, ReadWrite, "Capture X 1 Interrupt Enable", [
        Enum<"CX1IE_0", 0, "Interrupt request disabled for STS[CFX1].">,
        Enum<"CX1IE_1", 1, "Interrupt request enabled for STS[CFX1].">,
      ]>,
      Field<"CB0IE", 8, 1, ReadWrite, "Capture B 0 Interrupt Enable", [
        Enum<"CB0IE_0", 0, "Interrupt request disabled for STS[CFB0].">,
        Enum<"CB0IE_1", 1, "Interrupt request enabled for STS[CFB0].">,
      ]>,
      Field<"CB1IE", 9, 1, ReadWrite, "Capture B 1 Interrupt Enable", [
        Enum<"CB1IE_0", 0, "Interrupt request disabled for STS[CFB1].">,
        Enum<"CB1IE_1", 1, "Interrupt request enabled for STS[CFB1].">,
      ]>,
      Field<"CA0IE", 10, 1, ReadWrite, "Capture A 0 Interrupt Enable", [
        Enum<"CA0IE_0", 0, "Interrupt request disabled for STS[CFA0].">,
        Enum<"CA0IE_1", 1, "Interrupt request enabled for STS[CFA0].">,
      ]>,
      Field<"CA1IE", 11, 1, ReadWrite, "Capture A 1 Interrupt Enable", [
        Enum<"CA1IE_0", 0, "Interrupt request disabled for STS[CFA1].">,
        Enum<"CA1IE_1", 1, "Interrupt request enabled for STS[CFA1].">,
      ]>,
      Field<"RIE", 12, 1, ReadWrite, "Reload Interrupt Enable", [
        Enum<"RIE_0", 0, "STS[RF] CPU interrupt requests disabled">,
        Enum<"RIE_1", 1, "STS[RF] CPU interrupt requests enabled">,
      ]>,
      Field<"REIE", 13, 1, ReadWrite, "Reload Error Interrupt Enable", [
        Enum<"REIE_0", 0, "STS[REF] CPU interrupt requests disabled">,
        Enum<"REIE_1", 1, "STS[REF] CPU interrupt requests enabled">,
      ]>,
    ], "Interrupt Enable Register">,
    Register<"SM2DMAEN", 0xe8, 16, [
      Field<"CX0DE", 0, 1, ReadWrite, "Capture X0 FIFO DMA Enable">,
      Field<"CX1DE", 1, 1, ReadWrite, "Capture X1 FIFO DMA Enable">,
      Field<"CB0DE", 2, 1, ReadWrite, "Capture B0 FIFO DMA Enable">,
      Field<"CB1DE", 3, 1, ReadWrite, "Capture B1 FIFO DMA Enable">,
      Field<"CA0DE", 4, 1, ReadWrite, "Capture A0 FIFO DMA Enable">,
      Field<"CA1DE", 5, 1, ReadWrite, "Capture A1 FIFO DMA Enable">,
      Field<"CAPTDE", 6, 2, ReadWrite, "Capture DMA Enable Source Select", [
        Enum<"CAPTDE_0", 0, "Read DMA requests disabled.">,
        Enum<"CAPTDE_1", 1, "Exceeding a FIFO watermark sets the DMA read request. This requires at least one of DMAEN[CA1DE], DMAEN[CA0DE], DMAEN[CB1DE], DMAEN[CB0DE], DMAEN[CX1DE], or DMAEN[CX0DE] to also be set in order to determine to which watermark(s) the DMA request is sensitive.">,
        Enum<"CAPTDE_2", 2, "A local sync (VAL1 matches counter) sets the read DMA request.">,
        Enum<"CAPTDE_3", 3, "A local reload (STS[RF] being set) sets the read DMA request.">,
      ]>,
      Field<"FAND", 8, 1, ReadWrite, "FIFO Watermark AND Control", [
        Enum<"FAND_0", 0, "Selected FIFO watermarks are OR'ed together.">,
        Enum<"FAND_1", 1, "Selected FIFO watermarks are AND'ed together.">,
      ]>,
      Field<"VALDE", 9, 1, ReadWrite, "Value Registers DMA Enable", [
        Enum<"VALDE_0", 0, "DMA write requests disabled">,
        Enum<"VALDE_1", 1, "DMA write requests for the VALx and FRACVALx registers enabled">,
      ]>,
    ], "DMA Enable Register">,
    Register<"SM2TCTRL", 0xea, 16, [
      Field<"OUT_TRIG_EN", 0, 6, ReadWrite, "Output Trigger Enables", [
        Enum<"OUT_TRIG_EN_0", 0, "PWM_OUT_TRIGx will not set when the counter value matches the VALx value.">,
        Enum<"OUT_TRIG_EN_1", 1, "PWM_OUT_TRIGx will set when the counter value matches the VALx value.">,
      ]>,
      Field<"TRGFRQ", 12, 1, ReadWrite, "Trigger frequency", [
        Enum<"TRGFRQ_0", 0, "Trigger outputs are generated during every PWM period even if the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.">,
        Enum<"TRGFRQ_1", 1, "Trigger outputs are generated only during the final PWM period prior to a reload opportunity when the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.">,
      ]>,
      Field<"PWBOT1", 14, 1, ReadWrite, "Output Trigger 1 Source Select", [
        Enum<"PWBOT1_0", 0, "Route the PWM_OUT_TRIG1 signal to PWM_OUT_TRIG1 port.">,
        Enum<"PWBOT1_1", 1, "Route the PWMB output to the PWM_OUT_TRIG1 port.">,
      ]>,
      Field<"PWAOT0", 15, 1, ReadWrite, "Output Trigger 0 Source Select", [
        Enum<"PWAOT0_0", 0, "Route the PWM_OUT_TRIG0 signal to PWM_OUT_TRIG0 port.">,
        Enum<"PWAOT0_1", 1, "Route the PWMA output to the PWM_OUT_TRIG0 port.">,
      ]>,
    ], "Output Trigger Control Register">,
    Register<"SM2DISMAP0", 0xec, 16, [
      Field<"DIS0A", 0, 4, ReadWrite, "PWM_A Fault Disable Mask 0">,
      Field<"DIS0B", 4, 4, ReadWrite, "PWM_B Fault Disable Mask 0">,
      Field<"DIS0X", 8, 4, ReadWrite, "PWM_X Fault Disable Mask 0">,
    ], "Fault Disable Mapping Register 0">,
    Register<"SM2DISMAP1", 0xee, 16, [
      Field<"DIS1A", 0, 4, ReadWrite, "PWM_A Fault Disable Mask 1">,
      Field<"DIS1B", 4, 4, ReadWrite, "PWM_B Fault Disable Mask 1">,
      Field<"DIS1X", 8, 4, ReadWrite, "PWM_X Fault Disable Mask 1">,
    ], "Fault Disable Mapping Register 1">,
    Register<"SM2DTCNT0", 0xf0, 16, [
      Field<"DTCNT0", 0, 16, ReadWrite, "DTCNT0">,
    ], "Deadtime Count Register 0">,
    Register<"SM2DTCNT1", 0xf2, 16, [
      Field<"DTCNT1", 0, 16, ReadWrite, "DTCNT1">,
    ], "Deadtime Count Register 1">,
    Register<"SM2CAPTCTRLA", 0xf4, 16, [
      Field<"ARMA", 0, 1, ReadWrite, "Arm A", [
        Enum<"ARMA_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMA_1", 1, "Input capture operation as specified by CAPTCTRLA[EDGAx] is enabled.">,
      ]>,
      Field<"ONESHOTA", 1, 1, ReadWrite, "One Shot Mode A", [
        Enum<"ONESHOTA_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTA_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLA[ARMA] is cleared. No further captures will be performed until CAPTCTRLA[ARMA] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLA[ARMA] is then cleared.">,
      ]>,
      Field<"EDGA0", 2, 2, ReadWrite, "Edge A 0", [
        Enum<"EDGA0_0", 0, "Disabled">,
        Enum<"EDGA0_1", 1, "Capture falling edges">,
        Enum<"EDGA0_2", 2, "Capture rising edges">,
        Enum<"EDGA0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGA1", 4, 2, ReadWrite, "Edge A 1", [
        Enum<"EDGA1_0", 0, "Disabled">,
        Enum<"EDGA1_1", 1, "Capture falling edges">,
        Enum<"EDGA1_2", 2, "Capture rising edges">,
        Enum<"EDGA1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELA", 6, 1, ReadWrite, "Input Select A", [
        Enum<"INP_SELA_0", 0, "Raw PWM_A input signal selected as source.">,
        Enum<"INP_SELA_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLA[EDGA0] and CAPTCTRLA[EDGA1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRA[EDGA0] and/or CAPTCTRLA[EDGA1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTA_EN", 7, 1, ReadWrite, "Edge Counter A Enable", [
        Enum<"EDGCNTA_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTA_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFAWM", 8, 2, ReadWrite, "Capture A FIFOs Water Mark">,
      Field<"CA0CNT", 10, 3, Read, "Capture A0 FIFO Word Count">,
      Field<"CA1CNT", 13, 3, Read, "Capture A1 FIFO Word Count">,
    ], "Capture Control A Register">,
    Register<"SM2CAPTCOMPA", 0xf6, 16, [
      Field<"EDGCMPA", 0, 8, ReadWrite, "Edge Compare A">,
      Field<"EDGCNTA", 8, 8, Read, "Edge Counter A">,
    ], "Capture Compare A Register">,
    Register<"SM2CAPTCTRLB", 0xf8, 16, [
      Field<"ARMB", 0, 1, ReadWrite, "Arm B", [
        Enum<"ARMB_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMB_1", 1, "Input capture operation as specified by CAPTCTRLB[EDGBx] is enabled.">,
      ]>,
      Field<"ONESHOTB", 1, 1, ReadWrite, "One Shot Mode B", [
        Enum<"ONESHOTB_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTB_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLB[ARMB] is cleared. No further captures will be performed until CAPTCTRLB[ARMB] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLB[ARMB] is then cleared.">,
      ]>,
      Field<"EDGB0", 2, 2, ReadWrite, "Edge B 0", [
        Enum<"EDGB0_0", 0, "Disabled">,
        Enum<"EDGB0_1", 1, "Capture falling edges">,
        Enum<"EDGB0_2", 2, "Capture rising edges">,
        Enum<"EDGB0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGB1", 4, 2, ReadWrite, "Edge B 1", [
        Enum<"EDGB1_0", 0, "Disabled">,
        Enum<"EDGB1_1", 1, "Capture falling edges">,
        Enum<"EDGB1_2", 2, "Capture rising edges">,
        Enum<"EDGB1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELB", 6, 1, ReadWrite, "Input Select B", [
        Enum<"INP_SELB_0", 0, "Raw PWM_B input signal selected as source.">,
        Enum<"INP_SELB_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLB[EDGB0] and CAPTCTRLB[EDGB1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRB[EDGB0] and/or CAPTCTRLB[EDGB1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTB_EN", 7, 1, ReadWrite, "Edge Counter B Enable", [
        Enum<"EDGCNTB_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTB_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFBWM", 8, 2, ReadWrite, "Capture B FIFOs Water Mark">,
      Field<"CB0CNT", 10, 3, Read, "Capture B0 FIFO Word Count">,
      Field<"CB1CNT", 13, 3, Read, "Capture B1 FIFO Word Count">,
    ], "Capture Control B Register">,
    Register<"SM2CAPTCOMPB", 0xfa, 16, [
      Field<"EDGCMPB", 0, 8, ReadWrite, "Edge Compare B">,
      Field<"EDGCNTB", 8, 8, Read, "Edge Counter B">,
    ], "Capture Compare B Register">,
    Register<"SM2CAPTCTRLX", 0xfc, 16, [
      Field<"ARMX", 0, 1, ReadWrite, "Arm X", [
        Enum<"ARMX_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMX_1", 1, "Input capture operation as specified by CAPTCTRLX[EDGXx] is enabled.">,
      ]>,
      Field<"ONESHOTX", 1, 1, ReadWrite, "One Shot Mode Aux", [
        Enum<"ONESHOTX_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTX_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and the ARMX bit is cleared. No further captures will be performed until the ARMX bit is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and the ARMX bit is then cleared.">,
      ]>,
      Field<"EDGX0", 2, 2, ReadWrite, "Edge X 0", [
        Enum<"EDGX0_0", 0, "Disabled">,
        Enum<"EDGX0_1", 1, "Capture falling edges">,
        Enum<"EDGX0_2", 2, "Capture rising edges">,
        Enum<"EDGX0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGX1", 4, 2, ReadWrite, "Edge X 1", [
        Enum<"EDGX1_0", 0, "Disabled">,
        Enum<"EDGX1_1", 1, "Capture falling edges">,
        Enum<"EDGX1_2", 2, "Capture rising edges">,
        Enum<"EDGX1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELX", 6, 1, ReadWrite, "Input Select X", [
        Enum<"INP_SELX_0", 0, "Raw PWM_X input signal selected as source.">,
        Enum<"INP_SELX_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLX[EDGX0] and CAPTCTRLX[EDGX1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRX[EDGX0] and/or CAPTCTRLX[EDGX1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTX_EN", 7, 1, ReadWrite, "Edge Counter X Enable", [
        Enum<"EDGCNTX_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTX_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFXWM", 8, 2, ReadWrite, "Capture X FIFOs Water Mark">,
      Field<"CX0CNT", 10, 3, Read, "Capture X0 FIFO Word Count">,
      Field<"CX1CNT", 13, 3, Read, "Capture X1 FIFO Word Count">,
    ], "Capture Control X Register">,
    Register<"SM2CAPTCOMPX", 0xfe, 16, [
      Field<"EDGCMPX", 0, 8, ReadWrite, "Edge Compare X">,
      Field<"EDGCNTX", 8, 8, Read, "Edge Counter X">,
    ], "Capture Compare X Register">,
    Register<"SM2CVAL0", 0x100, 16, [
      Field<"CAPTVAL0", 0, 16, Read, "CAPTVAL0">,
    ], "Capture Value 0 Register">,
    Register<"SM2CVAL0CYC", 0x102, 16, [
      Field<"CVAL0CYC", 0, 4, Read, "CVAL0CYC">,
    ], "Capture Value 0 Cycle Register">,
    Register<"SM2CVAL1", 0x104, 16, [
      Field<"CAPTVAL1", 0, 16, Read, "CAPTVAL1">,
    ], "Capture Value 1 Register">,
    Register<"SM2CVAL1CYC", 0x106, 16, [
      Field<"CVAL1CYC", 0, 4, Read, "CVAL1CYC">,
    ], "Capture Value 1 Cycle Register">,
    Register<"SM2CVAL2", 0x108, 16, [
      Field<"CAPTVAL2", 0, 16, Read, "CAPTVAL2">,
    ], "Capture Value 2 Register">,
    Register<"SM2CVAL2CYC", 0x10a, 16, [
      Field<"CVAL2CYC", 0, 4, Read, "CVAL2CYC">,
    ], "Capture Value 2 Cycle Register">,
    Register<"SM2CVAL3", 0x10c, 16, [
      Field<"CAPTVAL3", 0, 16, Read, "CAPTVAL3">,
    ], "Capture Value 3 Register">,
    Register<"SM2CVAL3CYC", 0x10e, 16, [
      Field<"CVAL3CYC", 0, 4, Read, "CVAL3CYC">,
    ], "Capture Value 3 Cycle Register">,
    Register<"SM2CVAL4", 0x110, 16, [
      Field<"CAPTVAL4", 0, 16, Read, "CAPTVAL4">,
    ], "Capture Value 4 Register">,
    Register<"SM2CVAL4CYC", 0x112, 16, [
      Field<"CVAL4CYC", 0, 4, Read, "CVAL4CYC">,
    ], "Capture Value 4 Cycle Register">,
    Register<"SM2CVAL5", 0x114, 16, [
      Field<"CAPTVAL5", 0, 16, Read, "CAPTVAL5">,
    ], "Capture Value 5 Register">,
    Register<"SM2CVAL5CYC", 0x116, 16, [
      Field<"CVAL5CYC", 0, 4, Read, "CVAL5CYC">,
    ], "Capture Value 5 Cycle Register">,
    Register<"SM3CNT", 0x120, 16, [
      Field<"CNT", 0, 16, Read, "Counter Register Bits">,
    ], "Counter Register">,
    Register<"SM3INIT", 0x122, 16, [
      Field<"INIT", 0, 16, ReadWrite, "Initial Count Register Bits">,
    ], "Initial Count Register">,
    Register<"SM3CTRL2", 0x124, 16, [
      Field<"CLK_SEL", 0, 2, ReadWrite, "Clock Source Select", [
        Enum<"CLK_SEL_0", 0, "The IPBus clock is used as the clock for the local prescaler and counter.">,
        Enum<"CLK_SEL_1", 1, "EXT_CLK is used as the clock for the local prescaler and counter.">,
        Enum<"CLK_SEL_2", 2, "Submodule 0's clock (AUX_CLK) is used as the source clock for the local prescaler and counter. This setting should not be used in submodule 0 as it will force the clock to logic 0.">,
      ]>,
      Field<"RELOAD_SEL", 2, 1, ReadWrite, "Reload Source Select", [
        Enum<"RELOAD_SEL_0", 0, "The local RELOAD signal is used to reload registers.">,
        Enum<"RELOAD_SEL_1", 1, "The master RELOAD signal (from submodule 0) is used to reload registers. This setting should not be used in submodule 0 as it will force the RELOAD signal to logic 0.">,
      ]>,
      Field<"FORCE_SEL", 3, 3, ReadWrite, "This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.", [
        Enum<"FORCE_SEL_0", 0, "The local force signal, CTRL2[FORCE], from this submodule is used to force updates.">,
        Enum<"FORCE_SEL_1", 1, "The master force signal from submodule 0 is used to force updates. This setting should not be used in submodule 0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_2", 2, "The local reload signal from this submodule is used to force updates without regard to the state of LDOK.">,
        Enum<"FORCE_SEL_3", 3, "The master reload signal from submodule0 is used to force updates if LDOK is set. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_4", 4, "The local sync signal from this submodule is used to force updates.">,
        Enum<"FORCE_SEL_5", 5, "The master sync signal from submodule0 is used to force updates. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.">,
        Enum<"FORCE_SEL_6", 6, "The external force signal, EXT_FORCE, from outside the PWM module causes updates.">,
        Enum<"FORCE_SEL_7", 7, "The external sync signal, EXT_SYNC, from outside the PWM module causes updates.">,
      ]>,
      Field<"FORCE", 6, 1, ReadWrite, "Force Initialization">,
      Field<"FRCEN", 7, 1, ReadWrite, "FRCEN", [
        Enum<"FRCEN_0", 0, "Initialization from a FORCE_OUT is disabled.">,
        Enum<"FRCEN_1", 1, "Initialization from a FORCE_OUT is enabled.">,
      ]>,
      Field<"INIT_SEL", 8, 2, ReadWrite, "Initialization Control Select", [
        Enum<"INIT_SEL_0", 0, "Local sync (PWM_X) causes initialization.">,
        Enum<"INIT_SEL_1", 1, "Master reload from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0. The submodule counter will only reinitialize when a master reload occurs.">,
        Enum<"INIT_SEL_2", 2, "Master sync from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0.">,
        Enum<"INIT_SEL_3", 3, "EXT_SYNC causes initialization.">,
      ]>,
      Field<"PWMX_INIT", 10, 1, ReadWrite, "PWM_X Initial Value">,
      Field<"PWM45_INIT", 11, 1, ReadWrite, "PWM45 Initial Value">,
      Field<"PWM23_INIT", 12, 1, ReadWrite, "PWM23 Initial Value">,
      Field<"INDEP", 13, 1, ReadWrite, "Independent or Complementary Pair Operation", [
        Enum<"INDEP_0", 0, "PWM_A and PWM_B form a complementary PWM pair.">,
        Enum<"INDEP_1", 1, "PWM_A and PWM_B outputs are independent PWMs.">,
      ]>,
      Field<"WAITEN", 14, 1, ReadWrite, "WAIT Enable">,
      Field<"DBGEN", 15, 1, ReadWrite, "Debug Enable">,
    ], "Control 2 Register">,
    Register<"SM3CTRL", 0x126, 16, [
      Field<"DBLEN", 0, 1, ReadWrite, "Double Switching Enable", [
        Enum<"DBLEN_0", 0, "Double switching disabled.">,
        Enum<"DBLEN_1", 1, "Double switching enabled.">,
      ]>,
      Field<"DBLX", 1, 1, ReadWrite, "PWMX Double Switching Enable", [
        Enum<"DBLX_0", 0, "PWMX double pulse disabled.">,
        Enum<"DBLX_1", 1, "PWMX double pulse enabled.">,
      ]>,
      Field<"LDMOD", 2, 1, ReadWrite, "Load Mode Select", [
        Enum<"LDMOD_0", 0, "Buffered registers of this submodule are loaded and take effect at the next PWM reload if MCTRL[LDOK] is set.">,
        Enum<"LDMOD_1", 1, "Buffered registers of this submodule are loaded and take effect immediately upon MCTRL[LDOK] being set. In this case it is not necessary to set CTRL[FULL] or CTRL[HALF].">,
      ]>,
      Field<"SPLIT", 3, 1, ReadWrite, "Split the DBLPWM signal to PWMA and PWMB", [
        Enum<"SPLIT_0", 0, "DBLPWM is not split. PWMA and PWMB each have double pulses.">,
        Enum<"SPLIT_1", 1, "DBLPWM is split to PWMA and PWMB.">,
      ]>,
      Field<"PRSC", 4, 3, ReadWrite, "Prescaler", [
        Enum<"PRSC_0", 0, "PWM clock frequency = fclk">,
        Enum<"PRSC_1", 1, "PWM clock frequency = fclk/2">,
        Enum<"PRSC_2", 2, "PWM clock frequency = fclk/4">,
        Enum<"PRSC_3", 3, "PWM clock frequency = fclk/8">,
        Enum<"PRSC_4", 4, "PWM clock frequency = fclk/16">,
        Enum<"PRSC_5", 5, "PWM clock frequency = fclk/32">,
        Enum<"PRSC_6", 6, "PWM clock frequency = fclk/64">,
        Enum<"PRSC_7", 7, "PWM clock frequency = fclk/128">,
      ]>,
      Field<"COMPMODE", 7, 1, ReadWrite, "Compare Mode", [
        Enum<"COMPMODE_0", 0, "The VAL* registers and the PWM counter are compared using an \"equal to\" method. This means that PWM edges are only produced when the counter is equal to one of the VAL* register values. This implies that a PWMA output that is high at the end of a period will maintain this state until a match with VAL3 clears the output in the following period.">,
        Enum<"COMPMODE_1", 1, "The VAL* registers and the PWM counter are compared using an \"equal to or greater than\" method. This means that PWM edges are produced when the counter is equal to or greater than one of the VAL* register values. This implies that a PWMA output that is high at the end of a period could go low at the start of the next period if the starting counter value is greater than (but not necessarily equal to) the new VAL3 value.">,
      ]>,
      Field<"DT", 8, 2, Read, "Deadtime">,
      Field<"FULL", 10, 1, ReadWrite, "Full Cycle Reload", [
        Enum<"FULL_0", 0, "Full-cycle reloads disabled.">,
        Enum<"FULL_1", 1, "Full-cycle reloads enabled.">,
      ]>,
      Field<"HALF", 11, 1, ReadWrite, "Half Cycle Reload", [
        Enum<"HALF_0", 0, "Half-cycle reloads disabled.">,
        Enum<"HALF_1", 1, "Half-cycle reloads enabled.">,
      ]>,
      Field<"LDFQ", 12, 4, ReadWrite, "Load Frequency", [
        Enum<"LDFQ_0", 0, "Every PWM opportunity">,
        Enum<"LDFQ_1", 1, "Every 2 PWM opportunities">,
        Enum<"LDFQ_2", 2, "Every 3 PWM opportunities">,
        Enum<"LDFQ_3", 3, "Every 4 PWM opportunities">,
        Enum<"LDFQ_4", 4, "Every 5 PWM opportunities">,
        Enum<"LDFQ_5", 5, "Every 6 PWM opportunities">,
        Enum<"LDFQ_6", 6, "Every 7 PWM opportunities">,
        Enum<"LDFQ_7", 7, "Every 8 PWM opportunities">,
        Enum<"LDFQ_8", 8, "Every 9 PWM opportunities">,
        Enum<"LDFQ_9", 9, "Every 10 PWM opportunities">,
        Enum<"LDFQ_10", 10, "Every 11 PWM opportunities">,
        Enum<"LDFQ_11", 11, "Every 12 PWM opportunities">,
        Enum<"LDFQ_12", 12, "Every 13 PWM opportunities">,
        Enum<"LDFQ_13", 13, "Every 14 PWM opportunities">,
        Enum<"LDFQ_14", 14, "Every 15 PWM opportunities">,
        Enum<"LDFQ_15", 15, "Every 16 PWM opportunities">,
      ]>,
    ], "Control Register">,
    Register<"SM3VAL0", 0x12a, 16, [
      Field<"VAL0", 0, 16, ReadWrite, "Value Register 0">,
    ], "Value Register 0">,
    Register<"SM3FRACVAL1", 0x12c, 16, [
      Field<"FRACVAL1", 11, 5, ReadWrite, "Fractional Value 1 Register">,
    ], "Fractional Value Register 1">,
    Register<"SM3VAL1", 0x12e, 16, [
      Field<"VAL1", 0, 16, ReadWrite, "Value Register 1">,
    ], "Value Register 1">,
    Register<"SM3FRACVAL2", 0x130, 16, [
      Field<"FRACVAL2", 11, 5, ReadWrite, "Fractional Value 2">,
    ], "Fractional Value Register 2">,
    Register<"SM3VAL2", 0x132, 16, [
      Field<"VAL2", 0, 16, ReadWrite, "Value Register 2">,
    ], "Value Register 2">,
    Register<"SM3FRACVAL3", 0x134, 16, [
      Field<"FRACVAL3", 11, 5, ReadWrite, "Fractional Value 3">,
    ], "Fractional Value Register 3">,
    Register<"SM3VAL3", 0x136, 16, [
      Field<"VAL3", 0, 16, ReadWrite, "Value Register 3">,
    ], "Value Register 3">,
    Register<"SM3FRACVAL4", 0x138, 16, [
      Field<"FRACVAL4", 11, 5, ReadWrite, "Fractional Value 4">,
    ], "Fractional Value Register 4">,
    Register<"SM3VAL4", 0x13a, 16, [
      Field<"VAL4", 0, 16, ReadWrite, "Value Register 4">,
    ], "Value Register 4">,
    Register<"SM3FRACVAL5", 0x13c, 16, [
      Field<"FRACVAL5", 11, 5, ReadWrite, "Fractional Value 5">,
    ], "Fractional Value Register 5">,
    Register<"SM3VAL5", 0x13e, 16, [
      Field<"VAL5", 0, 16, ReadWrite, "Value Register 5">,
    ], "Value Register 5">,
    Register<"SM3FRCTRL", 0x140, 16, [
      Field<"FRAC1_EN", 1, 1, ReadWrite, "Fractional Cycle PWM Period Enable", [
        Enum<"FRAC1_EN_0", 0, "Disable fractional cycle length for the PWM period.">,
        Enum<"FRAC1_EN_1", 1, "Enable fractional cycle length for the PWM period.">,
      ]>,
      Field<"FRAC23_EN", 2, 1, ReadWrite, "Fractional Cycle Placement Enable for PWM_A", [
        Enum<"FRAC23_EN_0", 0, "Disable fractional cycle placement for PWM_A.">,
        Enum<"FRAC23_EN_1", 1, "Enable fractional cycle placement for PWM_A.">,
      ]>,
      Field<"FRAC45_EN", 4, 1, ReadWrite, "Fractional Cycle Placement Enable for PWM_B", [
        Enum<"FRAC45_EN_0", 0, "Disable fractional cycle placement for PWM_B.">,
        Enum<"FRAC45_EN_1", 1, "Enable fractional cycle placement for PWM_B.">,
      ]>,
      Field<"FRAC_PU", 8, 1, ReadWrite, "Fractional Delay Circuit Power Up", [
        Enum<"FRAC_PU_0", 0, "Turn off fractional delay logic.">,
        Enum<"FRAC_PU_1", 1, "Power up fractional delay logic.">,
      ]>,
      Field<"TEST", 15, 1, Read, "Test Status Bit">,
    ], "Fractional Control Register">,
    Register<"SM3OCTRL", 0x142, 16, [
      Field<"PWMXFS", 0, 2, ReadWrite, "PWM_X Fault State", [
        Enum<"PWMXFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMXFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMXFS_2", 2, "Output is tristated.">,
        Enum<"PWMXFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"PWMBFS", 2, 2, ReadWrite, "PWM_B Fault State", [
        Enum<"PWMBFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMBFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMBFS_2", 2, "Output is tristated.">,
        Enum<"PWMBFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"PWMAFS", 4, 2, ReadWrite, "PWM_A Fault State", [
        Enum<"PWMAFS_0", 0, "Output is forced to logic 0 state prior to consideration of output polarity control.">,
        Enum<"PWMAFS_1", 1, "Output is forced to logic 1 state prior to consideration of output polarity control.">,
        Enum<"PWMAFS_2", 2, "Output is tristated.">,
        Enum<"PWMAFS_3", 3, "Output is tristated.">,
      ]>,
      Field<"POLX", 8, 1, ReadWrite, "PWM_X Output Polarity", [
        Enum<"POLX_0", 0, "PWM_X output not inverted. A high level on the PWM_X pin represents the \"on\" or \"active\" state.">,
        Enum<"POLX_1", 1, "PWM_X output inverted. A low level on the PWM_X pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"POLB", 9, 1, ReadWrite, "PWM_B Output Polarity", [
        Enum<"POLB_0", 0, "PWM_B output not inverted. A high level on the PWM_B pin represents the \"on\" or \"active\" state.">,
        Enum<"POLB_1", 1, "PWM_B output inverted. A low level on the PWM_B pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"POLA", 10, 1, ReadWrite, "PWM_A Output Polarity", [
        Enum<"POLA_0", 0, "PWM_A output not inverted. A high level on the PWM_A pin represents the \"on\" or \"active\" state.">,
        Enum<"POLA_1", 1, "PWM_A output inverted. A low level on the PWM_A pin represents the \"on\" or \"active\" state.">,
      ]>,
      Field<"PWMX_IN", 13, 1, Read, "PWM_X Input">,
      Field<"PWMB_IN", 14, 1, Read, "PWM_B Input">,
      Field<"PWMA_IN", 15, 1, Read, "PWM_A Input">,
    ], "Output Control Register">,
    Register<"SM3STS", 0x144, 16, [
      Field<"CMPF", 0, 6, ReadWriteOneToClear, "Compare Flags", [
        Enum<"CMPF_0", 0, "No compare event has occurred for a particular VALx value.">,
        Enum<"CMPF_1", 1, "A compare event has occurred for a particular VALx value.">,
      ]>,
      Field<"CFX0", 6, 1, ReadWriteOneToClear, "Capture Flag X0">,
      Field<"CFX1", 7, 1, ReadWriteOneToClear, "Capture Flag X1">,
      Field<"CFB0", 8, 1, ReadWriteOneToClear, "Capture Flag B0">,
      Field<"CFB1", 9, 1, ReadWriteOneToClear, "Capture Flag B1">,
      Field<"CFA0", 10, 1, ReadWriteOneToClear, "Capture Flag A0">,
      Field<"CFA1", 11, 1, ReadWriteOneToClear, "Capture Flag A1">,
      Field<"RF", 12, 1, ReadWriteOneToClear, "Reload Flag", [
        Enum<"RF_0", 0, "No new reload cycle since last STS[RF] clearing">,
        Enum<"RF_1", 1, "New reload cycle since last STS[RF] clearing">,
      ]>,
      Field<"REF", 13, 1, ReadWriteOneToClear, "Reload Error Flag", [
        Enum<"REF_0", 0, "No reload error occurred.">,
        Enum<"REF_1", 1, "Reload signal occurred with non-coherent data and MCTRL[LDOK] = 0.">,
      ]>,
      Field<"RUF", 14, 1, Read, "Registers Updated Flag", [
        Enum<"RUF_0", 0, "No register update has occurred since last reload.">,
        Enum<"RUF_1", 1, "At least one of the double buffered registers has been updated since the last reload.">,
      ]>,
    ], "Status Register">,
    Register<"SM3INTEN", 0x146, 16, [
      Field<"CMPIE", 0, 6, ReadWrite, "Compare Interrupt Enables", [
        Enum<"CMPIE_0", 0, "The corresponding STS[CMPF] bit will not cause an interrupt request.">,
        Enum<"CMPIE_1", 1, "The corresponding STS[CMPF] bit will cause an interrupt request.">,
      ]>,
      Field<"CX0IE", 6, 1, ReadWrite, "Capture X 0 Interrupt Enable", [
        Enum<"CX0IE_0", 0, "Interrupt request disabled for STS[CFX0].">,
        Enum<"CX0IE_1", 1, "Interrupt request enabled for STS[CFX0].">,
      ]>,
      Field<"CX1IE", 7, 1, ReadWrite, "Capture X 1 Interrupt Enable", [
        Enum<"CX1IE_0", 0, "Interrupt request disabled for STS[CFX1].">,
        Enum<"CX1IE_1", 1, "Interrupt request enabled for STS[CFX1].">,
      ]>,
      Field<"CB0IE", 8, 1, ReadWrite, "Capture B 0 Interrupt Enable", [
        Enum<"CB0IE_0", 0, "Interrupt request disabled for STS[CFB0].">,
        Enum<"CB0IE_1", 1, "Interrupt request enabled for STS[CFB0].">,
      ]>,
      Field<"CB1IE", 9, 1, ReadWrite, "Capture B 1 Interrupt Enable", [
        Enum<"CB1IE_0", 0, "Interrupt request disabled for STS[CFB1].">,
        Enum<"CB1IE_1", 1, "Interrupt request enabled for STS[CFB1].">,
      ]>,
      Field<"CA0IE", 10, 1, ReadWrite, "Capture A 0 Interrupt Enable", [
        Enum<"CA0IE_0", 0, "Interrupt request disabled for STS[CFA0].">,
        Enum<"CA0IE_1", 1, "Interrupt request enabled for STS[CFA0].">,
      ]>,
      Field<"CA1IE", 11, 1, ReadWrite, "Capture A 1 Interrupt Enable", [
        Enum<"CA1IE_0", 0, "Interrupt request disabled for STS[CFA1].">,
        Enum<"CA1IE_1", 1, "Interrupt request enabled for STS[CFA1].">,
      ]>,
      Field<"RIE", 12, 1, ReadWrite, "Reload Interrupt Enable", [
        Enum<"RIE_0", 0, "STS[RF] CPU interrupt requests disabled">,
        Enum<"RIE_1", 1, "STS[RF] CPU interrupt requests enabled">,
      ]>,
      Field<"REIE", 13, 1, ReadWrite, "Reload Error Interrupt Enable", [
        Enum<"REIE_0", 0, "STS[REF] CPU interrupt requests disabled">,
        Enum<"REIE_1", 1, "STS[REF] CPU interrupt requests enabled">,
      ]>,
    ], "Interrupt Enable Register">,
    Register<"SM3DMAEN", 0x148, 16, [
      Field<"CX0DE", 0, 1, ReadWrite, "Capture X0 FIFO DMA Enable">,
      Field<"CX1DE", 1, 1, ReadWrite, "Capture X1 FIFO DMA Enable">,
      Field<"CB0DE", 2, 1, ReadWrite, "Capture B0 FIFO DMA Enable">,
      Field<"CB1DE", 3, 1, ReadWrite, "Capture B1 FIFO DMA Enable">,
      Field<"CA0DE", 4, 1, ReadWrite, "Capture A0 FIFO DMA Enable">,
      Field<"CA1DE", 5, 1, ReadWrite, "Capture A1 FIFO DMA Enable">,
      Field<"CAPTDE", 6, 2, ReadWrite, "Capture DMA Enable Source Select", [
        Enum<"CAPTDE_0", 0, "Read DMA requests disabled.">,
        Enum<"CAPTDE_1", 1, "Exceeding a FIFO watermark sets the DMA read request. This requires at least one of DMAEN[CA1DE], DMAEN[CA0DE], DMAEN[CB1DE], DMAEN[CB0DE], DMAEN[CX1DE], or DMAEN[CX0DE] to also be set in order to determine to which watermark(s) the DMA request is sensitive.">,
        Enum<"CAPTDE_2", 2, "A local sync (VAL1 matches counter) sets the read DMA request.">,
        Enum<"CAPTDE_3", 3, "A local reload (STS[RF] being set) sets the read DMA request.">,
      ]>,
      Field<"FAND", 8, 1, ReadWrite, "FIFO Watermark AND Control", [
        Enum<"FAND_0", 0, "Selected FIFO watermarks are OR'ed together.">,
        Enum<"FAND_1", 1, "Selected FIFO watermarks are AND'ed together.">,
      ]>,
      Field<"VALDE", 9, 1, ReadWrite, "Value Registers DMA Enable", [
        Enum<"VALDE_0", 0, "DMA write requests disabled">,
        Enum<"VALDE_1", 1, "DMA write requests for the VALx and FRACVALx registers enabled">,
      ]>,
    ], "DMA Enable Register">,
    Register<"SM3TCTRL", 0x14a, 16, [
      Field<"OUT_TRIG_EN", 0, 6, ReadWrite, "Output Trigger Enables", [
        Enum<"OUT_TRIG_EN_0", 0, "PWM_OUT_TRIGx will not set when the counter value matches the VALx value.">,
        Enum<"OUT_TRIG_EN_1", 1, "PWM_OUT_TRIGx will set when the counter value matches the VALx value.">,
      ]>,
      Field<"TRGFRQ", 12, 1, ReadWrite, "Trigger frequency", [
        Enum<"TRGFRQ_0", 0, "Trigger outputs are generated during every PWM period even if the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.">,
        Enum<"TRGFRQ_1", 1, "Trigger outputs are generated only during the final PWM period prior to a reload opportunity when the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.">,
      ]>,
      Field<"PWBOT1", 14, 1, ReadWrite, "Output Trigger 1 Source Select", [
        Enum<"PWBOT1_0", 0, "Route the PWM_OUT_TRIG1 signal to PWM_OUT_TRIG1 port.">,
        Enum<"PWBOT1_1", 1, "Route the PWMB output to the PWM_OUT_TRIG1 port.">,
      ]>,
      Field<"PWAOT0", 15, 1, ReadWrite, "Output Trigger 0 Source Select", [
        Enum<"PWAOT0_0", 0, "Route the PWM_OUT_TRIG0 signal to PWM_OUT_TRIG0 port.">,
        Enum<"PWAOT0_1", 1, "Route the PWMA output to the PWM_OUT_TRIG0 port.">,
      ]>,
    ], "Output Trigger Control Register">,
    Register<"SM3DISMAP0", 0x14c, 16, [
      Field<"DIS0A", 0, 4, ReadWrite, "PWM_A Fault Disable Mask 0">,
      Field<"DIS0B", 4, 4, ReadWrite, "PWM_B Fault Disable Mask 0">,
      Field<"DIS0X", 8, 4, ReadWrite, "PWM_X Fault Disable Mask 0">,
    ], "Fault Disable Mapping Register 0">,
    Register<"SM3DISMAP1", 0x14e, 16, [
      Field<"DIS1A", 0, 4, ReadWrite, "PWM_A Fault Disable Mask 1">,
      Field<"DIS1B", 4, 4, ReadWrite, "PWM_B Fault Disable Mask 1">,
      Field<"DIS1X", 8, 4, ReadWrite, "PWM_X Fault Disable Mask 1">,
    ], "Fault Disable Mapping Register 1">,
    Register<"SM3DTCNT0", 0x150, 16, [
      Field<"DTCNT0", 0, 16, ReadWrite, "DTCNT0">,
    ], "Deadtime Count Register 0">,
    Register<"SM3DTCNT1", 0x152, 16, [
      Field<"DTCNT1", 0, 16, ReadWrite, "DTCNT1">,
    ], "Deadtime Count Register 1">,
    Register<"SM3CAPTCTRLA", 0x154, 16, [
      Field<"ARMA", 0, 1, ReadWrite, "Arm A", [
        Enum<"ARMA_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMA_1", 1, "Input capture operation as specified by CAPTCTRLA[EDGAx] is enabled.">,
      ]>,
      Field<"ONESHOTA", 1, 1, ReadWrite, "One Shot Mode A", [
        Enum<"ONESHOTA_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTA_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLA[ARMA] is cleared. No further captures will be performed until CAPTCTRLA[ARMA] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLA[ARMA] is then cleared.">,
      ]>,
      Field<"EDGA0", 2, 2, ReadWrite, "Edge A 0", [
        Enum<"EDGA0_0", 0, "Disabled">,
        Enum<"EDGA0_1", 1, "Capture falling edges">,
        Enum<"EDGA0_2", 2, "Capture rising edges">,
        Enum<"EDGA0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGA1", 4, 2, ReadWrite, "Edge A 1", [
        Enum<"EDGA1_0", 0, "Disabled">,
        Enum<"EDGA1_1", 1, "Capture falling edges">,
        Enum<"EDGA1_2", 2, "Capture rising edges">,
        Enum<"EDGA1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELA", 6, 1, ReadWrite, "Input Select A", [
        Enum<"INP_SELA_0", 0, "Raw PWM_A input signal selected as source.">,
        Enum<"INP_SELA_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLA[EDGA0] and CAPTCTRLA[EDGA1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRA[EDGA0] and/or CAPTCTRLA[EDGA1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTA_EN", 7, 1, ReadWrite, "Edge Counter A Enable", [
        Enum<"EDGCNTA_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTA_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFAWM", 8, 2, ReadWrite, "Capture A FIFOs Water Mark">,
      Field<"CA0CNT", 10, 3, Read, "Capture A0 FIFO Word Count">,
      Field<"CA1CNT", 13, 3, Read, "Capture A1 FIFO Word Count">,
    ], "Capture Control A Register">,
    Register<"SM3CAPTCOMPA", 0x156, 16, [
      Field<"EDGCMPA", 0, 8, ReadWrite, "Edge Compare A">,
      Field<"EDGCNTA", 8, 8, Read, "Edge Counter A">,
    ], "Capture Compare A Register">,
    Register<"SM3CAPTCTRLB", 0x158, 16, [
      Field<"ARMB", 0, 1, ReadWrite, "Arm B", [
        Enum<"ARMB_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMB_1", 1, "Input capture operation as specified by CAPTCTRLB[EDGBx] is enabled.">,
      ]>,
      Field<"ONESHOTB", 1, 1, ReadWrite, "One Shot Mode B", [
        Enum<"ONESHOTB_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTB_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLB[ARMB] is cleared. No further captures will be performed until CAPTCTRLB[ARMB] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLB[ARMB] is then cleared.">,
      ]>,
      Field<"EDGB0", 2, 2, ReadWrite, "Edge B 0", [
        Enum<"EDGB0_0", 0, "Disabled">,
        Enum<"EDGB0_1", 1, "Capture falling edges">,
        Enum<"EDGB0_2", 2, "Capture rising edges">,
        Enum<"EDGB0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGB1", 4, 2, ReadWrite, "Edge B 1", [
        Enum<"EDGB1_0", 0, "Disabled">,
        Enum<"EDGB1_1", 1, "Capture falling edges">,
        Enum<"EDGB1_2", 2, "Capture rising edges">,
        Enum<"EDGB1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELB", 6, 1, ReadWrite, "Input Select B", [
        Enum<"INP_SELB_0", 0, "Raw PWM_B input signal selected as source.">,
        Enum<"INP_SELB_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLB[EDGB0] and CAPTCTRLB[EDGB1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRB[EDGB0] and/or CAPTCTRLB[EDGB1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTB_EN", 7, 1, ReadWrite, "Edge Counter B Enable", [
        Enum<"EDGCNTB_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTB_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFBWM", 8, 2, ReadWrite, "Capture B FIFOs Water Mark">,
      Field<"CB0CNT", 10, 3, Read, "Capture B0 FIFO Word Count">,
      Field<"CB1CNT", 13, 3, Read, "Capture B1 FIFO Word Count">,
    ], "Capture Control B Register">,
    Register<"SM3CAPTCOMPB", 0x15a, 16, [
      Field<"EDGCMPB", 0, 8, ReadWrite, "Edge Compare B">,
      Field<"EDGCNTB", 8, 8, Read, "Edge Counter B">,
    ], "Capture Compare B Register">,
    Register<"SM3CAPTCTRLX", 0x15c, 16, [
      Field<"ARMX", 0, 1, ReadWrite, "Arm X", [
        Enum<"ARMX_0", 0, "Input capture operation is disabled.">,
        Enum<"ARMX_1", 1, "Input capture operation as specified by CAPTCTRLX[EDGXx] is enabled.">,
      ]>,
      Field<"ONESHOTX", 1, 1, ReadWrite, "One Shot Mode Aux", [
        Enum<"ONESHOTX_0", 0, "Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.">,
        Enum<"ONESHOTX_1", 1, "One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and the ARMX bit is cleared. No further captures will be performed until the ARMX bit is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and the ARMX bit is then cleared.">,
      ]>,
      Field<"EDGX0", 2, 2, ReadWrite, "Edge X 0", [
        Enum<"EDGX0_0", 0, "Disabled">,
        Enum<"EDGX0_1", 1, "Capture falling edges">,
        Enum<"EDGX0_2", 2, "Capture rising edges">,
        Enum<"EDGX0_3", 3, "Capture any edge">,
      ]>,
      Field<"EDGX1", 4, 2, ReadWrite, "Edge X 1", [
        Enum<"EDGX1_0", 0, "Disabled">,
        Enum<"EDGX1_1", 1, "Capture falling edges">,
        Enum<"EDGX1_2", 2, "Capture rising edges">,
        Enum<"EDGX1_3", 3, "Capture any edge">,
      ]>,
      Field<"INP_SELX", 6, 1, ReadWrite, "Input Select X", [
        Enum<"INP_SELX_0", 0, "Raw PWM_X input signal selected as source.">,
        Enum<"INP_SELX_1", 1, "Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLX[EDGX0] and CAPTCTRLX[EDGX1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRX[EDGX0] and/or CAPTCTRLX[EDGX1] fields in order to enable one or both of the capture registers.">,
      ]>,
      Field<"EDGCNTX_EN", 7, 1, ReadWrite, "Edge Counter X Enable", [
        Enum<"EDGCNTX_EN_0", 0, "Edge counter disabled and held in reset">,
        Enum<"EDGCNTX_EN_1", 1, "Edge counter enabled">,
      ]>,
      Field<"CFXWM", 8, 2, ReadWrite, "Capture X FIFOs Water Mark">,
      Field<"CX0CNT", 10, 3, Read, "Capture X0 FIFO Word Count">,
      Field<"CX1CNT", 13, 3, Read, "Capture X1 FIFO Word Count">,
    ], "Capture Control X Register">,
    Register<"SM3CAPTCOMPX", 0x15e, 16, [
      Field<"EDGCMPX", 0, 8, ReadWrite, "Edge Compare X">,
      Field<"EDGCNTX", 8, 8, Read, "Edge Counter X">,
    ], "Capture Compare X Register">,
    Register<"SM3CVAL0", 0x160, 16, [
      Field<"CAPTVAL0", 0, 16, Read, "CAPTVAL0">,
    ], "Capture Value 0 Register">,
    Register<"SM3CVAL0CYC", 0x162, 16, [
      Field<"CVAL0CYC", 0, 4, Read, "CVAL0CYC">,
    ], "Capture Value 0 Cycle Register">,
    Register<"SM3CVAL1", 0x164, 16, [
      Field<"CAPTVAL1", 0, 16, Read, "CAPTVAL1">,
    ], "Capture Value 1 Register">,
    Register<"SM3CVAL1CYC", 0x166, 16, [
      Field<"CVAL1CYC", 0, 4, Read, "CVAL1CYC">,
    ], "Capture Value 1 Cycle Register">,
    Register<"SM3CVAL2", 0x168, 16, [
      Field<"CAPTVAL2", 0, 16, Read, "CAPTVAL2">,
    ], "Capture Value 2 Register">,
    Register<"SM3CVAL2CYC", 0x16a, 16, [
      Field<"CVAL2CYC", 0, 4, Read, "CVAL2CYC">,
    ], "Capture Value 2 Cycle Register">,
    Register<"SM3CVAL3", 0x16c, 16, [
      Field<"CAPTVAL3", 0, 16, Read, "CAPTVAL3">,
    ], "Capture Value 3 Register">,
    Register<"SM3CVAL3CYC", 0x16e, 16, [
      Field<"CVAL3CYC", 0, 4, Read, "CVAL3CYC">,
    ], "Capture Value 3 Cycle Register">,
    Register<"SM3CVAL4", 0x170, 16, [
      Field<"CAPTVAL4", 0, 16, Read, "CAPTVAL4">,
    ], "Capture Value 4 Register">,
    Register<"SM3CVAL4CYC", 0x172, 16, [
      Field<"CVAL4CYC", 0, 4, Read, "CVAL4CYC">,
    ], "Capture Value 4 Cycle Register">,
    Register<"SM3CVAL5", 0x174, 16, [
      Field<"CAPTVAL5", 0, 16, Read, "CAPTVAL5">,
    ], "Capture Value 5 Register">,
    Register<"SM3CVAL5CYC", 0x176, 16, [
      Field<"CVAL5CYC", 0, 4, Read, "CVAL5CYC">,
    ], "Capture Value 5 Cycle Register">,
    Register<"OUTEN", 0x180, 16, [
      Field<"PWMX_EN", 0, 4, ReadWrite, "PWM_X Output Enables", [
        Enum<"PWMX_EN_0", 0, "PWM_X output disabled.">,
        Enum<"PWMX_EN_1", 1, "PWM_X output enabled.">,
      ]>,
      Field<"PWMB_EN", 4, 4, ReadWrite, "PWM_B Output Enables", [
        Enum<"PWMB_EN_0", 0, "PWM_B output disabled.">,
        Enum<"PWMB_EN_1", 1, "PWM_B output enabled.">,
      ]>,
      Field<"PWMA_EN", 8, 4, ReadWrite, "PWM_A Output Enables", [
        Enum<"PWMA_EN_0", 0, "PWM_A output disabled.">,
        Enum<"PWMA_EN_1", 1, "PWM_A output enabled.">,
      ]>,
    ], "Output Enable Register">,
    Register<"MASK", 0x182, 16, [
      Field<"MASKX", 0, 4, ReadWrite, "PWM_X Masks", [
        Enum<"MASKX_0", 0, "PWM_X output normal.">,
        Enum<"MASKX_1", 1, "PWM_X output masked.">,
      ]>,
      Field<"MASKB", 4, 4, ReadWrite, "PWM_B Masks", [
        Enum<"MASKB_0", 0, "PWM_B output normal.">,
        Enum<"MASKB_1", 1, "PWM_B output masked.">,
      ]>,
      Field<"MASKA", 8, 4, ReadWrite, "PWM_A Masks", [
        Enum<"MASKA_0", 0, "PWM_A output normal.">,
        Enum<"MASKA_1", 1, "PWM_A output masked.">,
      ]>,
      Field<"UPDATE_MASK", 12, 4, Write, "Update Mask Bits Immediately", [
        Enum<"UPDATE_MASK_0", 0, "Normal operation. MASK* bits within the corresponding submodule are not updated until a FORCE_OUT event occurs within the submodule.">,
        Enum<"UPDATE_MASK_1", 1, "Immediate operation. MASK* bits within the corresponding submodule are updated on the following clock edge after setting this bit.">,
      ]>,
    ], "Mask Register">,
    Register<"SWCOUT", 0x184, 16, [
      Field<"SM0OUT45", 0, 1, ReadWrite, "Submodule 0 Software Controlled Output 45", [
        Enum<"SM0OUT45_0", 0, "A logic 0 is supplied to the deadtime generator of submodule 0 instead of PWM45.">,
        Enum<"SM0OUT45_1", 1, "A logic 1 is supplied to the deadtime generator of submodule 0 instead of PWM45.">,
      ]>,
      Field<"SM0OUT23", 1, 1, ReadWrite, "Submodule 0 Software Controlled Output 23", [
        Enum<"SM0OUT23_0", 0, "A logic 0 is supplied to the deadtime generator of submodule 0 instead of PWM23.">,
        Enum<"SM0OUT23_1", 1, "A logic 1 is supplied to the deadtime generator of submodule 0 instead of PWM23.">,
      ]>,
      Field<"SM1OUT45", 2, 1, ReadWrite, "Submodule 1 Software Controlled Output 45", [
        Enum<"SM1OUT45_0", 0, "A logic 0 is supplied to the deadtime generator of submodule 1 instead of PWM45.">,
        Enum<"SM1OUT45_1", 1, "A logic 1 is supplied to the deadtime generator of submodule 1 instead of PWM45.">,
      ]>,
      Field<"SM1OUT23", 3, 1, ReadWrite, "Submodule 1 Software Controlled Output 23", [
        Enum<"SM1OUT23_0", 0, "A logic 0 is supplied to the deadtime generator of submodule 1 instead of PWM23.">,
        Enum<"SM1OUT23_1", 1, "A logic 1 is supplied to the deadtime generator of submodule 1 instead of PWM23.">,
      ]>,
      Field<"SM2OUT45", 4, 1, ReadWrite, "Submodule 2 Software Controlled Output 45", [
        Enum<"SM2OUT45_0", 0, "A logic 0 is supplied to the deadtime generator of submodule 2 instead of PWM45.">,
        Enum<"SM2OUT45_1", 1, "A logic 1 is supplied to the deadtime generator of submodule 2 instead of PWM45.">,
      ]>,
      Field<"SM2OUT23", 5, 1, ReadWrite, "Submodule 2 Software Controlled Output 23", [
        Enum<"SM2OUT23_0", 0, "A logic 0 is supplied to the deadtime generator of submodule 2 instead of PWM23.">,
        Enum<"SM2OUT23_1", 1, "A logic 1 is supplied to the deadtime generator of submodule 2 instead of PWM23.">,
      ]>,
      Field<"SM3OUT45", 6, 1, ReadWrite, "Submodule 3 Software Controlled Output 45", [
        Enum<"SM3OUT45_0", 0, "A logic 0 is supplied to the deadtime generator of submodule 3 instead of PWM45.">,
        Enum<"SM3OUT45_1", 1, "A logic 1 is supplied to the deadtime generator of submodule 3 instead of PWM45.">,
      ]>,
      Field<"SM3OUT23", 7, 1, ReadWrite, "Submodule 3 Software Controlled Output 23", [
        Enum<"SM3OUT23_0", 0, "A logic 0 is supplied to the deadtime generator of submodule 3 instead of PWM23.">,
        Enum<"SM3OUT23_1", 1, "A logic 1 is supplied to the deadtime generator of submodule 3 instead of PWM23.">,
      ]>,
    ], "Software Controlled Output Register">,
    Register<"DTSRCSEL", 0x186, 16, [
      Field<"SM0SEL45", 0, 2, ReadWrite, "Submodule 0 PWM45 Control Select", [
        Enum<"SM0SEL45_0", 0, "Generated SM0PWM45 signal is used by the deadtime logic.">,
        Enum<"SM0SEL45_1", 1, "Inverted generated SM0PWM45 signal is used by the deadtime logic.">,
        Enum<"SM0SEL45_2", 2, "SWCOUT[SM0OUT45] is used by the deadtime logic.">,
        Enum<"SM0SEL45_3", 3, "PWM0_EXTB signal is used by the deadtime logic.">,
      ]>,
      Field<"SM0SEL23", 2, 2, ReadWrite, "Submodule 0 PWM23 Control Select", [
        Enum<"SM0SEL23_0", 0, "Generated SM0PWM23 signal is used by the deadtime logic.">,
        Enum<"SM0SEL23_1", 1, "Inverted generated SM0PWM23 signal is used by the deadtime logic.">,
        Enum<"SM0SEL23_2", 2, "SWCOUT[SM0OUT23] is used by the deadtime logic.">,
        Enum<"SM0SEL23_3", 3, "PWM0_EXTA signal is used by the deadtime logic.">,
      ]>,
      Field<"SM1SEL45", 4, 2, ReadWrite, "Submodule 1 PWM45 Control Select", [
        Enum<"SM1SEL45_0", 0, "Generated SM1PWM45 signal is used by the deadtime logic.">,
        Enum<"SM1SEL45_1", 1, "Inverted generated SM1PWM45 signal is used by the deadtime logic.">,
        Enum<"SM1SEL45_2", 2, "SWCOUT[SM1OUT45] is used by the deadtime logic.">,
        Enum<"SM1SEL45_3", 3, "PWM1_EXTB signal is used by the deadtime logic.">,
      ]>,
      Field<"SM1SEL23", 6, 2, ReadWrite, "Submodule 1 PWM23 Control Select", [
        Enum<"SM1SEL23_0", 0, "Generated SM1PWM23 signal is used by the deadtime logic.">,
        Enum<"SM1SEL23_1", 1, "Inverted generated SM1PWM23 signal is used by the deadtime logic.">,
        Enum<"SM1SEL23_2", 2, "SWCOUT[SM1OUT23] is used by the deadtime logic.">,
        Enum<"SM1SEL23_3", 3, "PWM1_EXTA signal is used by the deadtime logic.">,
      ]>,
      Field<"SM2SEL45", 8, 2, ReadWrite, "Submodule 2 PWM45 Control Select", [
        Enum<"SM2SEL45_0", 0, "Generated SM2PWM45 signal is used by the deadtime logic.">,
        Enum<"SM2SEL45_1", 1, "Inverted generated SM2PWM45 signal is used by the deadtime logic.">,
        Enum<"SM2SEL45_2", 2, "SWCOUT[SM2OUT45] is used by the deadtime logic.">,
        Enum<"SM2SEL45_3", 3, "PWM2_EXTB signal is used by the deadtime logic.">,
      ]>,
      Field<"SM2SEL23", 10, 2, ReadWrite, "Submodule 2 PWM23 Control Select", [
        Enum<"SM2SEL23_0", 0, "Generated SM2PWM23 signal is used by the deadtime logic.">,
        Enum<"SM2SEL23_1", 1, "Inverted generated SM2PWM23 signal is used by the deadtime logic.">,
        Enum<"SM2SEL23_2", 2, "SWCOUT[SM2OUT23] is used by the deadtime logic.">,
        Enum<"SM2SEL23_3", 3, "PWM2_EXTA signal is used by the deadtime logic.">,
      ]>,
      Field<"SM3SEL45", 12, 2, ReadWrite, "Submodule 3 PWM45 Control Select", [
        Enum<"SM3SEL45_0", 0, "Generated SM3PWM45 signal is used by the deadtime logic.">,
        Enum<"SM3SEL45_1", 1, "Inverted generated SM3PWM45 signal is used by the deadtime logic.">,
        Enum<"SM3SEL45_2", 2, "SWCOUT[SM3OUT45] is used by the deadtime logic.">,
        Enum<"SM3SEL45_3", 3, "PWM3_EXTB signal is used by the deadtime logic.">,
      ]>,
      Field<"SM3SEL23", 14, 2, ReadWrite, "Submodule 3 PWM23 Control Select", [
        Enum<"SM3SEL23_0", 0, "Generated SM3PWM23 signal is used by the deadtime logic.">,
        Enum<"SM3SEL23_1", 1, "Inverted generated SM3PWM23 signal is used by the deadtime logic.">,
        Enum<"SM3SEL23_2", 2, "SWCOUT[SM3OUT23] is used by the deadtime logic.">,
        Enum<"SM3SEL23_3", 3, "PWM3_EXTA signal is used by the deadtime logic.">,
      ]>,
    ], "PWM Source Select Register">,
    Register<"MCTRL", 0x188, 16, [
      Field<"LDOK", 0, 4, ReadWrite, "Load Okay", [
        Enum<"LDOK_0", 0, "Do not load new values.">,
        Enum<"LDOK_1", 1, "Load prescaler, modulus, and PWM values of the corresponding submodule.">,
      ]>,
      Field<"CLDOK", 4, 4, ReadWrite, "Clear Load Okay">,
      Field<"RUN", 8, 4, ReadWrite, "Run", [
        Enum<"RUN_0", 0, "PWM generator is disabled in the corresponding submodule.">,
        Enum<"RUN_1", 1, "PWM generator is enabled in the corresponding submodule.">,
      ]>,
      Field<"IPOL", 12, 4, ReadWrite, "Current Polarity", [
        Enum<"IPOL_0", 0, "PWM23 is used to generate complementary PWM pair in the corresponding submodule.">,
        Enum<"IPOL_1", 1, "PWM45 is used to generate complementary PWM pair in the corresponding submodule.">,
      ]>,
    ], "Master Control Register">,
    Register<"MCTRL2", 0x18a, 16, [
      Field<"MONPLL", 0, 2, ReadWrite, "Monitor PLL State", [
        Enum<"MONPLL_0", 0, "Not locked. Do not monitor PLL operation. Resetting of the fractional delay block in case of PLL losing lock will be controlled by software.">,
        Enum<"MONPLL_1", 1, "Not locked. Monitor PLL operation to automatically disable the fractional delay block when the PLL encounters problems.">,
        Enum<"MONPLL_2", 2, "Locked. Do not monitor PLL operation. Resetting of the fractional delay block in case of PLL losing lock will be controlled by software. These bits are write protected until the next reset.">,
        Enum<"MONPLL_3", 3, "Locked. Monitor PLL operation to automatically disable the fractional delay block when the PLL encounters problems. These bits are write protected until the next reset.">,
      ]>,
    ], "Master Control 2 Register">,
    Register<"FCTRL0", 0x18c, 16, [
      Field<"FIE", 0, 4, ReadWrite, "Fault Interrupt Enables", [
        Enum<"FIE_0", 0, "FAULTx CPU interrupt requests disabled.">,
        Enum<"FIE_1", 1, "FAULTx CPU interrupt requests enabled.">,
      ]>,
      Field<"FSAFE", 4, 4, ReadWrite, "Fault Safety Mode", [
        Enum<"FSAFE_0", 0, "Normal mode. PWM outputs disabled by this fault are not enabled until FSTS[FFLAGx] is clear at the start of a half cycle or full cycle depending on the state of FSTS[FFULL] without regard to the state of FSTS[FFPINx]. The PWM outputs disabled by this fault input will not be re-enabled until the actual FAULTx input signal de-asserts since the fault input will combinationally disable the PWM outputs (as programmed in DISMAPn).">,
        Enum<"FSAFE_1", 1, "Safe mode. PWM outputs disabled by this fault are not enabled until FSTS[FFLAGx] is clear and FSTS[FFPINx] is clear at the start of a half cycle or full cycle depending on the state of FSTS[FFULL].">,
      ]>,
      Field<"FAUTO", 8, 4, ReadWrite, "Automatic Fault Clearing", [
        Enum<"FAUTO_0", 0, "Manual fault clearing. PWM outputs disabled by this fault are not enabled until FSTS[FFLAGx] is clear at the start of a half cycle or full cycle depending the state of FSTS[FFULL]. This is further controlled by FCTRL[FSAFE].">,
        Enum<"FAUTO_1", 1, "Automatic fault clearing. PWM outputs disabled by this fault are enabled when FSTS[FFPINx] is clear at the start of a half cycle or full cycle depending on the state of FSTS[FFULL] without regard to the state of FSTS[FFLAGx].">,
      ]>,
      Field<"FLVL", 12, 4, ReadWrite, "Fault Level", [
        Enum<"FLVL_0", 0, "A logic 0 on the fault input indicates a fault condition.">,
        Enum<"FLVL_1", 1, "A logic 1 on the fault input indicates a fault condition.">,
      ]>,
    ], "Fault Control Register">,
    Register<"FSTS0", 0x18e, 16, [
      Field<"FFLAG", 0, 4, ReadWrite, "Fault Flags", [
        Enum<"FFLAG_0", 0, "No fault on the FAULTx pin.">,
        Enum<"FFLAG_1", 1, "Fault on the FAULTx pin.">,
      ]>,
      Field<"FFULL", 4, 4, ReadWrite, "Full Cycle", [
        Enum<"FFULL_0", 0, "PWM outputs are not re-enabled at the start of a full cycle">,
        Enum<"FFULL_1", 1, "PWM outputs are re-enabled at the start of a full cycle">,
      ]>,
      Field<"FFPIN", 8, 4, Read, "Filtered Fault Pins">,
      Field<"FHALF", 12, 4, ReadWrite, "Half Cycle Fault Recovery", [
        Enum<"FHALF_0", 0, "PWM outputs are not re-enabled at the start of a half cycle.">,
        Enum<"FHALF_1", 1, "PWM outputs are re-enabled at the start of a half cycle (as defined by VAL0).">,
      ]>,
    ], "Fault Status Register">,
    Register<"FFILT0", 0x190, 16, [
      Field<"FILT_PER", 0, 8, ReadWrite, "Fault Filter Period">,
      Field<"FILT_CNT", 8, 3, ReadWrite, "Fault Filter Count">,
      Field<"GSTR", 15, 1, ReadWrite, "Fault Glitch Stretch Enable", [
        Enum<"GSTR_0", 0, "Fault input glitch stretching is disabled.">,
        Enum<"GSTR_1", 1, "Input fault signals will be stretched to at least 2 IPBus clock cycles.">,
      ]>,
    ], "Fault Filter Register">,
    Register<"FTST0", 0x192, 16, [
      Field<"FTEST", 0, 1, ReadWrite, "Fault Test", [
        Enum<"FTEST_0", 0, "No fault">,
        Enum<"FTEST_1", 1, "Cause a simulated fault">,
      ]>,
    ], "Fault Test Register">,
    Register<"FCTRL20", 0x194, 16, [
      Field<"NOCOMB", 0, 4, ReadWrite, "No Combinational Path From Fault Input To PWM Output", [
        Enum<"NOCOMB_0", 0, "There is a combinational link from the fault inputs to the PWM outputs. The fault inputs are combined with the filtered and latched fault signals to disable the PWM outputs.">,
        Enum<"NOCOMB_1", 1, "The direct combinational path from the fault inputs to the PWM outputs is disabled and the filtered and latched fault signals are used to disable the PWM outputs.">,
      ]>,
    ], "Fault Control 2 Register">,
  ];
}

class PWM1Instance<string Name, int Base> : PeripheralInstance<Name, Base, PWM1Peripheral>;
def PWM1 : PWM1Instance<"PWM1", 0x403dc000>;
def PWM2 : PWM1Instance<"PWM2", 0x403e0000>;
def PWM3 : PWM1Instance<"PWM3", 0x403e4000>;
def PWM4 : PWM1Instance<"PWM4", 0x403e8000>;

#endif // _PERIPHERALS_PWM1_TD
