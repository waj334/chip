//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package usb_device_endpoint

import (
	"volatile"
)

type PeripheralType = _usbDeviceEndpoint

type _usbDeviceEndpoint struct {
	Epcfg       RegisterEpcfgType
	_           [3]byte
	Epstatusclr RegisterEpstatusclrType
	Epstatusset RegisterEpstatussetType
	Epstatus    RegisterEpstatusType
	Epintflag   RegisterEpintflagType
	Epintenclr  RegisterEpintenclrType
	Epintenset  RegisterEpintensetType
	_           [22]byte
}

// RegisterEpcfgType Device End Point Configuration
type RegisterEpcfgType uint8

func (r *RegisterEpcfgType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpcfgType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterEpcfgType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterEpcfgType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterEpcfgType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpcfgFieldEptype0Shift = 0
	RegisterEpcfgFieldEptype0Mask  = 0x7
)

// GetEptype0 End Point Type 0
func (r *RegisterEpcfgType) GetEptype0() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterEpcfgFieldEptype0Mask) >> RegisterEpcfgFieldEptype0Shift)
}

// SetEptype0 End Point Type 0
func (r *RegisterEpcfgType) SetEptype0(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterEpcfgFieldEptype0Mask)|(uint8(value)<<RegisterEpcfgFieldEptype0Shift))
}

const (
	RegisterEpcfgFieldEptype1Shift = 4
	RegisterEpcfgFieldEptype1Mask  = 0x70
)

// GetEptype1 End Point Type 1
func (r *RegisterEpcfgType) GetEptype1() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterEpcfgFieldEptype1Mask) >> RegisterEpcfgFieldEptype1Shift)
}

// SetEptype1 End Point Type 1
func (r *RegisterEpcfgType) SetEptype1(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterEpcfgFieldEptype1Mask)|(uint8(value)<<RegisterEpcfgFieldEptype1Shift))
}

const (
	RegisterEpcfgFieldNyetdisShift = 7
	RegisterEpcfgFieldNyetdisMask  = 0x80
)

// GetNyetdis NYET Token Disable
func (r *RegisterEpcfgType) GetNyetdis() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpcfgFieldNyetdisMask) != 0
}

// SetNyetdis NYET Token Disable
func (r *RegisterEpcfgType) SetNyetdis(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEpcfgFieldNyetdisMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEpcfgFieldNyetdisMask)
	}
}

// RegisterEpstatusclrType Device End Point Pipe Status Clear
type RegisterEpstatusclrType uint8

func (r *RegisterEpstatusclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpstatusclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEpstatusclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEpstatusclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterEpstatusclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpstatusclrFieldDtgloutShift = 0
	RegisterEpstatusclrFieldDtgloutMask  = 0x1
)

// ClearDtglout Data Toggle OUT Clear
//
// ClearDtglout clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearDtglout() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldDtgloutMask)
}

const (
	RegisterEpstatusclrFieldDtglinShift = 1
	RegisterEpstatusclrFieldDtglinMask  = 0x2
)

// ClearDtglin Data Toggle IN Clear
//
// ClearDtglin clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearDtglin() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldDtglinMask)
}

const (
	RegisterEpstatusclrFieldCurbkShift = 2
	RegisterEpstatusclrFieldCurbkMask  = 0x4
)

// ClearCurbk Current Bank Clear
//
// ClearCurbk clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearCurbk() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldCurbkMask)
}

const (
	RegisterEpstatusclrFieldStallrq0Shift = 4
	RegisterEpstatusclrFieldStallrq0Mask  = 0x10
)

// ClearStallrq0 Stall 0 Request Clear
//
// ClearStallrq0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearStallrq0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldStallrq0Mask)
}

const (
	RegisterEpstatusclrFieldStallrq1Shift = 5
	RegisterEpstatusclrFieldStallrq1Mask  = 0x20
)

// ClearStallrq1 Stall 1 Request Clear
//
// ClearStallrq1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearStallrq1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldStallrq1Mask)
}

const (
	RegisterEpstatusclrFieldBk0rdyShift = 6
	RegisterEpstatusclrFieldBk0rdyMask  = 0x40
)

// ClearBk0rdy Bank 0 Ready Clear
//
// ClearBk0rdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearBk0rdy() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldBk0rdyMask)
}

const (
	RegisterEpstatusclrFieldBk1rdyShift = 7
	RegisterEpstatusclrFieldBk1rdyMask  = 0x80
)

// ClearBk1rdy Bank 1 Ready Clear
//
// ClearBk1rdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearBk1rdy() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldBk1rdyMask)
}

