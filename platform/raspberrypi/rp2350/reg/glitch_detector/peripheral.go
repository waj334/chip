//go:build rp2350 || rp2350_riscv

package glitch_detector

import (
	"unsafe"
	"volatile"
)

var (
	GlitchDetector = (*_glitchDetector)(unsafe.Pointer(uintptr(0x40158000)))
)

type _glitchDetector struct {
	Arm         RegisterArmType
	Disarm      RegisterDisarmType
	Sensitivity RegisterSensitivityType
	Lock        RegisterLockType
	Trigstatus  RegisterTrigstatusType
	Trigforce   RegisterTrigforceType
}

// RegisterArmType Forcibly arm the glitch detectors, if they are not already armed by OTP. When armed, any individual detector trigger will cause a restart of the switched core power domain's power-on reset state machine. Glitch detector triggers are recorded accumulatively in TRIG_STATUS. If the system is reset by a glitch detector trigger, this is recorded in POWMAN_CHIP_RESET. This register is Secure read/write only.
type RegisterArmType uint32

func (r *RegisterArmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterArmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterArmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterArmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterArmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterArmFieldArmEnumType uint16

const (
	// RegisterArmFieldArmEnumNo Do not force the glitch detectors to be armed
	RegisterArmFieldArmEnumNo RegisterArmFieldArmEnumType = 0x5bad

	// RegisterArmFieldArmEnumYes Force the glitch detectors to be armed. (Any value other than ARM_NO counts as YES)
	RegisterArmFieldArmEnumYes RegisterArmFieldArmEnumType = 0x0

	RegisterArmFieldArmShift = 0
	RegisterArmFieldArmMask  = 0xffff
)

func (r *RegisterArmType) GetArm() RegisterArmFieldArmEnumType {
	return RegisterArmFieldArmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterArmFieldArmMask) >> RegisterArmFieldArmShift)
}

func (r *RegisterArmType) SetArm(value RegisterArmFieldArmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterArmFieldArmMask)|(uint32(value)<<RegisterArmFieldArmShift))
}

type RegisterDisarmType uint32

func (r *RegisterDisarmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDisarmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDisarmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDisarmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDisarmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDisarmFieldDisarmEnumType uint16

const (
	// RegisterDisarmFieldDisarmEnumNo Do not disarm the glitch detectors. (Any value other than DISARM_YES counts as NO)
	RegisterDisarmFieldDisarmEnumNo RegisterDisarmFieldDisarmEnumType = 0x0

	// RegisterDisarmFieldDisarmEnumYes Disarm the glitch detectors
	RegisterDisarmFieldDisarmEnumYes RegisterDisarmFieldDisarmEnumType = 0xdcaf

	RegisterDisarmFieldDisarmShift = 0
	RegisterDisarmFieldDisarmMask  = 0xffff
)

// GetDisarm Forcibly disarm the glitch detectors, if they are armed by OTP. Ignored if ARM is YES. This register is Secure read/write only.
func (r *RegisterDisarmType) GetDisarm() RegisterDisarmFieldDisarmEnumType {
	return RegisterDisarmFieldDisarmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDisarmFieldDisarmMask) >> RegisterDisarmFieldDisarmShift)
}

// SetDisarm Forcibly disarm the glitch detectors, if they are armed by OTP. Ignored if ARM is YES. This register is Secure read/write only.
func (r *RegisterDisarmType) SetDisarm(value RegisterDisarmFieldDisarmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDisarmFieldDisarmMask)|(uint32(value)<<RegisterDisarmFieldDisarmShift))
}

// RegisterSensitivityType Adjust the sensitivity of glitch detectors to values other than their OTP-provided defaults. This register is Secure read/write only.
type RegisterSensitivityType uint32

func (r *RegisterSensitivityType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSensitivityType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSensitivityType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSensitivityType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSensitivityType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSensitivityFieldDet0Shift = 0
	RegisterSensitivityFieldDet0Mask  = 0x3
)

// GetDet0 Set sensitivity for detector 0. Higher values are more sensitive.
func (r *RegisterSensitivityType) GetDet0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensitivityFieldDet0Mask) >> RegisterSensitivityFieldDet0Shift)
}

// SetDet0 Set sensitivity for detector 0. Higher values are more sensitive.
func (r *RegisterSensitivityType) SetDet0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensitivityFieldDet0Mask)|(uint32(value)<<RegisterSensitivityFieldDet0Shift))
}

const (
	RegisterSensitivityFieldDet1Shift = 2
	RegisterSensitivityFieldDet1Mask  = 0xc
)

