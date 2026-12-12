//go:build rp2350 || rp2350_riscv

package xip_ctrl

import (
	"unsafe"
	"volatile"
)

var (
	XipCtrl = (*_xipCtrl)(unsafe.Pointer(uintptr(0x400c8000)))
)

type _xipCtrl struct {
	Ctrl       RegisterCtrlType
	_          [4]byte
	Stat       RegisterStatType
	Ctrhit     RegisterCtrhitType
	Ctracc     RegisterCtraccType
	Streamaddr RegisterStreamaddrType
	Streamctr  RegisterStreamctrType
	Streamfifo RegisterStreamfifoType
}

// RegisterCtrlType Cache control register. Read-only from a Non-secure context.
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldEnsecureShift = 0
	RegisterCtrlFieldEnsecureMask  = 0x1
)

// GetEnsecure When 1, enable the cache for Secure accesses. When enabled, Secure XIP accesses to the cached (addr[26] == 0) window will query the cache, and QSPI accesses are performed only if the requested data is not present. When disabled, Secure access ignore the cache contents, and always access the QSPI interface. Accesses to the uncached (addr[26] == 1) window will never query the cache, irrespective of this bit. There is no cache-as-SRAM address window. Cache lines are allocated for SRAM-like use by individually pinning them, and keeping the cache enabled.
func (r *RegisterCtrlType) GetEnsecure() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnsecureMask) != 0
}

// SetEnsecure When 1, enable the cache for Secure accesses. When enabled, Secure XIP accesses to the cached (addr[26] == 0) window will query the cache, and QSPI accesses are performed only if the requested data is not present. When disabled, Secure access ignore the cache contents, and always access the QSPI interface. Accesses to the uncached (addr[26] == 1) window will never query the cache, irrespective of this bit. There is no cache-as-SRAM address window. Cache lines are allocated for SRAM-like use by individually pinning them, and keeping the cache enabled.
func (r *RegisterCtrlType) SetEnsecure(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnsecureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnsecureMask)
	}
}

const (
	RegisterCtrlFieldEnnonsecureShift = 1
	RegisterCtrlFieldEnnonsecureMask  = 0x2
)

// GetEnnonsecure When 1, enable the cache for Non-secure accesses. When enabled, Non-secure XIP accesses to the cached (addr[26] == 0) window will query the cache, and QSPI accesses are performed only if the requested data is not present. When disabled, Secure access ignore the cache contents, and always access the QSPI interface. Accesses to the uncached (addr[26] == 1) window will never query the cache, irrespective of this bit.
func (r *RegisterCtrlType) GetEnnonsecure() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnnonsecureMask) != 0
}

// SetEnnonsecure When 1, enable the cache for Non-secure accesses. When enabled, Non-secure XIP accesses to the cached (addr[26] == 0) window will query the cache, and QSPI accesses are performed only if the requested data is not present. When disabled, Secure access ignore the cache contents, and always access the QSPI interface. Accesses to the uncached (addr[26] == 1) window will never query the cache, irrespective of this bit.
func (r *RegisterCtrlType) SetEnnonsecure(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnnonsecureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnnonsecureMask)
	}
}

const (
	RegisterCtrlFieldPowerdownShift = 3
	RegisterCtrlFieldPowerdownMask  = 0x8
)

// GetPowerdown When 1, the cache memories are powered down. They retain state, but can not be accessed. This reduces static power dissipation. Writing 1 to this bit forces CTRL_EN_SECURE and CTRL_EN_NONSECURE to 0, i.e. the cache cannot be enabled when powered down.
func (r *RegisterCtrlType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPowerdownMask) != 0
}

// SetPowerdown When 1, the cache memories are powered down. They retain state, but can not be accessed. This reduces static power dissipation. Writing 1 to this bit forces CTRL_EN_SECURE and CTRL_EN_NONSECURE to 0, i.e. the cache cannot be enabled when powered down.
func (r *RegisterCtrlType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldPowerdownMask)
	}
}