// RegisterEpstatussetType Device End Point Pipe Status Set
type RegisterEpstatussetType uint8

func (r *RegisterEpstatussetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpstatussetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEpstatussetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEpstatussetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterEpstatussetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpstatussetFieldDtgloutShift = 0
	RegisterEpstatussetFieldDtgloutMask  = 0x1
)

// SetDtglout Data Toggle OUT Set
//
// SetDtglout sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetDtglout() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldDtgloutMask)
}

const (
	RegisterEpstatussetFieldDtglinShift = 1
	RegisterEpstatussetFieldDtglinMask  = 0x2
)

// SetDtglin Data Toggle IN Set
//
// SetDtglin sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetDtglin() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldDtglinMask)
}

const (
	RegisterEpstatussetFieldCurbkShift = 2
	RegisterEpstatussetFieldCurbkMask  = 0x4
)

// SetCurbk Current Bank Set
//
// SetCurbk sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetCurbk() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldCurbkMask)
}

const (
	RegisterEpstatussetFieldStallrq0Shift = 4
	RegisterEpstatussetFieldStallrq0Mask  = 0x10
)

// SetStallrq0 Stall 0 Request Set
//
// SetStallrq0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetStallrq0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldStallrq0Mask)
}

const (
	RegisterEpstatussetFieldStallrq1Shift = 5
	RegisterEpstatussetFieldStallrq1Mask  = 0x20
)

// SetStallrq1 Stall 1 Request Set
//
// SetStallrq1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetStallrq1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldStallrq1Mask)
}

const (
	RegisterEpstatussetFieldBk0rdyShift = 6
	RegisterEpstatussetFieldBk0rdyMask  = 0x40
)

// SetBk0rdy Bank 0 Ready Set
//
// SetBk0rdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetBk0rdy() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldBk0rdyMask)
}

const (
	RegisterEpstatussetFieldBk1rdyShift = 7
	RegisterEpstatussetFieldBk1rdyMask  = 0x80
)

// SetBk1rdy Bank 1 Ready Set
//
// SetBk1rdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetBk1rdy() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldBk1rdyMask)
}

// RegisterEpstatusType Device End Point Pipe Status
type RegisterEpstatusType uint8

func (r *RegisterEpstatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpstatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterEpstatusType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterEpstatusType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterEpstatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpstatusFieldDtgloutShift = 0
	RegisterEpstatusFieldDtgloutMask  = 0x1
)

// GetDtglout Data Toggle Out
func (r *RegisterEpstatusType) GetDtglout() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldDtgloutMask) != 0
}

const (
	RegisterEpstatusFieldDtglinShift = 1
	RegisterEpstatusFieldDtglinMask  = 0x2
)

// GetDtglin Data Toggle In
func (r *RegisterEpstatusType) GetDtglin() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldDtglinMask) != 0
}

const (
	RegisterEpstatusFieldCurbkShift = 2
	RegisterEpstatusFieldCurbkMask  = 0x4
)

// GetCurbk Current Bank
func (r *RegisterEpstatusType) GetCurbk() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldCurbkMask) != 0
}

const (
	RegisterEpstatusFieldStallrq0Shift = 4
	RegisterEpstatusFieldStallrq0Mask  = 0x10
)

// GetStallrq0 Stall 0 Request
func (r *RegisterEpstatusType) GetStallrq0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldStallrq0Mask) != 0
}

const (
	RegisterEpstatusFieldStallrq1Shift = 5
	RegisterEpstatusFieldStallrq1Mask  = 0x20
)

// GetStallrq1 Stall 1 Request
func (r *RegisterEpstatusType) GetStallrq1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldStallrq1Mask) != 0
}

const (
	RegisterEpstatusFieldBk0rdyShift = 6
	RegisterEpstatusFieldBk0rdyMask  = 0x40
)

// GetBk0rdy Bank 0 Ready
func (r *RegisterEpstatusType) GetBk0rdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldBk0rdyMask) != 0
}

const (
	RegisterEpstatusFieldBk1rdyShift = 7
	RegisterEpstatusFieldBk1rdyMask  = 0x80
)

// GetBk1rdy Bank 1 Ready
func (r *RegisterEpstatusType) GetBk1rdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldBk1rdyMask) != 0
}

// RegisterEpintflagType Device End Point Interrupt Flag
type RegisterEpintflagType uint8

func (r *RegisterEpintflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpintflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEpintflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEpintflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterEpintflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpintflagFieldTrcpt0Shift = 0
	RegisterEpintflagFieldTrcpt0Mask  = 0x1
)

// GetTrcpt0 Transfer Complete 0
func (r *RegisterEpintflagType) GetTrcpt0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldTrcpt0Mask) != 0
}

