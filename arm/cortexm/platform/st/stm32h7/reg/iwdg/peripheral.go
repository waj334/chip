//go:build stm32h7

package iwdg

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Iwdg1 = (*_iwdg)(unsafe.Pointer(uintptr(0x58004800)))
	Iwdg2 = (*_iwdg)(unsafe.Pointer(uintptr(0x58004c00)))

	Instances = [2]*_iwdg{
		Iwdg1,
		Iwdg2,
	}
)

type _iwdg struct {
	Kr   RegisterKrType
	Pr   RegisterPrType
	Rlr  RegisterRlrType
	Sr   RegisterSrType
	Winr RegisterWinrType
}

// RegisterKrType Key register
type RegisterKrType uint32

func (r *RegisterKrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKrFieldKeyShift = 0
	RegisterKrFieldKeyMask  = 0xffff
)

// GetKey Key value (write only, read 0x0000) These bits must be written by software at regular intervals with the key value 0xAAAA, otherwise the watchdog generates a reset when the counter reaches 0. Writing the key value 0x5555 to enable access to the IWDG_PR, IWDG_RLR and IWDG_WINR registers (see Section23.3.6: Register access protection) Writing the key value CCCCh starts the watchdog (except if the hardware watchdog option is selected)
func (r *RegisterKrType) GetKey() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKrFieldKeyMask) >> RegisterKrFieldKeyShift)
}

// SetKey Key value (write only, read 0x0000) These bits must be written by software at regular intervals with the key value 0xAAAA, otherwise the watchdog generates a reset when the counter reaches 0. Writing the key value 0x5555 to enable access to the IWDG_PR, IWDG_RLR and IWDG_WINR registers (see Section23.3.6: Register access protection) Writing the key value CCCCh starts the watchdog (except if the hardware watchdog option is selected)
func (r *RegisterKrType) SetKey(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKrFieldKeyMask)|(uint32(value)<<RegisterKrFieldKeyShift))
}

// RegisterPrType Prescaler register
type RegisterPrType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterPrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterPrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterPrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterPrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrFieldPrShift = 0
	RegisterPrFieldPrMask  = 0x7
)

// GetPr Prescaler divider These bits are write access protected see Section23.3.6: Register access protection. They are written by software to select the prescaler divider feeding the counter clock. PVU bit of IWDG_SR must be reset in order to be able to change the prescaler divider. Note: Reading this register returns the prescaler value from the VDD voltage domain. This value may not be up to date/valid if a write operation to this register is ongoing. For this reason the value read from this register is valid only when the PVU bit in the IWDG_SR register is reset.
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPrType) GetPr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrFieldPrMask) >> RegisterPrFieldPrShift)
}

// SetPr Prescaler divider These bits are write access protected see Section23.3.6: Register access protection. They are written by software to select the prescaler divider feeding the counter clock. PVU bit of IWDG_SR must be reset in order to be able to change the prescaler divider. Note: Reading this register returns the prescaler value from the VDD voltage domain. This value may not be up to date/valid if a write operation to this register is ongoing. For this reason the value read from this register is valid only when the PVU bit in the IWDG_SR register is reset.
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPrType) SetPr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrFieldPrMask)|(uint32(value)<<RegisterPrFieldPrShift))
	r.WaitWrite()
}

// RegisterPrValue is a whole value of the PR register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterPrValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterPrType) LoadValue() RegisterPrValue {
	return RegisterPrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterPrType) StoreValue(v RegisterPrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetPr returns the PR field of v.
func (v RegisterPrValue) GetPr() uint8 {
	return uint8((v & RegisterPrFieldPrMask) >> RegisterPrFieldPrShift)
}

// WithPr returns v with the PR field set to value.
func (v RegisterPrValue) WithPr(value uint8) RegisterPrValue {
	return (v &^ RegisterPrFieldPrMask) | ((RegisterPrValue(value) << RegisterPrFieldPrShift) & RegisterPrFieldPrMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SR.PVU is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterPrType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 8)))&0x1 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SR.PVU is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterPrType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 8)))&0x1 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterPrType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterRlrType Reload register