// GetDet1 Set sensitivity for detector 1. Higher values are more sensitive.
func (r *RegisterSensitivityType) GetDet1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensitivityFieldDet1Mask) >> RegisterSensitivityFieldDet1Shift)
}

// SetDet1 Set sensitivity for detector 1. Higher values are more sensitive.
func (r *RegisterSensitivityType) SetDet1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensitivityFieldDet1Mask)|(uint32(value)<<RegisterSensitivityFieldDet1Shift))
}

const (
	RegisterSensitivityFieldDet2Shift = 4
	RegisterSensitivityFieldDet2Mask  = 0x30
)

// GetDet2 Set sensitivity for detector 2. Higher values are more sensitive.
func (r *RegisterSensitivityType) GetDet2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensitivityFieldDet2Mask) >> RegisterSensitivityFieldDet2Shift)
}

// SetDet2 Set sensitivity for detector 2. Higher values are more sensitive.
func (r *RegisterSensitivityType) SetDet2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensitivityFieldDet2Mask)|(uint32(value)<<RegisterSensitivityFieldDet2Shift))
}

const (
	RegisterSensitivityFieldDet3Shift = 6
	RegisterSensitivityFieldDet3Mask  = 0xc0
)

// GetDet3 Set sensitivity for detector 3. Higher values are more sensitive.
func (r *RegisterSensitivityType) GetDet3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensitivityFieldDet3Mask) >> RegisterSensitivityFieldDet3Shift)
}

// SetDet3 Set sensitivity for detector 3. Higher values are more sensitive.
func (r *RegisterSensitivityType) SetDet3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensitivityFieldDet3Mask)|(uint32(value)<<RegisterSensitivityFieldDet3Shift))
}

const (
	RegisterSensitivityFieldDet0invShift = 8
	RegisterSensitivityFieldDet0invMask  = 0x300
)

// GetDet0inv Must be the inverse of DET0, else the default value is used.
func (r *RegisterSensitivityType) GetDet0inv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensitivityFieldDet0invMask) >> RegisterSensitivityFieldDet0invShift)
}

// SetDet0inv Must be the inverse of DET0, else the default value is used.
func (r *RegisterSensitivityType) SetDet0inv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensitivityFieldDet0invMask)|(uint32(value)<<RegisterSensitivityFieldDet0invShift))
}

const (
	RegisterSensitivityFieldDet1invShift = 10
	RegisterSensitivityFieldDet1invMask  = 0xc00
)

// GetDet1inv Must be the inverse of DET1, else the default value is used.
func (r *RegisterSensitivityType) GetDet1inv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensitivityFieldDet1invMask) >> RegisterSensitivityFieldDet1invShift)
}

// SetDet1inv Must be the inverse of DET1, else the default value is used.
func (r *RegisterSensitivityType) SetDet1inv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensitivityFieldDet1invMask)|(uint32(value)<<RegisterSensitivityFieldDet1invShift))
}

const (
	RegisterSensitivityFieldDet2invShift = 12
	RegisterSensitivityFieldDet2invMask  = 0x3000
)

// GetDet2inv Must be the inverse of DET2, else the default value is used.
func (r *RegisterSensitivityType) GetDet2inv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensitivityFieldDet2invMask) >> RegisterSensitivityFieldDet2invShift)
}

// SetDet2inv Must be the inverse of DET2, else the default value is used.
func (r *RegisterSensitivityType) SetDet2inv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensitivityFieldDet2invMask)|(uint32(value)<<RegisterSensitivityFieldDet2invShift))
}

const (
	RegisterSensitivityFieldDet3invShift = 14
	RegisterSensitivityFieldDet3invMask  = 0xc000
)

// GetDet3inv Must be the inverse of DET3, else the default value is used.
func (r *RegisterSensitivityType) GetDet3inv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensitivityFieldDet3invMask) >> RegisterSensitivityFieldDet3invShift)
}

// SetDet3inv Must be the inverse of DET3, else the default value is used.
func (r *RegisterSensitivityType) SetDet3inv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensitivityFieldDet3invMask)|(uint32(value)<<RegisterSensitivityFieldDet3invShift))
}

type RegisterSensitivityFieldDefaultEnumType uint8