// ClearTrcpt0 Transfer Complete 0
//
// ClearTrcpt0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearTrcpt0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldTrcpt0Mask)
}

const (
	RegisterEpintflagFieldTrcpt1Shift = 1
	RegisterEpintflagFieldTrcpt1Mask  = 0x2
)

// GetTrcpt1 Transfer Complete 1
func (r *RegisterEpintflagType) GetTrcpt1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldTrcpt1Mask) != 0
}

// ClearTrcpt1 Transfer Complete 1
//
// ClearTrcpt1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearTrcpt1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldTrcpt1Mask)
}

const (
	RegisterEpintflagFieldTrfail0Shift = 2
	RegisterEpintflagFieldTrfail0Mask  = 0x4
)

// GetTrfail0 Error Flow 0
func (r *RegisterEpintflagType) GetTrfail0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldTrfail0Mask) != 0
}

// ClearTrfail0 Error Flow 0
//
// ClearTrfail0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearTrfail0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldTrfail0Mask)
}

const (
	RegisterEpintflagFieldTrfail1Shift = 3
	RegisterEpintflagFieldTrfail1Mask  = 0x8
)

// GetTrfail1 Error Flow 1
func (r *RegisterEpintflagType) GetTrfail1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldTrfail1Mask) != 0
}

// ClearTrfail1 Error Flow 1
//
// ClearTrfail1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearTrfail1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldTrfail1Mask)
}

const (
	RegisterEpintflagFieldRxstpShift = 4
	RegisterEpintflagFieldRxstpMask  = 0x10
)

// GetRxstp Received Setup
func (r *RegisterEpintflagType) GetRxstp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldRxstpMask) != 0
}

// ClearRxstp Received Setup
//
// ClearRxstp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearRxstp() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldRxstpMask)
}

const (
	RegisterEpintflagFieldStall0Shift = 5
	RegisterEpintflagFieldStall0Mask  = 0x20
)

// GetStall0 Stall 0 In/Out
func (r *RegisterEpintflagType) GetStall0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldStall0Mask) != 0
}

// ClearStall0 Stall 0 In/Out
//
// ClearStall0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearStall0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldStall0Mask)
}

const (
	RegisterEpintflagFieldStall1Shift = 6
	RegisterEpintflagFieldStall1Mask  = 0x40
)

// GetStall1 Stall 1 In/Out
func (r *RegisterEpintflagType) GetStall1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldStall1Mask) != 0
}

// ClearStall1 Stall 1 In/Out
//
// ClearStall1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearStall1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldStall1Mask)
}

// RegisterEpintenclrType Device End Point Interrupt Clear Enable
type RegisterEpintenclrType uint8

func (r *RegisterEpintenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpintenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEpintenclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEpintenclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterEpintenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpintenclrFieldTrcpt0Shift = 0
	RegisterEpintenclrFieldTrcpt0Mask  = 0x1
)

// GetTrcpt0 Transfer Complete 0 Interrupt Disable
func (r *RegisterEpintenclrType) GetTrcpt0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldTrcpt0Mask) != 0
}

// ClearTrcpt0 Transfer Complete 0 Interrupt Disable
//
// ClearTrcpt0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearTrcpt0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldTrcpt0Mask)
}

const (
	RegisterEpintenclrFieldTrcpt1Shift = 1
	RegisterEpintenclrFieldTrcpt1Mask  = 0x2
)

// GetTrcpt1 Transfer Complete 1 Interrupt Disable
func (r *RegisterEpintenclrType) GetTrcpt1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldTrcpt1Mask) != 0
}

// ClearTrcpt1 Transfer Complete 1 Interrupt Disable
//
// ClearTrcpt1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearTrcpt1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldTrcpt1Mask)
}

const (
	RegisterEpintenclrFieldTrfail0Shift = 2
	RegisterEpintenclrFieldTrfail0Mask  = 0x4
)

// GetTrfail0 Error Flow 0 Interrupt Disable
func (r *RegisterEpintenclrType) GetTrfail0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldTrfail0Mask) != 0
}

// ClearTrfail0 Error Flow 0 Interrupt Disable
//
// ClearTrfail0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearTrfail0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldTrfail0Mask)
}

const (
	RegisterEpintenclrFieldTrfail1Shift = 3
	RegisterEpintenclrFieldTrfail1Mask  = 0x8
)

// GetTrfail1 Error Flow 1 Interrupt Disable
func (r *RegisterEpintenclrType) GetTrfail1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldTrfail1Mask) != 0
}

