#ifndef _BASE_TD
#define _BASE_TD

class Object<string Name, string Description = ""> {
    string name = Name;
    string description = Description;
}

class StringValue<string Value> {
    string value = Value;
}

class FPU<string Value, list<string> Features = []> : StringValue<Value> {
    list<string> features = Features;
}

def NoFPU : FPU<"nofpu">;

class AccessMode<string Value> : StringValue<Value>;

def Read : AccessMode<"R">;
def ReadOnly : AccessMode<"R">;

def Write : AccessMode<"W">;
def WriteOnly : AccessMode<"W">;

def ReadWrite : AccessMode<"RW">;

// Fields that writing acts on rather than stores into (SVD
// modifiedWriteValues). Writing the other value does nothing, so a store to the
// register must never write back what it read from these fields: the generated
// setters write each of them so that it does nothing unless the setter is for it.
def ReadWriteOneToClear : AccessMode<"RW1C">;  // oneToClear: writing 1 clears the bit.
def WriteOneToClear : AccessMode<"W1C">;       // oneToClear, reads as 0 (for example STM32 ICR).
def ReadWriteOneToSet : AccessMode<"RW1S">;    // oneToSet: writing 1 sets the bit.
def WriteOneToSet : AccessMode<"W1S">;         // oneToSet, reads as 0.
def ReadWriteOneToToggle : AccessMode<"RW1T">; // oneToToggle: writing 1 toggles the bit.
def WriteOneToToggle : AccessMode<"W1T">;      // oneToToggle, reads as 0.
def ReadWriteZeroToClear : AccessMode<"RW0C">; // zeroToClear: writing 0 clears the bit (STM32 rc_w0).

// A field that reading clears (SVD readAction "clear").
def ReadClear : AccessMode<"RC">;

class Family<string Name> : Object<Name>;
class Architecture<
      string Name,
      Family Fam,
      string Arch,
      string Triple,
      int PointerSize,
      int PointerAlignment,
      int StackAlignment,
      int MinHeapAlignment,
      FPU Fpu = NoFPU> : Object<Name> {
    Family family = Fam;
    FPU fpu = Fpu;
    string triple = Triple;
    string arch = Arch;

    int pointerSize = PointerSize;
    int pointerAlignment = PointerAlignment;
    int stackAlignment = StackAlignment;
    int minimumHeapAlignment = MinHeapAlignment;

    list<string> runtimePackages = [];
    list<string> tags = [];
    list<string> features = [];

    // Clang target flags after --target for C, assembly and linker-script
    // preprocessing. Empty means sigoc derives them for Cortex-M.
    list<string> cflags = [];

    // Directory under SiGo's sysroots/. Empty means sigoc derives it from
    // the triple and the float mode (armv7em-fp, armv6m-nofp, ...).
    string sysroot = "";
}

def UnsetFamily : Family<"">;
def UnsetArchitecture : Architecture<"", UnsetFamily, "", "", 0, 0, 0, 0>;

class Quantity<int Value, int Multiplier = 1> {
    int value = !mul(Value, Multiplier);
}

class Bit<int Value> : Quantity<Value>;

class Byte<int Value> : Quantity<Value>;
class ByteAlignment<int Value> : Byte<Value>;

class MemoryUnit<int Value, int Multiplier> : Quantity<Value, Multiplier>;
class B<int Value>  : MemoryUnit<Value, 1>;
class KB<int Value> : MemoryUnit<Value, 1024>;
class MB<int Value> : MemoryUnit<Value, 1048576>;     // 1024 * 1024
class GB<int Value> : MemoryUnit<Value, 1073741824>;  // 1024 * 1024 * 1024

class Range<int Offset, int Width> {
  int offset = Offset;
  int width = Width;
}

class BitRange<int Offset, int Width> : Range<Offset, Width>;
class ByteRange<int Offset, int Width> : Range<Offset, Width>;
class MemoryRange<string Name, int Origin, MemoryUnit Size, bit Executable = false, AccessMode Access = ReadWrite,
    string Description = "",
    Bit Align = Bit<32>,
    bit NonVolatile = false>
        : Object<Name, Description>, Range<Origin, Size.value>
{
    AccessMode access = Access;
    bit executable = Executable;
    int align = Align.value;
    bit nonVolatile = NonVolatile;
}

class FlashMemoryRange<string Name, int Origin, MemoryUnit Size, bit Executable = true, AccessMode Access = ReadWrite,
    string Description = "",
    Bit Align = Bit<32>>
        : MemoryRange<Name, Origin, Size, Executable, Access, Description, Align, true>;