const (
	RegisterCtrlFieldNouncachedsecShift = 4
	RegisterCtrlFieldNouncachedsecMask  = 0x10
)

// GetNouncachedsec When 1, Secure accesses to the uncached window (addr[27:26] == 1) will generate a bus error. This may reduce the number of SAU/MPU/PMP regions required to protect flash contents. Note this does not disable access to the uncached, untranslated window -- see NO_UNTRANSLATED_SEC.
func (r *RegisterCtrlType) GetNouncachedsec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldNouncachedsecMask) != 0
}

// SetNouncachedsec When 1, Secure accesses to the uncached window (addr[27:26] == 1) will generate a bus error. This may reduce the number of SAU/MPU/PMP regions required to protect flash contents. Note this does not disable access to the uncached, untranslated window -- see NO_UNTRANSLATED_SEC.
func (r *RegisterCtrlType) SetNouncachedsec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldNouncachedsecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldNouncachedsecMask)
	}
}

const (
	RegisterCtrlFieldNouncachednonsecShift = 5
	RegisterCtrlFieldNouncachednonsecMask  = 0x20
)

// GetNouncachednonsec When 1, Non-secure accesses to the uncached window (addr[27:26] == 1) will generate a bus error. This may reduce the number of SAU/MPU/PMP regions required to protect flash contents. Note this does not disable access to the uncached, untranslated window -- see NO_UNTRANSLATED_SEC.
func (r *RegisterCtrlType) GetNouncachednonsec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldNouncachednonsecMask) != 0
}

// SetNouncachednonsec When 1, Non-secure accesses to the uncached window (addr[27:26] == 1) will generate a bus error. This may reduce the number of SAU/MPU/PMP regions required to protect flash contents. Note this does not disable access to the uncached, untranslated window -- see NO_UNTRANSLATED_SEC.
func (r *RegisterCtrlType) SetNouncachednonsec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldNouncachednonsecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldNouncachednonsecMask)
	}
}

const (
	RegisterCtrlFieldNountranslatedsecShift = 6
	RegisterCtrlFieldNountranslatedsecMask  = 0x40
)

// GetNountranslatedsec When 1, Secure accesses to the uncached, untranslated window (addr[27:26] == 3) will generate a bus error.
func (r *RegisterCtrlType) GetNountranslatedsec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldNountranslatedsecMask) != 0
}

// SetNountranslatedsec When 1, Secure accesses to the uncached, untranslated window (addr[27:26] == 3) will generate a bus error.
func (r *RegisterCtrlType) SetNountranslatedsec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldNountranslatedsecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldNountranslatedsecMask)
	}
}

const (
	RegisterCtrlFieldNountranslatednonsecShift = 7
	RegisterCtrlFieldNountranslatednonsecMask  = 0x80
)

// GetNountranslatednonsec When 1, Non-secure accesses to the uncached, untranslated window (addr[27:26] == 3) will generate a bus error.
func (r *RegisterCtrlType) GetNountranslatednonsec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldNountranslatednonsecMask) != 0
}

// SetNountranslatednonsec When 1, Non-secure accesses to the uncached, untranslated window (addr[27:26] == 3) will generate a bus error.
func (r *RegisterCtrlType) SetNountranslatednonsec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldNountranslatednonsecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldNountranslatednonsecMask)
	}
}

const (
	RegisterCtrlFieldMaintnonsecShift = 8
	RegisterCtrlFieldMaintnonsecMask  = 0x100
)

// GetMaintnonsec When 0, Non-secure accesses to the cache maintenance address window (addr[27] == 1, addr[26] == 0) will generate a bus error. When 1, Non-secure accesses can perform cache maintenance operations by writing to the cache maintenance address window. Cache maintenance operations may be used to corrupt Secure data by invalidating cache lines inappropriately, or map Secure content into a Non-secure region by pinning cache lines. Therefore this bit should generally be set to 0, unless Secure code is not using the cache. Care should also be taken to clear the cache data memory and tag memory before granting maintenance operations to Non-secure code.
func (r *RegisterCtrlType) GetMaintnonsec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldMaintnonsecMask) != 0
}