// ClearTrfail1 Error Flow 1 Interrupt Disable
//
// ClearTrfail1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearTrfail1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldTrfail1Mask)
}

const (
	RegisterEpintenclrFieldRxstpShift = 4
	RegisterEpintenclrFieldRxstpMask  = 0x10
)

// GetRxstp Received Setup Interrupt Disable
func (r *RegisterEpintenclrType) GetRxstp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldRxstpMask) != 0
}

// ClearRxstp Received Setup Interrupt Disable
//
// ClearRxstp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearRxstp() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldRxstpMask)
}

const (
	RegisterEpintenclrFieldStall0Shift = 5
	RegisterEpintenclrFieldStall0Mask  = 0x20
)

// GetStall0 Stall 0 Interrupt Disable
func (r *RegisterEpintenclrType) GetStall0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldStall0Mask) != 0
}

// ClearStall0 Stall 0 Interrupt Disable
//
// ClearStall0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearStall0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldStall0Mask)
}

const (
	RegisterEpintenclrFieldStall1Shift = 6
	RegisterEpintenclrFieldStall1Mask  = 0x40
)

// GetStall1 Stall 1 Interrupt Disable
func (r *RegisterEpintenclrType) GetStall1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldStall1Mask) != 0
}

// ClearStall1 Stall 1 Interrupt Disable
//
// ClearStall1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearStall1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldStall1Mask)
}

// RegisterEpintensetType Device End Point Interrupt Set Enable
type RegisterEpintensetType uint8

func (r *RegisterEpintensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpintensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEpintensetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEpintensetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterEpintensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpintensetFieldTrcpt0Shift = 0
	RegisterEpintensetFieldTrcpt0Mask  = 0x1
)

// GetTrcpt0 Transfer Complete 0 Interrupt Enable
func (r *RegisterEpintensetType) GetTrcpt0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldTrcpt0Mask) != 0
}

// SetTrcpt0 Transfer Complete 0 Interrupt Enable
//
// SetTrcpt0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetTrcpt0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldTrcpt0Mask)
}

const (
	RegisterEpintensetFieldTrcpt1Shift = 1
	RegisterEpintensetFieldTrcpt1Mask  = 0x2
)

// GetTrcpt1 Transfer Complete 1 Interrupt Enable
func (r *RegisterEpintensetType) GetTrcpt1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldTrcpt1Mask) != 0
}

// SetTrcpt1 Transfer Complete 1 Interrupt Enable
//
// SetTrcpt1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetTrcpt1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldTrcpt1Mask)
}

const (
	RegisterEpintensetFieldTrfail0Shift = 2
	RegisterEpintensetFieldTrfail0Mask  = 0x4
)

// GetTrfail0 Error Flow 0 Interrupt Enable
func (r *RegisterEpintensetType) GetTrfail0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldTrfail0Mask) != 0
}

// SetTrfail0 Error Flow 0 Interrupt Enable
//
// SetTrfail0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetTrfail0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldTrfail0Mask)
}

const (
	RegisterEpintensetFieldTrfail1Shift = 3
	RegisterEpintensetFieldTrfail1Mask  = 0x8
)

// GetTrfail1 Error Flow 1 Interrupt Enable
func (r *RegisterEpintensetType) GetTrfail1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldTrfail1Mask) != 0
}

// SetTrfail1 Error Flow 1 Interrupt Enable
//
// SetTrfail1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetTrfail1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldTrfail1Mask)
}

const (
	RegisterEpintensetFieldRxstpShift = 4
	RegisterEpintensetFieldRxstpMask  = 0x10
)

// GetRxstp Received Setup Interrupt Enable
func (r *RegisterEpintensetType) GetRxstp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldRxstpMask) != 0
}

// SetRxstp Received Setup Interrupt Enable
//
// SetRxstp sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetRxstp() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldRxstpMask)
}

const (
	RegisterEpintensetFieldStall0Shift = 5
	RegisterEpintensetFieldStall0Mask  = 0x20
)

// GetStall0 Stall 0 Interrupt Enable
func (r *RegisterEpintensetType) GetStall0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldStall0Mask) != 0
}

// SetStall0 Stall 0 Interrupt Enable
//
// SetStall0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetStall0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldStall0Mask)
}

const (
	RegisterEpintensetFieldStall1Shift = 6
	RegisterEpintensetFieldStall1Mask  = 0x40
)

// GetStall1 Stall 1 Interrupt Enable
func (r *RegisterEpintensetType) GetStall1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldStall1Mask) != 0
}

// SetStall1 Stall 1 Interrupt Enable
//
// SetStall1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetStall1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldStall1Mask)
}