defvar Executable = true;

// Sentinel "unset" memory range. The empty name signals "no default chosen"
// to the consumer; the address and length are arbitrary placeholders.
def UnsetMemoryRange : MemoryRange<"", 0x0, B<0>>;

// Describes an acceptable value for a field.
class Enum<string Name, int Val, string Description = ""> : Object<Name, Description> {
    int value = Val;
}

// Describes a field within a register that a value can be read from and/or written to.
class Field<string Name, int Offset, int Width, AccessMode Access, string Description = "", list<Enum> Enums = []>
        : Object<Name, Description>, BitRange<Offset, Width> {
    AccessMode access = Access;
    list<Enum> enums = Enums;
    int count = 1;
}

class RepeatingField<string Name, int Count, int Offset, int Width, AccessMode Access, string Description = "",
    list<Enum> Enums = []>
        : Field<Name, Offset, Width, Access, Description, Enums>
{
    let count = Count;
}

// What reading a register returns relative to what was last written to it.
// Neither the SVD format nor vendor SVDs carry this: set it by hand from the
// reference manual.
class ReadBack<string Value> : StringValue<Value>;

// Reads return the last value written. Per-field read-modify-write setters are
// safe. The default.
def ReadsWritten : ReadBack<"">;

// Writes go to a shadow copy that becomes active on a reload the software or
// the hardware triggers; reads return the active value until then (STM32 LTDC
// layer registers). A read-modify-write before the reload rebuilds from the
// old value and drops the earlier pending write, so the generator emits no
// per-field setters: build the whole value and store it once.
def ReadsActive : ReadBack<"active">;

// Writes are queued and reads return the entry in use (STM32 ADC_JSQR context
// queue). Every write is a whole new entry, so the generator emits no per-field
// setters: build the whole value and store it once.
def ReadsQueueHead : ReadBack<"queue">;

// A register whose writes complete some time after the bus write, when a status
// flag in the same peripheral says so (writes that cross into another clock
// domain: STM32 IWDG_PR/RLR/WINR, LPTIM_ARR/CMP). Writing again before then is
// ignored or unpredictable, and reads may be stale.
//
// Register and Field name the status flag, in a register of the same
// peripheral type. The write has completed when the flag reads DoneValue. If
// ClearRegister and ClearField are set, the flag stays at DoneValue until the
// software writes 1 to that field, and the generated code does so after each
// completed write so that the next write can be waited for.
class WriteSync<string Register, string Field, bit DoneValue, string ClearRegister = "", string ClearField = ""> {
    string statusRegister = Register;
    string statusField = Field;
    bit doneValue = DoneValue;
    string clearRegister = ClearRegister;
    string clearField = ClearField;
}

def NoWriteSync : WriteSync<"", "", false>;

// Describes a register containing fields that can be read from of written.
class Register<string Name, int Offset, int Width, list<Field> Fields = [], string Description = "",
  Bit Alignment = Bit<32>>
        : Object<Name, Description>, ByteRange<Offset, Width> {
    list<Field> fields = Fields;
    int count = 1;
    int alignment = Alignment.value;
    ReadBack readBack = ReadsWritten;
    WriteSync writeSync = NoWriteSync;
}

// A Register with ReadsActive: shadowed until a reload.
class ShadowedRegister<string Name, int Offset, int Width, list<Field> Fields = [], string Description = "">
        : Register<Name, Offset, Width, Fields, Description> {
    let readBack = ReadsActive;
}

// A Register with ReadsQueueHead: writes queue, reads return the entry in use.
class QueuedRegister<string Name, int Offset, int Width, list<Field> Fields = [], string Description = "">
        : Register<Name, Offset, Width, Fields, Description> {
    let readBack = ReadsQueueHead;
}

// A Register whose writes complete when Sync's status flag says so.
class SyncedRegister<string Name, int Offset, int Width, WriteSync Sync, list<Field> Fields = [],
  string Description = "">
        : Register<Name, Offset, Width, Fields, Description> {
    let writeSync = Sync;
}

class RepeatingRegister<string Name, int Count, int Offset, int Width, list<Field> Fields = [], string Description = "">
    : Register<Name, Offset, Width, Fields, Description>
{
    let count = Count;
}

class PeripheralSubgroup<string Name, int Offset, int Count, Object SubgroupType, int Stride = 0>
        : Object<Name> {
    int offset = Offset;
    int count = Count;
    int stride = Stride;
    Object type = SubgroupType;
}

