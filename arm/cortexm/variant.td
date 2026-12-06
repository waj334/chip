#ifndef _ARM_CORTEXM_VARIANT_TD
#define _ARM_CORTEXM_VARIANT_TD

include "base.td"
include "arm/cortexm/interrupts.td"

defvar CortexMTags = [ "arm", "cortexm" ];

class CortexMVariant<string Name, list<MemoryRange> Memories = [], list<Interrupt> Interrupts = [],
    MemoryUnit StackSize = KB<4>, list<string> Tags, string Description = "",
    MemoryRange DefaultTextRegion = UnsetMemoryRange,
    MemoryRange DefaultRAMRegion = UnsetMemoryRange,
    MemoryRange DefaultHeapRegion = UnsetMemoryRange,
    MemoryRange DefaultStackRegion = UnsetMemoryRange,
    FlashConfig Flash = UnsetFlashConfig,
    int NumCores = 1,
    MemoryRange DefaultIPCRegion = UnsetMemoryRange>
        : Variant<Name, Memories, !listconcat(CortexMInterrupts, Interrupts), StackSize, !listconcat(CortexMTags, Tags),
            Description, DefaultTextRegion, DefaultRAMRegion, DefaultHeapRegion, DefaultStackRegion, Flash,
            NumCores, DefaultIPCRegion>;

// ARMv6MVariant is a CortexMVariant for an ARMv6-M core (Cortex-M0/M0+),
// with that architecture's smaller set of system exceptions.
class ARMv6MVariant<string Name, list<MemoryRange> Memories = [], list<Interrupt> Interrupts = [],
    MemoryUnit StackSize = KB<4>, list<string> Tags, string Description = "",
    MemoryRange DefaultTextRegion = UnsetMemoryRange,
    MemoryRange DefaultRAMRegion = UnsetMemoryRange,
    MemoryRange DefaultHeapRegion = UnsetMemoryRange,
    MemoryRange DefaultStackRegion = UnsetMemoryRange,
    FlashConfig Flash = UnsetFlashConfig,
    int NumCores = 1,
    MemoryRange DefaultIPCRegion = UnsetMemoryRange>
        : Variant<Name, Memories, !listconcat(ARMv6MInterrupts, Interrupts), StackSize, !listconcat(CortexMTags, Tags),
            Description, DefaultTextRegion, DefaultRAMRegion, DefaultHeapRegion, DefaultStackRegion, Flash,
            NumCores, DefaultIPCRegion>;

#endif // _ARM_CORTEXM_VARIANT_TD
