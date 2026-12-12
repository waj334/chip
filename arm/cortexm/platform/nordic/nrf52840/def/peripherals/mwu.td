#ifndef _PERIPHERALS_MWU_TD
#define _PERIPHERALS_MWU_TD

include "base.td"

def MWU_EVENTS_REGIONPeripheral : PeripheralType<"EVENTS_REGION", "Peripheral events."> {
  let accessWidth = 32;
  let size = 0x8;
  let registers = [
    Register<"WA", 0x0, 32, [
      Field<"WA", 0, 1, ReadWrite, "Write access to region n detected", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description cluster: Write access to region n detected">,
    Register<"RA", 0x4, 32, [
      Field<"RA", 0, 1, ReadWrite, "Read access to region n detected", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description cluster: Read access to region n detected">,
  ];
}

def MWU_EVENTS_PREGIONPeripheral : PeripheralType<"EVENTS_PREGION", "Peripheral events."> {
  let accessWidth = 32;
  let size = 0x8;
  let registers = [
    Register<"WA", 0x0, 32, [
      Field<"WA", 0, 1, ReadWrite, "Write access to peripheral region n detected", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description cluster: Write access to peripheral region n detected">,
    Register<"RA", 0x4, 32, [
      Field<"RA", 0, 1, ReadWrite, "Read access to peripheral region n detected", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description cluster: Read access to peripheral region n detected">,
  ];
}

def MWU_PERREGIONPeripheral : PeripheralType<"PERREGION", "Unspecified"> {
  let accessWidth = 32;
  let size = 0x8;
  let registers = [
    Register<"SUBSTATWA", 0x0, 32, [
      Field<"SR0", 0, 1, ReadWriteOneToClear, "Subregion 0 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR1", 1, 1, ReadWriteOneToClear, "Subregion 1 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR2", 2, 1, ReadWriteOneToClear, "Subregion 2 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR3", 3, 1, ReadWriteOneToClear, "Subregion 3 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR4", 4, 1, ReadWriteOneToClear, "Subregion 4 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR5", 5, 1, ReadWriteOneToClear, "Subregion 5 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR6", 6, 1, ReadWriteOneToClear, "Subregion 6 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR7", 7, 1, ReadWriteOneToClear, "Subregion 7 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR8", 8, 1, ReadWriteOneToClear, "Subregion 8 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR9", 9, 1, ReadWriteOneToClear, "Subregion 9 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR10", 10, 1, ReadWriteOneToClear, "Subregion 10 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR11", 11, 1, ReadWriteOneToClear, "Subregion 11 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR12", 12, 1, ReadWriteOneToClear, "Subregion 12 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR13", 13, 1, ReadWriteOneToClear, "Subregion 13 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR14", 14, 1, ReadWriteOneToClear, "Subregion 14 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR15", 15, 1, ReadWriteOneToClear, "Subregion 15 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR16", 16, 1, ReadWriteOneToClear, "Subregion 16 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR17", 17, 1, ReadWriteOneToClear, "Subregion 17 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR18", 18, 1, ReadWriteOneToClear, "Subregion 18 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR19", 19, 1, ReadWriteOneToClear, "Subregion 19 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR20", 20, 1, ReadWriteOneToClear, "Subregion 20 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR21", 21, 1, ReadWriteOneToClear, "Subregion 21 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR22", 22, 1, ReadWriteOneToClear, "Subregion 22 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR23", 23, 1, ReadWriteOneToClear, "Subregion 23 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR24", 24, 1, ReadWriteOneToClear, "Subregion 24 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR25", 25, 1, ReadWriteOneToClear, "Subregion 25 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR26", 26, 1, ReadWriteOneToClear, "Subregion 26 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR27", 27, 1, ReadWriteOneToClear, "Subregion 27 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR28", 28, 1, ReadWriteOneToClear, "Subregion 28 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR29", 29, 1, ReadWriteOneToClear, "Subregion 29 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR30", 30, 1, ReadWriteOneToClear, "Subregion 30 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
      Field<"SR31", 31, 1, ReadWriteOneToClear, "Subregion 31 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No write access occurred in this subregion">,
        Enum<"Access", 1, "Write access(es) occurred in this subregion">,
      ]>,
    ], "Description cluster: Source of event/interrupt in region n, write access detected while corresponding subregion was enabled for watching">,
    Register<"SUBSTATRA", 0x4, 32, [
      Field<"SR0", 0, 1, ReadWriteOneToClear, "Subregion 0 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR1", 1, 1, ReadWriteOneToClear, "Subregion 1 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR2", 2, 1, ReadWriteOneToClear, "Subregion 2 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR3", 3, 1, ReadWriteOneToClear, "Subregion 3 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR4", 4, 1, ReadWriteOneToClear, "Subregion 4 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR5", 5, 1, ReadWriteOneToClear, "Subregion 5 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR6", 6, 1, ReadWriteOneToClear, "Subregion 6 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR7", 7, 1, ReadWriteOneToClear, "Subregion 7 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR8", 8, 1, ReadWriteOneToClear, "Subregion 8 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR9", 9, 1, ReadWriteOneToClear, "Subregion 9 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR10", 10, 1, ReadWriteOneToClear, "Subregion 10 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR11", 11, 1, ReadWriteOneToClear, "Subregion 11 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR12", 12, 1, ReadWriteOneToClear, "Subregion 12 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR13", 13, 1, ReadWriteOneToClear, "Subregion 13 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR14", 14, 1, ReadWriteOneToClear, "Subregion 14 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR15", 15, 1, ReadWriteOneToClear, "Subregion 15 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR16", 16, 1, ReadWriteOneToClear, "Subregion 16 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR17", 17, 1, ReadWriteOneToClear, "Subregion 17 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR18", 18, 1, ReadWriteOneToClear, "Subregion 18 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR19", 19, 1, ReadWriteOneToClear, "Subregion 19 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR20", 20, 1, ReadWriteOneToClear, "Subregion 20 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR21", 21, 1, ReadWriteOneToClear, "Subregion 21 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR22", 22, 1, ReadWriteOneToClear, "Subregion 22 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR23", 23, 1, ReadWriteOneToClear, "Subregion 23 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR24", 24, 1, ReadWriteOneToClear, "Subregion 24 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR25", 25, 1, ReadWriteOneToClear, "Subregion 25 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR26", 26, 1, ReadWriteOneToClear, "Subregion 26 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR27", 27, 1, ReadWriteOneToClear, "Subregion 27 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR28", 28, 1, ReadWriteOneToClear, "Subregion 28 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR29", 29, 1, ReadWriteOneToClear, "Subregion 29 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR30", 30, 1, ReadWriteOneToClear, "Subregion 30 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
      Field<"SR31", 31, 1, ReadWriteOneToClear, "Subregion 31 in region n (write '1' to clear)", [
        Enum<"NoAccess", 0, "No read access occurred in this subregion">,
        Enum<"Access", 1, "Read access(es) occurred in this subregion">,
      ]>,
    ], "Description cluster: Source of event/interrupt in region n, read access detected while corresponding subregion was enabled for watching">,
  ];
}

def MWU_REGIONPeripheral : PeripheralType<"REGION", "Unspecified"> {
  let accessWidth = 32;
  let size = 0x10;
  let registers = [
    Register<"START", 0x0, 32, [
      Field<"START", 0, 32, ReadWrite, "Start address for region">,
    ], "Description cluster: Start address for region n">,
    Register<"END", 0x4, 32, [
      Field<"END", 0, 32, ReadWrite, "End address of region.">,
    ], "Description cluster: End address of region n">,
  ];
}

def MWU_PREGIONPeripheral : PeripheralType<"PREGION", "Unspecified"> {
  let accessWidth = 32;
  let size = 0x10;
  let registers = [
    Register<"START", 0x0, 32, [
      Field<"START", 0, 32, Read, "Reserved for future use">,
    ], "Description cluster: Reserved for future use">,
    Register<"END", 0x4, 32, [
      Field<"END", 0, 32, Read, "Reserved for future use">,
    ], "Description cluster: Reserved for future use">,
    Register<"SUBS", 0x8, 32, [
      Field<"SR0", 0, 1, ReadWrite, "Include or exclude subregion 0 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR1", 1, 1, ReadWrite, "Include or exclude subregion 1 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR2", 2, 1, ReadWrite, "Include or exclude subregion 2 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR3", 3, 1, ReadWrite, "Include or exclude subregion 3 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR4", 4, 1, ReadWrite, "Include or exclude subregion 4 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR5", 5, 1, ReadWrite, "Include or exclude subregion 5 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR6", 6, 1, ReadWrite, "Include or exclude subregion 6 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR7", 7, 1, ReadWrite, "Include or exclude subregion 7 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR8", 8, 1, ReadWrite, "Include or exclude subregion 8 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR9", 9, 1, ReadWrite, "Include or exclude subregion 9 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR10", 10, 1, ReadWrite, "Include or exclude subregion 10 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR11", 11, 1, ReadWrite, "Include or exclude subregion 11 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR12", 12, 1, ReadWrite, "Include or exclude subregion 12 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR13", 13, 1, ReadWrite, "Include or exclude subregion 13 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR14", 14, 1, ReadWrite, "Include or exclude subregion 14 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR15", 15, 1, ReadWrite, "Include or exclude subregion 15 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR16", 16, 1, ReadWrite, "Include or exclude subregion 16 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR17", 17, 1, ReadWrite, "Include or exclude subregion 17 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR18", 18, 1, ReadWrite, "Include or exclude subregion 18 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR19", 19, 1, ReadWrite, "Include or exclude subregion 19 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR20", 20, 1, ReadWrite, "Include or exclude subregion 20 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR21", 21, 1, ReadWrite, "Include or exclude subregion 21 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR22", 22, 1, ReadWrite, "Include or exclude subregion 22 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR23", 23, 1, ReadWrite, "Include or exclude subregion 23 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR24", 24, 1, ReadWrite, "Include or exclude subregion 24 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR25", 25, 1, ReadWrite, "Include or exclude subregion 25 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR26", 26, 1, ReadWrite, "Include or exclude subregion 26 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR27", 27, 1, ReadWrite, "Include or exclude subregion 27 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR28", 28, 1, ReadWrite, "Include or exclude subregion 28 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR29", 29, 1, ReadWrite, "Include or exclude subregion 29 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR30", 30, 1, ReadWrite, "Include or exclude subregion 30 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
      Field<"SR31", 31, 1, ReadWrite, "Include or exclude subregion 31 in region", [
        Enum<"Exclude", 0, "Exclude">,
        Enum<"Include", 1, "Include">,
      ]>,
    ], "Description cluster: Subregions of region n">,
  ];
}

def MWUPeripheral : PeripheralType<"MWU", "Memory Watch Unit"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"EVENTS_REGION", 0x100, 4, MWU_EVENTS_REGIONPeripheral, 8>,
    PeripheralSubgroup<"EVENTS_PREGION", 0x160, 2, MWU_EVENTS_PREGIONPeripheral, 8>,
    PeripheralSubgroup<"PERREGION", 0x400, 2, MWU_PERREGIONPeripheral, 8>,
    PeripheralSubgroup<"REGION", 0x600, 4, MWU_REGIONPeripheral, 16>,
    PeripheralSubgroup<"PREGION", 0x6c0, 2, MWU_PREGIONPeripheral, 16>,
  ];
  let registers = [
    Register<"INTEN", 0x300, 32, [
      Field<"REGION0WA", 0, 1, ReadWrite, "Enable or disable interrupt for event REGION0WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION0RA", 1, 1, ReadWrite, "Enable or disable interrupt for event REGION0RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION1WA", 2, 1, ReadWrite, "Enable or disable interrupt for event REGION1WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION1RA", 3, 1, ReadWrite, "Enable or disable interrupt for event REGION1RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION2WA", 4, 1, ReadWrite, "Enable or disable interrupt for event REGION2WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION2RA", 5, 1, ReadWrite, "Enable or disable interrupt for event REGION2RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION3WA", 6, 1, ReadWrite, "Enable or disable interrupt for event REGION3WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION3RA", 7, 1, ReadWrite, "Enable or disable interrupt for event REGION3RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"PREGION0WA", 24, 1, ReadWrite, "Enable or disable interrupt for event PREGION0WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"PREGION0RA", 25, 1, ReadWrite, "Enable or disable interrupt for event PREGION0RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"PREGION1WA", 26, 1, ReadWrite, "Enable or disable interrupt for event PREGION1WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"PREGION1RA", 27, 1, ReadWrite, "Enable or disable interrupt for event PREGION1RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable or disable interrupt">,
    Register<"INTENSET", 0x304, 32, [
      Field<"REGION0WA", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION0WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION0RA", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION0RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION1WA", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION1WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION1RA", 3, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION1RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION2WA", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION2WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION2RA", 5, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION2RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION3WA", 6, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION3WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION3RA", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION3RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PREGION0WA", 24, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PREGION0WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PREGION0RA", 25, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PREGION0RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PREGION1WA", 26, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PREGION1WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PREGION1RA", 27, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PREGION1RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"REGION0WA", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION0WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION0RA", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION0RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION1WA", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION1WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION1RA", 3, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION1RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION2WA", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION2WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION2RA", 5, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION2RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION3WA", 6, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION3WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION3RA", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION3RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PREGION0WA", 24, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PREGION0WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PREGION0RA", 25, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PREGION0RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PREGION1WA", 26, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PREGION1WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PREGION1RA", 27, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PREGION1RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"NMIEN", 0x320, 32, [
      Field<"REGION0WA", 0, 1, ReadWrite, "Enable or disable interrupt for event REGION0WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION0RA", 1, 1, ReadWrite, "Enable or disable interrupt for event REGION0RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION1WA", 2, 1, ReadWrite, "Enable or disable interrupt for event REGION1WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION1RA", 3, 1, ReadWrite, "Enable or disable interrupt for event REGION1RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION2WA", 4, 1, ReadWrite, "Enable or disable interrupt for event REGION2WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION2RA", 5, 1, ReadWrite, "Enable or disable interrupt for event REGION2RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION3WA", 6, 1, ReadWrite, "Enable or disable interrupt for event REGION3WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"REGION3RA", 7, 1, ReadWrite, "Enable or disable interrupt for event REGION3RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"PREGION0WA", 24, 1, ReadWrite, "Enable or disable interrupt for event PREGION0WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"PREGION0RA", 25, 1, ReadWrite, "Enable or disable interrupt for event PREGION0RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"PREGION1WA", 26, 1, ReadWrite, "Enable or disable interrupt for event PREGION1WA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"PREGION1RA", 27, 1, ReadWrite, "Enable or disable interrupt for event PREGION1RA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable or disable interrupt">,
    Register<"NMIENSET", 0x324, 32, [
      Field<"REGION0WA", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION0WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION0RA", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION0RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION1WA", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION1WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION1RA", 3, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION1RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION2WA", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION2WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION2RA", 5, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION2RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION3WA", 6, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION3WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REGION3RA", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REGION3RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PREGION0WA", 24, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PREGION0WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PREGION0RA", 25, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PREGION0RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PREGION1WA", 26, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PREGION1WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PREGION1RA", 27, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PREGION1RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"NMIENCLR", 0x328, 32, [
      Field<"REGION0WA", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION0WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION0RA", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION0RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION1WA", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION1WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION1RA", 3, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION1RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION2WA", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION2WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION2RA", 5, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION2RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION3WA", 6, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION3WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REGION3RA", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REGION3RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PREGION0WA", 24, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PREGION0WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PREGION0RA", 25, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PREGION0RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PREGION1WA", 26, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PREGION1WA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PREGION1RA", 27, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PREGION1RA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"REGIONEN", 0x510, 32, [
      Field<"RGN0WA", 0, 1, ReadWrite, "Enable/disable write access watch in region[0]", [
        Enum<"Disable", 0, "Disable write access watch in this region">,
        Enum<"Enable", 1, "Enable write access watch in this region">,
      ]>,
      Field<"RGN0RA", 1, 1, ReadWrite, "Enable/disable read access watch in region[0]", [
        Enum<"Disable", 0, "Disable read access watch in this region">,
        Enum<"Enable", 1, "Enable read access watch in this region">,
      ]>,
      Field<"RGN1WA", 2, 1, ReadWrite, "Enable/disable write access watch in region[1]", [
        Enum<"Disable", 0, "Disable write access watch in this region">,
        Enum<"Enable", 1, "Enable write access watch in this region">,
      ]>,
      Field<"RGN1RA", 3, 1, ReadWrite, "Enable/disable read access watch in region[1]", [
        Enum<"Disable", 0, "Disable read access watch in this region">,
        Enum<"Enable", 1, "Enable read access watch in this region">,
      ]>,
      Field<"RGN2WA", 4, 1, ReadWrite, "Enable/disable write access watch in region[2]", [
        Enum<"Disable", 0, "Disable write access watch in this region">,
        Enum<"Enable", 1, "Enable write access watch in this region">,
      ]>,
      Field<"RGN2RA", 5, 1, ReadWrite, "Enable/disable read access watch in region[2]", [
        Enum<"Disable", 0, "Disable read access watch in this region">,
        Enum<"Enable", 1, "Enable read access watch in this region">,
      ]>,
      Field<"RGN3WA", 6, 1, ReadWrite, "Enable/disable write access watch in region[3]", [
        Enum<"Disable", 0, "Disable write access watch in this region">,
        Enum<"Enable", 1, "Enable write access watch in this region">,
      ]>,
      Field<"RGN3RA", 7, 1, ReadWrite, "Enable/disable read access watch in region[3]", [
        Enum<"Disable", 0, "Disable read access watch in this region">,
        Enum<"Enable", 1, "Enable read access watch in this region">,
      ]>,
      Field<"PRGN0WA", 24, 1, ReadWrite, "Enable/disable write access watch in PREGION[0]", [
        Enum<"Disable", 0, "Disable write access watch in this PREGION">,
        Enum<"Enable", 1, "Enable write access watch in this PREGION">,
      ]>,
      Field<"PRGN0RA", 25, 1, ReadWrite, "Enable/disable read access watch in PREGION[0]", [
        Enum<"Disable", 0, "Disable read access watch in this PREGION">,
        Enum<"Enable", 1, "Enable read access watch in this PREGION">,
      ]>,
      Field<"PRGN1WA", 26, 1, ReadWrite, "Enable/disable write access watch in PREGION[1]", [
        Enum<"Disable", 0, "Disable write access watch in this PREGION">,
        Enum<"Enable", 1, "Enable write access watch in this PREGION">,
      ]>,
      Field<"PRGN1RA", 27, 1, ReadWrite, "Enable/disable read access watch in PREGION[1]", [
        Enum<"Disable", 0, "Disable read access watch in this PREGION">,
        Enum<"Enable", 1, "Enable read access watch in this PREGION">,
      ]>,
    ], "Enable/disable regions watch">,
    Register<"REGIONENSET", 0x514, 32, [
      Field<"RGN0WA", 0, 1, ReadWriteOneToSet, "Enable write access watch in region[0]", [
        Enum<"Disabled", 0, "Write access watch in this region is disabled">,
        Enum<"Enabled", 1, "Write access watch in this region is enabled">,
        Enum<"Set", 1, "Enable write access watch in this region">,
      ]>,
      Field<"RGN0RA", 1, 1, ReadWriteOneToSet, "Enable read access watch in region[0]", [
        Enum<"Disabled", 0, "Read access watch in this region is disabled">,
        Enum<"Enabled", 1, "Read access watch in this region is enabled">,
        Enum<"Set", 1, "Enable read access watch in this region">,
      ]>,
      Field<"RGN1WA", 2, 1, ReadWriteOneToSet, "Enable write access watch in region[1]", [
        Enum<"Disabled", 0, "Write access watch in this region is disabled">,
        Enum<"Enabled", 1, "Write access watch in this region is enabled">,
        Enum<"Set", 1, "Enable write access watch in this region">,
      ]>,
      Field<"RGN1RA", 3, 1, ReadWriteOneToSet, "Enable read access watch in region[1]", [
        Enum<"Disabled", 0, "Read access watch in this region is disabled">,
        Enum<"Enabled", 1, "Read access watch in this region is enabled">,
        Enum<"Set", 1, "Enable read access watch in this region">,
      ]>,
      Field<"RGN2WA", 4, 1, ReadWriteOneToSet, "Enable write access watch in region[2]", [
        Enum<"Disabled", 0, "Write access watch in this region is disabled">,
        Enum<"Enabled", 1, "Write access watch in this region is enabled">,
        Enum<"Set", 1, "Enable write access watch in this region">,
      ]>,
      Field<"RGN2RA", 5, 1, ReadWriteOneToSet, "Enable read access watch in region[2]", [
        Enum<"Disabled", 0, "Read access watch in this region is disabled">,
        Enum<"Enabled", 1, "Read access watch in this region is enabled">,
        Enum<"Set", 1, "Enable read access watch in this region">,
      ]>,
      Field<"RGN3WA", 6, 1, ReadWriteOneToSet, "Enable write access watch in region[3]", [
        Enum<"Disabled", 0, "Write access watch in this region is disabled">,
        Enum<"Enabled", 1, "Write access watch in this region is enabled">,
        Enum<"Set", 1, "Enable write access watch in this region">,
      ]>,
      Field<"RGN3RA", 7, 1, ReadWriteOneToSet, "Enable read access watch in region[3]", [
        Enum<"Disabled", 0, "Read access watch in this region is disabled">,
        Enum<"Enabled", 1, "Read access watch in this region is enabled">,
        Enum<"Set", 1, "Enable read access watch in this region">,
      ]>,
      Field<"PRGN0WA", 24, 1, ReadWriteOneToSet, "Enable write access watch in PREGION[0]", [
        Enum<"Disabled", 0, "Write access watch in this PREGION is disabled">,
        Enum<"Enabled", 1, "Write access watch in this PREGION is enabled">,
        Enum<"Set", 1, "Enable write access watch in this PREGION">,
      ]>,
      Field<"PRGN0RA", 25, 1, ReadWriteOneToSet, "Enable read access watch in PREGION[0]", [
        Enum<"Disabled", 0, "Read access watch in this PREGION is disabled">,
        Enum<"Enabled", 1, "Read access watch in this PREGION is enabled">,
        Enum<"Set", 1, "Enable read access watch in this PREGION">,
      ]>,
      Field<"PRGN1WA", 26, 1, ReadWriteOneToSet, "Enable write access watch in PREGION[1]", [
        Enum<"Disabled", 0, "Write access watch in this PREGION is disabled">,
        Enum<"Enabled", 1, "Write access watch in this PREGION is enabled">,
        Enum<"Set", 1, "Enable write access watch in this PREGION">,
      ]>,
      Field<"PRGN1RA", 27, 1, ReadWriteOneToSet, "Enable read access watch in PREGION[1]", [
        Enum<"Disabled", 0, "Read access watch in this PREGION is disabled">,
        Enum<"Enabled", 1, "Read access watch in this PREGION is enabled">,
        Enum<"Set", 1, "Enable read access watch in this PREGION">,
      ]>,
    ], "Enable regions watch">,
    Register<"REGIONENCLR", 0x518, 32, [
      Field<"RGN0WA", 0, 1, ReadWriteOneToClear, "Disable write access watch in region[0]", [
        Enum<"Disabled", 0, "Write access watch in this region is disabled">,
        Enum<"Enabled", 1, "Write access watch in this region is enabled">,
        Enum<"Clear", 1, "Disable write access watch in this region">,
      ]>,
      Field<"RGN0RA", 1, 1, ReadWriteOneToClear, "Disable read access watch in region[0]", [
        Enum<"Disabled", 0, "Read access watch in this region is disabled">,
        Enum<"Enabled", 1, "Read access watch in this region is enabled">,
        Enum<"Clear", 1, "Disable read access watch in this region">,
      ]>,
      Field<"RGN1WA", 2, 1, ReadWriteOneToClear, "Disable write access watch in region[1]", [
        Enum<"Disabled", 0, "Write access watch in this region is disabled">,
        Enum<"Enabled", 1, "Write access watch in this region is enabled">,
        Enum<"Clear", 1, "Disable write access watch in this region">,
      ]>,
      Field<"RGN1RA", 3, 1, ReadWriteOneToClear, "Disable read access watch in region[1]", [
        Enum<"Disabled", 0, "Read access watch in this region is disabled">,
        Enum<"Enabled", 1, "Read access watch in this region is enabled">,
        Enum<"Clear", 1, "Disable read access watch in this region">,
      ]>,
      Field<"RGN2WA", 4, 1, ReadWriteOneToClear, "Disable write access watch in region[2]", [
        Enum<"Disabled", 0, "Write access watch in this region is disabled">,
        Enum<"Enabled", 1, "Write access watch in this region is enabled">,
        Enum<"Clear", 1, "Disable write access watch in this region">,
      ]>,
      Field<"RGN2RA", 5, 1, ReadWriteOneToClear, "Disable read access watch in region[2]", [
        Enum<"Disabled", 0, "Read access watch in this region is disabled">,
        Enum<"Enabled", 1, "Read access watch in this region is enabled">,
        Enum<"Clear", 1, "Disable read access watch in this region">,
      ]>,
      Field<"RGN3WA", 6, 1, ReadWriteOneToClear, "Disable write access watch in region[3]", [
        Enum<"Disabled", 0, "Write access watch in this region is disabled">,
        Enum<"Enabled", 1, "Write access watch in this region is enabled">,
        Enum<"Clear", 1, "Disable write access watch in this region">,
      ]>,
      Field<"RGN3RA", 7, 1, ReadWriteOneToClear, "Disable read access watch in region[3]", [
        Enum<"Disabled", 0, "Read access watch in this region is disabled">,
        Enum<"Enabled", 1, "Read access watch in this region is enabled">,
        Enum<"Clear", 1, "Disable read access watch in this region">,
      ]>,
      Field<"PRGN0WA", 24, 1, ReadWriteOneToClear, "Disable write access watch in PREGION[0]", [
        Enum<"Disabled", 0, "Write access watch in this PREGION is disabled">,
        Enum<"Enabled", 1, "Write access watch in this PREGION is enabled">,
        Enum<"Clear", 1, "Disable write access watch in this PREGION">,
      ]>,
      Field<"PRGN0RA", 25, 1, ReadWriteOneToClear, "Disable read access watch in PREGION[0]", [
        Enum<"Disabled", 0, "Read access watch in this PREGION is disabled">,
        Enum<"Enabled", 1, "Read access watch in this PREGION is enabled">,
        Enum<"Clear", 1, "Disable read access watch in this PREGION">,
      ]>,
      Field<"PRGN1WA", 26, 1, ReadWriteOneToClear, "Disable write access watch in PREGION[1]", [
        Enum<"Disabled", 0, "Write access watch in this PREGION is disabled">,
        Enum<"Enabled", 1, "Write access watch in this PREGION is enabled">,
        Enum<"Clear", 1, "Disable write access watch in this PREGION">,
      ]>,
      Field<"PRGN1RA", 27, 1, ReadWriteOneToClear, "Disable read access watch in PREGION[1]", [
        Enum<"Disabled", 0, "Read access watch in this PREGION is disabled">,
        Enum<"Enabled", 1, "Read access watch in this PREGION is enabled">,
        Enum<"Clear", 1, "Disable read access watch in this PREGION">,
      ]>,
    ], "Disable regions watch">,
  ];
}

class MWUInstance<string Name, int Base> : PeripheralInstance<Name, Base, MWUPeripheral>;
def MWU : MWUInstance<"MWU", 0x40020000>;

#endif // _PERIPHERALS_MWU_TD
