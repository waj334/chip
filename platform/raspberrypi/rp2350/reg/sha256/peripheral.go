//go:build rp2350 || rp2350_riscv

package sha256

import (
	"unsafe"
	"volatile"
)

var (
	Sha256 = (*_sha256)(unsafe.Pointer(uintptr(0x400f8000)))
)

type _sha256 struct {
	Csr   RegisterCsrType
	Wdata RegisterWdataType
	Sum0  RegisterSum0Type
	Sum1  RegisterSum1Type
	Sum2  RegisterSum2Type
	Sum3  RegisterSum3Type
	Sum4  RegisterSum4Type
	Sum5  RegisterSum5Type
	Sum6  RegisterSum6Type
	Sum7  RegisterSum7Type
}

// RegisterCsrType Control and status register
type RegisterCsrType uint32

func (r *RegisterCsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1300)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1300)&^mask)
}

func (r *RegisterCsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsrFieldStartShift = 0
	RegisterCsrFieldStartMask  = 0x1
)

// GetStart Write 1 to prepare the SHA-256 core for a new checksum. The SUMx registers are initialised to the proper values (fractional bits of square roots of first 8 primes) and internal counters are cleared. This immediately forces WDATA_RDY and SUM_VLD high. START must be written before initiating a DMA transfer to the SHA-256 core, because the core will always request 16 transfers at a time (1 512-bit block). Additionally, the DMA channel should be configured for a multiple of 16 32-bit transfers.
func (r *RegisterCsrType) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldStartMask) != 0
}

// SetStart Write 1 to prepare the SHA-256 core for a new checksum. The SUMx registers are initialised to the proper values (fractional bits of square roots of first 8 primes) and internal counters are cleared. This immediately forces WDATA_RDY and SUM_VLD high. START must be written before initiating a DMA transfer to the SHA-256 core, because the core will always request 16 transfers at a time (1 512-bit block). Additionally, the DMA channel should be configured for a multiple of 16 32-bit transfers.
//
// SetStart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCsrType) SetStart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1300)|RegisterCsrFieldStartMask)
}

const (
	RegisterCsrFieldWdatardyShift = 1
	RegisterCsrFieldWdatardyMask  = 0x2
)

// GetWdatardy If 1, the SHA-256 core is ready to accept more data through the WDATA register. After writing 16 words, this flag will go low for 57 cycles whilst the core completes its digest.
func (r *RegisterCsrType) GetWdatardy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldWdatardyMask) != 0
}

const (
	RegisterCsrFieldSumvldShift = 2
	RegisterCsrFieldSumvldMask  = 0x4
)

// GetSumvld If 1, the SHA-256 checksum presented in registers SUM0 through SUM7 is currently valid. Goes low when WDATA is first written, then returns high once 16 words have been written and the digest of the current 512-bit block has subsequently completed.
func (r *RegisterCsrType) GetSumvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldSumvldMask) != 0
}

const (
	RegisterCsrFieldErrwdatanotrdyShift = 4
	RegisterCsrFieldErrwdatanotrdyMask  = 0x10
)

// GetErrwdatanotrdy Set when a write occurs whilst the SHA-256 core is not ready for data (WDATA_RDY is low). Write one to clear.
func (r *RegisterCsrType) GetErrwdatanotrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldErrwdatanotrdyMask) != 0
}

// ClearErrwdatanotrdy Set when a write occurs whilst the SHA-256 core is not ready for data (WDATA_RDY is low). Write one to clear.
//
// ClearErrwdatanotrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCsrType) ClearErrwdatanotrdy() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1300)|RegisterCsrFieldErrwdatanotrdyMask)
}

type RegisterCsrFieldDma_sizeEnumType uint8

const (
	RegisterCsrFieldDmasizeEnum8bit  RegisterCsrFieldDma_sizeEnumType = 0x0
	RegisterCsrFieldDmasizeEnum16bit RegisterCsrFieldDma_sizeEnumType = 0x1
	RegisterCsrFieldDmasizeEnum32bit RegisterCsrFieldDma_sizeEnumType = 0x2

	RegisterCsrFieldDmasizeShift = 8
	RegisterCsrFieldDmasizeMask  = 0x300
)

// GetDmasize Configure DREQ logic for the correct DMA data size. Must be configured before the DMA channel is triggered. The SHA-256 core's DREQ logic requests one entire block of data at once, since there is no FIFO, and data goes straight into the core's message schedule and digest hardware. Therefore, when transferring data with DMA, CSR_DMA_SIZE must be configured in advance so that the correct number of transfers can be requested per block.
func (r *RegisterCsrType) GetDmasize() RegisterCsrFieldDma_sizeEnumType {
	return RegisterCsrFieldDma_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldDmasizeMask) >> RegisterCsrFieldDmasizeShift)
}

// SetDmasize Configure DREQ logic for the correct DMA data size. Must be configured before the DMA channel is triggered. The SHA-256 core's DREQ logic requests one entire block of data at once, since there is no FIFO, and data goes straight into the core's message schedule and digest hardware. Therefore, when transferring data with DMA, CSR_DMA_SIZE must be configured in advance so that the correct number of transfers can be requested per block.
func (r *RegisterCsrType) SetDmasize(value RegisterCsrFieldDma_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1000)|(uint32(value)<<RegisterCsrFieldDmasizeShift))
}

const (
	RegisterCsrFieldBswapShift = 12
	RegisterCsrFieldBswapMask  = 0x1000
)