type RegisterRlrType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterRlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterRlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterRlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterRlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterRlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRlrFieldRlShift = 0
	RegisterRlrFieldRlMask  = 0xfff
)

// GetRl Watchdog counter reload value These bits are write access protected see Section23.3.6. They are written by software to define the value to be loaded in the watchdog counter each time the value 0xAAAA is written in the IWDG_KR register. The watchdog counter counts down from this value. The timeout period is a function of this value and the clock prescaler. Refer to the datasheet for the timeout information. The RVU bit in the IWDG_SR register must be reset in order to be able to change the reload value. Note: Reading this register returns the reload value from the VDD voltage domain. This value may not be up to date/valid if a write operation to this register is ongoing on this register. For this reason the value read from this register is valid only when the RVU bit in the IWDG_SR register is reset.
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterRlrType) GetRl() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRlrFieldRlMask) >> RegisterRlrFieldRlShift)
}

// SetRl Watchdog counter reload value These bits are write access protected see Section23.3.6. They are written by software to define the value to be loaded in the watchdog counter each time the value 0xAAAA is written in the IWDG_KR register. The watchdog counter counts down from this value. The timeout period is a function of this value and the clock prescaler. Refer to the datasheet for the timeout information. The RVU bit in the IWDG_SR register must be reset in order to be able to change the reload value. Note: Reading this register returns the reload value from the VDD voltage domain. This value may not be up to date/valid if a write operation to this register is ongoing on this register. For this reason the value read from this register is valid only when the RVU bit in the IWDG_SR register is reset.
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterRlrType) SetRl(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRlrFieldRlMask)|(uint32(value)<<RegisterRlrFieldRlShift))
	r.WaitWrite()
}

// RegisterRlrValue is a whole value of the RLR register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterRlrValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterRlrType) LoadValue() RegisterRlrValue {
	return RegisterRlrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterRlrType) StoreValue(v RegisterRlrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetRl returns the RL field of v.
func (v RegisterRlrValue) GetRl() uint16 {
	return uint16((v & RegisterRlrFieldRlMask) >> RegisterRlrFieldRlShift)
}

// WithRl returns v with the RL field set to value.
func (v RegisterRlrValue) WithRl(value uint16) RegisterRlrValue {
	return (v &^ RegisterRlrFieldRlMask) | ((RegisterRlrValue(value) << RegisterRlrFieldRlShift) & RegisterRlrFieldRlMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SR.RVU is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterRlrType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 4)))&0x2 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SR.RVU is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterRlrType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 4)))&0x2 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterRlrType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterSrType Status register
type RegisterSrType uint32

func (r *RegisterSrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrFieldPvuShift = 0
	RegisterSrFieldPvuMask  = 0x1
)

// GetPvu Watchdog prescaler value update This bit is set by hardware to indicate that an update of the prescaler value is ongoing. It is reset by hardware when the prescaler update operation is completed in the VDD voltage domain (takes up to 5 RC 40 kHz cycles). Prescaler value can be updated only when PVU bit is reset.
func (r *RegisterSrType) GetPvu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldPvuMask) != 0
}

// SetPvu Watchdog prescaler value update This bit is set by hardware to indicate that an update of the prescaler value is ongoing. It is reset by hardware when the prescaler update operation is completed in the VDD voltage domain (takes up to 5 RC 40 kHz cycles). Prescaler value can be updated only when PVU bit is reset.
func (r *RegisterSrType) SetPvu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSrFieldPvuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSrFieldPvuMask)
	}
}

const (
	RegisterSrFieldRvuShift = 1
	RegisterSrFieldRvuMask  = 0x2
)