// SetMaintnonsec When 0, Non-secure accesses to the cache maintenance address window (addr[27] == 1, addr[26] == 0) will generate a bus error. When 1, Non-secure accesses can perform cache maintenance operations by writing to the cache maintenance address window. Cache maintenance operations may be used to corrupt Secure data by invalidating cache lines inappropriately, or map Secure content into a Non-secure region by pinning cache lines. Therefore this bit should generally be set to 0, unless Secure code is not using the cache. Care should also be taken to clear the cache data memory and tag memory before granting maintenance operations to Non-secure code.
func (r *RegisterCtrlType) SetMaintnonsec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldMaintnonsecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldMaintnonsecMask)
	}
}

const (
	RegisterCtrlFieldSplitwaysShift = 9
	RegisterCtrlFieldSplitwaysMask  = 0x200
)

// GetSplitways When 1, route all cached+Secure accesses to way 0 of the cache, and route all cached+Non-secure accesses to way 1 of the cache. This partitions the cache into two half-sized direct-mapped regions, such that Non-secure code can not observe cache line state changes caused by Secure execution. A full cache flush is required when changing the value of SPLIT_WAYS. The flush should be performed whilst SPLIT_WAYS is 0, so that both cache ways are accessible for invalidation.
func (r *RegisterCtrlType) GetSplitways() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSplitwaysMask) != 0
}

// SetSplitways When 1, route all cached+Secure accesses to way 0 of the cache, and route all cached+Non-secure accesses to way 1 of the cache. This partitions the cache into two half-sized direct-mapped regions, such that Non-secure code can not observe cache line state changes caused by Secure execution. A full cache flush is required when changing the value of SPLIT_WAYS. The flush should be performed whilst SPLIT_WAYS is 0, so that both cache ways are accessible for invalidation.
func (r *RegisterCtrlType) SetSplitways(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSplitwaysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSplitwaysMask)
	}
}

const (
	RegisterCtrlFieldWritablem0Shift = 10
	RegisterCtrlFieldWritablem0Mask  = 0x400
)

// GetWritablem0 If 1, enable writes to XIP memory window 0 (addresses 0x10000000 through 0x10ffffff, and their uncached mirrors). If 0, this region is read-only. XIP memory is *read-only by default*. This bit must be set to enable writes if a RAM device is attached on QSPI chip select 0. The default read-only behaviour avoids two issues with writing to a read-only QSPI device (e.g. flash). First, a write will initially appear to succeed due to caching, but the data will eventually be lost when the written line is evicted, causing unpredictable behaviour. Second, when a written line is evicted, it will cause a write command to be issued to the flash, which can break the flash out of its continuous read mode. After this point, flash reads will return garbage. This is a security concern, as it allows Non-secure software to break Secure flash reads if it has permission to write to any flash address. Note the read-only behaviour is implemented by downgrading writes to reads, so writes will still cause allocation of an address, but have no other effect.
func (r *RegisterCtrlType) GetWritablem0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWritablem0Mask) != 0
}

// SetWritablem0 If 1, enable writes to XIP memory window 0 (addresses 0x10000000 through 0x10ffffff, and their uncached mirrors). If 0, this region is read-only. XIP memory is *read-only by default*. This bit must be set to enable writes if a RAM device is attached on QSPI chip select 0. The default read-only behaviour avoids two issues with writing to a read-only QSPI device (e.g. flash). First, a write will initially appear to succeed due to caching, but the data will eventually be lost when the written line is evicted, causing unpredictable behaviour. Second, when a written line is evicted, it will cause a write command to be issued to the flash, which can break the flash out of its continuous read mode. After this point, flash reads will return garbage. This is a security concern, as it allows Non-secure software to break Secure flash reads if it has permission to write to any flash address. Note the read-only behaviour is implemented by downgrading writes to reads, so writes will still cause allocation of an address, but have no other effect.
func (r *RegisterCtrlType) SetWritablem0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldWritablem0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWritablem0Mask)
	}
}

