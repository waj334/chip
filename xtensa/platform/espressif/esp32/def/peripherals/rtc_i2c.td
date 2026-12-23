#ifndef _PERIPHERALS_RTC_I2C_TD
#define _PERIPHERALS_RTC_I2C_TD

include "base.td"

def RTC_I2CPeripheral : PeripheralType<"RTC_I2C", "Low-power I2C (Inter-Integrated Circuit) Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCL_LOW_PERIOD", 0x0, 32, [
      Field<"SCL_LOW_PERIOD", 0, 25, ReadWrite, "number of cycles that scl == 0">,
    ], "">,
    Register<"CTRL", 0x4, 32, [
      Field<"SDA_FORCE_OUT", 0, 1, ReadWrite, "SDA is push-pull (1) or open-drain (0)">,
      Field<"SCL_FORCE_OUT", 1, 1, ReadWrite, "SCL is push-pull (1) or open-drain (0)">,
      Field<"MS_MODE", 4, 1, ReadWrite, "Master (1) or slave (0)">,
      Field<"TRANS_START", 5, 1, ReadWrite, "Force to generate start condition">,
      Field<"TX_LSB_FIRST", 6, 1, ReadWrite, "Send LSB first">,
      Field<"RX_LSB_FIRST", 7, 1, ReadWrite, "Receive LSB first">,
    ], "">,
    Register<"DEBUG_STATUS", 0x8, 32, [
      Field<"ACK_VAL", 0, 1, ReadWrite, "The value of an acknowledge signal on the bus">,
      Field<"SLAVE_RW", 1, 1, ReadWrite, "When working as a slave, the value of R/W bit received">,
      Field<"TIMED_OUT", 2, 1, ReadWrite, "Transfer has timed out">,
      Field<"ARB_LOST", 3, 1, ReadWrite, "When working as a master, lost control of I2C bus">,
      Field<"BUS_BUSY", 4, 1, ReadWrite, "operation is in progress">,
      Field<"SLAVE_ADDR_MATCH", 5, 1, ReadWrite, "When working as a slave, whether address was matched">,
      Field<"BYTE_TRANS", 6, 1, ReadWrite, "8 bit transmit done">,
      Field<"MAIN_STATE", 25, 3, ReadWrite, "state of the main state machine">,
      Field<"SCL_STATE", 28, 3, ReadWrite, "state of SCL state machine">,
    ], "">,
    Register<"TIMEOUT", 0xc, 32, [
      Field<"TIMEOUT", 0, 20, ReadWrite, "Maximum number of FAST_CLK cycles that the transmission can take">,
    ], "">,
    Register<"SLAVE_ADDR", 0x10, 32, [
      Field<"SLAVE_ADDR", 0, 15, ReadWrite, "local slave address">,
      Field<"_10BIT", 31, 1, ReadWrite, "Set if local slave address is 10-bit">,
    ], "">,
    Register<"DATA", 0x1c, 32, [], "">,
    Register<"INT_RAW", 0x20, 32, [
      Field<"SLAVE_TRANS_COMPLETE_INT_RAW", 3, 1, ReadWrite, "Slave accepted 1 byte and address matched">,
      Field<"ARBITRATION_LOST_INT_RAW", 4, 1, ReadWrite, "Master lost arbitration">,
      Field<"MASTER_TRANS_COMPLETE_INT_RAW", 5, 1, ReadWrite>,
      Field<"TRANS_COMPLETE_INT_RAW", 6, 1, ReadWrite, "Stop condition has been detected interrupt raw status">,
      Field<"TIME_OUT_INT_RAW", 7, 1, Read, "time out interrupt raw status">,
    ], "">,
    Register<"INT_CLR", 0x24, 32, [
      Field<"SLAVE_TRANS_COMPLETE_INT_CLR", 4, 1, ReadWrite>,
      Field<"ARBITRATION_LOST_INT_CLR", 5, 1, ReadWrite>,
      Field<"MASTER_TRANS_COMPLETE_INT_CLR", 6, 1, ReadWrite>,
      Field<"TRANS_COMPLETE_INT_CLR", 7, 1, ReadWrite>,
      Field<"TIME_OUT_INT_CLR", 8, 1, Write>,
    ], "">,
    Register<"INT_EN", 0x28, 32, [], "">,
    Register<"INT_ST", 0x2c, 32, [], "">,
    Register<"SDA_DUTY", 0x30, 32, [
      Field<"SDA_DUTY", 0, 20, ReadWrite, "Number of FAST_CLK cycles SDA will switch after falling edge of SCL">,
    ], "">,
    Register<"SCL_HIGH_PERIOD", 0x38, 32, [
      Field<"SCL_HIGH_PERIOD", 0, 20, ReadWrite, "Number of FAST_CLK cycles for SCL to be high">,
    ], "">,
    Register<"SCL_START_PERIOD", 0x40, 32, [
      Field<"SCL_START_PERIOD", 0, 20, ReadWrite, "Number of FAST_CLK cycles to wait before generating start condition">,
    ], "">,
    Register<"SCL_STOP_PERIOD", 0x44, 32, [
      Field<"SCL_STOP_PERIOD", 0, 20, ReadWrite, "Number of FAST_CLK cycles to wait before generating stop condition">,
    ], "">,
    Register<"CMD", 0x48, 32, [
      Field<"VAL", 0, 14, ReadWrite, "Command content">,
      Field<"DONE", 31, 1, ReadWrite, "Bit is set by HW when command is done">,
    ], "">,
  ];
}

class RTC_I2CInstance<string Name, int Base> : PeripheralInstance<Name, Base, RTC_I2CPeripheral>;
def RTC_I2C : RTC_I2CInstance<"RTC_I2C", 0x3ff48c00>;

#endif // _PERIPHERALS_RTC_I2C_TD
