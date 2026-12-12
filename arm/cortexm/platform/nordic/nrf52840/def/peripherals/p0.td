#ifndef _PERIPHERALS_P0_TD
#define _PERIPHERALS_P0_TD

include "base.td"

def P0Peripheral : PeripheralType<"P0", "GPIO Port 1"> {
  let accessWidth = 32;
  let registers = [
    Register<"OUT", 0x504, 32, [
      Field<"PIN0", 0, 1, ReadWrite, "Pin 0", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN1", 1, 1, ReadWrite, "Pin 1", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN2", 2, 1, ReadWrite, "Pin 2", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN3", 3, 1, ReadWrite, "Pin 3", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN4", 4, 1, ReadWrite, "Pin 4", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN5", 5, 1, ReadWrite, "Pin 5", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN6", 6, 1, ReadWrite, "Pin 6", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN7", 7, 1, ReadWrite, "Pin 7", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN8", 8, 1, ReadWrite, "Pin 8", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN9", 9, 1, ReadWrite, "Pin 9", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN10", 10, 1, ReadWrite, "Pin 10", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN11", 11, 1, ReadWrite, "Pin 11", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN12", 12, 1, ReadWrite, "Pin 12", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN13", 13, 1, ReadWrite, "Pin 13", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN14", 14, 1, ReadWrite, "Pin 14", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN15", 15, 1, ReadWrite, "Pin 15", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN16", 16, 1, ReadWrite, "Pin 16", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN17", 17, 1, ReadWrite, "Pin 17", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN18", 18, 1, ReadWrite, "Pin 18", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN19", 19, 1, ReadWrite, "Pin 19", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN20", 20, 1, ReadWrite, "Pin 20", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN21", 21, 1, ReadWrite, "Pin 21", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN22", 22, 1, ReadWrite, "Pin 22", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN23", 23, 1, ReadWrite, "Pin 23", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN24", 24, 1, ReadWrite, "Pin 24", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN25", 25, 1, ReadWrite, "Pin 25", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN26", 26, 1, ReadWrite, "Pin 26", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN27", 27, 1, ReadWrite, "Pin 27", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN28", 28, 1, ReadWrite, "Pin 28", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN29", 29, 1, ReadWrite, "Pin 29", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN30", 30, 1, ReadWrite, "Pin 30", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
      Field<"PIN31", 31, 1, ReadWrite, "Pin 31", [
        Enum<"Low", 0, "Pin driver is low">,
        Enum<"High", 1, "Pin driver is high">,
      ]>,
    ], "Write GPIO port">,
    Register<"OUTSET", 0x508, 32, [
      Field<"PIN0", 0, 1, ReadWriteOneToSet, "Pin 0", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN1", 1, 1, ReadWriteOneToSet, "Pin 1", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN2", 2, 1, ReadWriteOneToSet, "Pin 2", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN3", 3, 1, ReadWriteOneToSet, "Pin 3", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN4", 4, 1, ReadWriteOneToSet, "Pin 4", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN5", 5, 1, ReadWriteOneToSet, "Pin 5", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN6", 6, 1, ReadWriteOneToSet, "Pin 6", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN7", 7, 1, ReadWriteOneToSet, "Pin 7", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN8", 8, 1, ReadWriteOneToSet, "Pin 8", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN9", 9, 1, ReadWriteOneToSet, "Pin 9", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN10", 10, 1, ReadWriteOneToSet, "Pin 10", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN11", 11, 1, ReadWriteOneToSet, "Pin 11", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN12", 12, 1, ReadWriteOneToSet, "Pin 12", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN13", 13, 1, ReadWriteOneToSet, "Pin 13", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN14", 14, 1, ReadWriteOneToSet, "Pin 14", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN15", 15, 1, ReadWriteOneToSet, "Pin 15", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN16", 16, 1, ReadWriteOneToSet, "Pin 16", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN17", 17, 1, ReadWriteOneToSet, "Pin 17", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN18", 18, 1, ReadWriteOneToSet, "Pin 18", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN19", 19, 1, ReadWriteOneToSet, "Pin 19", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN20", 20, 1, ReadWriteOneToSet, "Pin 20", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN21", 21, 1, ReadWriteOneToSet, "Pin 21", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN22", 22, 1, ReadWriteOneToSet, "Pin 22", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN23", 23, 1, ReadWriteOneToSet, "Pin 23", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN24", 24, 1, ReadWriteOneToSet, "Pin 24", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN25", 25, 1, ReadWriteOneToSet, "Pin 25", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN26", 26, 1, ReadWriteOneToSet, "Pin 26", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN27", 27, 1, ReadWriteOneToSet, "Pin 27", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN28", 28, 1, ReadWriteOneToSet, "Pin 28", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN29", 29, 1, ReadWriteOneToSet, "Pin 29", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN30", 30, 1, ReadWriteOneToSet, "Pin 30", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
      Field<"PIN31", 31, 1, ReadWriteOneToSet, "Pin 31", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Set", 1, "Write: a '1' sets the pin high; a '0' has no effect">,
      ]>,
    ], "Set individual bits in GPIO port">,
    Register<"OUTCLR", 0x50c, 32, [
      Field<"PIN0", 0, 1, ReadWriteOneToClear, "Pin 0", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN1", 1, 1, ReadWriteOneToClear, "Pin 1", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN2", 2, 1, ReadWriteOneToClear, "Pin 2", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN3", 3, 1, ReadWriteOneToClear, "Pin 3", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN4", 4, 1, ReadWriteOneToClear, "Pin 4", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN5", 5, 1, ReadWriteOneToClear, "Pin 5", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN6", 6, 1, ReadWriteOneToClear, "Pin 6", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN7", 7, 1, ReadWriteOneToClear, "Pin 7", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN8", 8, 1, ReadWriteOneToClear, "Pin 8", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN9", 9, 1, ReadWriteOneToClear, "Pin 9", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN10", 10, 1, ReadWriteOneToClear, "Pin 10", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN11", 11, 1, ReadWriteOneToClear, "Pin 11", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN12", 12, 1, ReadWriteOneToClear, "Pin 12", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN13", 13, 1, ReadWriteOneToClear, "Pin 13", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN14", 14, 1, ReadWriteOneToClear, "Pin 14", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN15", 15, 1, ReadWriteOneToClear, "Pin 15", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN16", 16, 1, ReadWriteOneToClear, "Pin 16", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN17", 17, 1, ReadWriteOneToClear, "Pin 17", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN18", 18, 1, ReadWriteOneToClear, "Pin 18", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN19", 19, 1, ReadWriteOneToClear, "Pin 19", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN20", 20, 1, ReadWriteOneToClear, "Pin 20", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN21", 21, 1, ReadWriteOneToClear, "Pin 21", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN22", 22, 1, ReadWriteOneToClear, "Pin 22", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN23", 23, 1, ReadWriteOneToClear, "Pin 23", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN24", 24, 1, ReadWriteOneToClear, "Pin 24", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN25", 25, 1, ReadWriteOneToClear, "Pin 25", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN26", 26, 1, ReadWriteOneToClear, "Pin 26", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN27", 27, 1, ReadWriteOneToClear, "Pin 27", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN28", 28, 1, ReadWriteOneToClear, "Pin 28", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN29", 29, 1, ReadWriteOneToClear, "Pin 29", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN30", 30, 1, ReadWriteOneToClear, "Pin 30", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
      Field<"PIN31", 31, 1, ReadWriteOneToClear, "Pin 31", [
        Enum<"Low", 0, "Read: pin driver is low">,
        Enum<"High", 1, "Read: pin driver is high">,
        Enum<"Clear", 1, "Write: a '1' sets the pin low; a '0' has no effect">,
      ]>,
    ], "Clear individual bits in GPIO port">,
    Register<"IN", 0x510, 32, [
      Field<"PIN0", 0, 1, Read, "Pin 0", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN1", 1, 1, Read, "Pin 1", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN2", 2, 1, Read, "Pin 2", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN3", 3, 1, Read, "Pin 3", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN4", 4, 1, Read, "Pin 4", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN5", 5, 1, Read, "Pin 5", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN6", 6, 1, Read, "Pin 6", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN7", 7, 1, Read, "Pin 7", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN8", 8, 1, Read, "Pin 8", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN9", 9, 1, Read, "Pin 9", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN10", 10, 1, Read, "Pin 10", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN11", 11, 1, Read, "Pin 11", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN12", 12, 1, Read, "Pin 12", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN13", 13, 1, Read, "Pin 13", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN14", 14, 1, Read, "Pin 14", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN15", 15, 1, Read, "Pin 15", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN16", 16, 1, Read, "Pin 16", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN17", 17, 1, Read, "Pin 17", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN18", 18, 1, Read, "Pin 18", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN19", 19, 1, Read, "Pin 19", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN20", 20, 1, Read, "Pin 20", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN21", 21, 1, Read, "Pin 21", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN22", 22, 1, Read, "Pin 22", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN23", 23, 1, Read, "Pin 23", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN24", 24, 1, Read, "Pin 24", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN25", 25, 1, Read, "Pin 25", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN26", 26, 1, Read, "Pin 26", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN27", 27, 1, Read, "Pin 27", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN28", 28, 1, Read, "Pin 28", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN29", 29, 1, Read, "Pin 29", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN30", 30, 1, Read, "Pin 30", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
      Field<"PIN31", 31, 1, Read, "Pin 31", [
        Enum<"Low", 0, "Pin input is low">,
        Enum<"High", 1, "Pin input is high">,
      ]>,
    ], "Read GPIO port">,
    Register<"DIR", 0x514, 32, [
      Field<"PIN0", 0, 1, ReadWrite, "Pin 0", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN1", 1, 1, ReadWrite, "Pin 1", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN2", 2, 1, ReadWrite, "Pin 2", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN3", 3, 1, ReadWrite, "Pin 3", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN4", 4, 1, ReadWrite, "Pin 4", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN5", 5, 1, ReadWrite, "Pin 5", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN6", 6, 1, ReadWrite, "Pin 6", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN7", 7, 1, ReadWrite, "Pin 7", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN8", 8, 1, ReadWrite, "Pin 8", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN9", 9, 1, ReadWrite, "Pin 9", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN10", 10, 1, ReadWrite, "Pin 10", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN11", 11, 1, ReadWrite, "Pin 11", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN12", 12, 1, ReadWrite, "Pin 12", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN13", 13, 1, ReadWrite, "Pin 13", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN14", 14, 1, ReadWrite, "Pin 14", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN15", 15, 1, ReadWrite, "Pin 15", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN16", 16, 1, ReadWrite, "Pin 16", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN17", 17, 1, ReadWrite, "Pin 17", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN18", 18, 1, ReadWrite, "Pin 18", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN19", 19, 1, ReadWrite, "Pin 19", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN20", 20, 1, ReadWrite, "Pin 20", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN21", 21, 1, ReadWrite, "Pin 21", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN22", 22, 1, ReadWrite, "Pin 22", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN23", 23, 1, ReadWrite, "Pin 23", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN24", 24, 1, ReadWrite, "Pin 24", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN25", 25, 1, ReadWrite, "Pin 25", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN26", 26, 1, ReadWrite, "Pin 26", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN27", 27, 1, ReadWrite, "Pin 27", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN28", 28, 1, ReadWrite, "Pin 28", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN29", 29, 1, ReadWrite, "Pin 29", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN30", 30, 1, ReadWrite, "Pin 30", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
      Field<"PIN31", 31, 1, ReadWrite, "Pin 31", [
        Enum<"Input", 0, "Pin set as input">,
        Enum<"Output", 1, "Pin set as output">,
      ]>,
    ], "Direction of GPIO pins">,
    Register<"DIRSET", 0x518, 32, [
      Field<"PIN0", 0, 1, ReadWriteOneToSet, "Set as output pin 0", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN1", 1, 1, ReadWriteOneToSet, "Set as output pin 1", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN2", 2, 1, ReadWriteOneToSet, "Set as output pin 2", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN3", 3, 1, ReadWriteOneToSet, "Set as output pin 3", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN4", 4, 1, ReadWriteOneToSet, "Set as output pin 4", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN5", 5, 1, ReadWriteOneToSet, "Set as output pin 5", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN6", 6, 1, ReadWriteOneToSet, "Set as output pin 6", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN7", 7, 1, ReadWriteOneToSet, "Set as output pin 7", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN8", 8, 1, ReadWriteOneToSet, "Set as output pin 8", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN9", 9, 1, ReadWriteOneToSet, "Set as output pin 9", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN10", 10, 1, ReadWriteOneToSet, "Set as output pin 10", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN11", 11, 1, ReadWriteOneToSet, "Set as output pin 11", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN12", 12, 1, ReadWriteOneToSet, "Set as output pin 12", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN13", 13, 1, ReadWriteOneToSet, "Set as output pin 13", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN14", 14, 1, ReadWriteOneToSet, "Set as output pin 14", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN15", 15, 1, ReadWriteOneToSet, "Set as output pin 15", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN16", 16, 1, ReadWriteOneToSet, "Set as output pin 16", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN17", 17, 1, ReadWriteOneToSet, "Set as output pin 17", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN18", 18, 1, ReadWriteOneToSet, "Set as output pin 18", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN19", 19, 1, ReadWriteOneToSet, "Set as output pin 19", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN20", 20, 1, ReadWriteOneToSet, "Set as output pin 20", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN21", 21, 1, ReadWriteOneToSet, "Set as output pin 21", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN22", 22, 1, ReadWriteOneToSet, "Set as output pin 22", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN23", 23, 1, ReadWriteOneToSet, "Set as output pin 23", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN24", 24, 1, ReadWriteOneToSet, "Set as output pin 24", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN25", 25, 1, ReadWriteOneToSet, "Set as output pin 25", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN26", 26, 1, ReadWriteOneToSet, "Set as output pin 26", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN27", 27, 1, ReadWriteOneToSet, "Set as output pin 27", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN28", 28, 1, ReadWriteOneToSet, "Set as output pin 28", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN29", 29, 1, ReadWriteOneToSet, "Set as output pin 29", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN30", 30, 1, ReadWriteOneToSet, "Set as output pin 30", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
      Field<"PIN31", 31, 1, ReadWriteOneToSet, "Set as output pin 31", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Set", 1, "Write: a '1' sets pin to output; a '0' has no effect">,
      ]>,
    ], "DIR set register">,
    Register<"DIRCLR", 0x51c, 32, [
      Field<"PIN0", 0, 1, ReadWriteOneToClear, "Set as input pin 0", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN1", 1, 1, ReadWriteOneToClear, "Set as input pin 1", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN2", 2, 1, ReadWriteOneToClear, "Set as input pin 2", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN3", 3, 1, ReadWriteOneToClear, "Set as input pin 3", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN4", 4, 1, ReadWriteOneToClear, "Set as input pin 4", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN5", 5, 1, ReadWriteOneToClear, "Set as input pin 5", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN6", 6, 1, ReadWriteOneToClear, "Set as input pin 6", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN7", 7, 1, ReadWriteOneToClear, "Set as input pin 7", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN8", 8, 1, ReadWriteOneToClear, "Set as input pin 8", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN9", 9, 1, ReadWriteOneToClear, "Set as input pin 9", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN10", 10, 1, ReadWriteOneToClear, "Set as input pin 10", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN11", 11, 1, ReadWriteOneToClear, "Set as input pin 11", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN12", 12, 1, ReadWriteOneToClear, "Set as input pin 12", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN13", 13, 1, ReadWriteOneToClear, "Set as input pin 13", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN14", 14, 1, ReadWriteOneToClear, "Set as input pin 14", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN15", 15, 1, ReadWriteOneToClear, "Set as input pin 15", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN16", 16, 1, ReadWriteOneToClear, "Set as input pin 16", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN17", 17, 1, ReadWriteOneToClear, "Set as input pin 17", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN18", 18, 1, ReadWriteOneToClear, "Set as input pin 18", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN19", 19, 1, ReadWriteOneToClear, "Set as input pin 19", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN20", 20, 1, ReadWriteOneToClear, "Set as input pin 20", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN21", 21, 1, ReadWriteOneToClear, "Set as input pin 21", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN22", 22, 1, ReadWriteOneToClear, "Set as input pin 22", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN23", 23, 1, ReadWriteOneToClear, "Set as input pin 23", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN24", 24, 1, ReadWriteOneToClear, "Set as input pin 24", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN25", 25, 1, ReadWriteOneToClear, "Set as input pin 25", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN26", 26, 1, ReadWriteOneToClear, "Set as input pin 26", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN27", 27, 1, ReadWriteOneToClear, "Set as input pin 27", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN28", 28, 1, ReadWriteOneToClear, "Set as input pin 28", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN29", 29, 1, ReadWriteOneToClear, "Set as input pin 29", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN30", 30, 1, ReadWriteOneToClear, "Set as input pin 30", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
      Field<"PIN31", 31, 1, ReadWriteOneToClear, "Set as input pin 31", [
        Enum<"Input", 0, "Read: pin set as input">,
        Enum<"Output", 1, "Read: pin set as output">,
        Enum<"Clear", 1, "Write: a '1' sets pin to input; a '0' has no effect">,
      ]>,
    ], "DIR clear register">,
    Register<"LATCH", 0x520, 32, [
      Field<"PIN0", 0, 1, ReadWriteOneToClear, "Status on whether PIN0 has met criteria set in PIN_CNF0.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN1", 1, 1, ReadWriteOneToClear, "Status on whether PIN1 has met criteria set in PIN_CNF1.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN2", 2, 1, ReadWriteOneToClear, "Status on whether PIN2 has met criteria set in PIN_CNF2.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN3", 3, 1, ReadWriteOneToClear, "Status on whether PIN3 has met criteria set in PIN_CNF3.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN4", 4, 1, ReadWriteOneToClear, "Status on whether PIN4 has met criteria set in PIN_CNF4.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN5", 5, 1, ReadWriteOneToClear, "Status on whether PIN5 has met criteria set in PIN_CNF5.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN6", 6, 1, ReadWriteOneToClear, "Status on whether PIN6 has met criteria set in PIN_CNF6.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN7", 7, 1, ReadWriteOneToClear, "Status on whether PIN7 has met criteria set in PIN_CNF7.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN8", 8, 1, ReadWriteOneToClear, "Status on whether PIN8 has met criteria set in PIN_CNF8.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN9", 9, 1, ReadWriteOneToClear, "Status on whether PIN9 has met criteria set in PIN_CNF9.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN10", 10, 1, ReadWriteOneToClear, "Status on whether PIN10 has met criteria set in PIN_CNF10.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN11", 11, 1, ReadWriteOneToClear, "Status on whether PIN11 has met criteria set in PIN_CNF11.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN12", 12, 1, ReadWriteOneToClear, "Status on whether PIN12 has met criteria set in PIN_CNF12.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN13", 13, 1, ReadWriteOneToClear, "Status on whether PIN13 has met criteria set in PIN_CNF13.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN14", 14, 1, ReadWriteOneToClear, "Status on whether PIN14 has met criteria set in PIN_CNF14.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN15", 15, 1, ReadWriteOneToClear, "Status on whether PIN15 has met criteria set in PIN_CNF15.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN16", 16, 1, ReadWriteOneToClear, "Status on whether PIN16 has met criteria set in PIN_CNF16.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN17", 17, 1, ReadWriteOneToClear, "Status on whether PIN17 has met criteria set in PIN_CNF17.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN18", 18, 1, ReadWriteOneToClear, "Status on whether PIN18 has met criteria set in PIN_CNF18.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN19", 19, 1, ReadWriteOneToClear, "Status on whether PIN19 has met criteria set in PIN_CNF19.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN20", 20, 1, ReadWriteOneToClear, "Status on whether PIN20 has met criteria set in PIN_CNF20.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN21", 21, 1, ReadWriteOneToClear, "Status on whether PIN21 has met criteria set in PIN_CNF21.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN22", 22, 1, ReadWriteOneToClear, "Status on whether PIN22 has met criteria set in PIN_CNF22.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN23", 23, 1, ReadWriteOneToClear, "Status on whether PIN23 has met criteria set in PIN_CNF23.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN24", 24, 1, ReadWriteOneToClear, "Status on whether PIN24 has met criteria set in PIN_CNF24.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN25", 25, 1, ReadWriteOneToClear, "Status on whether PIN25 has met criteria set in PIN_CNF25.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN26", 26, 1, ReadWriteOneToClear, "Status on whether PIN26 has met criteria set in PIN_CNF26.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN27", 27, 1, ReadWriteOneToClear, "Status on whether PIN27 has met criteria set in PIN_CNF27.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN28", 28, 1, ReadWriteOneToClear, "Status on whether PIN28 has met criteria set in PIN_CNF28.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN29", 29, 1, ReadWriteOneToClear, "Status on whether PIN29 has met criteria set in PIN_CNF29.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN30", 30, 1, ReadWriteOneToClear, "Status on whether PIN30 has met criteria set in PIN_CNF30.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
      Field<"PIN31", 31, 1, ReadWriteOneToClear, "Status on whether PIN31 has met criteria set in PIN_CNF31.SENSE register. Write '1' to clear.", [
        Enum<"NotLatched", 0, "Criteria has not been met">,
        Enum<"Latched", 1, "Criteria has been met">,
      ]>,
    ], "Latch register indicating what GPIO pins that have met the criteria set in the PIN_CNF[n].SENSE registers">,
    Register<"DETECTMODE", 0x524, 32, [
      Field<"DETECTMODE", 0, 1, ReadWrite, "Select between default DETECT signal behavior and LDETECT mode", [
        Enum<"Default", 0, "DETECT directly connected to PIN DETECT signals">,
        Enum<"LDETECT", 1, "Use the latched LDETECT behavior">,
      ]>,
    ], "Select between default DETECT signal behavior and LDETECT mode">,
    RepeatingRegister<"PIN_CNF", 32, 0x700, 32, [
      Field<"DIR", 0, 1, ReadWrite, "Pin direction. Same physical register as DIR register", [
        Enum<"Input", 0, "Configure pin as an input pin">,
        Enum<"Output", 1, "Configure pin as an output pin">,
      ]>,
      Field<"INPUT", 1, 1, ReadWrite, "Connect or disconnect input buffer", [
        Enum<"Connect", 0, "Connect input buffer">,
        Enum<"Disconnect", 1, "Disconnect input buffer">,
      ]>,
      Field<"PULL", 2, 2, ReadWrite, "Pull configuration", [
        Enum<"Disabled", 0, "No pull">,
        Enum<"Pulldown", 1, "Pull down on pin">,
        Enum<"Pullup", 3, "Pull up on pin">,
      ]>,
      Field<"DRIVE", 8, 3, ReadWrite, "Drive configuration", [
        Enum<"S0S1", 0, "Standard '0', standard '1'">,
        Enum<"H0S1", 1, "High drive '0', standard '1'">,
        Enum<"S0H1", 2, "Standard '0', high drive '1'">,
        Enum<"H0H1", 3, "High drive '0', high 'drive '1''">,
        Enum<"D0S1", 4, "Disconnect '0' standard '1' (normally used for wired-or connections)">,
        Enum<"D0H1", 5, "Disconnect '0', high drive '1' (normally used for wired-or connections)">,
        Enum<"S0D1", 6, "Standard '0'. disconnect '1' (normally used for wired-and connections)">,
        Enum<"H0D1", 7, "High drive '0', disconnect '1' (normally used for wired-and connections)">,
      ]>,
      Field<"SENSE", 16, 2, ReadWrite, "Pin sensing mechanism", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"High", 2, "Sense for high level">,
        Enum<"Low", 3, "Sense for low level">,
      ]>,
    ], "Description collection: Configuration of GPIO pins">,
  ];
}

class P0Instance<string Name, int Base> : PeripheralInstance<Name, Base, P0Peripheral>;
def P0 : P0Instance<"P0", 0x50000000>;
def P1 : P0Instance<"P1", 0x50000300>;

#endif // _PERIPHERALS_P0_TD