const (
	RegisterCtrlFieldWritablem1Shift = 11
	RegisterCtrlFieldWritablem1Mask  = 0x800
)

// GetWritablem1 If 1, enable writes to XIP memory window 1 (addresses 0x11000000 through 0x11ffffff, and their uncached mirrors). If 0, this region is read-only. XIP memory is *read-only by default*. This bit must be set to enable writes if a RAM device is attached on QSPI chip select 1. The default read-only behaviour avoids two issues with writing to a read-only QSPI device (e.g. flash). First, a write will initially appear to succeed due to caching, but the data will eventually be lost when the written line is evicted, causing unpredictable behaviour. Second, when a written line is evicted, it will cause a write command to be issued to the flash, which can break the flash out of its continuous read mode. After this point, flash reads will return garbage. This is a security concern, as it allows Non-secure software to break Secure flash reads if it has permission to write to any flash address. Note the read-only behaviour is implemented by downgrading writes to reads, so writes will still cause allocation of an address, but have no other effect.
func (r *RegisterCtrlType) GetWritablem1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWritablem1Mask) != 0
}

// SetWritablem1 If 1, enable writes to XIP memory window 1 (addresses 0x11000000 through 0x11ffffff, and their uncached mirrors). If 0, this region is read-only. XIP memory is *read-only by default*. This bit must be set to enable writes if a RAM device is attached on QSPI chip select 1. The default read-only behaviour avoids two issues with writing to a read-only QSPI device (e.g. flash). First, a write will initially appear to succeed due to caching, but the data will eventually be lost when the written line is evicted, causing unpredictable behaviour. Second, when a written line is evicted, it will cause a write command to be issued to the flash, which can break the flash out of its continuous read mode. After this point, flash reads will return garbage. This is a security concern, as it allows Non-secure software to break Secure flash reads if it has permission to write to any flash address. Note the read-only behaviour is implemented by downgrading writes to reads, so writes will still cause allocation of an address, but have no other effect.
func (r *RegisterCtrlType) SetWritablem1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldWritablem1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWritablem1Mask)
	}
}

type RegisterStatType uint32

func (r *RegisterStatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatFieldFifoemptyShift = 1
	RegisterStatFieldFifoemptyMask  = 0x2
)

// GetFifoempty When 1, indicates the XIP streaming FIFO is completely empty.
func (r *RegisterStatType) GetFifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldFifoemptyMask) != 0
}

const (
	RegisterStatFieldFifofullShift = 2
	RegisterStatFieldFifofullMask  = 0x4
)

// GetFifofull When 1, indicates the XIP streaming FIFO is completely full. The streaming FIFO is 2 entries deep, so the full and empty flag allow its level to be ascertained.
func (r *RegisterStatType) GetFifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldFifofullMask) != 0
}

// RegisterCtrhitType Cache Hit counter
type RegisterCtrhitType uint32

func (r *RegisterCtrhitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrhitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrhitType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrhitType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCtrhitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrhitFieldCtrhitShift = 0
	RegisterCtrhitFieldCtrhitMask  = 0xffffffff
)

// GetCtrhit A 32 bit saturating counter that increments upon each cache hit, i.e. when an XIP access is serviced directly from cached data. Write any value to clear.
func (r *RegisterCtrhitType) GetCtrhit() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCtrhitFieldCtrhitMask) >> RegisterCtrhitFieldCtrhitShift)
}

// ClearCtrhit A 32 bit saturating counter that increments upon each cache hit, i.e. when an XIP access is serviced directly from cached data. Write any value to clear.
//
// ClearCtrhit clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrhitType) ClearCtrhit(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCtrhitFieldCtrhitShift) & RegisterCtrhitFieldCtrhitMask))
}

// RegisterCtraccType Cache Access counter
type RegisterCtraccType uint32

