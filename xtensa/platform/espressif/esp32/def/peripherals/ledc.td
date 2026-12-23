#ifndef _PERIPHERALS_LEDC_TD
#define _PERIPHERALS_LEDC_TD

include "base.td"

def LEDCPeripheral : PeripheralType<"LEDC", "LED Control PWM (Pulse Width Modulation)"> {
  let accessWidth = 32;
  let registers = [
    Register<"HSCH0_CONF0", 0x0, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for high speed channel0">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when high speed channel0 is off.">,
    ], "">,
    Register<"HSCH0_HPOINT", 0x4, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]">,
    ], "">,
    Register<"HSCH0_DUTY", 0x8, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for high speed channel0.">,
    ], "">,
    Register<"HSCH0_CONF1", 0xc, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for high speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for high speed channel0.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"HSCH0_DUTY_R", 0x10, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for high-speed channel %s">,
    ], "">,
    Register<"HSCH1_CONF0", 0x14, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for high speed channel0">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when high speed channel0 is off.">,
    ], "">,
    Register<"HSCH1_HPOINT", 0x18, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]">,
    ], "">,
    Register<"HSCH1_DUTY", 0x1c, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for high speed channel0.">,
    ], "">,
    Register<"HSCH1_CONF1", 0x20, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for high speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for high speed channel0.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"HSCH1_DUTY_R", 0x24, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for high-speed channel %s">,
    ], "">,
    Register<"HSCH2_CONF0", 0x28, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for high speed channel0">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when high speed channel0 is off.">,
    ], "">,
    Register<"HSCH2_HPOINT", 0x2c, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]">,
    ], "">,
    Register<"HSCH2_DUTY", 0x30, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for high speed channel0.">,
    ], "">,
    Register<"HSCH2_CONF1", 0x34, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for high speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for high speed channel0.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"HSCH2_DUTY_R", 0x38, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for high-speed channel %s">,
    ], "">,
    Register<"HSCH3_CONF0", 0x3c, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for high speed channel0">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when high speed channel0 is off.">,
    ], "">,
    Register<"HSCH3_HPOINT", 0x40, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]">,
    ], "">,
    Register<"HSCH3_DUTY", 0x44, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for high speed channel0.">,
    ], "">,
    Register<"HSCH3_CONF1", 0x48, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for high speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for high speed channel0.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"HSCH3_DUTY_R", 0x4c, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for high-speed channel %s">,
    ], "">,
    Register<"HSCH4_CONF0", 0x50, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for high speed channel0">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when high speed channel0 is off.">,
    ], "">,
    Register<"HSCH4_HPOINT", 0x54, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]">,
    ], "">,
    Register<"HSCH4_DUTY", 0x58, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for high speed channel0.">,
    ], "">,
    Register<"HSCH4_CONF1", 0x5c, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for high speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for high speed channel0.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"HSCH4_DUTY_R", 0x60, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for high-speed channel %s">,
    ], "">,
    Register<"HSCH5_CONF0", 0x64, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for high speed channel0">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when high speed channel0 is off.">,
    ], "">,
    Register<"HSCH5_HPOINT", 0x68, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]">,
    ], "">,
    Register<"HSCH5_DUTY", 0x6c, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for high speed channel0.">,
    ], "">,
    Register<"HSCH5_CONF1", 0x70, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for high speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for high speed channel0.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"HSCH5_DUTY_R", 0x74, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for high-speed channel %s">,
    ], "">,
    Register<"HSCH6_CONF0", 0x78, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for high speed channel0">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when high speed channel0 is off.">,
    ], "">,
    Register<"HSCH6_HPOINT", 0x7c, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]">,
    ], "">,
    Register<"HSCH6_DUTY", 0x80, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for high speed channel0.">,
    ], "">,
    Register<"HSCH6_CONF1", 0x84, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for high speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for high speed channel0.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"HSCH6_DUTY_R", 0x88, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for high-speed channel %s">,
    ], "">,
    Register<"HSCH7_CONF0", 0x8c, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for high speed channel0">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when high speed channel0 is off.">,
    ], "">,
    Register<"HSCH7_HPOINT", 0x90, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]">,
    ], "">,
    Register<"HSCH7_DUTY", 0x94, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for high speed channel0.">,
    ], "">,
    Register<"HSCH7_CONF1", 0x98, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for high speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for high speed channel0.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"HSCH7_DUTY_R", 0x9c, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for high-speed channel %s">,
    ], "">,
    Register<"LSCH0_CONF0", 0xa0, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for low speed channel0.">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when low speed channel0 is off.">,
      Field<"PARA_UP", 4, 1, ReadWrite, "This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.">,
    ], "">,
    Register<"LSCH0_HPOINT", 0xa4, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]">,
    ], "">,
    Register<"LSCH0_DUTY", 0xa8, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for low speed channel0.">,
    ], "">,
    Register<"LSCH0_CONF1", 0xac, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for low speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for low speed channel6.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"LSCH0_DUTY_R", 0xb0, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for low-speed channel %s">,
    ], "">,
    Register<"LSCH1_CONF0", 0xb4, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for low speed channel0.">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when low speed channel0 is off.">,
      Field<"PARA_UP", 4, 1, ReadWrite, "This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.">,
    ], "">,
    Register<"LSCH1_HPOINT", 0xb8, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]">,
    ], "">,
    Register<"LSCH1_DUTY", 0xbc, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for low speed channel0.">,
    ], "">,
    Register<"LSCH1_CONF1", 0xc0, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for low speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for low speed channel6.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"LSCH1_DUTY_R", 0xc4, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for low-speed channel %s">,
    ], "">,
    Register<"LSCH2_CONF0", 0xc8, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for low speed channel0.">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when low speed channel0 is off.">,
      Field<"PARA_UP", 4, 1, ReadWrite, "This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.">,
    ], "">,
    Register<"LSCH2_HPOINT", 0xcc, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]">,
    ], "">,
    Register<"LSCH2_DUTY", 0xd0, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for low speed channel0.">,
    ], "">,
    Register<"LSCH2_CONF1", 0xd4, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for low speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for low speed channel6.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"LSCH2_DUTY_R", 0xd8, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for low-speed channel %s">,
    ], "">,
    Register<"LSCH3_CONF0", 0xdc, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for low speed channel0.">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when low speed channel0 is off.">,
      Field<"PARA_UP", 4, 1, ReadWrite, "This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.">,
    ], "">,
    Register<"LSCH3_HPOINT", 0xe0, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]">,
    ], "">,
    Register<"LSCH3_DUTY", 0xe4, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for low speed channel0.">,
    ], "">,
    Register<"LSCH3_CONF1", 0xe8, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for low speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for low speed channel6.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"LSCH3_DUTY_R", 0xec, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for low-speed channel %s">,
    ], "">,
    Register<"LSCH4_CONF0", 0xf0, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for low speed channel0.">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when low speed channel0 is off.">,
      Field<"PARA_UP", 4, 1, ReadWrite, "This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.">,
    ], "">,
    Register<"LSCH4_HPOINT", 0xf4, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]">,
    ], "">,
    Register<"LSCH4_DUTY", 0xf8, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for low speed channel0.">,
    ], "">,
    Register<"LSCH4_CONF1", 0xfc, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for low speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for low speed channel6.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"LSCH4_DUTY_R", 0x100, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for low-speed channel %s">,
    ], "">,
    Register<"LSCH5_CONF0", 0x104, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for low speed channel0.">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when low speed channel0 is off.">,
      Field<"PARA_UP", 4, 1, ReadWrite, "This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.">,
    ], "">,
    Register<"LSCH5_HPOINT", 0x108, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]">,
    ], "">,
    Register<"LSCH5_DUTY", 0x10c, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for low speed channel0.">,
    ], "">,
    Register<"LSCH5_CONF1", 0x110, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for low speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for low speed channel6.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"LSCH5_DUTY_R", 0x114, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for low-speed channel %s">,
    ], "">,
    Register<"LSCH6_CONF0", 0x118, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for low speed channel0.">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when low speed channel0 is off.">,
      Field<"PARA_UP", 4, 1, ReadWrite, "This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.">,
    ], "">,
    Register<"LSCH6_HPOINT", 0x11c, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]">,
    ], "">,
    Register<"LSCH6_DUTY", 0x120, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for low speed channel0.">,
    ], "">,
    Register<"LSCH6_CONF1", 0x124, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for low speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for low speed channel6.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"LSCH6_DUTY_R", 0x128, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for low-speed channel %s">,
    ], "">,
    Register<"LSCH7_CONF0", 0x12c, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "This is the output enable control bit for low speed channel0.">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "This bit is used to control the output value when low speed channel0 is off.">,
      Field<"PARA_UP", 4, 1, ReadWrite, "This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.">,
    ], "">,
    Register<"LSCH7_HPOINT", 0x130, 32, [
      Field<"HPOINT", 0, 20, ReadWrite, "The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]">,
    ], "">,
    Register<"LSCH7_DUTY", 0x134, 32, [
      Field<"DUTY", 0, 25, ReadWrite, "This register represents the current duty of the output signal for low speed channel0.">,
    ], "">,
    Register<"LSCH7_CONF1", 0x138, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "This register controls the increase or decrease step scale for low speed channel0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "This register is used to control the num of increased or decreased times for low speed channel6.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.">,
    ], "">,
    Register<"LSCH7_DUTY_R", 0x13c, 32, [
      Field<"DUTY_R", 0, 25, Read, "This register represents the current duty cycle of the output signal for low-speed channel %s">,
    ], "">,
    Register<"HSTIMER0_CONF", 0x140, 32, [
      Field<"DUTY_RES", 0, 5, ReadWrite, "This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.">,
      Field<"DIV_NUM", 5, 18, ReadWrite, "This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.">,
      Field<"PAUSE", 23, 1, ReadWrite, "This bit is used to pause the counter in high speed timer0">,
      Field<"RST", 24, 1, ReadWrite, "This bit is used to reset high speed timer0 the counter will be 0 after reset.">,
      Field<"TICK_SEL", 25, 1, ReadWrite, "This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick">,
    ], "">,
    Register<"HSTIMER0_VALUE", 0x144, 32, [
      Field<"CNT", 0, 20, Read, "software can read this register to get the current counter value in high speed timer0">,
    ], "">,
    Register<"HSTIMER1_CONF", 0x148, 32, [
      Field<"DUTY_RES", 0, 5, ReadWrite, "This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.">,
      Field<"DIV_NUM", 5, 18, ReadWrite, "This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.">,
      Field<"PAUSE", 23, 1, ReadWrite, "This bit is used to pause the counter in high speed timer0">,
      Field<"RST", 24, 1, ReadWrite, "This bit is used to reset high speed timer0 the counter will be 0 after reset.">,
      Field<"TICK_SEL", 25, 1, ReadWrite, "This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick">,
    ], "">,
    Register<"HSTIMER1_VALUE", 0x14c, 32, [
      Field<"CNT", 0, 20, Read, "software can read this register to get the current counter value in high speed timer0">,
    ], "">,
    Register<"HSTIMER2_CONF", 0x150, 32, [
      Field<"DUTY_RES", 0, 5, ReadWrite, "This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.">,
      Field<"DIV_NUM", 5, 18, ReadWrite, "This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.">,
      Field<"PAUSE", 23, 1, ReadWrite, "This bit is used to pause the counter in high speed timer0">,
      Field<"RST", 24, 1, ReadWrite, "This bit is used to reset high speed timer0 the counter will be 0 after reset.">,
      Field<"TICK_SEL", 25, 1, ReadWrite, "This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick">,
    ], "">,
    Register<"HSTIMER2_VALUE", 0x154, 32, [
      Field<"CNT", 0, 20, Read, "software can read this register to get the current counter value in high speed timer0">,
    ], "">,
    Register<"HSTIMER3_CONF", 0x158, 32, [
      Field<"DUTY_RES", 0, 5, ReadWrite, "This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.">,
      Field<"DIV_NUM", 5, 18, ReadWrite, "This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.">,
      Field<"PAUSE", 23, 1, ReadWrite, "This bit is used to pause the counter in high speed timer0">,
      Field<"RST", 24, 1, ReadWrite, "This bit is used to reset high speed timer0 the counter will be 0 after reset.">,
      Field<"TICK_SEL", 25, 1, ReadWrite, "This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick">,
    ], "">,
    Register<"HSTIMER3_VALUE", 0x15c, 32, [
      Field<"CNT", 0, 20, Read, "software can read this register to get the current counter value in high speed timer0">,
    ], "">,
    Register<"LSTIMER0_CONF", 0x160, 32, [
      Field<"DUTY_RES", 0, 5, ReadWrite, "This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.">,
      Field<"DIV_NUM", 5, 18, ReadWrite, "This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.">,
      Field<"PAUSE", 23, 1, ReadWrite, "This bit is used to pause the counter in low speed timer0.">,
      Field<"RST", 24, 1, ReadWrite, "This bit is used to reset low speed timer0 the counter will be 0 after reset.">,
      Field<"TICK_SEL", 25, 1, ReadWrite, "This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick">,
      Field<"PARA_UP", 26, 1, ReadWrite, "Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.">,
    ], "">,
    Register<"LSTIMER0_VALUE", 0x164, 32, [
      Field<"CNT", 0, 20, Read, "software can read this register to get the current counter value in low speed timer0.">,
    ], "">,
    Register<"LSTIMER1_CONF", 0x168, 32, [
      Field<"DUTY_RES", 0, 5, ReadWrite, "This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.">,
      Field<"DIV_NUM", 5, 18, ReadWrite, "This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.">,
      Field<"PAUSE", 23, 1, ReadWrite, "This bit is used to pause the counter in low speed timer0.">,
      Field<"RST", 24, 1, ReadWrite, "This bit is used to reset low speed timer0 the counter will be 0 after reset.">,
      Field<"TICK_SEL", 25, 1, ReadWrite, "This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick">,
      Field<"PARA_UP", 26, 1, ReadWrite, "Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.">,
    ], "">,
    Register<"LSTIMER1_VALUE", 0x16c, 32, [
      Field<"CNT", 0, 20, Read, "software can read this register to get the current counter value in low speed timer0.">,
    ], "">,
    Register<"LSTIMER2_CONF", 0x170, 32, [
      Field<"DUTY_RES", 0, 5, ReadWrite, "This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.">,
      Field<"DIV_NUM", 5, 18, ReadWrite, "This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.">,
      Field<"PAUSE", 23, 1, ReadWrite, "This bit is used to pause the counter in low speed timer0.">,
      Field<"RST", 24, 1, ReadWrite, "This bit is used to reset low speed timer0 the counter will be 0 after reset.">,
      Field<"TICK_SEL", 25, 1, ReadWrite, "This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick">,
      Field<"PARA_UP", 26, 1, ReadWrite, "Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.">,
    ], "">,
    Register<"LSTIMER2_VALUE", 0x174, 32, [
      Field<"CNT", 0, 20, Read, "software can read this register to get the current counter value in low speed timer0.">,
    ], "">,
    Register<"LSTIMER3_CONF", 0x178, 32, [
      Field<"DUTY_RES", 0, 5, ReadWrite, "This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.">,
      Field<"DIV_NUM", 5, 18, ReadWrite, "This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.">,
      Field<"PAUSE", 23, 1, ReadWrite, "This bit is used to pause the counter in low speed timer0.">,
      Field<"RST", 24, 1, ReadWrite, "This bit is used to reset low speed timer0 the counter will be 0 after reset.">,
      Field<"TICK_SEL", 25, 1, ReadWrite, "This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick">,
      Field<"PARA_UP", 26, 1, ReadWrite, "Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.">,
    ], "">,
    Register<"LSTIMER3_VALUE", 0x17c, 32, [
      Field<"CNT", 0, 20, Read, "software can read this register to get the current counter value in low speed timer0.">,
    ], "">,
    Register<"INT_RAW", 0x180, 32, [
      Field<"HSTIMER0_OVF_INT_RAW", 0, 1, Read, "The interrupt raw bit for high speed channel0 counter overflow.">,
      Field<"HSTIMER1_OVF_INT_RAW", 1, 1, Read, "The interrupt raw bit for high speed channel1 counter overflow.">,
      Field<"HSTIMER2_OVF_INT_RAW", 2, 1, Read, "The interrupt raw bit for high speed channel2 counter overflow.">,
      Field<"HSTIMER3_OVF_INT_RAW", 3, 1, Read, "The interrupt raw bit for high speed channel3 counter overflow.">,
      Field<"LSTIMER0_OVF_INT_RAW", 4, 1, Read, "The interrupt raw bit for low speed channel0 counter overflow.">,
      Field<"LSTIMER1_OVF_INT_RAW", 5, 1, Read, "The interrupt raw bit for low speed channel1 counter overflow.">,
      Field<"LSTIMER2_OVF_INT_RAW", 6, 1, Read, "The interrupt raw bit for low speed channel2 counter overflow.">,
      Field<"LSTIMER3_OVF_INT_RAW", 7, 1, Read, "The interrupt raw bit for low speed channel3 counter overflow.">,
      Field<"DUTY_CHNG_END_HSCH0_INT_RAW", 8, 1, Read, "The interrupt raw bit for high speed channel 0 duty change done.">,
      Field<"DUTY_CHNG_END_HSCH1_INT_RAW", 9, 1, Read, "The interrupt raw bit for high speed channel 1 duty change done.">,
      Field<"DUTY_CHNG_END_HSCH2_INT_RAW", 10, 1, Read, "The interrupt raw bit for high speed channel 2 duty change done.">,
      Field<"DUTY_CHNG_END_HSCH3_INT_RAW", 11, 1, Read, "The interrupt raw bit for high speed channel 3 duty change done.">,
      Field<"DUTY_CHNG_END_HSCH4_INT_RAW", 12, 1, Read, "The interrupt raw bit for high speed channel 4 duty change done.">,
      Field<"DUTY_CHNG_END_HSCH5_INT_RAW", 13, 1, Read, "The interrupt raw bit for high speed channel 5 duty change done.">,
      Field<"DUTY_CHNG_END_HSCH6_INT_RAW", 14, 1, Read, "The interrupt raw bit for high speed channel 6 duty change done.">,
      Field<"DUTY_CHNG_END_HSCH7_INT_RAW", 15, 1, Read, "The interrupt raw bit for high speed channel 7 duty change done.">,
      Field<"DUTY_CHNG_END_LSCH0_INT_RAW", 16, 1, Read, "The interrupt raw bit for low speed channel 0 duty change done.">,
      Field<"DUTY_CHNG_END_LSCH1_INT_RAW", 17, 1, Read, "The interrupt raw bit for low speed channel 1 duty change done.">,
      Field<"DUTY_CHNG_END_LSCH2_INT_RAW", 18, 1, Read, "The interrupt raw bit for low speed channel 2 duty change done.">,
      Field<"DUTY_CHNG_END_LSCH3_INT_RAW", 19, 1, Read, "The interrupt raw bit for low speed channel 3 duty change done.">,
      Field<"DUTY_CHNG_END_LSCH4_INT_RAW", 20, 1, Read, "The interrupt raw bit for low speed channel 4 duty change done.">,
      Field<"DUTY_CHNG_END_LSCH5_INT_RAW", 21, 1, Read, "The interrupt raw bit for low speed channel 5 duty change done.">,
      Field<"DUTY_CHNG_END_LSCH6_INT_RAW", 22, 1, Read, "The interrupt raw bit for low speed channel 6 duty change done.">,
      Field<"DUTY_CHNG_END_LSCH7_INT_RAW", 23, 1, Read, "The interrupt raw bit for low speed channel 7 duty change done.">,
    ], "">,
    Register<"INT_ST", 0x184, 32, [
      Field<"HSTIMER0_OVF_INT_ST", 0, 1, Read, "The interrupt status bit for high speed channel0 counter overflow event.">,
      Field<"HSTIMER1_OVF_INT_ST", 1, 1, Read, "The interrupt status bit for high speed channel1 counter overflow event.">,
      Field<"HSTIMER2_OVF_INT_ST", 2, 1, Read, "The interrupt status bit for high speed channel2 counter overflow event.">,
      Field<"HSTIMER3_OVF_INT_ST", 3, 1, Read, "The interrupt status bit for high speed channel3 counter overflow event.">,
      Field<"LSTIMER0_OVF_INT_ST", 4, 1, Read, "The interrupt status bit for low speed channel0 counter overflow event.">,
      Field<"LSTIMER1_OVF_INT_ST", 5, 1, Read, "The interrupt status bit for low speed channel1 counter overflow event.">,
      Field<"LSTIMER2_OVF_INT_ST", 6, 1, Read, "The interrupt status bit for low speed channel2 counter overflow event.">,
      Field<"LSTIMER3_OVF_INT_ST", 7, 1, Read, "The interrupt status bit for low speed channel3 counter overflow event.">,
      Field<"DUTY_CHNG_END_HSCH0_INT_ST", 8, 1, Read, "The interrupt status bit for high speed channel 0 duty change done event.">,
      Field<"DUTY_CHNG_END_HSCH1_INT_ST", 9, 1, Read, "The interrupt status bit for high speed channel 1 duty change done event.">,
      Field<"DUTY_CHNG_END_HSCH2_INT_ST", 10, 1, Read, "The interrupt status bit for high speed channel 2 duty change done event.">,
      Field<"DUTY_CHNG_END_HSCH3_INT_ST", 11, 1, Read, "The interrupt status bit for high speed channel 3 duty change done event.">,
      Field<"DUTY_CHNG_END_HSCH4_INT_ST", 12, 1, Read, "The interrupt status bit for high speed channel 4 duty change done event.">,
      Field<"DUTY_CHNG_END_HSCH5_INT_ST", 13, 1, Read, "The interrupt status bit for high speed channel 5 duty change done event.">,
      Field<"DUTY_CHNG_END_HSCH6_INT_ST", 14, 1, Read, "The interrupt status bit for high speed channel 6 duty change done event.">,
      Field<"DUTY_CHNG_END_HSCH7_INT_ST", 15, 1, Read, "The interrupt status bit for high speed channel 7 duty change done event.">,
      Field<"DUTY_CHNG_END_LSCH0_INT_ST", 16, 1, Read, "The interrupt status bit for low speed channel 0 duty change done event.">,
      Field<"DUTY_CHNG_END_LSCH1_INT_ST", 17, 1, Read, "The interrupt status bit for low speed channel 1 duty change done event.">,
      Field<"DUTY_CHNG_END_LSCH2_INT_ST", 18, 1, Read, "The interrupt status bit for low speed channel 2 duty change done event.">,
      Field<"DUTY_CHNG_END_LSCH3_INT_ST", 19, 1, Read, "The interrupt status bit for low speed channel 3 duty change done event.">,
      Field<"DUTY_CHNG_END_LSCH4_INT_ST", 20, 1, Read, "The interrupt status bit for low speed channel 4 duty change done event.">,
      Field<"DUTY_CHNG_END_LSCH5_INT_ST", 21, 1, Read, "The interrupt status bit for low speed channel 5 duty change done event.">,
      Field<"DUTY_CHNG_END_LSCH6_INT_ST", 22, 1, Read, "The interrupt status bit for low speed channel 6 duty change done event.">,
      Field<"DUTY_CHNG_END_LSCH7_INT_ST", 23, 1, Read, "The interrupt status bit for low speed channel 7 duty change done event">,
    ], "">,
    Register<"INT_ENA", 0x188, 32, [
      Field<"HSTIMER0_OVF_INT_ENA", 0, 1, ReadWrite, "The interrupt enable bit for high speed channel0 counter overflow interrupt.">,
      Field<"HSTIMER1_OVF_INT_ENA", 1, 1, ReadWrite, "The interrupt enable bit for high speed channel1 counter overflow interrupt.">,
      Field<"HSTIMER2_OVF_INT_ENA", 2, 1, ReadWrite, "The interrupt enable bit for high speed channel2 counter overflow interrupt.">,
      Field<"HSTIMER3_OVF_INT_ENA", 3, 1, ReadWrite, "The interrupt enable bit for high speed channel3 counter overflow interrupt.">,
      Field<"LSTIMER0_OVF_INT_ENA", 4, 1, ReadWrite, "The interrupt enable bit for low speed channel0 counter overflow interrupt.">,
      Field<"LSTIMER1_OVF_INT_ENA", 5, 1, ReadWrite, "The interrupt enable bit for low speed channel1 counter overflow interrupt.">,
      Field<"LSTIMER2_OVF_INT_ENA", 6, 1, ReadWrite, "The interrupt enable bit for low speed channel2 counter overflow interrupt.">,
      Field<"LSTIMER3_OVF_INT_ENA", 7, 1, ReadWrite, "The interrupt enable bit for low speed channel3 counter overflow interrupt.">,
      Field<"DUTY_CHNG_END_HSCH0_INT_ENA", 8, 1, ReadWrite, "The interrupt enable bit for high speed channel 0 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH1_INT_ENA", 9, 1, ReadWrite, "The interrupt enable bit for high speed channel 1 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH2_INT_ENA", 10, 1, ReadWrite, "The interrupt enable bit for high speed channel 2 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH3_INT_ENA", 11, 1, ReadWrite, "The interrupt enable bit for high speed channel 3 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH4_INT_ENA", 12, 1, ReadWrite, "The interrupt enable bit for high speed channel 4 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH5_INT_ENA", 13, 1, ReadWrite, "The interrupt enable bit for high speed channel 5 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH6_INT_ENA", 14, 1, ReadWrite, "The interrupt enable bit for high speed channel 6 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH7_INT_ENA", 15, 1, ReadWrite, "The interrupt enable bit for high speed channel 7 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH0_INT_ENA", 16, 1, ReadWrite, "The interrupt enable bit for low speed channel 0 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH1_INT_ENA", 17, 1, ReadWrite, "The interrupt enable bit for low speed channel 1 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH2_INT_ENA", 18, 1, ReadWrite, "The interrupt enable bit for low speed channel 2 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH3_INT_ENA", 19, 1, ReadWrite, "The interrupt enable bit for low speed channel 3 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH4_INT_ENA", 20, 1, ReadWrite, "The interrupt enable bit for low speed channel 4 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH5_INT_ENA", 21, 1, ReadWrite, "The interrupt enable bit for low speed channel 5 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH6_INT_ENA", 22, 1, ReadWrite, "The interrupt enable bit for low speed channel 6 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH7_INT_ENA", 23, 1, ReadWrite, "The interrupt enable bit for low speed channel 7 duty change done interrupt.">,
    ], "">,
    Register<"INT_CLR", 0x18c, 32, [
      Field<"HSTIMER0_OVF_INT_CLR", 0, 1, Write, "Set this bit to clear high speed channel0 counter overflow interrupt.">,
      Field<"HSTIMER1_OVF_INT_CLR", 1, 1, Write, "Set this bit to clear high speed channel1 counter overflow interrupt.">,
      Field<"HSTIMER2_OVF_INT_CLR", 2, 1, Write, "Set this bit to clear high speed channel2 counter overflow interrupt.">,
      Field<"HSTIMER3_OVF_INT_CLR", 3, 1, Write, "Set this bit to clear high speed channel3 counter overflow interrupt.">,
      Field<"LSTIMER0_OVF_INT_CLR", 4, 1, Write, "Set this bit to clear low speed channel0 counter overflow interrupt.">,
      Field<"LSTIMER1_OVF_INT_CLR", 5, 1, Write, "Set this bit to clear low speed channel1 counter overflow interrupt.">,
      Field<"LSTIMER2_OVF_INT_CLR", 6, 1, Write, "Set this bit to clear low speed channel2 counter overflow interrupt.">,
      Field<"LSTIMER3_OVF_INT_CLR", 7, 1, Write, "Set this bit to clear low speed channel3 counter overflow interrupt.">,
      Field<"DUTY_CHNG_END_HSCH0_INT_CLR", 8, 1, Write, "Set this bit to clear high speed channel 0 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH1_INT_CLR", 9, 1, Write, "Set this bit to clear high speed channel 1 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH2_INT_CLR", 10, 1, Write, "Set this bit to clear high speed channel 2 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH3_INT_CLR", 11, 1, Write, "Set this bit to clear high speed channel 3 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH4_INT_CLR", 12, 1, Write, "Set this bit to clear high speed channel 4 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH5_INT_CLR", 13, 1, Write, "Set this bit to clear high speed channel 5 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH6_INT_CLR", 14, 1, Write, "Set this bit to clear high speed channel 6 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_HSCH7_INT_CLR", 15, 1, Write, "Set this bit to clear high speed channel 7 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH0_INT_CLR", 16, 1, Write, "Set this bit to clear low speed channel 0 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH1_INT_CLR", 17, 1, Write, "Set this bit to clear low speed channel 1 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH2_INT_CLR", 18, 1, Write, "Set this bit to clear low speed channel 2 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH3_INT_CLR", 19, 1, Write, "Set this bit to clear low speed channel 3 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH4_INT_CLR", 20, 1, Write, "Set this bit to clear low speed channel 4 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH5_INT_CLR", 21, 1, Write, "Set this bit to clear low speed channel 5 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH6_INT_CLR", 22, 1, Write, "Set this bit to clear low speed channel 6 duty change done interrupt.">,
      Field<"DUTY_CHNG_END_LSCH7_INT_CLR", 23, 1, Write, "Set this bit to clear low speed channel 7 duty change done interrupt.">,
    ], "">,
    Register<"CONF", 0x190, 32, [
      Field<"APB_CLK_SEL", 0, 1, ReadWrite, "This bit is used to set the frequency of slow_clk. 1'b1:80mhz 1'b0:8mhz">,
    ], "">,
    Register<"DATE", 0x1fc, 32, [
      Field<"DATE", 0, 32, ReadWrite, "This register represents the version .">,
    ], "">,
  ];
}

class LEDCInstance<string Name, int Base> : PeripheralInstance<Name, Base, LEDCPeripheral>;
def LEDC : LEDCInstance<"LEDC", 0x3ff59000>;

#endif // _PERIPHERALS_LEDC_TD
