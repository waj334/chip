#ifndef _PERIPHERALS_OTP_TD
#define _PERIPHERALS_OTP_TD

include "base.td"

def OTPPeripheral : PeripheralType<"OTP", "SNPS OTP control IF (SBPI and RPi wrapper control)"> {
  let accessWidth = 32;
  let registers = [
    Register<"SW_LOCK0", 0x0, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 0. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK1", 0x4, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 1. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK2", 0x8, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 2. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK3", 0xc, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 3. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK4", 0x10, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 4. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK5", 0x14, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 5. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK6", 0x18, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 6. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK7", 0x1c, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 7. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK8", 0x20, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 8. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK9", 0x24, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 9. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK10", 0x28, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 10. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK11", 0x2c, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 11. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK12", 0x30, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 12. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK13", 0x34, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 13. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK14", 0x38, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 14. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK15", 0x3c, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 15. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK16", 0x40, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 16. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK17", 0x44, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 17. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK18", 0x48, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 18. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK19", 0x4c, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 19. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK20", 0x50, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 20. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK21", 0x54, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 21. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK22", 0x58, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 22. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK23", 0x5c, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 23. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK24", 0x60, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 24. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK25", 0x64, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 25. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK26", 0x68, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 26. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK27", 0x6c, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 27. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK28", 0x70, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 28. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK29", 0x74, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 29. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK30", 0x78, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 30. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK31", 0x7c, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 31. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK32", 0x80, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 32. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK33", 0x84, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 33. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK34", 0x88, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 34. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK35", 0x8c, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 35. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK36", 0x90, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 36. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK37", 0x94, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 37. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK38", 0x98, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 38. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK39", 0x9c, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 39. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK40", 0xa0, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 40. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK41", 0xa4, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 41. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK42", 0xa8, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 42. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK43", 0xac, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 43. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK44", 0xb0, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 44. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK45", 0xb4, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 45. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK46", 0xb8, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 46. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK47", 0xbc, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 47. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK48", 0xc0, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 48. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK49", 0xc4, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 49. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK50", 0xc8, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 50. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK51", 0xcc, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 51. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK52", 0xd0, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 52. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK53", 0xd4, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 53. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK54", 0xd8, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 54. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK55", 0xdc, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 55. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK56", 0xe0, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 56. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK57", 0xe4, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 57. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK58", 0xe8, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 58. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK59", 0xec, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 59. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK60", 0xf0, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 60. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK61", 0xf4, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 61. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK62", 0xf8, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 62. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SW_LOCK63", 0xfc, 32, [
      Field<"SEC", 0, 2, ReadWrite, "Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
      Field<"NSEC", 2, 2, ReadWrite, "Non-secure lock status. Writes are OR'd with the current value.", [
        Enum<"read_write", 0>,
        Enum<"read_only", 1>,
        Enum<"inaccessible", 3>,
      ]>,
    ], "Software lock register for page 63. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.">,
    Register<"SBPI_INSTR", 0x100, 32, [
      Field<"SHORT_WDATA", 0, 8, ReadWrite, "wdata to be used only when payload_size_m1=0">,
      Field<"CMD", 8, 8, ReadWrite>,
      Field<"TARGET", 16, 8, ReadWrite, "Instruction target, it can be PMC (0x3a) or DAP (0x02)">,
      Field<"PAYLOAD_SIZE_M1", 24, 4, ReadWrite, "Instruction payload size in bytes minus 1">,
      Field<"HAS_PAYLOAD", 28, 1, ReadWrite, "Instruction has payload (data to be written or to be read)">,
      Field<"IS_WR", 29, 1, ReadWrite, "Payload type is write">,
      Field<"EXEC", 30, 1, ReadWriteOneToSet, "Execute instruction">,
    ], "Dispatch instructions to the SBPI interface, used for programming the OTP fuses.">,
    Register<"SBPI_WDATA_0", 0x104, 32, [
      Field<"SBPI_WDATA_0", 0, 32, ReadWrite>,
    ], "SBPI write payload bytes 3..0">,
    Register<"SBPI_WDATA_1", 0x108, 32, [
      Field<"SBPI_WDATA_1", 0, 32, ReadWrite>,
    ], "SBPI write payload bytes 7..4">,
    Register<"SBPI_WDATA_2", 0x10c, 32, [
      Field<"SBPI_WDATA_2", 0, 32, ReadWrite>,
    ], "SBPI write payload bytes 11..8">,
    Register<"SBPI_WDATA_3", 0x110, 32, [
      Field<"SBPI_WDATA_3", 0, 32, ReadWrite>,
    ], "SBPI write payload bytes 15..12">,
    Register<"SBPI_RDATA_0", 0x114, 32, [
      Field<"SBPI_RDATA_0", 0, 32, Read>,
    ], "Read payload bytes 3..0. Once read, the data in the register will automatically clear to 0.">,
    Register<"SBPI_RDATA_1", 0x118, 32, [
      Field<"SBPI_RDATA_1", 0, 32, Read>,
    ], "Read payload bytes 7..4. Once read, the data in the register will automatically clear to 0.">,
    Register<"SBPI_RDATA_2", 0x11c, 32, [
      Field<"SBPI_RDATA_2", 0, 32, Read>,
    ], "Read payload bytes 11..8. Once read, the data in the register will automatically clear to 0.">,
    Register<"SBPI_RDATA_3", 0x120, 32, [
      Field<"SBPI_RDATA_3", 0, 32, Read>,
    ], "Read payload bytes 15..12. Once read, the data in the register will automatically clear to 0.">,
    Register<"SBPI_STATUS", 0x124, 32, [
      Field<"RDATA_VLD", 0, 1, ReadWriteOneToClear, "Read command has returned data">,
      Field<"INSTR_DONE", 4, 1, ReadWriteOneToClear, "Last instruction done">,
      Field<"INSTR_MISS", 8, 1, ReadWriteOneToClear, "Last instruction missed (dropped), as the previous has not finished running">,
      Field<"FLAG", 12, 1, Read, "SBPI flag">,
      Field<"MISO", 16, 8, Read, "SBPI MISO (master in - slave out): response from SBPI">,
    ], "">,
    Register<"USR", 0x128, 32, [
      Field<"DCTRL", 0, 1, ReadWrite, "1 enables USER interface; 0 disables USER interface (enables SBPI). This bit must be cleared before performing any SBPI access, such as when programming the OTP. The APB data read interface (USER interface) will be inaccessible during this time, and will return a bus error if any read is attempted.">,
      Field<"PD", 4, 1, ReadWrite, "Power-down; 1 disables current reference. Must be 0 to read data from the OTP.">,
    ], "Controls for APB data read interface (USER interface)">,
    Register<"DBG", 0x12c, 32, [
      Field<"PSM_DONE", 0, 1, Read, "PSM done status flag">,
      Field<"BOOT_DONE", 1, 1, Read, "PSM boot done status flag">,
      Field<"ROSC_UP_SEEN", 2, 1, ReadWriteOneToClear, "Ring oscillator was seen up and running">,
      Field<"ROSC_UP", 3, 1, Read, "Ring oscillator is up and running">,
      Field<"PSM_STATE", 4, 4, Read, "Monitor the PSM FSM's state">,
      Field<"CUSTOMER_RMA_FLAG", 12, 1, Read, "The chip is in RMA mode">,
    ], "Debug for OTP power-on state machine">,
    Register<"BIST", 0x134, 32, [
      Field<"CNT", 0, 13, Read, "Number of locations that have at least one leaky bit. Note: This count is true only if the BIST was initiated without the fix option.">,
      Field<"CNT_MAX", 16, 12, ReadWrite, "The cnt_fail flag will be set if the number of leaky locations exceeds this number">,
      Field<"CNT_ENA", 28, 1, ReadWrite, "Enable the counter before the BIST function is initiated">,
      Field<"CNT_CLR", 29, 1, ReadWriteOneToSet, "Clear counter before use">,
      Field<"CNT_FAIL", 30, 1, Read, "Flag if the count of address locations with at least one leaky bit exceeds cnt_max">,
    ], "During BIST, count address locations that have at least one leaky bit">,
    Register<"CRT_KEY_W0", 0x138, 32, [
      Field<"CRT_KEY_W0", 0, 32, Write>,
    ], "Word 0 (bits 31..0) of the key. Write only, read returns 0x0">,
    Register<"CRT_KEY_W1", 0x13c, 32, [
      Field<"CRT_KEY_W1", 0, 32, Write>,
    ], "Word 1 (bits 63..32) of the key. Write only, read returns 0x0">,
    Register<"CRT_KEY_W2", 0x140, 32, [
      Field<"CRT_KEY_W2", 0, 32, Write>,
    ], "Word 2 (bits 95..64) of the key. Write only, read returns 0x0">,
    Register<"CRT_KEY_W3", 0x144, 32, [
      Field<"CRT_KEY_W3", 0, 32, Write>,
    ], "Word 3 (bits 127..96) of the key. Write only, read returns 0x0">,
    Register<"CRITICAL", 0x148, 32, [
      Field<"SECURE_BOOT_ENABLE", 0, 1, Read>,
      Field<"SECURE_DEBUG_DISABLE", 1, 1, Read>,
      Field<"DEBUG_DISABLE", 2, 1, Read>,
      Field<"DEFAULT_ARCHSEL", 3, 1, Read>,
      Field<"GLITCH_DETECTOR_ENABLE", 4, 1, Read>,
      Field<"GLITCH_DETECTOR_SENS", 5, 2, Read>,
      Field<"ARM_DISABLE", 16, 1, Read>,
      Field<"RISCV_DISABLE", 17, 1, Read>,
    ], "Quickly check values of critical flags read during boot up">,
    Register<"KEY_VALID", 0x14c, 32, [
      Field<"KEY_VALID", 0, 8, Read>,
    ], "Which keys were valid (enrolled) at boot time">,
    Register<"DEBUGEN", 0x150, 32, [
      Field<"PROC0", 0, 1, ReadWrite, "Enable core 0's Mem-AP if it is currently disabled. The Mem-AP is disabled by default if either of the debug disable critical flags is set, or if at least one debug key has been enrolled and the least secure of these enrolled key values has not been provided over SWD. Note also that core Mem-APs are unconditionally disabled when a core is switched to RISC-V mode (by setting the ARCHSEL bit and performing a warm reset of the core).">,
      Field<"PROC0_SECURE", 1, 1, ReadWrite, "Permit core 0's Mem-AP to generate Secure accesses, assuming it is enabled at all. Also enable secure debug of core 0 (SPIDEN and SPNIDEN). Secure debug of core 0 is disabled by default if the secure debug disable critical flag is set, or if at least one debug key has been enrolled and the most secure of these enrolled key values not yet provided over SWD. Note also that core Mem-APs are unconditionally disabled when a core is switched to RISC-V mode (by setting the ARCHSEL bit and performing a warm reset of the core).">,
      Field<"PROC1", 2, 1, ReadWrite, "Enable core 1's Mem-AP if it is currently disabled. The Mem-AP is disabled by default if either of the debug disable critical flags is set, or if at least one debug key has been enrolled and the least secure of these enrolled key values has not been provided over SWD.">,
      Field<"PROC1_SECURE", 3, 1, ReadWrite, "Permit core 1's Mem-AP to generate Secure accesses, assuming it is enabled at all. Also enable secure debug of core 1 (SPIDEN and SPNIDEN). Secure debug of core 1 is disabled by default if the secure debug disable critical flag is set, or if at least one debug key has been enrolled and the most secure of these enrolled key values not yet provided over SWD.">,
      Field<"MISC", 8, 1, ReadWrite, "Enable other debug components. Specifically, the CTI, and the APB-AP used to access the RISC-V Debug Module. These components are disabled by default if either of the debug disable critical flags is set, or if at least one debug key has been enrolled and the least secure of these enrolled key values has not been provided over SWD.">,
    ], "Enable a debug feature that has been disabled. Debug features are disabled if one of the relevant critical boot flags is set in OTP (DEBUG_DISABLE or SECURE_DEBUG_DISABLE), OR if a debug key is marked valid in OTP, and the matching key value has not been supplied over SWD. Specifically: - The DEBUG_DISABLE flag disables all debug features. This can be fully overridden by setting all bits of this register. - The SECURE_DEBUG_DISABLE flag disables secure processor debug. This can be fully overridden by setting the PROC0_SECURE and PROC1_SECURE bits of this register. - If a single debug key has been registered, and no matching key value has been supplied over SWD, then all debug features are disabled. This can be fully overridden by setting all bits of this register. - If both debug keys have been registered, and the Non-secure key's value (key 6) has been supplied over SWD, secure processor debug is disabled. This can be fully overridden by setting the PROC0_SECURE and PROC1_SECURE bits of this register. - If both debug keys have been registered, and the Secure key's value (key 5) has been supplied over SWD, then no debug features are disabled by the key mechanism. However, note that in this case debug features may still be disabled by the critical boot flags.">,
    Register<"DEBUGEN_LOCK", 0x154, 32, [
      Field<"PROC0", 0, 1, ReadWrite, "Write 1 to lock the PROC0 bit of DEBUGEN. Can't be cleared once set.">,
      Field<"PROC0_SECURE", 1, 1, ReadWrite, "Write 1 to lock the PROC0_SECURE bit of DEBUGEN. Can't be cleared once set.">,
      Field<"PROC1", 2, 1, ReadWrite, "Write 1 to lock the PROC1 bit of DEBUGEN. Can't be cleared once set.">,
      Field<"PROC1_SECURE", 3, 1, ReadWrite, "Write 1 to lock the PROC1_SECURE bit of DEBUGEN. Can't be cleared once set.">,
      Field<"MISC", 8, 1, ReadWrite, "Write 1 to lock the MISC bit of DEBUGEN. Can't be cleared once set.">,
    ], "Write 1s to lock corresponding bits in DEBUGEN. This register is reset by the processor cold reset.">,
    Register<"ARCHSEL", 0x158, 32, [
      Field<"CORE0", 0, 1, ReadWrite, "Select architecture for core 0.", [
        Enum<"arm", 0, "Switch core 0 to Arm (Cortex-M33)">,
        Enum<"riscv", 1, "Switch core 0 to RISC-V (Hazard3)">,
      ]>,
      Field<"CORE1", 1, 1, ReadWrite, "Select architecture for core 1.", [
        Enum<"arm", 0, "Switch core 1 to Arm (Cortex-M33)">,
        Enum<"riscv", 1, "Switch core 1 to RISC-V (Hazard3)">,
      ]>,
    ], "Architecture select (Arm/RISC-V). The default and allowable values of this register are constrained by the critical boot flags. This register is reset by the earliest reset in the switched core power domain (before a processor cold reset). Cores sample their architecture select signal on a warm reset. The source of the warm reset could be the system power-up state machine, the watchdog timer, Arm SYSRESETREQ or from RISC-V hartresetreq. Note that when an Arm core is deselected, its cold reset domain is also held in reset, since in particular the SYSRESETREQ bit becomes inaccessible once the core is deselected. Note also the RISC-V cores do not have a cold reset domain, since their corresponding controls are located in the Debug Module.">,
    Register<"ARCHSEL_STATUS", 0x15c, 32, [
      Field<"CORE0", 0, 1, Read, "Current architecture for core 0. Updated on processor warm reset.", [
        Enum<"arm", 0, "Core 0 is currently Arm (Cortex-M33)">,
        Enum<"riscv", 1, "Core 0 is currently RISC-V (Hazard3)">,
      ]>,
      Field<"CORE1", 1, 1, Read, "Current architecture for core 0. Updated on processor warm reset.", [
        Enum<"arm", 0, "Core 1 is currently Arm (Cortex-M33)">,
        Enum<"riscv", 1, "Core 1 is currently RISC-V (Hazard3)">,
      ]>,
    ], "Get the current architecture select state of each core. Cores sample the current value of the ARCHSEL register when their warm reset is released, at which point the corresponding bit in this register will also update.">,
    Register<"BOOTDIS", 0x160, 32, [
      Field<"NOW", 0, 1, ReadWriteOneToClear, "When the core is powered down, the current value of BOOTDIS_NEXT is OR'd into BOOTDIS_NOW, and BOOTDIS_NEXT is cleared. The bootrom checks this flag before reading the boot scratch registers. If it is set, the bootrom clears it, and ignores the BOOT registers. This prevents Secure software from diverting the boot path before a bootloader has had the chance to soft lock OTP pages containing sensitive data.">,
      Field<"NEXT", 1, 1, ReadWrite, "This flag always ORs writes into its current contents. It can be set but not cleared by software. The BOOTDIS_NEXT bit is OR'd into the BOOTDIS_NOW bit when the core is powered down. Simultaneously, the BOOTDIS_NEXT bit is cleared. Setting this bit means that the boot scratch registers will be ignored following the next core power down. This flag should be set by an early boot stage that has soft-locked OTP pages, to prevent later stages from unlocking it via watchdog reset.">,
    ], "Tell the bootrom to ignore scratch register boot vectors (both power manager and watchdog) on the next power up. If an early boot stage has soft-locked some OTP pages in order to protect their contents from later stages, there is a risk that Secure code running at a later stage can unlock the pages by performing a watchdog reset that resets the OTP. This register can be used to ensure that the bootloader runs as normal on the next power up, preventing Secure code at a later stage from accessing OTP in its unlocked state. Should be used in conjunction with the power manager BOOTDIS register.">,
    Register<"INTR", 0x164, 32, [
      Field<"SBPI_FLAG_N", 0, 1, Read>,
      Field<"SBPI_WR_FAIL", 1, 1, ReadWriteOneToClear>,
      Field<"APB_DCTRL_FAIL", 2, 1, ReadWriteOneToClear>,
      Field<"APB_RD_SEC_FAIL", 3, 1, ReadWriteOneToClear>,
      Field<"APB_RD_NSEC_FAIL", 4, 1, ReadWriteOneToClear>,
    ], "Raw Interrupts">,
    Register<"INTE", 0x168, 32, [
      Field<"SBPI_FLAG_N", 0, 1, ReadWrite>,
      Field<"SBPI_WR_FAIL", 1, 1, ReadWrite>,
      Field<"APB_DCTRL_FAIL", 2, 1, ReadWrite>,
      Field<"APB_RD_SEC_FAIL", 3, 1, ReadWrite>,
      Field<"APB_RD_NSEC_FAIL", 4, 1, ReadWrite>,
    ], "Interrupt Enable">,
    Register<"INTF", 0x16c, 32, [
      Field<"SBPI_FLAG_N", 0, 1, ReadWrite>,
      Field<"SBPI_WR_FAIL", 1, 1, ReadWrite>,
      Field<"APB_DCTRL_FAIL", 2, 1, ReadWrite>,
      Field<"APB_RD_SEC_FAIL", 3, 1, ReadWrite>,
      Field<"APB_RD_NSEC_FAIL", 4, 1, ReadWrite>,
    ], "Interrupt Force">,
    Register<"INTS", 0x170, 32, [
      Field<"SBPI_FLAG_N", 0, 1, Read>,
      Field<"SBPI_WR_FAIL", 1, 1, Read>,
      Field<"APB_DCTRL_FAIL", 2, 1, Read>,
      Field<"APB_RD_SEC_FAIL", 3, 1, Read>,
      Field<"APB_RD_NSEC_FAIL", 4, 1, Read>,
    ], "Interrupt status after masking & forcing">,
  ];
}

class OTPInstance<string Name, int Base> : PeripheralInstance<Name, Base, OTPPeripheral>;
def OTP : OTPInstance<"OTP", 0x40120000>;

#endif // _PERIPHERALS_OTP_TD