func (r *RegisterCtraccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtraccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtraccType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtraccType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCtraccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtraccFieldCtraccShift = 0
	RegisterCtraccFieldCtraccMask  = 0xffffffff
)

// GetCtracc A 32 bit saturating counter that increments upon each XIP access, whether the cache is hit or not. This includes noncacheable accesses. Write any value to clear.
func (r *RegisterCtraccType) GetCtracc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCtraccFieldCtraccMask) >> RegisterCtraccFieldCtraccShift)
}

// ClearCtracc A 32 bit saturating counter that increments upon each XIP access, whether the cache is hit or not. This includes noncacheable accesses. Write any value to clear.
//
// ClearCtracc clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtraccType) ClearCtracc(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCtraccFieldCtraccShift) & RegisterCtraccFieldCtraccMask))
}

// RegisterStreamaddrType FIFO stream address
type RegisterStreamaddrType uint32

func (r *RegisterStreamaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStreamaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStreamaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStreamaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStreamaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStreamaddrFieldStreamaddrShift = 2
	RegisterStreamaddrFieldStreamaddrMask  = 0xfffffffc
)

// GetStreamaddr The address of the next word to be streamed from flash to the streaming FIFO. Increments automatically after each flash access. Write the initial access address here before starting a streaming read.
func (r *RegisterStreamaddrType) GetStreamaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStreamaddrFieldStreamaddrMask) >> RegisterStreamaddrFieldStreamaddrShift)
}

// SetStreamaddr The address of the next word to be streamed from flash to the streaming FIFO. Increments automatically after each flash access. Write the initial access address here before starting a streaming read.
func (r *RegisterStreamaddrType) SetStreamaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStreamaddrFieldStreamaddrMask)|(uint32(value)<<RegisterStreamaddrFieldStreamaddrShift))
}

// RegisterStreamctrType FIFO stream control
type RegisterStreamctrType uint32

func (r *RegisterStreamctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStreamctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStreamctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStreamctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStreamctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStreamctrFieldStreamctrShift = 0
	RegisterStreamctrFieldStreamctrMask  = 0x3fffff
)

// GetStreamctr Write a nonzero value to start a streaming read. This will then progress in the background, using flash idle cycles to transfer a linear data block from flash to the streaming FIFO. Decrements automatically (1 at a time) as the stream progresses, and halts on reaching 0. Write 0 to halt an in-progress stream, and discard any in-flight read, so that a new stream can immediately be started (after draining the FIFO and reinitialising STREAM_ADDR)
func (r *RegisterStreamctrType) GetStreamctr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStreamctrFieldStreamctrMask) >> RegisterStreamctrFieldStreamctrShift)
}

// SetStreamctr Write a nonzero value to start a streaming read. This will then progress in the background, using flash idle cycles to transfer a linear data block from flash to the streaming FIFO. Decrements automatically (1 at a time) as the stream progresses, and halts on reaching 0. Write 0 to halt an in-progress stream, and discard any in-flight read, so that a new stream can immediately be started (after draining the FIFO and reinitialising STREAM_ADDR)
func (r *RegisterStreamctrType) SetStreamctr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStreamctrFieldStreamctrMask)|(uint32(value)<<RegisterStreamctrFieldStreamctrShift))
}

// RegisterStreamfifoType FIFO stream data
type RegisterStreamfifoType uint32

func (r *RegisterStreamfifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStreamfifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStreamfifoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStreamfifoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStreamfifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStreamfifoFieldStreamfifoShift = 0
	RegisterStreamfifoFieldStreamfifoMask  = 0xffffffff
)

// GetStreamfifo Streamed data is buffered here, for retrieval by the system DMA. This FIFO can also be accessed via the XIP_AUX slave, to avoid exposing the DMA to bus stalls caused by other XIP traffic.
func (r *RegisterStreamfifoType) GetStreamfifo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStreamfifoFieldStreamfifoMask) >> RegisterStreamfifoFieldStreamfifoShift)
}