// Describes the prototype of a peripheral.
class PeripheralType<string Name, string Description = ""> : Object<Name, Description> {
    list<Register> registers = [];
    list<PeripheralSubgroup> subgroups = [];
    int accessWidth = 32;
    int count = 1;
    int size = 0;
    string arrayLabel = "";
}

class RepeatingPeripheralType<string Name, int Count, string Description = ""> : PeripheralType<Name, Description> {
    int count = Count;
}

class PeripheralInstance<string Name, int Base, PeripheralType Type, string Description = "", list<string> Tags = []>
        : Object<Name, Description> {
    int base = Base;
    PeripheralType type = Type;
    list<string> tags = Tags;
}

// Describes a grouping of peripherals. Memboers of the group MUST be the same derived type.
class PeripheralGroup<list<PeripheralInstance> Instances, string Description = "">
        : Object<"Instances", Description> {
    list<PeripheralInstance> instances = Instances;
}

class Interrupt<string Name, int Line, string Description = ""> : Object<Name, Description> {
    int line = Line;
}

// Programming and debug probe defaults for a chip series or variant.
class FlashConfig<
    string DefaultProgrammer = "",
    string DebugInterface = "",
    int DefaultSpeedKHz = 0,
    string JLinkDevice = "",
    string JLinkCore = "",
    string JLinkVendor = "",
    string ProbeRsChip = "",
    string OpenOCDInterface = "",
    string OpenOCDTarget = "",
    string DFUVidPid = "",
    int UF2FamilyID = 0,
    string QEMUMachine = "",
    string QEMUCPU = "",
    string ESPChip = "">
{
    string defaultProgrammer = DefaultProgrammer;
    string debugInterface = DebugInterface;
    int defaultSpeedKHz = DefaultSpeedKHz;
    string jlinkDevice = JLinkDevice;
    string jlinkCore = JLinkCore;
    string jlinkVendor = JLinkVendor;
    string probeRsChip = ProbeRsChip;
    string openocdInterface = OpenOCDInterface;
    string openocdTarget = OpenOCDTarget;
    string dfuVidPid = DFUVidPid;
    int uf2FamilyID = UF2FamilyID;
    string qemuMachine = QEMUMachine;
    string qemuCPU = QEMUCPU;
    // Espressif chip for the ESP app image and the esptool programmer
    // (esp32c3, esp32c6, ...).
    string espChip = ESPChip;
}

def UnsetFlashConfig : FlashConfig;

// Describes a variant within a chip series.
class Variant<string Name, list<MemoryRange> Memories = [], list<Interrupt> Interrupts = [],
    MemoryUnit StackSize = KB<4>, list<string> Tags = [], string Description = "",
    MemoryRange DefaultTextRegion = UnsetMemoryRange,
    MemoryRange DefaultRAMRegion = UnsetMemoryRange,
    MemoryRange DefaultHeapRegion = UnsetMemoryRange,
    MemoryRange DefaultStackRegion = UnsetMemoryRange,
    FlashConfig Flash = UnsetFlashConfig,
    int NumCores = 1,
    MemoryRange DefaultIPCRegion = UnsetMemoryRange>
        : Object<Name, Description> {
    list<MemoryRange> memories = Memories;
    list<Interrupt> interrupts = Interrupts;
    int stackSize = StackSize.value;
    list<string> tags = Tags;
    string defaultTextRegion = DefaultTextRegion.name;
    string defaultRAMRegion = DefaultRAMRegion.name;
    string defaultHeapRegion = DefaultHeapRegion.name;
    string defaultStackRegion = DefaultStackRegion.name;
    string defaultIPCRegion = DefaultIPCRegion.name;
    int numCores = NumCores;
    FlashConfig flash = Flash;
    // Optional per-variant architecture override (e.g. RP2350-RISCV sharing
    // the RP2350 series with Cortex-M33). Empty name inherits Series.arch.
    Architecture arch = UnsetArchitecture;
    // Extra preprocessor definitions emitted into the generated linker script
    // before <program.ld> is included (e.g. "POST_VECTOR_SECTIONS KEEP(*(.foo))").
    list<string> linkerDefines = [];
    // The program layout the generated linker script includes last: the
    // architecture's program.ld unless a platform needs its own (e.g. a
    // memory map with flash-mapped code and data buses).
    string programLayout = "";
}

class Series<string Name, Architecture Arch, string Description = ""> : Object<Name, Description> {
    Architecture arch = Arch;
    list<Variant> variants = [];
    list<PeripheralType> peripheralTypes = [];
    list<string> runtimePackages = [];
    bit internal = false;
    int numCores = 1;
    FlashConfig flash = UnsetFlashConfig;
}

#endif // _BASE_TD
