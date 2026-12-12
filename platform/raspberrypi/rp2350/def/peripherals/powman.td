#ifndef _PERIPHERALS_POWMAN_TD
#define _PERIPHERALS_POWMAN_TD

include "base.td"

def POWMANPeripheral : PeripheralType<"POWMAN", "Controls vreg, bor, lposc, chip resets & xosc startup, powman and provides scratch register for general use and for bootcode use"> {
  let accessWidth = 32;
  let registers = [
    Register<"BADPASSWD", 0x0, 32, [
      Field<"BADPASSWD", 0, 1, ReadWriteOneToClear>,
    ], "Indicates a bad password has been used">,
    Register<"VREG_CTRL", 0x4, 32, [
      Field<"HT_TH", 4, 3, ReadWrite, "high temperature protection threshold regulator power transistors are disabled when junction temperature exceeds threshold 000 - 100C 001 - 105C 010 - 110C 011 - 115C 100 - 120C 101 - 125C 110 - 135C 111 - 150C">,
      Field<"DISABLE_VOLTAGE_LIMIT", 8, 1, ReadWrite, "0=not disabled, 1=enabled">,
      Field<"ISOLATE", 12, 1, ReadWrite, "isolates the VREG control interface 0 - not isolated (default) 1 - isolated">,
      Field<"UNLOCK", 13, 1, ReadWrite, "unlocks the VREG control interface after power up 0 - Locked (default) 1 - Unlocked It cannot be relocked when it is unlocked.">,
      Field<"RST_N", 15, 1, ReadWrite, "returns the regulator to its startup settings 0 - reset 1 - not reset (default)">,
    ], "Voltage Regulator Control">,
    Register<"VREG_STS", 0x8, 32, [
      Field<"STARTUP", 0, 1, Read, "startup status 0=startup complete, 1=starting up">,
      Field<"VOUT_OK", 4, 1, Read, "output regulation status 0=not in regulation, 1=in regulation">,
    ], "Voltage Regulator Status">,
    Register<"VREG", 0xc, 32, [
      Field<"HIZ", 1, 1, ReadWrite, "high impedance mode select 0=not in high impedance mode, 1=in high impedance mode">,
      Field<"VSEL", 4, 5, ReadWrite, "output voltage select the regulator output voltage is limited to 1.3V unless the voltage limit is disabled using the disable_voltage_limit field in the vreg_ctrl register 00000 - 0.55V 00001 - 0.60V 00010 - 0.65V 00011 - 0.70V 00100 - 0.75V 00101 - 0.80V 00110 - 0.85V 00111 - 0.90V 01000 - 0.95V 01001 - 1.00V 01010 - 1.05V 01011 - 1.10V (default) 01100 - 1.15V 01101 - 1.20V 01110 - 1.25V 01111 - 1.30V 10000 - 1.35V 10001 - 1.40V 10010 - 1.50V 10011 - 1.60V 10100 - 1.65V 10101 - 1.70V 10110 - 1.80V 10111 - 1.90V 11000 - 2.00V 11001 - 2.35V 11010 - 2.50V 11011 - 2.65V 11100 - 2.80V 11101 - 3.00V 11110 - 3.15V 11111 - 3.30V">,
      Field<"UPDATE_IN_PROGRESS", 15, 1, Read, "regulator state is being updated writes to the vreg register will be ignored when this field is set">,
    ], "Voltage Regulator Settings">,
    Register<"VREG_LP_ENTRY", 0x10, 32, [
      Field<"HIZ", 1, 1, ReadWrite, "high impedance mode select 0=not in high impedance mode, 1=in high impedance mode">,
      Field<"MODE", 2, 1, ReadWrite, "selects either normal (switching) mode or low power (linear) mode low power mode can only be selected for output voltages up to 1.3V 0 = normal mode (switching) 1 = low power mode (linear)">,
      Field<"VSEL", 4, 5, ReadWrite, "output voltage select the regulator output voltage is limited to 1.3V unless the voltage limit is disabled using the disable_voltage_limit field in the vreg_ctrl register 00000 - 0.55V 00001 - 0.60V 00010 - 0.65V 00011 - 0.70V 00100 - 0.75V 00101 - 0.80V 00110 - 0.85V 00111 - 0.90V 01000 - 0.95V 01001 - 1.00V 01010 - 1.05V 01011 - 1.10V (default) 01100 - 1.15V 01101 - 1.20V 01110 - 1.25V 01111 - 1.30V 10000 - 1.35V 10001 - 1.40V 10010 - 1.50V 10011 - 1.60V 10100 - 1.65V 10101 - 1.70V 10110 - 1.80V 10111 - 1.90V 11000 - 2.00V 11001 - 2.35V 11010 - 2.50V 11011 - 2.65V 11100 - 2.80V 11101 - 3.00V 11110 - 3.15V 11111 - 3.30V">,
    ], "Voltage Regulator Low Power Entry Settings">,
    Register<"VREG_LP_EXIT", 0x14, 32, [
      Field<"HIZ", 1, 1, ReadWrite, "high impedance mode select 0=not in high impedance mode, 1=in high impedance mode">,
      Field<"MODE", 2, 1, ReadWrite, "selects either normal (switching) mode or low power (linear) mode low power mode can only be selected for output voltages up to 1.3V 0 = normal mode (switching) 1 = low power mode (linear)">,
      Field<"VSEL", 4, 5, ReadWrite, "output voltage select the regulator output voltage is limited to 1.3V unless the voltage limit is disabled using the disable_voltage_limit field in the vreg_ctrl register 00000 - 0.55V 00001 - 0.60V 00010 - 0.65V 00011 - 0.70V 00100 - 0.75V 00101 - 0.80V 00110 - 0.85V 00111 - 0.90V 01000 - 0.95V 01001 - 1.00V 01010 - 1.05V 01011 - 1.10V (default) 01100 - 1.15V 01101 - 1.20V 01110 - 1.25V 01111 - 1.30V 10000 - 1.35V 10001 - 1.40V 10010 - 1.50V 10011 - 1.60V 10100 - 1.65V 10101 - 1.70V 10110 - 1.80V 10111 - 1.90V 11000 - 2.00V 11001 - 2.35V 11010 - 2.50V 11011 - 2.65V 11100 - 2.80V 11101 - 3.00V 11110 - 3.15V 11111 - 3.30V">,
    ], "Voltage Regulator Low Power Exit Settings">,
    Register<"BOD_CTRL", 0x18, 32, [
      Field<"ISOLATE", 12, 1, ReadWrite, "isolates the brown-out detection control interface 0 - not isolated (default) 1 - isolated">,
    ], "Brown-out Detection Control">,
    Register<"BOD", 0x1c, 32, [
      Field<"EN", 0, 1, ReadWrite, "enable brown-out detection 0=not enabled, 1=enabled">,
      Field<"VSEL", 4, 5, ReadWrite, "threshold select 00000 - 0.473V 00001 - 0.516V 00010 - 0.559V 00011 - 0.602V 00100 - 0.645VS 00101 - 0.688V 00110 - 0.731V 00111 - 0.774V 01000 - 0.817V 01001 - 0.860V (default) 01010 - 0.903V 01011 - 0.946V 01100 - 0.989V 01101 - 1.032V 01110 - 1.075V 01111 - 1.118V 10000 - 1.161 10001 - 1.204V">,
    ], "Brown-out Detection Settings">,
    Register<"BOD_LP_ENTRY", 0x20, 32, [
      Field<"EN", 0, 1, ReadWrite, "enable brown-out detection 0=not enabled, 1=enabled">,
      Field<"VSEL", 4, 5, ReadWrite, "threshold select 00000 - 0.473V 00001 - 0.516V 00010 - 0.559V 00011 - 0.602V 00100 - 0.645VS 00101 - 0.688V 00110 - 0.731V 00111 - 0.774V 01000 - 0.817V 01001 - 0.860V (default) 01010 - 0.903V 01011 - 0.946V 01100 - 0.989V 01101 - 1.032V 01110 - 1.075V 01111 - 1.118V 10000 - 1.161 10001 - 1.204V">,
    ], "Brown-out Detection Low Power Entry Settings">,
    Register<"BOD_LP_EXIT", 0x24, 32, [
      Field<"EN", 0, 1, ReadWrite, "enable brown-out detection 0=not enabled, 1=enabled">,
      Field<"VSEL", 4, 5, ReadWrite, "threshold select 00000 - 0.473V 00001 - 0.516V 00010 - 0.559V 00011 - 0.602V 00100 - 0.645VS 00101 - 0.688V 00110 - 0.731V 00111 - 0.774V 01000 - 0.817V 01001 - 0.860V (default) 01010 - 0.903V 01011 - 0.946V 01100 - 0.989V 01101 - 1.032V 01110 - 1.075V 01111 - 1.118V 10000 - 1.161 10001 - 1.204V">,
    ], "Brown-out Detection Low Power Exit Settings">,
    Register<"LPOSC", 0x28, 32, [
      Field<"MODE", 0, 2, ReadWrite, "This feature has been removed">,
      Field<"TRIM", 4, 6, ReadWrite, "Frequency trim - the trim step is typically 1% of the reset frequency, but can be up to 3%">,
    ], "Low power oscillator control register.">,
    Register<"CHIP_RESET", 0x2c, 32, [
      Field<"DOUBLE_TAP", 0, 1, ReadWrite, "This flag is set by double-tapping RUN. It tells bootcode to go into the bootloader.">,
      Field<"RESCUE_FLAG", 4, 1, ReadWriteOneToClear, "This is set by a rescue reset from the RP-AP. Its purpose is to halt before the bootrom before booting from flash in order to recover from a boot lock-up. The debugger can then attach once the bootrom has been halted and flash some working code that does not lock up.">,
      Field<"HAD_POR", 16, 1, Read, "Last reset was from the power-on reset This resets: double_tap flag yes DP yes RPAP yes rescue_flag yes timer yes powman yes swcore yes psm yes then starts the power sequencer">,
      Field<"HAD_BOR", 17, 1, Read, "Last reset was from the brown-out detection block This resets: double_tap flag yes DP yes RPAP yes rescue_flag yes timer yes powman yes swcore yes psm yes then starts the power sequencer">,
      Field<"HAD_RUN_LOW", 18, 1, Read, "Last reset was from the RUN pin This resets: double_tap flag no DP yes RPAP yes rescue_flag yes timer yes powman yes swcore yes psm yes then starts the power sequencer">,
      Field<"HAD_DP_RESET_REQ", 19, 1, Read, "Last reset was an reset request from the arm debugger This resets: double_tap flag no DP no RPAP no rescue_flag yes timer yes powman yes swcore yes psm yes then starts the power sequencer">,
      Field<"HAD_RESCUE", 21, 1, Read, "Last reset was a rescue reset from the debugger This resets: double_tap flag no DP no RPAP no rescue_flag no, it sets this flag timer yes powman yes swcore yes psm yes then starts the power sequencer">,
      Field<"HAD_WATCHDOG_RESET_POWMAN_ASYNC", 22, 1, Read, "Last reset was a watchdog timeout which was configured to reset the power manager asynchronously This resets: double_tap flag no DP no RPAP no rescue_flag no timer yes powman yes swcore yes psm yes then starts the power sequencer">,
      Field<"HAD_WATCHDOG_RESET_POWMAN", 23, 1, Read, "Last reset was a watchdog timeout which was configured to reset the power manager This resets: double_tap flag no DP no RPAP no rescue_flag no timer yes powman yes swcore yes psm yes then starts the power sequencer">,
      Field<"HAD_WATCHDOG_RESET_SWCORE", 24, 1, Read, "Last reset was a watchdog timeout which was configured to reset the switched-core This resets: double_tap flag no DP no RPAP no rescue_flag no timer no powman no swcore yes psm yes then starts the power sequencer">,
      Field<"HAD_SWCORE_PD", 25, 1, Read, "Last reset was a switched core powerdown This resets: double_tap flag no DP no RPAP no rescue_flag no timer no powman no swcore yes psm yes then starts the power sequencer">,
      Field<"HAD_GLITCH_DETECT", 26, 1, Read, "Last reset was due to a power supply glitch This resets: double_tap flag no DP no RPAP no rescue_flag no timer no powman no swcore no psm yes and does not change the power state">,
      Field<"HAD_HZD_SYS_RESET_REQ", 27, 1, Read, "Last reset was a system reset from the hazard debugger This resets: double_tap flag no DP no RPAP no rescue_flag no timer no powman no swcore no psm yes and does not change the power state">,
      Field<"HAD_WATCHDOG_RESET_PSM", 28, 1, Read, "Last reset was a watchdog timeout which was configured to reset the power-on state machine This resets: double_tap flag no DP no RPAP no rescue_flag no timer no powman no swcore no psm yes and does not change the power state">,
    ], "Chip reset control and status">,
    Register<"WDSEL", 0x30, 32, [
      Field<"RESET_POWMAN_ASYNC", 0, 1, ReadWrite, "If set to 1, a watchdog reset will restore powman defaults, reset the timer, reset the switched core domain and run the full power-on state machine (PSM) sequence This does not rely on clk_ref running">,
      Field<"RESET_POWMAN", 4, 1, ReadWrite, "If set to 1, a watchdog reset will restore powman defaults, reset the timer, reset the switched core power domain and run the full power-on state machine (PSM) sequence This relies on clk_ref running. Use reset_powman_async if that may not be true">,
      Field<"RESET_SWCORE", 8, 1, ReadWrite, "If set to 1, a watchdog reset will reset the switched core power domain and run the full power-on state machine (PSM) sequence From a user perspective it is the same as setting PSM_WDSEL_PROC_COLD From a hardware debug perspective it has the same effect as a power-on reset for the switched core power domain">,
      Field<"RESET_PSM", 12, 1, ReadWrite, "If set to 1, a watchdog reset will run the full power-on state machine (PSM) sequence From a user perspective it is the same as setting PSM_WDSEL_PROC_COLD From a hardware debug perspective it has the same effect as a reset from a glitch detector">,
    ], "Allows a watchdog reset to reset the internal state of powman in addition to the power-on state machine (PSM). Note that powman ignores watchdog resets that do not select at least the CLOCKS stage or earlier stages in the PSM. If using these bits, it's recommended to set PSM_WDSEL to all-ones in addition to the desired bits in this register. Failing to select CLOCKS or earlier will result in the POWMAN_WDSEL register having no effect.">,
    Register<"SEQ_CFG", 0x34, 32, [
      Field<"HW_PWRUP_SRAM1", 0, 1, ReadWrite, "Specifies the power state of SRAM1 when powering up swcore from a low power state (P1.xxx) to a high power state (P0.0xx). 0=power-up 1=no change">,
      Field<"HW_PWRUP_SRAM0", 1, 1, ReadWrite, "Specifies the power state of SRAM0 when powering up swcore from a low power state (P1.xxx) to a high power state (P0.0xx). 0=power-up 1=no change">,
      Field<"USE_VREG_LP", 4, 1, ReadWrite, "Set to 0 to prevent automatic switching to vreg low power mode when switched-core is powered down This setting takes effect when the swcore is next powered down">,
      Field<"USE_VREG_HP", 5, 1, ReadWrite, "Set to 0 to prevent automatic switching to vreg high power mode when switched-core is powered up This setting takes effect when the swcore is next powered up">,
      Field<"USE_BOD_LP", 6, 1, ReadWrite, "Set to 0 to prevent automatic switching to bod low power mode when switched-core is powered down This setting takes effect when the swcore is next powered down">,
      Field<"USE_BOD_HP", 7, 1, ReadWrite, "Set to 0 to prevent automatic switching to bod high power mode when switched-core is powered up This setting takes effect when the swcore is next powered up">,
      Field<"RUN_LPOSC_IN_LP", 8, 1, ReadWrite, "Set to 0 to stop the low power osc when the switched-core is powered down, which is unwise if using it to clock the timer This setting takes effect when the swcore is next powered down">,
      Field<"USE_FAST_POWCK", 12, 1, ReadWrite, "selects the reference clock (clk_ref) as the source of the POWMAN clock when switched-core is powered. The POWMAN clock always switches to the slow clock (lposc) when switched-core is powered down because the fast clock stops running. 0 always run the POWMAN clock from the slow clock (lposc) 1 run the POWMAN clock from the fast clock when available This setting takes effect when a power up sequence is next run">,
      Field<"USING_VREG_LP", 16, 1, Read, "Indicates the voltage regulator (VREG) mode 0 = VREG high power mode which is the default 1 = VREG low power mode">,
      Field<"USING_BOD_LP", 17, 1, Read, "Indicates the brown-out detector (BOD) mode 0 = BOD high power mode which is the default 1 = BOD low power mode">,
      Field<"USING_FAST_POWCK", 20, 1, Read, "0 indicates the POWMAN clock is running from the low power oscillator (32kHz) 1 indicates the POWMAN clock is running from the reference clock (2-50MHz)">,
    ], "For configuration of the power sequencer Writes are ignored while POWMAN_STATE_CHANGING=1">,
    Register<"STATE", 0x38, 32, [
      Field<"CURRENT", 0, 4, Read, "Indicates the current power state">,
      Field<"REQ", 4, 4, ReadWrite, "This is written by software or hardware to request a new power state">,
      Field<"REQ_IGNORED", 8, 1, ReadWriteOneToClear, "Indicates that a software state change request was ignored because it clashed with an ongoing hardware or debugger request">,
      Field<"PWRUP_WHILE_WAITING", 9, 1, ReadWriteOneToClear, "Indicates that a power state change request was ignored because of a pending power state change request">,
      Field<"BAD_SW_REQ", 10, 1, Read, "Invalid software initiated state request ignored">,
      Field<"BAD_HW_REQ", 11, 1, Read, "Invalid hardware initiated state request, power up requests actioned, power down requests ignored">,
      Field<"WAITING", 12, 1, Read, "Indicates the power manager has received a state change request and is waiting for other actions to complete before executing it">,
      Field<"CHANGING", 13, 1, Read, "Indicates a power state change is in progress">,
    ], "This register controls the power state of the 4 power domains. The current power state is indicated in POWMAN_STATE_CURRENT which is read-only. To change the state, write to POWMAN_STATE_REQ. The coding of POWMAN_STATE_CURRENT & POWMAN_STATE_REQ corresponds to the power states defined in the datasheet: bit 3 = SWCORE bit 2 = XIP cache bit 1 = SRAM0 bit 0 = SRAM1 0 = powered up 1 = powered down When POWMAN_STATE_REQ is written, the POWMAN_STATE_WAITING flag is set while the Power Manager determines what is required. If an invalid transition is requested the Power Manager will still register the request in POWMAN_STATE_REQ but will also set the POWMAN_BAD_REQ flag. It will then implement the power-up requests and ignore the power down requests. To do nothing would risk entering an unrecoverable lock-up state. Invalid requests are: any combination of power up and power down requests any request that results in swcore being powered and xip unpowered If the request is to power down the switched-core domain then POWMAN_STATE_WAITING stays active until the processors halt. During this time the POWMAN_STATE_REQ field can be re-written to change or cancel the request. When the power state transition begins the POWMAN_STATE_WAITING_flag is cleared, the POWMAN_STATE_CHANGING flag is set and POWMAN register writes are ignored until the transition completes.">,
    Register<"POW_FASTDIV", 0x3c, 32, [
      Field<"POW_FASTDIV", 0, 11, ReadWrite, "divides the POWMAN clock to provide a tick for the delay module and state machines when clk_pow is running from the slow clock it is not divided when clk_pow is running from the fast clock it is divided by tick_div">,
    ], "">,
    Register<"POW_DELAY", 0x40, 32, [
      Field<"SWCORE_STEP", 0, 4, ReadWrite, "timing between the swcore power state machine steps measured in units of the lposc period, 0 gives a delay of 1 unit">,
      Field<"XIP_STEP", 4, 4, ReadWrite, "timing between the xip power state machine steps measured in units of the lposc period, 0 gives a delay of 1 unit">,
      Field<"SRAM_STEP", 8, 8, ReadWrite, "timing between the sram0 and sram1 power state machine steps measured in units of the powman tick period (>=1us), 0 gives a delay of 1 unit">,
    ], "power state machine delays">,
    Register<"EXT_CTRL0", 0x44, 32, [
      Field<"GPIO_SELECT", 0, 6, ReadWrite, "selects from gpio 0->30 set to 31 to disable this feature">,
      Field<"INIT", 8, 1, ReadWrite>,
      Field<"INIT_STATE", 12, 1, ReadWrite>,
      Field<"LP_ENTRY_STATE", 13, 1, ReadWrite, "output level when entering the low power state">,
      Field<"LP_EXIT_STATE", 14, 1, ReadWrite, "output level when exiting the low power state">,
    ], "Configures a gpio as a power mode aware control output">,
    Register<"EXT_CTRL1", 0x48, 32, [
      Field<"GPIO_SELECT", 0, 6, ReadWrite, "selects from gpio 0->30 set to 31 to disable this feature">,
      Field<"INIT", 8, 1, ReadWrite>,
      Field<"INIT_STATE", 12, 1, ReadWrite>,
      Field<"LP_ENTRY_STATE", 13, 1, ReadWrite, "output level when entering the low power state">,
      Field<"LP_EXIT_STATE", 14, 1, ReadWrite, "output level when exiting the low power state">,
    ], "Configures a gpio as a power mode aware control output">,
    Register<"EXT_TIME_REF", 0x4c, 32, [
      Field<"SOURCE_SEL", 0, 2, ReadWrite, "", [
        Enum<"gpio12", 0>,
        Enum<"gpio20", 1>,
        Enum<"gpio14", 2>,
        Enum<"gpio22", 3>,
      ]>,
      Field<"DRIVE_LPCK", 4, 1, ReadWrite, "Use the selected GPIO to drive the 32kHz low power clock, in place of LPOSC. This field must only be written when POWMAN_TIMER_RUN=0">,
    ], "Select a GPIO to use as a time reference, the source can be used to drive the low power clock at 32kHz, or to provide a 1ms tick to the timer, or provide a 1Hz tick to the timer. The tick selection is controlled by the POWMAN_TIMER register.">,
    Register<"LPOSC_FREQ_KHZ_INT", 0x50, 32, [
      Field<"LPOSC_FREQ_KHZ_INT", 0, 6, ReadWrite, "Integer component of the LPOSC or GPIO clock source frequency in kHz. Default = 32 This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=1">,
    ], "Informs the AON Timer of the integer component of the clock frequency when running off the LPOSC.">,
    Register<"LPOSC_FREQ_KHZ_FRAC", 0x54, 32, [
      Field<"LPOSC_FREQ_KHZ_FRAC", 0, 16, ReadWrite, "Fractional component of the LPOSC or GPIO clock source frequency in kHz. Default = 0.768 This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=1">,
    ], "Informs the AON Timer of the fractional component of the clock frequency when running off the LPOSC.">,
    Register<"XOSC_FREQ_KHZ_INT", 0x58, 32, [
      Field<"XOSC_FREQ_KHZ_INT", 0, 16, ReadWrite, "Integer component of the XOSC frequency in kHz. Default = 12000 Must be >1 This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=0">,
    ], "Informs the AON Timer of the integer component of the clock frequency when running off the XOSC.">,
    Register<"XOSC_FREQ_KHZ_FRAC", 0x5c, 32, [
      Field<"XOSC_FREQ_KHZ_FRAC", 0, 16, ReadWrite, "Fractional component of the XOSC frequency in kHz. This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=0">,
    ], "Informs the AON Timer of the fractional component of the clock frequency when running off the XOSC.">,
    Register<"SET_TIME_63TO48", 0x60, 32, [
      Field<"SET_TIME_63TO48", 0, 16, ReadWrite, "For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0">,
    ], "">,
    Register<"SET_TIME_47TO32", 0x64, 32, [
      Field<"SET_TIME_47TO32", 0, 16, ReadWrite, "For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0">,
    ], "">,
    Register<"SET_TIME_31TO16", 0x68, 32, [
      Field<"SET_TIME_31TO16", 0, 16, ReadWrite, "For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0">,
    ], "">,
    Register<"SET_TIME_15TO0", 0x6c, 32, [
      Field<"SET_TIME_15TO0", 0, 16, ReadWrite, "For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0">,
    ], "">,
    Register<"READ_TIME_UPPER", 0x70, 32, [
      Field<"READ_TIME_UPPER", 0, 32, Read, "For reading bits 63:32 of the timer. When reading all 64 bits it is possible for the LOWER count to rollover during the read. It is recommended to read UPPER, then LOWER, then re-read UPPER and, if it has changed, re-read LOWER.">,
    ], "">,
    Register<"READ_TIME_LOWER", 0x74, 32, [
      Field<"READ_TIME_LOWER", 0, 32, Read, "For reading bits 31:0 of the timer.">,
    ], "">,
    Register<"ALARM_TIME_63TO48", 0x78, 32, [
      Field<"ALARM_TIME_63TO48", 0, 16, ReadWrite, "This field must only be written when POWMAN_ALARM_ENAB=0">,
    ], "">,
    Register<"ALARM_TIME_47TO32", 0x7c, 32, [
      Field<"ALARM_TIME_47TO32", 0, 16, ReadWrite, "This field must only be written when POWMAN_ALARM_ENAB=0">,
    ], "">,
    Register<"ALARM_TIME_31TO16", 0x80, 32, [
      Field<"ALARM_TIME_31TO16", 0, 16, ReadWrite, "This field must only be written when POWMAN_ALARM_ENAB=0">,
    ], "">,
    Register<"ALARM_TIME_15TO0", 0x84, 32, [
      Field<"ALARM_TIME_15TO0", 0, 16, ReadWrite, "This field must only be written when POWMAN_ALARM_ENAB=0">,
    ], "">,
    Register<"TIMER", 0x88, 32, [
      Field<"NONSEC_WRITE", 0, 1, ReadWrite, "Control whether Non-secure software can write to the timer registers. All other registers are hardwired to be inaccessible to Non-secure.">,
      Field<"RUN", 1, 1, ReadWrite, "Timer enable. Setting this bit loads the timer with the values within the SET_TIME registers, and causes the timer to begin counting up. Clearing this bit stops the timer from counting. Before enabling the timer, set the POWMAN_LPOSC_FREQ* and POWMAN_XOSC_FREQ* registers to configure the count rate, and initialise the current time by writing to SET_TIME_63TO48 through SET_TIME_15TO0. You must not write to the SET_TIME_x registers when the timer is running. Once configured, start the timer by setting POWMAN_TIMER_RUN=1. This will start the timer running from the LPOSC. When the XOSC is available switch the reference clock to XOSC then select it as the timer clock by setting POWMAN_TIMER_USE_XOSC=1">,
      Field<"CLEAR", 2, 1, ReadWriteOneToSet, "Clears the timer, does not disable the timer and does not affect the alarm. This control can be written at any time.">,
      Field<"ALARM_ENAB", 4, 1, ReadWrite, "Enables the alarm. The alarm must be disabled while writing the alarm time.">,
      Field<"PWRUP_ON_ALARM", 5, 1, ReadWrite, "Alarm wakes the chip from low power mode">,
      Field<"ALARM", 6, 1, ReadWriteOneToClear, "Alarm has fired. Write to 1 to clear the alarm.">,
      Field<"USE_LPOSC", 8, 1, ReadWriteOneToSet, "Switch to lposc as the source of the 1kHz timer tick">,
      Field<"USE_XOSC", 9, 1, ReadWriteOneToSet, "switch to xosc as the source of the 1kHz timer tick">,
      Field<"USE_GPIO_1KHZ", 10, 1, ReadWriteOneToSet, "switch to gpio as the source of the 1kHz timer tick">,
      Field<"USE_GPIO_1HZ", 13, 1, ReadWrite, "Selects the gpio source as the reference for the sec counter. The msec counter will continue to use the lposc or xosc reference.">,
      Field<"USING_XOSC", 16, 1, Read, "Timer is running from xosc">,
      Field<"USING_LPOSC", 17, 1, Read, "Timer is running from lposc">,
      Field<"USING_GPIO_1KHZ", 18, 1, Read, "Timer is running from a 1khz gpio source">,
      Field<"USING_GPIO_1HZ", 19, 1, Read, "Timer is synchronised to a 1hz gpio source">,
    ], "">,
    Register<"PWRUP0", 0x8c, 32, [
      Field<"SOURCE", 0, 6, ReadWrite>,
      Field<"ENABLE", 6, 1, ReadWrite, "Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.">,
      Field<"DIRECTION", 7, 1, ReadWrite, "", [
        Enum<"low_falling", 0>,
        Enum<"high_rising", 1>,
      ]>,
      Field<"MODE", 8, 1, ReadWrite, "Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.", [
        Enum<"level", 0>,
        Enum<"edge", 1>,
      ]>,
      Field<"STATUS", 9, 1, ReadWriteOneToClear, "Status of gpio wakeup. Write to 1 to clear a latched edge detect.">,
      Field<"RAW_STATUS", 10, 1, Read, "Value of selected gpio pin (only if enable == 1)">,
    ], "4 GPIO powerup events can be configured to wake the chip up from a low power state. The pwrups are level/edge sensitive and can be set to trigger on a high/rising or low/falling event The number of gpios available depends on the package option. An invalid selection will be ignored source = 0 selects gpio0 . . source = 47 selects gpio47 source = 48 selects qspi_ss source = 49 selects qspi_sd0 source = 50 selects qspi_sd1 source = 51 selects qspi_sd2 source = 52 selects qspi_sd3 source = 53 selects qspi_sclk level = 0 triggers the pwrup when the source is low level = 1 triggers the pwrup when the source is high">,
    Register<"PWRUP1", 0x90, 32, [
      Field<"SOURCE", 0, 6, ReadWrite>,
      Field<"ENABLE", 6, 1, ReadWrite, "Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.">,
      Field<"DIRECTION", 7, 1, ReadWrite, "", [
        Enum<"low_falling", 0>,
        Enum<"high_rising", 1>,
      ]>,
      Field<"MODE", 8, 1, ReadWrite, "Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.", [
        Enum<"level", 0>,
        Enum<"edge", 1>,
      ]>,
      Field<"STATUS", 9, 1, ReadWriteOneToClear, "Status of gpio wakeup. Write to 1 to clear a latched edge detect.">,
      Field<"RAW_STATUS", 10, 1, Read, "Value of selected gpio pin (only if enable == 1)">,
    ], "4 GPIO powerup events can be configured to wake the chip up from a low power state. The pwrups are level/edge sensitive and can be set to trigger on a high/rising or low/falling event The number of gpios available depends on the package option. An invalid selection will be ignored source = 0 selects gpio0 . . source = 47 selects gpio47 source = 48 selects qspi_ss source = 49 selects qspi_sd0 source = 50 selects qspi_sd1 source = 51 selects qspi_sd2 source = 52 selects qspi_sd3 source = 53 selects qspi_sclk level = 0 triggers the pwrup when the source is low level = 1 triggers the pwrup when the source is high">,
    Register<"PWRUP2", 0x94, 32, [
      Field<"SOURCE", 0, 6, ReadWrite>,
      Field<"ENABLE", 6, 1, ReadWrite, "Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.">,
      Field<"DIRECTION", 7, 1, ReadWrite, "", [
        Enum<"low_falling", 0>,
        Enum<"high_rising", 1>,
      ]>,
      Field<"MODE", 8, 1, ReadWrite, "Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.", [
        Enum<"level", 0>,
        Enum<"edge", 1>,
      ]>,
      Field<"STATUS", 9, 1, ReadWriteOneToClear, "Status of gpio wakeup. Write to 1 to clear a latched edge detect.">,
      Field<"RAW_STATUS", 10, 1, Read, "Value of selected gpio pin (only if enable == 1)">,
    ], "4 GPIO powerup events can be configured to wake the chip up from a low power state. The pwrups are level/edge sensitive and can be set to trigger on a high/rising or low/falling event The number of gpios available depends on the package option. An invalid selection will be ignored source = 0 selects gpio0 . . source = 47 selects gpio47 source = 48 selects qspi_ss source = 49 selects qspi_sd0 source = 50 selects qspi_sd1 source = 51 selects qspi_sd2 source = 52 selects qspi_sd3 source = 53 selects qspi_sclk level = 0 triggers the pwrup when the source is low level = 1 triggers the pwrup when the source is high">,
    Register<"PWRUP3", 0x98, 32, [
      Field<"SOURCE", 0, 6, ReadWrite>,
      Field<"ENABLE", 6, 1, ReadWrite, "Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.">,
      Field<"DIRECTION", 7, 1, ReadWrite, "", [
        Enum<"low_falling", 0>,
        Enum<"high_rising", 1>,
      ]>,
      Field<"MODE", 8, 1, ReadWrite, "Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.", [
        Enum<"level", 0>,
        Enum<"edge", 1>,
      ]>,
      Field<"STATUS", 9, 1, ReadWriteOneToClear, "Status of gpio wakeup. Write to 1 to clear a latched edge detect.">,
      Field<"RAW_STATUS", 10, 1, Read, "Value of selected gpio pin (only if enable == 1)">,
    ], "4 GPIO powerup events can be configured to wake the chip up from a low power state. The pwrups are level/edge sensitive and can be set to trigger on a high/rising or low/falling event The number of gpios available depends on the package option. An invalid selection will be ignored source = 0 selects gpio0 . . source = 47 selects gpio47 source = 48 selects qspi_ss source = 49 selects qspi_sd0 source = 50 selects qspi_sd1 source = 51 selects qspi_sd2 source = 52 selects qspi_sd3 source = 53 selects qspi_sclk level = 0 triggers the pwrup when the source is low level = 1 triggers the pwrup when the source is high">,
    Register<"CURRENT_PWRUP_REQ", 0x9c, 32, [
      Field<"CURRENT_PWRUP_REQ", 0, 7, Read>,
    ], "Indicates current powerup request state pwrup events can be cleared by removing the enable from the pwrup register. The alarm pwrup req can be cleared by clearing timer.alarm_enab 0 = chip reset, for the source of the last reset see POWMAN_CHIP_RESET 1 = pwrup0 2 = pwrup1 3 = pwrup2 4 = pwrup3 5 = coresight_pwrup 6 = alarm_pwrup">,
    Register<"LAST_SWCORE_PWRUP", 0xa0, 32, [
      Field<"LAST_SWCORE_PWRUP", 0, 7, Read>,
    ], "Indicates which pwrup source triggered the last switched-core power up 0 = chip reset, for the source of the last reset see POWMAN_CHIP_RESET 1 = pwrup0 2 = pwrup1 3 = pwrup2 4 = pwrup3 5 = coresight_pwrup 6 = alarm_pwrup">,
    Register<"DBG_PWRCFG", 0xa4, 32, [
      Field<"IGNORE", 0, 1, ReadWrite, "Ignore pwrup req from debugger. If pwrup req is asserted then this will prevent power down and set powerdown blocked. Set ignore to stop paying attention to pwrup_req">,
    ], "">,
    Register<"BOOTDIS", 0xa8, 32, [
      Field<"NOW", 0, 1, ReadWriteOneToClear, "When powman resets the PSM, the current value of BOOTDIS_NEXT is OR'd into BOOTDIS_NOW, and BOOTDIS_NEXT is cleared. The bootrom checks this flag before reading the BOOT0..3 registers. If it is set, the bootrom clears it, and ignores the BOOT registers. This prevents Secure software from diverting the boot path before a bootloader has had the chance to soft lock OTP pages containing sensitive data.">,
      Field<"NEXT", 1, 1, ReadWrite, "This flag always ORs writes into its current contents. It can be set but not cleared by software. The BOOTDIS_NEXT bit is OR'd into the BOOTDIS_NOW bit when the core is powered down. Simultaneously, the BOOTDIS_NEXT bit is cleared. Setting this bit means that the BOOT0..3 registers will be ignored following the next reset of the PSM by powman. This flag should be set by an early boot stage that has soft-locked OTP pages, to prevent later stages from unlocking it by power cycling.">,
    ], "Tell the bootrom to ignore the BOOT0..3 registers following the next PSM reset (e.g. the next core power down/up). If an early boot stage has soft-locked some OTP pages in order to protect their contents from later stages, there is a risk that Secure code running at a later stage can unlock the pages by powering the core up and down. This register can be used to ensure that the bootloader runs as normal on the next power up, preventing Secure code at a later stage from accessing OTP in its unlocked state. Should be used in conjunction with the OTP BOOTDIS register.">,
    Register<"DBGCONFIG", 0xac, 32, [
      Field<"DP_INSTID", 0, 4, ReadWrite, "Configure DP instance ID for SWD multidrop selection. Recommend that this is NOT changed until you require debug access in multi-chip environment">,
    ], "">,
    Register<"SCRATCH0", 0xb0, 32, [
      Field<"SCRATCH0", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"SCRATCH1", 0xb4, 32, [
      Field<"SCRATCH1", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"SCRATCH2", 0xb8, 32, [
      Field<"SCRATCH2", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"SCRATCH3", 0xbc, 32, [
      Field<"SCRATCH3", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"SCRATCH4", 0xc0, 32, [
      Field<"SCRATCH4", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"SCRATCH5", 0xc4, 32, [
      Field<"SCRATCH5", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"SCRATCH6", 0xc8, 32, [
      Field<"SCRATCH6", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"SCRATCH7", 0xcc, 32, [
      Field<"SCRATCH7", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"BOOT0", 0xd0, 32, [
      Field<"BOOT0", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"BOOT1", 0xd4, 32, [
      Field<"BOOT1", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"BOOT2", 0xd8, 32, [
      Field<"BOOT2", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"BOOT3", 0xdc, 32, [
      Field<"BOOT3", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists in low power mode">,
    Register<"INTR", 0xe0, 32, [
      Field<"VREG_OUTPUT_LOW", 0, 1, ReadWriteOneToClear>,
      Field<"TIMER", 1, 1, Read>,
      Field<"STATE_REQ_IGNORED", 2, 1, Read, "Source is state.req_ignored">,
      Field<"PWRUP_WHILE_WAITING", 3, 1, Read, "Source is state.pwrup_while_waiting">,
    ], "Raw Interrupts">,
    Register<"INTE", 0xe4, 32, [
      Field<"VREG_OUTPUT_LOW", 0, 1, ReadWrite>,
      Field<"TIMER", 1, 1, ReadWrite>,
      Field<"STATE_REQ_IGNORED", 2, 1, ReadWrite, "Source is state.req_ignored">,
      Field<"PWRUP_WHILE_WAITING", 3, 1, ReadWrite, "Source is state.pwrup_while_waiting">,
    ], "Interrupt Enable">,
    Register<"INTF", 0xe8, 32, [
      Field<"VREG_OUTPUT_LOW", 0, 1, ReadWrite>,
      Field<"TIMER", 1, 1, ReadWrite>,
      Field<"STATE_REQ_IGNORED", 2, 1, ReadWrite, "Source is state.req_ignored">,
      Field<"PWRUP_WHILE_WAITING", 3, 1, ReadWrite, "Source is state.pwrup_while_waiting">,
    ], "Interrupt Force">,
    Register<"INTS", 0xec, 32, [
      Field<"VREG_OUTPUT_LOW", 0, 1, Read>,
      Field<"TIMER", 1, 1, Read>,
      Field<"STATE_REQ_IGNORED", 2, 1, Read, "Source is state.req_ignored">,
      Field<"PWRUP_WHILE_WAITING", 3, 1, Read, "Source is state.pwrup_while_waiting">,
    ], "Interrupt status after masking & forcing">,
  ];
}

class POWMANInstance<string Name, int Base> : PeripheralInstance<Name, Base, POWMANPeripheral>;
def POWMAN : POWMANInstance<"POWMAN", 0x40100000>;

#endif // _PERIPHERALS_POWMAN_TD