// GetBswap Enable byte swapping of 32-bit values at the point they are committed to the SHA message scheduler. This block's bus interface assembles byte/halfword data into message words in little-endian order, so that DMAing the same buffer with different transfer sizes always gives the same result on a little-endian system like RP2350. However, when marshalling bytes into blocks, SHA expects that the first byte is the *most significant* in each message word. To resolve this, once the bus interface has accumulated 32 bits of data (either a word write, two halfword writes in little-endian order, or four byte writes in little-endian order) the final value can be byte-swapped before passing to the actual SHA core. This feature is enabled by default because using the SHA core to checksum byte buffers is expected to be more common than having preformatted SHA message words lying around.
func (r *RegisterCsrType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldBswapMask) != 0
}

// SetBswap Enable byte swapping of 32-bit values at the point they are committed to the SHA message scheduler. This block's bus interface assembles byte/halfword data into message words in little-endian order, so that DMAing the same buffer with different transfer sizes always gives the same result on a little-endian system like RP2350. However, when marshalling bytes into blocks, SHA expects that the first byte is the *most significant* in each message word. To resolve this, once the bus interface has accumulated 32 bits of data (either a word write, two halfword writes in little-endian order, or four byte writes in little-endian order) the final value can be byte-swapped before passing to the actual SHA core. This feature is enabled by default because using the SHA core to checksum byte buffers is expected to be more common than having preformatted SHA message words lying around.
func (r *RegisterCsrType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x300)|RegisterCsrFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x300)&^RegisterCsrFieldBswapMask)
	}
}

// RegisterWdataType Write data register
type RegisterWdataType uint32

func (r *RegisterWdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdataFieldWdataShift = 0
	RegisterWdataFieldWdataMask  = 0xffffffff
)

// SetWdata After pulsing START and writing 16 words of data to this register, WDATA_RDY will go low and the SHA-256 core will complete the digest of the current 512-bit block. Software is responsible for ensuring the data is correctly padded and terminated to a whole number of 512-bit blocks. After this, WDATA_RDY will return high, and more data can be written (if any). This register supports word, halfword and byte writes, so that DMA from non-word-aligned buffers can be supported. The total amount of data per block remains the same (16 words, 32 halfwords or 64 bytes) and byte/halfword transfers must not be mixed within a block.
func (r *RegisterWdataType) SetWdata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdataFieldWdataMask)|(uint32(value)<<RegisterWdataFieldWdataShift))
}

// RegisterSum0Type 256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.
type RegisterSum0Type uint32

func (r *RegisterSum0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSum0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSum0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSum0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSum0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSum0FieldSum0Shift = 0
	RegisterSum0FieldSum0Mask  = 0xffffffff
)

func (r *RegisterSum0Type) GetSum0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSum0FieldSum0Mask) >> RegisterSum0FieldSum0Shift)
}

// RegisterSum1Type 256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.
type RegisterSum1Type uint32

func (r *RegisterSum1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSum1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSum1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSum1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSum1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSum1FieldSum1Shift = 0
	RegisterSum1FieldSum1Mask  = 0xffffffff
)

func (r *RegisterSum1Type) GetSum1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSum1FieldSum1Mask) >> RegisterSum1FieldSum1Shift)
}

// RegisterSum2Type 256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.
type RegisterSum2Type uint32

func (r *RegisterSum2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSum2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSum2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSum2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSum2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSum2FieldSum2Shift = 0
	RegisterSum2FieldSum2Mask  = 0xffffffff
)

func (r *RegisterSum2Type) GetSum2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSum2FieldSum2Mask) >> RegisterSum2FieldSum2Shift)
}

// RegisterSum3Type 256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.
type RegisterSum3Type uint32

func (r *RegisterSum3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSum3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSum3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSum3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSum3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSum3FieldSum3Shift = 0
	RegisterSum3FieldSum3Mask  = 0xffffffff
)

func (r *RegisterSum3Type) GetSum3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSum3FieldSum3Mask) >> RegisterSum3FieldSum3Shift)
}

// RegisterSum4Type 256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.
type RegisterSum4Type uint32

func (r *RegisterSum4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSum4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSum4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSum4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSum4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSum4FieldSum4Shift = 0
	RegisterSum4FieldSum4Mask  = 0xffffffff
)

func (r *RegisterSum4Type) GetSum4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSum4FieldSum4Mask) >> RegisterSum4FieldSum4Shift)
}

// RegisterSum5Type 256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.
type RegisterSum5Type uint32

func (r *RegisterSum5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSum5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSum5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSum5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSum5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSum5FieldSum5Shift = 0
	RegisterSum5FieldSum5Mask  = 0xffffffff
)

func (r *RegisterSum5Type) GetSum5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSum5FieldSum5Mask) >> RegisterSum5FieldSum5Shift)
}

// RegisterSum6Type 256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.
type RegisterSum6Type uint32

func (r *RegisterSum6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSum6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSum6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSum6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSum6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSum6FieldSum6Shift = 0
	RegisterSum6FieldSum6Mask  = 0xffffffff
)

func (r *RegisterSum6Type) GetSum6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSum6FieldSum6Mask) >> RegisterSum6FieldSum6Shift)
}

// RegisterSum7Type 256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.
type RegisterSum7Type uint32

func (r *RegisterSum7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSum7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSum7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSum7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSum7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSum7FieldSum7Shift = 0
	RegisterSum7FieldSum7Mask  = 0xffffffff
)

func (r *RegisterSum7Type) GetSum7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSum7FieldSum7Mask) >> RegisterSum7FieldSum7Shift)
}
