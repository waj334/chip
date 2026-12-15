// Package flashloader holds the pieces every CMSIS flash loader shares: the
// FlashDevice descriptor with the CMSIS v1.01 layout, the result codes the
// entry points return, and bounded waits on registers.
//
// A flash loader is a package without main, built to a .flm output:
//
//	sigoc build --cpu stm32h750vb -o build/qspiloader.flm ./qspiloader
//
// It exports the CMSIS entry points with //sigo:export (Init, UnInit,
// EraseSector, ProgramPage, and optionally EraseChip, BlankCheck and
// Verify) and a Device named FlashDevice in the DevDscr section. The host
// loads only the code and writable data into target RAM, never DevDscr, so
// the code must not read FlashDevice: keep the values it needs in constants.
//
// A loader is built freestanding. Package initialization never runs, there
// is no heap, and a panic traps. Nothing here returns error, which is an
// interface: the helpers report success as a bool, and the entry points
// turn it into OK or Fail with Result.
package flashloader

// Version is the descriptor layout version the Device type follows.
const Version = 0x0101

// DeviceType is the kind of flash a loader programs.
type DeviceType uint16

const (
	Unknown       DeviceType = 0
	OnChip        DeviceType = 1 // on-chip flash
	External8Bit  DeviceType = 2 // external flash on an 8-bit bus
	External16Bit DeviceType = 3 // external flash on a 16-bit bus
	External32Bit DeviceType = 4 // external flash on a 32-bit bus
	ExternalSPI   DeviceType = 5 // external flash on SPI or QSPI
)

// Sector describes a run of sectors of one size: every sector from Offset,
// relative to Device.Base, up to the next Sector's Offset is Size bytes.
type Sector struct {
	Size   uint32
	Offset uint32
}

// End marks the end of the sector list: the entry after the last run of
// sectors has End in both fields, {Size: End, Offset: End}. Go has no struct
// constants, and a descriptor that copied a Sector variable would need
// initialization code, which never runs in a loader.
const End = 0xFFFF_FFFF

// MaxSectors is the length of the CMSIS sector list.
const MaxSectors = 512

// Sectors is the sector list of a Device. Entries after the End entry are
// ignored.
type Sectors [MaxSectors]Sector

// Device is the CMSIS FlashDevice descriptor. Declare it in the loader as a
// composite literal of constants: initialization code never runs, so a value
// computed by a function call stays zero.
//
//	//sigo:section DevDscr
//	//sigo:export FlashDevice
//	var FlashDevice = flashloader.Device{ ... }
type Device struct {
	Version uint16     // descriptor layout version, Version
	Name    [128]byte  // device name, NUL-terminated
	Type    DeviceType // kind of flash
	Base    uint32     // address of the flash
	Size    uint32     // size of the flash in bytes
	// PageSize is the most bytes a host passes to ProgramPage at once.
	PageSize uint32
	_        uint32
	Empty    uint8 // value of an erased byte
	// ProgramTimeout is how long ProgramPage may take, in milliseconds.
	ProgramTimeout uint32
	// EraseTimeout is how long EraseSector may take, in milliseconds.
	EraseTimeout uint32
	Sectors      Sectors
}

// What the host is about to do, passed to Init and UnInit as fnc.
const (
	FuncErase   uint32 = 1
	FuncProgram uint32 = 2
	FuncVerify  uint32 = 3
)

// Result codes returned by the entry points.
const (
	OK   uint32 = 0
	Fail uint32 = 1
)

// Result returns OK if ok is true and Fail otherwise.
func Result(ok bool) uint32 {
	if ok {
		return OK
	}
	return Fail
}

// Register is a memory-mapped register, such as a pointer to a field of the
// chip's generated register structs.
type Register interface {
	Load() uint32
}

// Forever is a spin count with no practical bound: about 4 billion polls.
const Forever = ^uint32(0)

// WaitSet polls r until a bit of mask is set, at most spins times. It
// reports whether one was set: a missing or unwired device fails the call
// instead of hanging the host.
func WaitSet[R Register](r R, mask uint32, spins uint32) bool {
	for ; spins != 0; spins-- {
		if r.Load()&mask != 0 {
			return true
		}
	}
	return false
}

// WaitClear polls r until every bit of mask is clear, at most spins times,
// and reports whether they cleared.
func WaitClear[R Register](r R, mask uint32, spins uint32) bool {
	for ; spins != 0; spins-- {
		if r.Load()&mask == 0 {
			return true
		}
	}
	return false
}