const (
	// RegisterSensitivityFieldDefaultEnumYes Use the default sensitivity configured in OTP for all detectors. (Any value other than DEFAULT_NO counts as YES)
	RegisterSensitivityFieldDefaultEnumYes RegisterSensitivityFieldDefaultEnumType = 0x0

	// RegisterSensitivityFieldDefaultEnumNo Do not use the default sensitivity configured in OTP. Instead use the value from this register.
	RegisterSensitivityFieldDefaultEnumNo RegisterSensitivityFieldDefaultEnumType = 0xde

	RegisterSensitivityFieldDefaultShift = 24
	RegisterSensitivityFieldDefaultMask  = 0xff000000
)

func (r *RegisterSensitivityType) GetDefault() RegisterSensitivityFieldDefaultEnumType {
	return RegisterSensitivityFieldDefaultEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSensitivityFieldDefaultMask) >> RegisterSensitivityFieldDefaultShift)
}

func (r *RegisterSensitivityType) SetDefault(value RegisterSensitivityFieldDefaultEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensitivityFieldDefaultMask)|(uint32(value)<<RegisterSensitivityFieldDefaultShift))
}

type RegisterLockType uint32

func (r *RegisterLockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLockFieldLockShift = 0
	RegisterLockFieldLockMask  = 0xff
)

// GetLock Write any nonzero value to disable writes to ARM, DISARM, SENSITIVITY and LOCK. This register is Secure read/write only.
func (r *RegisterLockType) GetLock() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldLockMask) >> RegisterLockFieldLockShift)
}

// SetLock Write any nonzero value to disable writes to ARM, DISARM, SENSITIVITY and LOCK. This register is Secure read/write only.
func (r *RegisterLockType) SetLock(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLockFieldLockMask)|(uint32(value)<<RegisterLockFieldLockShift))
}

// RegisterTrigstatusType Set when a detector output triggers. Write-1-clear. (May immediately return high if the detector remains in a failed state. Detectors can only be cleared by a full reset of the switched core power domain.) This register is Secure read/write only.
type RegisterTrigstatusType uint32

func (r *RegisterTrigstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrigstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTrigstatusType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTrigstatusType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterTrigstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrigstatusFieldDet0Shift = 0
	RegisterTrigstatusFieldDet0Mask  = 0x1
)

func (r *RegisterTrigstatusType) GetDet0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrigstatusFieldDet0Mask) != 0
}

// ClearDet0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTrigstatusType) ClearDet0() {
	volatile.StoreUint32((*uint32)(r), RegisterTrigstatusFieldDet0Mask)
}

const (
	RegisterTrigstatusFieldDet1Shift = 1
	RegisterTrigstatusFieldDet1Mask  = 0x2
)

func (r *RegisterTrigstatusType) GetDet1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrigstatusFieldDet1Mask) != 0
}

// ClearDet1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTrigstatusType) ClearDet1() {
	volatile.StoreUint32((*uint32)(r), RegisterTrigstatusFieldDet1Mask)
}

const (
	RegisterTrigstatusFieldDet2Shift = 2
	RegisterTrigstatusFieldDet2Mask  = 0x4
)

func (r *RegisterTrigstatusType) GetDet2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrigstatusFieldDet2Mask) != 0
}

// ClearDet2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTrigstatusType) ClearDet2() {
	volatile.StoreUint32((*uint32)(r), RegisterTrigstatusFieldDet2Mask)
}

const (
	RegisterTrigstatusFieldDet3Shift = 3
	RegisterTrigstatusFieldDet3Mask  = 0x8
)

func (r *RegisterTrigstatusType) GetDet3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrigstatusFieldDet3Mask) != 0
}

// ClearDet3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTrigstatusType) ClearDet3() {
	volatile.StoreUint32((*uint32)(r), RegisterTrigstatusFieldDet3Mask)
}

// RegisterTrigforceType Simulate the firing of one or more detectors. Writing ones to this register will set the matching bits in STATUS_TRIG. If the glitch detectors are currently armed, writing ones will also immediately reset the switched core power domain, and set the reset reason latches in POWMAN_CHIP_RESET to indicate a glitch detector resets. This register is Secure read/write only.
type RegisterTrigforceType uint32

func (r *RegisterTrigforceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrigforceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTrigforceType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTrigforceType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterTrigforceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrigforceFieldTrigforceShift = 0
	RegisterTrigforceFieldTrigforceMask  = 0xf
)

func (r *RegisterTrigforceType) GetTrigforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrigforceFieldTrigforceMask) >> RegisterTrigforceFieldTrigforceShift)
}

// ClearTrigforce clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterTrigforceType) ClearTrigforce(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterTrigforceFieldTrigforceShift) & RegisterTrigforceFieldTrigforceMask))
}
