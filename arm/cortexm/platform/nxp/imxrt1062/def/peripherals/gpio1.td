#ifndef _PERIPHERALS_GPIO1_TD
#define _PERIPHERALS_GPIO1_TD

include "base.td"

def GPIO1Peripheral : PeripheralType<"GPIO1", "GPIO"> {
  let accessWidth = 32;
  let registers = [
    Register<"DR", 0x0, 32, [
      Field<"DR", 0, 32, ReadWrite, "DR">,
    ], "GPIO data register">,
    Register<"GDIR", 0x4, 32, [
      Field<"GDIR", 0, 32, ReadWrite, "GDIR">,
    ], "GPIO direction register">,
    Register<"PSR", 0x8, 32, [
      Field<"PSR", 0, 32, Read, "PSR">,
    ], "GPIO pad status register">,
    Register<"ICR1", 0xc, 32, [
      Field<"ICR0", 0, 2, ReadWrite, "ICR0", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR1", 2, 2, ReadWrite, "ICR1", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR2", 4, 2, ReadWrite, "ICR2", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR3", 6, 2, ReadWrite, "ICR3", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR4", 8, 2, ReadWrite, "ICR4", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR5", 10, 2, ReadWrite, "ICR5", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR6", 12, 2, ReadWrite, "ICR6", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR7", 14, 2, ReadWrite, "ICR7", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR8", 16, 2, ReadWrite, "ICR8", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR9", 18, 2, ReadWrite, "ICR9", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR10", 20, 2, ReadWrite, "ICR10", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR11", 22, 2, ReadWrite, "ICR11", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR12", 24, 2, ReadWrite, "ICR12", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR13", 26, 2, ReadWrite, "ICR13", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR14", 28, 2, ReadWrite, "ICR14", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR15", 30, 2, ReadWrite, "ICR15", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
    ], "GPIO interrupt configuration register1">,
    Register<"ICR2", 0x10, 32, [
      Field<"ICR16", 0, 2, ReadWrite, "ICR16", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR17", 2, 2, ReadWrite, "ICR17", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR18", 4, 2, ReadWrite, "ICR18", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR19", 6, 2, ReadWrite, "ICR19", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR20", 8, 2, ReadWrite, "ICR20", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR21", 10, 2, ReadWrite, "ICR21", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR22", 12, 2, ReadWrite, "ICR22", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR23", 14, 2, ReadWrite, "ICR23", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR24", 16, 2, ReadWrite, "ICR24", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR25", 18, 2, ReadWrite, "ICR25", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR26", 20, 2, ReadWrite, "ICR26", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR27", 22, 2, ReadWrite, "ICR27", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR28", 24, 2, ReadWrite, "ICR28", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR29", 26, 2, ReadWrite, "ICR29", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR30", 28, 2, ReadWrite, "ICR30", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
      Field<"ICR31", 30, 2, ReadWrite, "ICR31", [
        Enum<"LOW_LEVEL", 0, "Interrupt n is low-level sensitive.">,
        Enum<"HIGH_LEVEL", 1, "Interrupt n is high-level sensitive.">,
        Enum<"RISING_EDGE", 2, "Interrupt n is rising-edge sensitive.">,
        Enum<"FALLING_EDGE", 3, "Interrupt n is falling-edge sensitive.">,
      ]>,
    ], "GPIO interrupt configuration register2">,
    Register<"IMR", 0x14, 32, [
      Field<"IMR", 0, 32, ReadWrite, "IMR">,
    ], "GPIO interrupt mask register">,
    Register<"ISR", 0x18, 32, [
      Field<"ISR", 0, 32, ReadWriteOneToClear, "ISR">,
    ], "GPIO interrupt status register">,
    Register<"EDGE_SEL", 0x1c, 32, [
      Field<"GPIO_EDGE_SEL", 0, 32, ReadWrite, "GPIO_EDGE_SEL">,
    ], "GPIO edge select register">,
    Register<"DR_SET", 0x84, 32, [
      Field<"DR_SET", 0, 32, Write, "DR_SET">,
    ], "GPIO data register SET">,
    Register<"DR_CLEAR", 0x88, 32, [
      Field<"DR_CLEAR", 0, 32, Write, "DR_CLEAR">,
    ], "GPIO data register CLEAR">,
    Register<"DR_TOGGLE", 0x8c, 32, [
      Field<"DR_TOGGLE", 0, 32, Write, "DR_TOGGLE">,
    ], "GPIO data register TOGGLE">,
  ];
}

class GPIO1Instance<string Name, int Base> : PeripheralInstance<Name, Base, GPIO1Peripheral>;
def GPIO5 : GPIO1Instance<"GPIO5", 0x400c0000>;
def GPIO1 : GPIO1Instance<"GPIO1", 0x401b8000>;
def GPIO2 : GPIO1Instance<"GPIO2", 0x401bc000>;
def GPIO3 : GPIO1Instance<"GPIO3", 0x401c0000>;
def GPIO4 : GPIO1Instance<"GPIO4", 0x401c4000>;
def GPIO6 : GPIO1Instance<"GPIO6", 0x42000000>;
def GPIO7 : GPIO1Instance<"GPIO7", 0x42004000>;
def GPIO8 : GPIO1Instance<"GPIO8", 0x42008000>;
def GPIO9 : GPIO1Instance<"GPIO9", 0x4200c000>;

#endif // _PERIPHERALS_GPIO1_TD