// GetRvu Watchdog counter reload value update This bit is set by hardware to indicate that an update of the reload value is ongoing. It is reset by hardware when the reload value update operation is completed in the VDD voltage domain (takes up to 5 RC 40 kHz cycles). Reload value can be updated only when RVU bit is reset.
func (r *RegisterSrType) GetRvu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldRvuMask) != 0
}

// SetRvu Watchdog counter reload value update This bit is set by hardware to indicate that an update of the reload value is ongoing. It is reset by hardware when the reload value update operation is completed in the VDD voltage domain (takes up to 5 RC 40 kHz cycles). Reload value can be updated only when RVU bit is reset.
func (r *RegisterSrType) SetRvu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSrFieldRvuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSrFieldRvuMask)
	}
}

const (
	RegisterSrFieldWvuShift = 2
	RegisterSrFieldWvuMask  = 0x4
)

// GetWvu Watchdog counter window value update This bit is set by hardware to indicate that an update of the window value is ongoing. It is reset by hardware when the reload value update operation is completed in the VDD voltage domain (takes up to 5 RC 40 kHz cycles). Window value can be updated only when WVU bit is reset. This bit is generated only if generic window = 1
func (r *RegisterSrType) GetWvu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldWvuMask) != 0
}

// SetWvu Watchdog counter window value update This bit is set by hardware to indicate that an update of the window value is ongoing. It is reset by hardware when the reload value update operation is completed in the VDD voltage domain (takes up to 5 RC 40 kHz cycles). Window value can be updated only when WVU bit is reset. This bit is generated only if generic window = 1
func (r *RegisterSrType) SetWvu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSrFieldWvuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSrFieldWvuMask)
	}
}

// RegisterWinrType Window register
type RegisterWinrType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWinrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterWinrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterWinrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterWinrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterWinrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWinrFieldWinShift = 0
	RegisterWinrFieldWinMask  = 0xfff
)

// GetWin Watchdog counter window value These bits are write access protected see Section23.3.6. These bits contain the high limit of the window value to be compared to the downcounter. To prevent a reset, the downcounter must be reloaded when its value is lower than the window register value and greater than 0x0 The WVU bit in the IWDG_SR register must be reset in order to be able to change the reload value. Note: Reading this register returns the reload value from the VDD voltage domain. This value may not be valid if a write operation to this register is ongoing. For this reason the value read from this register is valid only when the WVU bit in the IWDG_SR register is reset.
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWinrType) GetWin() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWinrFieldWinMask) >> RegisterWinrFieldWinShift)
}

// SetWin Watchdog counter window value These bits are write access protected see Section23.3.6. These bits contain the high limit of the window value to be compared to the downcounter. To prevent a reset, the downcounter must be reloaded when its value is lower than the window register value and greater than 0x0 The WVU bit in the IWDG_SR register must be reset in order to be able to change the reload value. Note: Reading this register returns the reload value from the VDD voltage domain. This value may not be valid if a write operation to this register is ongoing. For this reason the value read from this register is valid only when the WVU bit in the IWDG_SR register is reset.
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWinrType) SetWin(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWinrFieldWinMask)|(uint32(value)<<RegisterWinrFieldWinShift))
	r.WaitWrite()
}

// RegisterWinrValue is a whole value of the WINR register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterWinrValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterWinrType) LoadValue() RegisterWinrValue {
	return RegisterWinrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterWinrType) StoreValue(v RegisterWinrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetWin returns the WIN field of v.
func (v RegisterWinrValue) GetWin() uint16 {
	return uint16((v & RegisterWinrFieldWinMask) >> RegisterWinrFieldWinShift)
}

// WithWin returns v with the WIN field set to value.
func (v RegisterWinrValue) WithWin(value uint16) RegisterWinrValue {
	return (v &^ RegisterWinrFieldWinMask) | ((RegisterWinrValue(value) << RegisterWinrFieldWinShift) & RegisterWinrFieldWinMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SR.WVU is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterWinrType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -4)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SR.WVU is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterWinrType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -4)))&0x4 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterWinrType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}
